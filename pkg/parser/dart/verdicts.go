package dart

import "strings"

// testNeverRuns reports only unconditional skip markers attached to a test,
// an enclosing group, or the library's leading annotations.
func testNeverRuns(src, masked string, testOffset int, librarySkipped bool, groups []dartGroup) bool {
	if librarySkipped {
		return true
	}
	callOpen := strings.IndexByte(src[testOffset:], '(')
	if callOpen < 0 {
		return false
	}
	callOpen += testOffset
	callClose := findMatchingParen(src, callOpen)
	if callClose < 0 {
		return false
	}
	if hasAlwaysSkip(masked[callOpen+1 : callClose]) {
		return true
	}
	for _, group := range groups {
		if group.start < testOffset && testOffset < group.end {
			return true
		}
	}
	return false
}

// findSkippedGroups returns ranges of skipped group calls so tests inside the
// full call are marked even when the callback is an expression.
func findSkippedGroups(src, masked string) []dartGroup {
	var skipped []dartGroup
	for i := 0; i < len(src); {
		next := skipDartLexeme(src, i)
		if next != i {
			i = next
			continue
		}
		if strings.HasPrefix(src[i:], "group") && (i == 0 || !isIdentPart(src[i-1])) && (i+5 == len(src) || !isIdentPart(src[i+5])) {
			open := skipWhitespaceAndOnlyComments(src, i+5)
			if open < len(src) && src[open] == '(' {
				close := findMatchingParen(src, open)
				if close > open {
					if hasAlwaysSkip(masked[open+1 : close]) {
						skipped = append(skipped, dartGroup{start: open, end: close})
					}
					i = open + 1
					continue
				}
			}
		}
		i++
	}
	return skipped
}

// hasAlwaysSkip accepts only literal true or one or more adjacent strings in a
// top-level named skip argument; conditional expressions remain uncertain.
func hasAlwaysSkip(args string) bool {
	for _, span := range splitDartTopLevel(args) {
		start, end := argsTrim(args, span)
		colon := -1
		for i := start; i < end; {
			next := skipDartLexeme(args, i)
			if next != i {
				i = next
				continue
			}
			if args[i] == ':' {
				colon = i
				break
			}
			i++
		}
		if colon < 0 || strings.TrimSpace(args[start:colon]) != "skip" {
			continue
		}
		value := skipWhitespaceAndOnlyComments(args, colon+1)
		if strings.HasPrefix(args[value:], "true") && (value+4 == end || !isIdentPart(args[value+4])) {
			if skipWhitespaceAndOnlyComments(args, value+4) >= end {
				return true
			}
		}
		count := 0
		for value < end {
			value = skipWhitespaceAndOnlyComments(args, value)
			if value >= end {
				break
			}
			if args[value] == 'r' || args[value] == 'R' {
				value++
			}
			if value >= end || (args[value] != '\'' && args[value] != '"') {
				count = 0
				break
			}
			_, next := readDartStringLiteral(args, value)
			if next <= value || next > end {
				count = 0
				break
			}
			count++
			value = next
		}
		if count > 0 && skipWhitespaceAndOnlyComments(args, value) >= end {
			return true
		}
	}
	return false
}

// splitDartTopLevel returns comma-delimited argument spans, ignoring separators
// inside comments, strings and nested brackets.
func splitDartTopLevel(src string) [][2]int {
	var spans [][2]int
	start := 0
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < len(src); {
		next := skipDartLexeme(src, i)
		if next != i {
			i = next
			continue
		}
		switch src[i] {
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		case ',':
			if paren == 0 && bracket == 0 && brace == 0 {
				spans = append(spans, [2]int{start, i})
				start = i + 1
			}
		}
		i++
	}
	return append(spans, [2]int{start, len(src)})
}

func argsTrim(src string, span [2]int) (int, int) {
	start, end := span[0], span[1]
	for start < end && (src[start] == ' ' || src[start] == '\n' || src[start] == '\r' || src[start] == '\t') {
		start++
	}
	for end > start && (src[end-1] == ' ' || src[end-1] == '\n' || src[end-1] == '\r' || src[end-1] == '\t') {
		end--
	}
	return start, end
}

func hasLibrarySkip(src string) bool {
	for i := skipWhitespaceAndOnlyComments(src, 0); i < len(src); {
		if src[i] != '@' {
			return false
		}
		nameStart := i + 1
		nameEnd := nameStart
		for nameEnd < len(src) && isIdentPart(src[nameEnd]) {
			nameEnd++
		}
		if nameEnd == nameStart {
			return false
		}
		lastNameStart := nameStart
		for nameEnd+1 < len(src) && src[nameEnd] == '.' && isIdentStart(src[nameEnd+1]) {
			lastNameStart = nameEnd + 1
			nameEnd = lastNameStart + 1
			for nameEnd < len(src) && isIdentPart(src[nameEnd]) {
				nameEnd++
			}
		}
		name := src[lastNameStart:nameEnd]
		end := skipWhitespaceAndOnlyComments(src, nameEnd)
		if end < len(src) && src[end] == '(' {
			close := findMatchingParen(src, end)
			if close < 0 {
				return false
			}
			if name == "Skip" {
				return true
			}
			i = skipWhitespaceAndOnlyComments(src, close+1)
		} else {
			i = end
		}
	}
	return false
}
