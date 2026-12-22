package kotlin

import (
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

// sourceRange records a start-inclusive, end-exclusive byte interval in Kotlin
// source. disabled marks a skipped declaration/block; nested marks @Nested.
type sourceRange struct {
	start, end int
	disabled   bool
	nested     bool
}

// analyzeKotlinSource returns masked source, class-body ranges, and disabled
// Kotest block ranges. Class syntax is read from masked text so comments and
// literal contents cannot imitate brackets or keywords; Kotest titles are read
// from raw source because their text determines whether a block starts with "!".
func analyzeKotlinSource(src string) (string, []sourceRange, []sourceRange) {
	masked := parser.Mask(src, func(i int) int {
		if end, ok := skipCommentOrQuoted(src, i); ok {
			return end
		}
		return i
	})
	return masked, kotlinClassRanges(masked), kotestSkipRanges(src)
}

// kotlinClassRanges returns class/interface/object suite ranges and records
// class-level @Disabled, @Ignore, or Kotest @Ignored plus @Nested metadata.
func kotlinClassRanges(src string) []sourceRange {
	var ranges []sourceRange
	for i := 0; i < len(src); {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		word, length := kotlinClassKeyword(src, i)
		if word == "" {
			i++
			continue
		}
		open := findKotlinClassBody(src, i+length)
		if open < 0 || open >= len(src) || src[open] != '{' {
			i += length
			continue
		}
		close := findMatchingBrace(src, open)
		if close < 0 {
			i += length
			continue
		}
		annoStart := classAnnotationStart(src, i)
		annotations := parseAnnotationsBeforeFun(src, annoStart, i)
		disabled, nested := false, false
		for _, annotation := range annotations {
			disabled = disabled || annotation.Ignored || annotation.Name == "Ignored"
			nested = nested || annotation.Name == "Nested"
		}
		ranges = append(ranges, sourceRange{start: open, end: close, disabled: disabled, nested: nested})
		i += length
	}
	return ranges
}

func kotlinClassKeyword(src string, i int) (string, int) {
	for _, word := range []string{"class", "interface", "object"} {
		if strings.HasPrefix(src[i:], word) && (i == 0 || (!isIdentPart(src[i-1]) && src[i-1] != ':')) && (i+len(word) == len(src) || !isIdentPart(src[i+len(word)])) {
			return word, len(word)
		}
	}
	return "", 0
}

// findKotlinClassBody returns the class body brace offset, a fallback lambda
// brace offset, or -1 when neither exists. The fallback captures suites such as
// class A : FunSpec({ ... }) without claiming a later class body.
func findKotlinClassBody(src string, start int) int {
	parenDepth, bracketDepth := 0, 0
	fallback := -1
	for i := start; i < len(src); {
		if word, _ := kotlinClassKeyword(src, i); word != "" {
			return fallback
		}
		if next := skipCommentsAndStrings(src, i); next != i {
			i = next
			continue
		}
		switch src[i] {
		case '(':
			parenDepth++
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		case '{':
			if parenDepth == 0 && bracketDepth == 0 {
				return i
			}
			if fallback < 0 {
				fallback = i
			}
			if end := findMatchingBrace(src, i); end >= 0 {
				i = end + 1
				continue
			}
		case ';':
			if parenDepth == 0 && bracketDepth == 0 {
				return -1
			}
		}
		i++
	}
	return fallback
}

// classAnnotationStart returns the earliest modifier or annotation offset
// immediately preceding a class declaration.
func classAnnotationStart(src string, classOffset int) int {
	i := classOffset - 1
	start := classOffset
	for i >= 0 {
		if src[i] == '\n' || src[i] == ' ' || src[i] == '\t' || src[i] == '\r' {
			i--
			continue
		}
		if src[i] == ')' || src[i] == ']' {
			open := findMatchingParenOrBracketRev(src, i)
			if open >= 0 {
				i = open - 1
				continue
			}
		}
		if isIdentPart(src[i]) || src[i] == '.' {
			end := i + 1
			for i >= 0 && (isIdentPart(src[i]) || src[i] == '.') {
				i--
			}
			word := src[i+1 : end]
			if isClassModifier(word) {
				start = i + 1
				continue
			}
			if i >= 0 && src[i] == '@' {
				start = i
				i--
				continue
			}
			break
		}
		if src[i] == '@' {
			start = i
			i--
			continue
		}
		break
	}
	return start
}

// isClassModifier reports modifiers and class-kind keywords that belong to a
// class declaration and should be included when scanning back to its annotations.
func isClassModifier(word string) bool {
	return isModifier(word) || word == "inner" || word == "data" || word == "sealed" || word == "value" || word == "enum" || word == "companion" || word == "annotation"
}

// classNeverRuns reports whether a test is disabled by an enclosing class.
// Under the JUnit nesting rule, @Disabled propagates only through @Nested inner
// classes; an ordinary nested class starts a new scope.
func classNeverRuns(testOffset int, classes []sourceRange) bool {
	var containing []sourceRange
	for _, class := range classes {
		if testOffset > class.start && testOffset < class.end {
			containing = append(containing, class)
		}
	}
	for i := len(containing) - 1; i >= 0; i-- {
		if containing[i].disabled {
			return true
		}
		if i > 0 && !containing[i].nested {
			return false
		}
	}
	return false
}

// kotestSkipRanges returns disabled Kotest group ranges: xdescribe/xcontext,
// bang-prefixed describe/context titles, and groups configured with a top-level
// enabled = false argument.
func kotestSkipRanges(src string) []sourceRange {
	var ranges []sourceRange
	for i := 0; i < len(src); {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		kind, length := "", 0
		for _, candidate := range []string{"xdescribe", "xcontext", "describe", "context"} {
			if strings.HasPrefix(src[i:], candidate) && (i == 0 || !isIdentPart(src[i-1])) && (i+len(candidate) == len(src) || !isIdentPart(src[i+len(candidate)])) {
				kind, length = candidate, len(candidate)
				break
			}
		}
		if kind == "" {
			i++
			continue
		}
		openParen := skipWhitespaceAndComments(src, i+length)
		if openParen >= len(src) || src[openParen] != '(' {
			i += length
			continue
		}
		closeParen := findMatchingParen(src, openParen)
		if closeParen < 0 {
			i += length
			continue
		}
		afterTitle := skipWhitespaceAndComments(src, closeParen+1)
		configDisabled := false
		if afterTitle < len(src) && src[afterTitle] == '.' &&
			strings.HasPrefix(src[afterTitle+1:], "config") &&
			(afterTitle+1+len("config") == len(src) || !isIdentPart(src[afterTitle+1+len("config")])) {
			openConfig := skipWhitespaceAndComments(src, afterTitle+1+len("config"))
			if openConfig < len(src) && src[openConfig] == '(' {
				closeConfig := findMatchingParen(src, openConfig)
				if closeConfig >= 0 {
					configDisabled = kotestConfigDisables(src[openConfig+1 : closeConfig])
					afterTitle = closeConfig + 1
				}
			}
		}
		openBrace := skipWhitespaceAndComments(src, afterTitle)
		if openBrace >= len(src) || src[openBrace] != '{' {
			i += length
			continue
		}
		closeBrace := findMatchingBrace(src, openBrace)
		if closeBrace < 0 {
			i += length
			continue
		}
		title := strings.TrimSpace(src[openParen+1 : closeParen])
		disabled := strings.HasPrefix(kind, "x") ||
			strings.HasPrefix(strings.Trim(title, "\"'` "), "!") || configDisabled
		if disabled {
			ranges = append(ranges, sourceRange{start: openBrace, end: closeBrace, disabled: true})
		}
		i += length
	}
	return ranges
}

// inSkippedRange reports whether offset lies strictly inside any skipped range.
func kotestConfigDisables(args string) bool {
	start := 0
	depthParen, depthBracket, depthBrace := 0, 0, 0
	for i := 0; i < len(args); {
		if next, _ := skipCommentOrString(args, i); next != i {
			i = next
			continue
		}
		switch args[i] {
		case '(':
			depthParen++
		case ')':
			if depthParen > 0 {
				depthParen--
			}
		case '[':
			depthBracket++
		case ']':
			if depthBracket > 0 {
				depthBracket--
			}
		case '{':
			depthBrace++
		case '}':
			if depthBrace > 0 {
				depthBrace--
			}
		case ',':
			if depthParen == 0 && depthBracket == 0 && depthBrace == 0 {
				if kotestDisabledEnabledArgument(args[start:i]) {
					return true
				}
				start = i + 1
			}
		}
		i++
	}
	return kotestDisabledEnabledArgument(args[start:])
}

func kotestDisabledEnabledArgument(arg string) bool {
	i := skipWhitespaceAndComments(arg, 0)
	if !strings.HasPrefix(arg[i:], "enabled") ||
		(i+len("enabled") < len(arg) && isIdentPart(arg[i+len("enabled")])) {
		return false
	}
	i = skipWhitespaceAndComments(arg, i+len("enabled"))
	if i >= len(arg) || arg[i] != '=' || (i+1 < len(arg) && arg[i+1] == '=') {
		return false
	}
	i = skipWhitespaceAndComments(arg, i+1)
	if !strings.HasPrefix(arg[i:], "false") ||
		(i+len("false") < len(arg) && isIdentPart(arg[i+len("false")])) {
		return false
	}
	return skipWhitespaceAndComments(arg, i+len("false")) == len(arg)
}

func inSkippedRange(offset int, ranges []sourceRange) bool {
	for _, r := range ranges {
		if offset > r.start && offset < r.end {
			return true
		}
	}
	return false
}

// declarationLine returns the first annotation line above a test declaration,
// or zero when there is no earlier annotation. Ignore directives sit directly
// above that annotation, not necessarily above the fun line.
func declarationLine(lineOffsets []int, masked string, funOffset, startLine int) int {
	line := lineFromOffset(lineOffsets, findAnnotationStart(masked, funOffset))
	if line < startLine {
		return line
	}
	return 0
}

func kotlinCalls(maskedBody string) []string {
	return parser.ListCalls(maskedBody, parser.CallSyntaxKotlin)
}
