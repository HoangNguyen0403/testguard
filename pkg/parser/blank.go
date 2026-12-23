package parser

import (
	"unicode"
	"unicode/utf8"
)

// UnicodeSpaceLen returns the length of the white space outside ASCII at the
// start of s, or 0: a byte order mark, a no-break space, a line separator.
func UnicodeSpaceLen(s string) int {
	if s == "" || s[0] < utf8.RuneSelf {
		return 0
	}
	r, size := utf8.DecodeRuneInString(s)
	if unicode.IsSpace(r) || r == '\uFEFF' {
		return size
	}
	return 0
}

// IsBlank reports whether code holds nothing but whitespace and comments.
func IsBlank(code string) bool {
	for i := 0; i < len(code); {
		switch {
		case isSpaceByte(code[i]):
			i++
		case hasPrefixAt(code, i, "//"):
			i += 2
			for i < len(code) && code[i] != '\n' && code[i] != '\r' {
				i++
			}
		case hasPrefixAt(code, i, "/*"):
			end, ok := skipNestedBlockComment(code, i)
			if !ok {
				return false
			}
			i = end
		default:
			return false
		}
	}
	return true
}

// Mask blanks every comment and literal in src and keeps offsets and line
// breaks. skip returns the end of the comment or literal that starts at i, or i
// when none starts there.
//
// A literal keeps both of its quotes on its first line: the first at its first
// position and the second at the last position before the first line break
// inside it. A reader that knows strings then sees a short one-line literal,
// and the closing quote of a literal over several lines no longer stands alone
// on a line, where it would be read as the start of a new string and hide the
// rest of that line.
func Mask(src string, skip func(i int) int) string {
	masked := []byte(src)
	for i := 0; i < len(src); {
		end := skip(i)
		if end <= i {
			i++
			continue
		}
		if end > len(src) {
			end = len(src)
		}
		comment := src[i] == '/'
		for j := i; j < end; j++ {
			switch src[j] {
			case '\n', '\r':
				masked[j] = src[j]
			default:
				masked[j] = ' '
			}
		}
		if !comment {
			masked[i] = '"'
			last := end - 1
			for j := i; j < end; j++ {
				if src[j] == '\n' || src[j] == '\r' {
					last = j - 1
					break
				}
			}
			masked[last] = '"'
		}
		i = end
	}
	return string(masked)
}

// skipNestedBlockComment returns the offset just past the block comment that
// starts at i. Block comments nest in Dart, Kotlin and Swift.
func skipNestedBlockComment(code string, i int) (int, bool) {
	depth := 0
	for i < len(code) {
		switch {
		case hasPrefixAt(code, i, "/*"):
			depth++
			i += 2
		case hasPrefixAt(code, i, "*/"):
			depth--
			i += 2
			if depth == 0 {
				return i, true
			}
		default:
			i++
		}
	}
	return len(code), false
}

func hasPrefixAt(code string, i int, prefix string) bool {
	return i+len(prefix) <= len(code) && code[i:i+len(prefix)] == prefix
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}
