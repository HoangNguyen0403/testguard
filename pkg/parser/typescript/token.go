package typescript

import (
	"fmt"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

// TokenType identifies a lexical token in JavaScript/TypeScript source code.
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenIdent
	TokenKeyword
	TokenString
	TokenTemplate
	TokenNumber
	TokenRegex
	TokenPunct
)

// Token represents a lexical token with its position and raw content.
type Token struct {
	Type   TokenType
	Value  string
	Offset int
	Line   int
}

// jsxElement is an open JSX element. tagOpen reports that its opening tag is
// still being read, in which case tagOffset and tagLine locate the `<` so the
// whole tag becomes one punctuation token when it ends.
type jsxElement struct {
	exprDepth int
	tagOpen   bool
	tagOffset int
	tagLine   int
}

// Lexer scans JavaScript and TypeScript source text into tokens.
type Lexer struct {
	src          string
	n            int
	pos          int
	line         int
	enableJSX    bool
	jsxStack     []jsxElement
	openTags     int
	jsxExprDepth int
	scanErr      error
	// closingTags holds, per element name, the offset of its last closing tag.
	// It is built once, when a `<Name>(` candidate first needs it.
	closingTags map[string]int
}

// delimiterPairs maps an opening bracket to the bracket that closes it.
var delimiterPairs = map[string]string{"(": ")", "[": "]", "{": "}"}

// scanError reports the first structural failure found while tokenising. It
// exists so an adapter can fail closed: a truncated token stream would
// otherwise silently swallow every test that follows the fault.
func (l *Lexer) scanError() error {
	return l.scanErr
}

// fail records the first lexical failure; later failures are consequences of it
// and would only obscure the root cause.
func (l *Lexer) fail(line int, reason string) {
	if l.scanErr == nil {
		l.scanErr = fmt.Errorf("line %d: %s", line, reason)
	}
}

// trackDelimiter keeps the stream structurally honest: an unclosed or
// mismatched bracket means the tokens no longer describe the source, so the
// scan is reported as failed instead of returning a partial test list.
func (l *Lexer) trackDelimiter(stack *[]string, value string, line int) {
	switch value {
	case "(", "[", "{":
		*stack = append(*stack, value)
	case ")", "]", "}":
		if len(*stack) == 0 {
			l.fail(line, fmt.Sprintf("unexpected %q", value))
			return
		}
		top := (*stack)[len(*stack)-1]
		if delimiterPairs[top] != value {
			l.fail(line, fmt.Sprintf("%q closes %q", value, top))
		}
		*stack = (*stack)[:len(*stack)-1]
	}
}

// NewLexer creates a new Lexer for the given source text without JSX support.
func NewLexer(src string) *Lexer {
	return NewLexerWithJSX(src, false)
}

// NewLexerWithJSX creates a new Lexer with optional JSX syntax support.
func NewLexerWithJSX(src string, enableJSX bool) *Lexer {
	return &Lexer{
		src:       src,
		n:         len(src),
		pos:       0,
		line:      1,
		enableJSX: enableJSX,
	}
}

func isIdentStart(c byte) bool {
	return c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
}

// isLineCommentBreak reports whether pos starts a JavaScript single-line comment terminator.
func isLineCommentBreak(src string, pos int) bool {
	return src[pos] == '\n' || src[pos] == '\r' ||
		strings.HasPrefix(src[pos:], "\u2028") || strings.HasPrefix(src[pos:], "\u2029")
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// appendToken reports tok unless an opening tag is still being read: everything
// inside a tag belongs to that tag's single punctuation token. The previous
// token is tracked either way, because an expression inside a tag still needs
// it to tell a regular expression from a division.
func (l *Lexer) appendToken(tokens *[]Token, prevToken *string, tok Token, prev string) {
	if l.openTags == 0 {
		*tokens = append(*tokens, tok)
	}
	*prevToken = prev
}

// inJSXTag reports whether the innermost element's opening tag is being read.
func (l *Lexer) inJSXTag() bool {
	if len(l.jsxStack) == 0 {
		return false
	}
	top := l.jsxStack[len(l.jsxStack)-1]
	return top.tagOpen && l.jsxExprDepth == top.exprDepth
}

// inJSXText reports whether the innermost element's tag is complete, so its
// children are being read.
func (l *Lexer) inJSXText() bool {
	if len(l.jsxStack) == 0 {
		return false
	}
	top := l.jsxStack[len(l.jsxStack)-1]
	return !top.tagOpen && l.jsxExprDepth == top.exprDepth
}

// Tokenize processes the entire source and returns all non-comment tokens.
func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	var delims []string
	l.scanErr = nil
	prevToken := ""

	for l.pos < l.n {
		// 1. An opening tag is read here, on the main loop: its attributes and
		// expressions may hold anything the language allows, so a scanner of
		// its own could not know where the tag ends. A `{` is left for the
		// shared code below, so the expression is read with every rule.
		if l.enableJSX && l.inJSXTag() {
			if l.src[l.pos] != '{' {
				l.scanJSXTag(&tokens, &prevToken)
				continue
			}
		}

		// 2. In JSX Children text mode (between opening tag and closing tag or child element/expression)
		if l.enableJSX && l.inJSXText() {
			c := l.src[l.pos]
			if c != '<' && c != '{' {
				for l.pos < l.n && l.src[l.pos] != '<' && l.src[l.pos] != '{' {
					if l.src[l.pos] == '\n' {
						l.line++
					}
					l.pos++
				}
				continue
			}
		}

		c := l.src[l.pos]

		// Whitespace
		if c == ' ' || c == '\t' || c == '\r' {
			l.pos++
			continue
		}
		if c == '\n' {
			l.line++
			l.pos++
			continue
		}
		if width := parser.UnicodeSpaceLen(l.src[l.pos:]); width > 0 {
			l.pos += width
			continue
		}

		// Single-line comment: // ...
		if c == '/' && l.pos+1 < l.n && l.src[l.pos+1] == '/' {
			l.pos += 2
			for l.pos < l.n && !isLineCommentBreak(l.src, l.pos) {
				l.pos++
			}
			continue
		}

		// Block comment: /* ... */
		if c == '/' && l.pos+1 < l.n && l.src[l.pos+1] == '*' {
			startLine := l.line
			l.pos += 2
			closed := false
			for l.pos+1 < l.n {
				if l.src[l.pos] == '*' && l.src[l.pos+1] == '/' {
					closed = true
					break
				}
				if l.src[l.pos] == '\n' {
					l.line++
				}
				l.pos++
			}
			if closed {
				l.pos += 2 // skip */
			} else {
				l.pos = l.n
				l.fail(startLine, "unterminated block comment")
			}
			continue
		}

		// Regular Expression literal: /pattern/flags
		if c == '/' && isRegexStarterToken(prevToken) {
			start := l.pos
			startLine := l.line
			if end, closed := l.scanRegex(start); closed {
				l.pos = end
				tok := Token{
					Type:   TokenRegex,
					Value:  l.src[start:l.pos],
					Offset: start,
					Line:   startLine,
				}
				l.appendToken(&tokens, &prevToken, tok, tok.Value)
				continue
			}
			// Fallback: the slash is punctuation, not the start of a regex
			l.pos = start
		}

		// Strings: '...' or "..."
		if c == '\'' || c == '"' {
			start := l.pos
			startLine := l.line
			end, closed := l.scanQuoted(l.pos)
			if !closed {
				l.fail(startLine, "unterminated string literal")
			}
			l.pos = end
			tok := Token{
				Type:   TokenString,
				Value:  l.src[start:l.pos],
				Offset: start,
				Line:   startLine,
			}
			l.appendToken(&tokens, &prevToken, tok, tok.Value)
			continue
		}

		// Template literal: `...`
		if c == '`' {
			start := l.pos
			startLine := l.line
			end, closed := l.scanTemplate(l.pos)
			if !closed {
				l.fail(startLine, "unterminated template literal")
			}
			l.pos = end
			tok := Token{
				Type:   TokenTemplate,
				Value:  l.src[start:l.pos],
				Offset: start,
				Line:   startLine,
			}
			l.appendToken(&tokens, &prevToken, tok, tok.Value)
			continue
		}

		// Numbers: digits or .digit
		if isDigit(c) || (c == '.' && l.pos+1 < l.n && isDigit(l.src[l.pos+1])) {
			start := l.pos
			startLine := l.line
			for l.pos < l.n && (isIdentPart(l.src[l.pos]) || l.src[l.pos] == '.') {
				l.pos++
			}
			tok := Token{
				Type:   TokenNumber,
				Value:  l.src[start:l.pos],
				Offset: start,
				Line:   startLine,
			}
			l.appendToken(&tokens, &prevToken, tok, tok.Value)
			continue
		}

		// Identifiers and keywords
		if isIdentStart(c) {
			start := l.pos
			startLine := l.line
			for l.pos < l.n && isIdentPart(l.src[l.pos]) && parser.UnicodeSpaceLen(l.src[l.pos:]) == 0 {
				l.pos++
			}
			val := l.src[start:l.pos]
			tok := Token{
				Type:   TokenIdent,
				Value:  val,
				Offset: start,
				Line:   startLine,
			}
			l.appendToken(&tokens, &prevToken, tok, val)
			continue
		}

		// JSX constructs when enabled
		if c == '<' && l.enableJSX {
			// Closing tag: </Tag> or </>, only in the text of an element
			if l.inJSXText() && l.pos+1 < l.n && l.src[l.pos+1] == '/' {
				start := l.pos
				startLine := l.line
				l.pos += 2
				for l.pos < l.n && l.src[l.pos] != '>' {
					if l.src[l.pos] == '\n' {
						l.line++
					}
					l.pos++
				}
				if l.pos < l.n && l.src[l.pos] == '>' {
					l.pos++
				}
				l.jsxStack = l.jsxStack[:len(l.jsxStack)-1]
				tok := Token{
					Type:   TokenPunct,
					Value:  l.src[start:l.pos],
					Offset: start,
					Line:   startLine,
				}
				l.appendToken(&tokens, &prevToken, tok, ">")
				continue
			}

			// Fragment opener <> or opening tag <Tag .../>
			if l.isJSXTagStart(prevToken) {
				el := jsxElement{
					exprDepth: l.jsxExprDepth,
					tagOpen:   true,
					tagOffset: l.pos,
					tagLine:   l.line,
				}
				l.pos++                  // skip '<'
				if l.src[l.pos] != '>' { // a fragment has no name or type arguments
					l.pos = jsxNameEnd(l.src, l.pos)
					l.skipJSXTypeArguments()
				}
				l.openTags++
				l.jsxStack = append(l.jsxStack, el)
				continue
			}
		}

		// Braces tracking for JSX expression containers
		if c == '{' {
			start := l.pos
			startLine := l.line
			l.pos++
			if l.enableJSX && len(l.jsxStack) > 0 {
				l.jsxExprDepth++
			}
			l.trackDelimiter(&delims, "{", startLine)
			tok := Token{
				Type:   TokenPunct,
				Value:  "{",
				Offset: start,
				Line:   startLine,
			}
			l.appendToken(&tokens, &prevToken, tok, "{")
			continue
		}
		if c == '}' {
			start := l.pos
			startLine := l.line
			l.pos++
			if l.enableJSX && len(l.jsxStack) > 0 && l.jsxExprDepth > 0 {
				l.jsxExprDepth--
			}
			l.trackDelimiter(&delims, "}", startLine)
			tok := Token{
				Type:   TokenPunct,
				Value:  "}",
				Offset: start,
				Line:   startLine,
			}
			l.appendToken(&tokens, &prevToken, tok, "}")
			continue
		}

		// Multi-character punctuation: =>, ===, !==, ==, !=, <=, >=, &&, ||, ??, ?., ...
		start := l.pos
		startLine := l.line
		l.pos += punctTokenLen(l.src, start)

		tok := Token{
			Type:   TokenPunct,
			Value:  l.src[start:l.pos],
			Offset: start,
			Line:   startLine,
		}
		l.trackDelimiter(&delims, tok.Value, startLine)
		l.appendToken(&tokens, &prevToken, tok, tok.Value)
	}

	if l.scanErr == nil && l.openTags > 0 {
		for i := len(l.jsxStack) - 1; i >= 0; i-- {
			if l.jsxStack[i].tagOpen {
				l.fail(l.jsxStack[i].tagLine, "unterminated JSX tag")
				break
			}
		}
	}
	if l.scanErr == nil && len(delims) > 0 {
		l.fail(l.line, fmt.Sprintf("unclosed %q", delims[len(delims)-1]))
	}

	return tokens
}

func isRegexStarterToken(prevToken string) bool {
	switch prevToken {
	case "", "(", ",", "=", ":", "[", "!", "&", "|", "?", "{", "}", ";",
		"return", "typeof", "case", "default", "void", "delete", "throw", "await", "yield",
		"=>", "&&", "||", "??", "==", "===", "!=", "!==", "+", "-", "*", "<", ">", "<=", ">=", "...",
		"in", "of", "else", "instanceof":
		return true
	default:
		return false
	}
}

// scanQuoted consumes a single- or double-quoted string starting at pos and
// returns the offset just past its closing quote, plus whether it closed. A
// bare newline ends the scan because ordinary strings cannot cross one.
func (l *Lexer) scanQuoted(pos int) (int, bool) {
	quote := l.src[pos]
	for i := pos + 1; i < l.n; {
		switch c := l.src[i]; c {
		case '\\':
			if i+1 < l.n && l.src[i+1] == '\n' {
				l.line++
			}
			i += 2
		case quote:
			return i + 1, true
		case '\n':
			return i, false
		default:
			i++
		}
	}
	return l.n, false
}

// scanRegex consumes a regular-expression literal starting at pos, which must
// hold '/', and returns the offset just past its pattern and flags, plus
// whether it closed. Escaped characters and character classes are skipped, so
// quotes, braces, backticks and slashes inside the pattern stay literal. An
// unescaped newline ends the scan as unclosed: a regex cannot span lines.
func (l *Lexer) scanRegex(pos int) (int, bool) {
	inClass := false
	for i := pos + 1; i < l.n; {
		switch c := l.src[i]; {
		case c == '\n':
			return i, false
		case c == '\\':
			if i+1 < l.n && l.src[i+1] == '\n' {
				l.line++
			}
			i += 2
		case c == '[':
			inClass = true
			i++
		case c == ']':
			inClass = false
			i++
		case c == '/' && !inClass:
			i++ // consume the closing /
			for i < l.n && isIdentPart(l.src[i]) {
				i++
			}
			return i, true
		default:
			i++
		}
	}
	return l.n, false
}

// punctTokenLen returns the width of the punctuation token starting at start.
// It is the single table for multi-character punctuation: the main token loop
// and interpolation scanning share it, so a regex-vs-division decision after
// `=>`, `&&` or `++` matches the token stream callers actually see.
func punctTokenLen(src string, start int) int {
	if start+1 >= len(src) {
		return 1
	}
	switch src[start : start+2] {
	case "=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "++", "--", "+=", "-=", "*=", "/=":
		if start+2 < len(src) {
			switch src[start : start+3] {
			case "===", "!==", "...":
				return 3
			}
		}
		return 2
	}
	return 1
}

// scanTemplate consumes a template literal starting at pos, which must hold a
// backtick. Interpolations are scanned recursively, so a template nested inside
// `${...}` and braces or backticks inside nested strings cannot end the literal
// early.
func (l *Lexer) scanTemplate(pos int) (int, bool) {
	for i := pos + 1; i < l.n; {
		switch c := l.src[i]; c {
		case '\\':
			if i+1 < l.n && l.src[i+1] == '\n' {
				l.line++
			}
			i += 2
		case '`':
			return i + 1, true
		case '$':
			if i+1 < l.n && l.src[i+1] == '{' {
				end, closed := l.scanInterpolation(i + 2)
				if !closed {
					return end, false
				}
				i = end
				continue
			}
			i++
		case '\n':
			l.line++
			i++
		default:
			i++
		}
	}
	return l.n, false
}

// scanInterpolation consumes the expression of a `${` interpolation, starting
// just past its opening brace, and returns the offset just past the matching
// closing brace. It tracks the preceding significant token so a regex literal
// and a division operator are told apart with the same decision model as the
// main token loop; a regex pattern is skipped with escape, character-class and
// flag awareness, so its quotes, backticks, braces and slashes cannot end the
// interpolation early. A construct that cannot be closed still returns false,
// which surfaces as an unterminated template instead of a truncated scan.
func (l *Lexer) scanInterpolation(pos int) (int, bool) {
	depth := 1
	prev := "{" // the `${` opening brace precedes the expression
	for i := pos; i < l.n; {
		switch c := l.src[i]; c {
		case '{':
			depth++
			prev = "{"
			i++
		case '}':
			depth--
			i++
			if depth == 0 {
				return i, true
			}
			prev = "}"
		case '`':
			end, closed := l.scanTemplate(i)
			if !closed {
				return end, false
			}
			prev = l.src[i:end]
			i = end
		case '\'', '"':
			end, closed := l.scanQuoted(i)
			if !closed {
				return end, false
			}
			prev = l.src[i:end]
			i = end
		case '/':
			if i+1 < l.n && l.src[i+1] == '/' {
				for i < l.n && l.src[i] != '\n' {
					i++
				}
				continue
			}
			if i+1 < l.n && l.src[i+1] == '*' {
				i += 2
				for i+1 < l.n && !(l.src[i] == '*' && l.src[i+1] == '/') {
					if l.src[i] == '\n' {
						l.line++
					}
					i++
				}
				if i+1 < l.n {
					i += 2
				} else {
					i = l.n
				}
				continue
			}
			if isRegexStarterToken(prev) {
				if end, closed := l.scanRegex(i); closed {
					prev = l.src[i:end]
					i = end
					continue
				}
			}
			if i+1 < l.n && l.src[i+1] == '=' {
				prev = "/="
				i += 2
				continue
			}
			prev = "/"
			i++
		case '\n':
			l.line++
			i++
		default:
			switch {
			case isIdentStart(c):
				start := i
				for i < l.n && isIdentPart(l.src[i]) {
					i++
				}
				prev = l.src[start:i]
			case isDigit(c):
				start := i
				for i < l.n && (isIdentPart(l.src[i]) || l.src[i] == '.') {
					i++
				}
				prev = l.src[start:i]
			default:
				width := punctTokenLen(l.src, i)
				prev = l.src[i : i+width]
				i += width
			}
		}
	}
	return l.n, false
}

func isExpressionStarterToken(prevToken string) bool {
	switch prevToken {
	case "", "(", ",", "=", ":", "?", "[", "{", "}", ";", "=>", "&&", "||", "??", "!",
		"return", "yield", "default", "await", "case":
		return true
	default:
		return false
	}
}

func isArrowGeneric(src string, pos int) bool {
	i := pos + 1
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}
	if i >= len(src) || !isIdentStart(src[i]) {
		return false
	}
	for i < len(src) && isIdentPart(src[i]) {
		i++
	}
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}
	if i >= len(src) {
		return false
	}
	if src[i] == ',' || src[i] == '=' {
		return true
	}
	if strings.HasPrefix(src[i:], "extends") {
		after := i + len("extends")
		if after < len(src) && (src[after] == ' ' || src[after] == '\t' || src[after] == '\r' || src[after] == '\n' || src[after] == '{') {
			return true
		}
	}
	return false
}

// scanJSXTag reads one step inside an opening tag, where nothing is JavaScript
// until `{`: white space, names, `=` and every other byte are skipped. JSX
// strings know no escapes, so `path="C:\"` ends at its closing quote. The end
// of the tag is reported as one punctuation token.
func (l *Lexer) scanJSXTag(tokens *[]Token, prevToken *string) {
	switch c := l.src[l.pos]; {
	case c == ' ' || c == '\t' || c == '\r':
		l.pos++
	case c == '\n':
		l.line++
		l.pos++
	case c == '/' && l.pos+1 < l.n && l.src[l.pos+1] == '/':
		l.pos += 2
		for l.pos < l.n && !isLineCommentBreak(l.src, l.pos) {
			l.pos++
		}
	case c == '/' && l.pos+1 < l.n && l.src[l.pos+1] == '*':
		l.pos += 2
		closed := false
		for l.pos+1 < l.n {
			if l.src[l.pos] == '*' && l.src[l.pos+1] == '/' {
				closed = true
				break
			}
			if l.src[l.pos] == '\n' {
				l.line++
			}
			l.pos++
		}
		if closed {
			l.pos += 2
		} else {
			l.pos = l.n // the end of the source reports the tag as unterminated
		}
	case c == '"' || c == '\'':
		quote := c
		l.pos++
		for l.pos < l.n {
			if l.src[l.pos] == quote {
				l.pos++
				break
			}
			if l.src[l.pos] == '\n' {
				l.line++
			}
			l.pos++
		}
	case c == '/' && l.pos+1 < l.n && l.src[l.pos+1] == '>':
		l.pos += 2
		l.finishJSXTag(tokens, prevToken, true)
	case c == '>':
		l.pos++
		l.finishJSXTag(tokens, prevToken, false)
	default:
		l.pos++
	}
}

// finishJSXTag reports the opening tag that just ended, then removes it: a
// self-closing element leaves the stack, while `>` only completes the tag so
// the element's text follows. The whole tag is one punctuation token; a tag
// nested inside another tag's expression stays inside that token.
func (l *Lexer) finishJSXTag(tokens *[]Token, prevToken *string, selfClosing bool) {
	el := l.jsxStack[len(l.jsxStack)-1]
	if selfClosing {
		l.jsxStack = l.jsxStack[:len(l.jsxStack)-1]
	} else {
		l.jsxStack[len(l.jsxStack)-1].tagOpen = false
	}
	l.openTags--
	tok := Token{
		Type:   TokenPunct,
		Value:  l.src[el.tagOffset:l.pos],
		Offset: el.tagOffset,
		Line:   el.tagLine,
	}
	l.appendToken(tokens, prevToken, tok, ">")
}

// isJSXTagStart reports whether the `<` at pos opens a fragment or an element.
// In the text of an element it always does; anywhere else, including inside an
// element's `{...}`, only behind an expression starter, so a type such as
// `React.ReactElement<any>` stays code. Type parameters behind an expression
// starter look like `<T>(value: T) => T`; the closing tag a real element has
// tells them apart.
func (l *Lexer) isJSXTagStart(prevToken string) bool {
	if l.pos+1 >= l.n {
		return false
	}
	text := l.inJSXText()
	if !text && !isExpressionStarterToken(prevToken) {
		return false
	}
	next := l.src[l.pos+1]
	if next == '>' {
		return true
	}
	if !isIdentStart(next) {
		return false
	}
	if text {
		return true
	}
	if isArrowGeneric(l.src, l.pos) {
		return false
	}
	end := jsxNameEnd(l.src, l.pos+1)
	name := l.src[l.pos+1 : end]
	after := afterSpace(l.src, end)
	if name == "const" && after < l.n && isIdentStart(l.src[after]) {
		return false
	}
	// `<Name>` closes its own name, so the call of a generic type parameter
	// starts behind that `>`.
	if after < l.n && l.src[after] == '>' {
		after = afterSpace(l.src, after+1)
	}
	if after < l.n && l.src[after] == '(' {
		return l.jsxClosingTags()[name] > l.pos
	}
	return true
}

// jsxNameEnd returns the offset just past the element name starting at pos.
func jsxNameEnd(src string, pos int) int {
	for pos < len(src) && (isIdentPart(src[pos]) || src[pos] == '.' || src[pos] == '-') {
		pos++
	}
	return pos
}

// afterSpace returns the offset of the first byte at or after pos that is not
// ASCII white space.
func afterSpace(src string, pos int) int {
	for pos < len(src) && (src[pos] == ' ' || src[pos] == '\t' || src[pos] == '\r' || src[pos] == '\n') {
		pos++
	}
	return pos
}

// jsxClosingTags maps each element name to the offset of the last closing tag
// of that name in the source. It is built once, on first use: searching the
// rest of the file for every `<Name>(` candidate would be quadratic.
func (l *Lexer) jsxClosingTags() map[string]int {
	if l.closingTags != nil {
		return l.closingTags
	}
	l.closingTags = make(map[string]int)
	for i := 0; i+2 < l.n; i++ {
		if l.src[i] != '<' || l.src[i+1] != '/' {
			continue
		}
		end := jsxNameEnd(l.src, i+2)
		if end == i+2 {
			continue
		}
		l.closingTags[l.src[i+2:end]] = i
	}
	return l.closingTags
}

// skipJSXTypeArguments consumes a balanced type-argument list that follows a JSX
// element name (`<Table<{ n: number }> rows={...} />`). It tracks angle depth
// only outside (), [] and {} so object, function and tuple types may contain
// `>` freely, and it skips strings, template literals and comments. The `>` of
// `=>` never closes the list. An unterminated list leaves the lexer untouched,
// so malformed input still reports the usual delimiter error.
func (l *Lexer) skipJSXTypeArguments() {
	if l.pos >= l.n || l.src[l.pos] != '<' {
		return
	}
	pos, line := l.pos, l.line
	angle, nest := 0, 0
	for pos < l.n {
		c := l.src[pos]
		switch {
		case c == '\n':
			line++
			pos++
		case c == '\'' || c == '"' || c == '`':
			quote := c
			pos++
			for pos < l.n && l.src[pos] != quote {
				if l.src[pos] == '\\' {
					pos++
				}
				if pos < l.n && l.src[pos] == '\n' {
					line++
				}
				pos++
			}
			if pos >= l.n {
				return
			}
			pos++
		case c == '/' && pos+1 < l.n && l.src[pos+1] == '/':
			for pos < l.n && l.src[pos] != '\n' {
				pos++
			}
		case c == '/' && pos+1 < l.n && l.src[pos+1] == '*':
			end := strings.Index(l.src[pos+2:], "*/")
			if end < 0 {
				return
			}
			line += strings.Count(l.src[pos:pos+2+end], "\n")
			pos += end + 4
		case c == '=' && pos+1 < l.n && l.src[pos+1] == '>':
			pos += 2
		case c == '(' || c == '[' || c == '{':
			nest++
			pos++
		case c == ')' || c == ']' || c == '}':
			nest--
			if nest < 0 {
				return
			}
			pos++
		case c == '<' && nest == 0:
			angle++
			pos++
		case c == '>' && nest == 0:
			angle--
			pos++
			if angle == 0 {
				l.pos, l.line = pos, line
				return
			}
		default:
			pos++
		}
	}
}
