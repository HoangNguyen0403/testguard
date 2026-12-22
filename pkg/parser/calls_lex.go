package parser

import (
	"strings"
	"unicode/utf8"
)

// lexCalls tokenizes code and records whether spaces or a line break precede each token.
func lexCalls(src string, syntax CallSyntax) []readerToken {
	var tokens []readerToken
	line, space := false, false
	for i := 0; i < len(src); {
		c := src[i]
		if width := UnicodeSpaceLen(src[i:]); width > 0 {
			r, _ := utf8.DecodeRuneInString(src[i:])
			line = line || r == '\u2028' || r == '\u2029'
			space = true
			i += width
			continue
		}
		if isCallSpace(c) {
			line = line || c == '\n' || c == '\r'
			space = true
			i++
			continue
		}
		start := i
		switch {
		case isCallNameStart(c):
			i++
			for i < len(src) && isCallNamePart(src[i]) && UnicodeSpaceLen(src[i:]) == 0 {
				i++
			}
			tokens = append(tokens, readerToken{kind: nameToken, text: src[start:i], line: line, space: space})
		case c >= '0' && c <= '9':
			i++
			for i < len(src) && (isCallNamePart(src[i]) || src[i] == '_' || (src[i] == '.' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9')) {
				i++
			}
			tokens = append(tokens, readerToken{kind: numberToken, text: src[start:i], line: line, space: space})
		case c == '`' && (syntax == CallSyntaxKotlin || syntax == CallSyntaxSwift):
			i++
			for i < len(src) && src[i] != '`' {
				i++
			}
			end := i
			if i < len(src) {
				i++
			}
			tokens = append(tokens, readerToken{kind: nameToken, text: src[start+1 : end], line: line, space: space, quoted: true})
		case c == '\'' || c == '"' || c == '`':
			quote := c
			i++
			for i < len(src) && src[i] != quote {
				if src[i] == '\\' && i+1 < len(src) {
					i += 2
				} else {
					i++
				}
			}
			if i < len(src) {
				i++
			}
			tokens = append(tokens, readerToken{kind: literalToken, line: line, space: space})
		default:
			text := string(c)
			for _, punct := range multiPunctuation[syntax] {
				if strings.HasPrefix(src[i:], punct) {
					text = punct
					break
				}
			}
			i += len(text)
			tokens = append(tokens, readerToken{kind: punctToken, text: text, line: line, space: space})
		}
		line, space = false, false
	}
	return tokens
}

// isCallSpace reports whether a byte separates source tokens.
func isCallSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// isCallNameStart reports whether a byte may begin an identifier.
func isCallNameStart(c byte) bool {
	return c >= 0x80 || c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isCallNamePart reports whether a byte may continue an identifier.
func isCallNamePart(c byte) bool { return isCallNameStart(c) || (c >= '0' && c <= '9') }
