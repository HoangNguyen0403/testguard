package dart

import "strings"

// testNeverRuns reports only unconditional skip markers attached to a test,
// an enclosing group, or the library's leading annotations.
func testNeverRuns(src string, call dartCall, librarySkipped bool, groups []dartCall) bool {
	if librarySkipped {
		return true
	}
	if span, ok := call.namedArgs["skip"]; ok && hasAlwaysSkip(src, span) {
		return true
	}
	for _, group := range groups {
		if group.start < call.start && call.start < group.close {
			return true
		}
	}
	return false
}

// hasAlwaysSkip accepts only literal true or adjacent string literals.
func hasAlwaysSkip(src string, span [2]int) bool {
	start := skipWhitespaceAndOnlyComments(src, span[0])
	end := span[1]
	if start > end {
		return false
	}
	if strings.HasPrefix(src[start:end], "true") && skipWhitespaceAndOnlyComments(src, start+4) == end {
		return true
	}
	_, stringEnd, ok := readAdjacentDartStrings(src, start, end)
	return ok && stringEnd == end
}

// hasLibrarySkip finds an unconditional @Skip annotation before declarations.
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
