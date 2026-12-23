package kotlin

import (
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

// sourceRange records a start-inclusive, end-exclusive byte interval in Kotlin
// source. disabled marks a skipped declaration/block; nested marks @Nested.
type sourceRange struct {
	start, end int
	name       string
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
		_, className, _ := readIdent(src, skipWhitespaceAndComments(src, i+length))
		ranges = append(ranges, sourceRange{start: open, end: close, name: className, disabled: disabled, nested: nested})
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

// findKotlinClassBody reads a class header and returns only its top-level body
// brace, retaining the FunSpec lambda fallback when a supertype has no body.
func findKotlinClassBody(src string, start int) int {
	i := skipWhitespaceAndComments(src, start)
	_, name, i := readIdent(src, i)
	if name == "" {
		return -1
	}
	i = skipWhitespaceAndComments(src, i)
	if i < len(src) && src[i] == '<' {
		end, ok := scanTypeArgumentList(src, i)
		if !ok {
			return -1
		}
		i = skipWhitespaceAndComments(src, end+1)
	}
	hasConstructorPrefix, hasConstructor := false, false
	for {
		if i >= len(src) {
			return -1
		}
		if src[i] == '@' {
			hasConstructorPrefix = true
			i = skipWhitespaceAndComments(src, skipKotlinAnnotation(src, i))
			continue
		}
		word, _, end := readIdent(src, i)
		if word == "constructor" {
			hasConstructorPrefix, hasConstructor = true, true
			i = skipWhitespaceAndComments(src, end)
			continue
		}
		if isModifier(word) {
			hasConstructorPrefix = true
			i = skipWhitespaceAndComments(src, end)
			continue
		}
		break
	}
	if hasConstructorPrefix && !hasConstructor {
		return -1
	}
	if i < len(src) && src[i] == '(' {
		end := findMatchingParen(src, i)
		if end < 0 {
			return -1
		}
		i = skipWhitespaceAndComments(src, end+1)
	}
	fallback := -1
	if i < len(src) && src[i] == ':' {
		i = skipWhitespaceAndComments(src, i+1)
		for {
			typeStart := i
			typeEnd := skipKotlinType(src, typeStart)
			if typeEnd == typeStart {
				return -1
			}
			i = skipWhitespaceAndComments(src, typeEnd)
			if i < len(src) && src[i] == '(' {
				end := findMatchingParen(src, i)
				if end < 0 {
					return -1
				}
				fallback = findLambdaInRange(src, typeStart, end+1)
				i = skipWhitespaceAndComments(src, end+1)
			}
			if word, _, end := readIdent(src, i); word == "by" {
				i = skipKotlinDelegationExpression(src, end)
				if i == end {
					return -1
				}
				i = skipWhitespaceAndComments(src, i)
			}
			if i < len(src) && src[i] == ',' {
				i = skipWhitespaceAndComments(src, i+1)
				continue
			}
			break
		}
	}
	if word, _, _ := readIdent(src, i); word == "where" {
		i = skipKotlinWhereClause(src, i)
		if i < 0 {
			return -1
		}
	}
	i = skipWhitespaceAndComments(src, i)
	if i < len(src) && src[i] == '{' {
		return i
	}
	return fallback
}

// skipKotlinAnnotation skips an annotation and its optional arguments. Only a
// parenthesis directly behind the name belongs to the annotation; one behind
// white space starts a function type such as `@Composable () -> Unit`.
func skipKotlinAnnotation(src string, i int) int {
	i++
	for i < len(src) && (isIdentPart(src[i]) || src[i] == '.' || src[i] == ':') {
		i++
	}
	if i < len(src) && src[i] == '(' {
		if end := findMatchingParen(src, i); end >= 0 {
			return end + 1
		}
	}
	return i
}

// findLambdaInRange returns the first lambda brace within a source range.
func findLambdaInRange(src string, start, end int) int {
	for i := start; i < end; i++ {
		if next := skipCommentsAndStrings(src, i); next != i {
			i = next - 1
			continue
		}
		if src[i] == '{' {
			return i
		}
	}
	return -1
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
		afterTitle, configDisabled := skipKotestConfig(src, closeParen+1)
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

// skipKotestConfig reads an optional .config(...) call and reports whether it disables the test.
func skipKotestConfig(src string, start int) (int, bool) {
	i := skipWhitespaceAndComments(src, start)
	if i >= len(src) || src[i] != '.' {
		return start, false
	}
	i = skipWhitespaceAndComments(src, i+1)
	if !strings.HasPrefix(src[i:], "config") || (i+len("config") < len(src) && isIdentPart(src[i+len("config")])) {
		return start, false
	}
	i = skipWhitespaceAndComments(src, i+len("config"))
	if i >= len(src) || src[i] != '(' {
		return start, false
	}
	end := findMatchingParen(src, i)
	if end < 0 {
		return start, false
	}
	return end + 1, kotestConfigDisables(src[i+1 : end])
}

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

// inSkippedRange reports whether offset lies strictly inside any skipped range.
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
