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

// openKind is what an unfinished construct on the lexer's stack is.
type openKind int

const (
	jsxTagOpen     openKind = iota // the opening tag is still being read
	jsxElementText                 // the tag is complete, its children are read
	templateOpen                   // a template literal is still being read
)

// openEntry is an unfinished construct: a JSX element or a template literal.
// depth is the brace depth it belongs to; offset and line locate its start so
// the whole construct becomes one token and a fault reports where it began.
type openEntry struct {
	kind   openKind
	depth  int
	offset int
	line   int
}

// Lexer scans JavaScript and TypeScript source text into tokens.
type Lexer struct {
	src       string
	n         int
	pos       int
	line      int
	enableJSX bool
	openStack []openEntry
	// openCount counts the entries that are still being read: an open tag or an
	// open template. While it is not zero, no token is reported.
	openCount  int
	braceDepth int
	// delims holds the brackets of the reported tokens, balanced or not.
	delims  []string
	scanErr error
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
func (l *Lexer) trackDelimiter(value string, line int) {
	switch value {
	case "(", "[", "{":
		l.delims = append(l.delims, value)
	case ")", "]", "}":
		if len(l.delims) == 0 {
			l.fail(line, fmt.Sprintf("unexpected %q", value))
			return
		}
		top := l.delims[len(l.delims)-1]
		if delimiterPairs[top] != value {
			l.fail(line, fmt.Sprintf("%q closes %q", value, top))
		}
		l.delims = l.delims[:len(l.delims)-1]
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

// appendToken reports tok unless a tag or template is still being read:
// everything inside either belongs to that construct's single token. The
// previous token is tracked either way, because an expression inside them still
// needs it to tell a regular expression from a division. The bracket stack
// describes the reported tokens and nothing else, so it changes here, only for
// a token that is reported.
func (l *Lexer) appendToken(tokens *[]Token, prevToken *string, tok Token, prev string) {
	if l.openCount == 0 {
		l.trackDelimiter(tok.Value, tok.Line)
		*tokens = append(*tokens, tok)
	}
	*prevToken = prev
}

// topOpen returns the innermost construct, when it stands at the current brace
// depth. Its kind says which text mode applies.
func (l *Lexer) topOpen() (openEntry, bool) {
	if len(l.openStack) == 0 {
		return openEntry{}, false
	}
	top := l.openStack[len(l.openStack)-1]
	if l.braceDepth != top.depth {
		return openEntry{}, false
	}
	return top, true
}

// inJSXTag reports whether the innermost element's opening tag is being read.
func (l *Lexer) inJSXTag() bool {
	top, ok := l.topOpen()
	return ok && top.kind == jsxTagOpen
}

// inJSXText reports whether the innermost element's tag is complete, so its
// children are being read.
func (l *Lexer) inJSXText() bool {
	top, ok := l.topOpen()
	return ok && top.kind == jsxElementText
}

// inTemplate reports whether the innermost template's text is being read.
func (l *Lexer) inTemplate() bool {
	top, ok := l.topOpen()
	return ok && top.kind == templateOpen
}

// Tokenize processes the entire source and returns all non-comment tokens.
func (l *Lexer) Tokenize() []Token {
	var tokens []Token
	l.scanErr = nil
	l.delims = nil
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

		// 2. A template is read the same way. A `$` in front of `{` is stepped
		// over alone so the `{` reaches the shared code below: one place tracks
		// the brace depth, the delimiter stack and the previous token.
		if l.inTemplate() && !l.scanTemplateText(&tokens, &prevToken) {
			continue
		}

		// 3. In JSX Children text mode (between opening tag and closing tag or child element/expression)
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
			l.openCount++
			l.openStack = append(l.openStack, openEntry{
				kind:   templateOpen,
				depth:  l.braceDepth,
				offset: l.pos,
				line:   l.line,
			})
			l.pos++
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
			prev := val
			if prevToken == "." || prevToken == "?." {
				prev = valueEnd
			}
			l.appendToken(&tokens, &prevToken, tok, prev)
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
				l.openStack = l.openStack[:len(l.openStack)-1]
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
				el := openEntry{
					kind:   jsxTagOpen,
					depth:  l.braceDepth,
					offset: l.pos,
					line:   l.line,
				}
				l.pos++                  // skip '<'
				if l.src[l.pos] != '>' { // a fragment has no name or type arguments
					l.pos = jsxNameEnd(l.src, l.pos)
					typeArgsLine := l.line
					if !l.skipJSXTypeArguments() {
						l.fail(typeArgsLine, "unterminated type arguments")
						l.pos = l.n
					}
				}
				l.openCount++
				l.openStack = append(l.openStack, el)
				continue
			}
		}

		// Braces tracking for JSX expression containers
		if c == '{' {
			start := l.pos
			startLine := l.line
			l.pos++
			if len(l.openStack) > 0 {
				l.braceDepth++
			}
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
			if len(l.openStack) > 0 && l.braceDepth > 0 {
				l.braceDepth--
			}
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
		prev := tok.Value
		// `size!` is a value, `!size` is not: directly behind a value, `!` is
		// TypeScript's non-null operator. No line break may stand in front of it.
		if prev == "!" && !isRegexStarterToken(prevToken) && !isSpaceByte(l.src[start-1]) {
			prev = valueEnd
		}
		l.appendToken(&tokens, &prevToken, tok, prev)
	}

	if l.scanErr == nil && l.openCount > 0 {
		for i := len(l.openStack) - 1; i >= 0; i-- {
			el := l.openStack[i]
			if el.kind == jsxElementText {
				continue
			}
			if el.kind == templateOpen {
				l.fail(el.line, "unterminated template literal")
			} else {
				l.fail(el.line, "unterminated JSX tag")
			}
			break
		}
	}
	if l.scanErr == nil && len(l.delims) > 0 {
		l.fail(l.line, fmt.Sprintf("unclosed %q", l.delims[len(l.delims)-1]))
	}

	return tokens
}

// valueEnd is the previous token after something that ends a value: a property
// name behind `.` or `?.`, or a `!` non-null assertion. Such a token starts
// neither an expression nor a regular expression, whatever its text says, and
// no source produces this value.
const valueEnd = "a value ends here"

// isRegexStarterToken reports whether a `/` behind this token starts a regular
// expression rather than a division.
func isRegexStarterToken(prevToken string) bool {
	switch prevToken {
	// A `.` is here because `...` is three of them: nothing but a regular
	// expression can start with `/` behind one.
	case "", "(", ",", "=", ":", "[", "!", "&", "|", "?", "{", "}", ";", ".",
		"return", "typeof", "case", "default", "void", "delete", "throw", "await", "yield",
		"=>", "&&", "||", "??", "==", "===", "!=", "!==", "+", "-", "*", "<", ">", "<=", ">=",
		"+=", "-=", "*=", "/=",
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
// It is the single table for multi-character punctuation, so a regex-vs-division
// decision after `=>`, `&&` or `++` matches the token stream callers actually
// see.
func punctTokenLen(src string, start int) int {
	if start+1 >= len(src) {
		return 1
	}
	switch src[start : start+2] {
	case "=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "++", "--", "+=", "-=", "*=", "/=":
		if start+2 < len(src) {
			switch src[start : start+3] {
			case "===", "!==":
				return 3
			}
		}
		return 2
	}
	return 1
}

func isExpressionStarterToken(prevToken string) bool {
	switch prevToken {
	case "", "(", ",", "=", "+=", ":", "?", "[", "{", "}", ";", "=>", "&&", "||", "??", "!",
		"return", "yield", "default", "await", "case",
		"void", "typeof", "delete", "throw", "else", "do":
		return true
	default:
		return false
	}
}

func isArrowGeneric(src string, pos int) bool {
	i := afterSpace(src, pos+1)
	if i >= len(src) || !isIdentStart(src[i]) {
		return false
	}
	for i < len(src) && isIdentPart(src[i]) {
		i++
	}
	i = afterSpace(src, i)
	if i >= len(src) {
		return false
	}
	if src[i] == ',' || src[i] == '=' {
		return true
	}
	if strings.HasPrefix(src[i:], "extends") {
		after := i + len("extends")
		if after >= len(src) || !isIdentPart(src[after]) {
			return true
		}
	}
	return false
}

// scanTemplateText reads one step of a template's text. `\` takes the next byte
// with it, a backtick ends the template, and line breaks are counted. It reports
// true when a `$` in front of `{` was stepped over, so the caller reads the `{`
// with the shared brace code.
func (l *Lexer) scanTemplateText(tokens *[]Token, prevToken *string) bool {
	switch c := l.src[l.pos]; {
	case c == '\\':
		l.pos++
		if l.pos < l.n {
			if l.src[l.pos] == '\n' {
				l.line++
			}
			l.pos++
		}
	case c == '`':
		l.pos++
		l.finishTemplate(tokens, prevToken)
	case c == '$' && l.pos+1 < l.n && l.src[l.pos+1] == '{':
		l.pos++
		return true
	case c == '\n':
		l.line++
		l.pos++
	default:
		l.pos++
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
	el := l.openStack[len(l.openStack)-1]
	if selfClosing {
		l.openStack = l.openStack[:len(l.openStack)-1]
	} else {
		l.openStack[len(l.openStack)-1].kind = jsxElementText
	}
	l.openCount--
	tok := Token{
		Type:   TokenPunct,
		Value:  l.src[el.offset:l.pos],
		Offset: el.offset,
		Line:   el.line,
	}
	l.appendToken(tokens, prevToken, tok, ">")
}

// finishTemplate removes the template that just closed and reports it as one
// token, as a template has always been reported.
func (l *Lexer) finishTemplate(tokens *[]Token, prevToken *string) {
	el := l.openStack[len(l.openStack)-1]
	l.openStack = l.openStack[:len(l.openStack)-1]
	l.openCount--
	tok := Token{
		Type:   TokenTemplate,
		Value:  l.src[el.offset:l.pos],
		Offset: el.offset,
		Line:   el.line,
	}
	l.appendToken(tokens, prevToken, tok, tok.Value)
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

// afterSpace returns the offset of the first byte at or after pos that is
// neither white space nor a comment, so a comment between a name and what
// follows it changes nothing.
func afterSpace(src string, pos int) int {
	for pos < len(src) {
		if width := parser.UnicodeSpaceLen(src[pos:]); width > 0 {
			pos += width
			continue
		}
		switch c := src[pos]; {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			pos++
		case c == '/' && pos+1 < len(src) && src[pos+1] == '/':
			pos += 2
			for pos < len(src) && !isLineCommentBreak(src, pos) {
				pos++
			}
		case c == '/' && pos+1 < len(src) && src[pos+1] == '*':
			end := strings.Index(src[pos+2:], "*/")
			if end < 0 {
				return len(src)
			}
			pos += end + 4
		default:
			return pos
		}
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
// `=>` never closes the list. It reports false when the list has no end, leaving
// the lexer untouched; a list with no end is a fault in valid code, so the
// caller fails at once instead of looking on from every tag, which would take
// quadratic time. A position that holds no list reports true.
func (l *Lexer) skipJSXTypeArguments() bool {
	if l.pos >= l.n || l.src[l.pos] != '<' {
		return true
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
				return false
			}
			pos++
		case c == '/' && pos+1 < l.n && l.src[pos+1] == '/':
			for pos < l.n && l.src[pos] != '\n' {
				pos++
			}
		case c == '/' && pos+1 < l.n && l.src[pos+1] == '*':
			end := strings.Index(l.src[pos+2:], "*/")
			if end < 0 {
				return false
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
				return false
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
				return true
			}
		default:
			pos++
		}
	}
	return false
}
