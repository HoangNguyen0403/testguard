package parser

import "strings"

// The reader pairs brackets once, then walks tokens left to right without skipping guessed
// declaration spans. chain reads a postfix expression; scan advances through statements;
// callbacks select function-valued arguments; block scans a statement body; operand tracks
// whether the next name can begin an expression rather than continue the previous one.

// newCallReader tokenizes source, pairs brackets, and indexes type bodies and local functions.
func newCallReader(code string, syntax CallSyntax) *callReader {
	l := &callReader{syntax: syntax, tokens: lexCalls(code, syntax), types: map[int]bool{}, local: map[string]bool{}, seen: map[string]bool{}, notSingle: map[tokenRange]bool{}}
	l.closing = make([]int, len(l.tokens))
	for i := range l.closing {
		l.closing[i] = -1
	}
	var stack []int
	for i, t := range l.tokens {
		if t.kind != punctToken {
			continue
		}
		switch t.text {
		case "(", "[", "{":
			stack = append(stack, i)
		case ")", "]", "}":
			if len(stack) > 0 {
				o := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				l.closing[o], l.closing[i] = i, o
			}
		}
	}
	for _, i := range stack {
		l.closing[i] = len(l.tokens)
	}
	l.findLocalFunctions()
	return l
}

// tok returns the token at i, or a boundary token outside the source.
func (l *callReader) tok(i int) readerToken {
	if i < 0 || i >= len(l.tokens) {
		return readerToken{line: true, space: true}
	}
	return l.tokens[i]
}

// text returns the visible token spelling, hiding literal and quoted-name contents.
func (l *callReader) text(i int) string {
	t := l.tok(i)
	if t.kind == literalToken || t.quoted {
		return ""
	}
	return t.text
}

// isName reports whether i is an identifier token.
func (l *callReader) isName(i int) bool { return l.tok(i).kind == nameToken }

// isOpen reports whether i opens a parenthesis, bracket, or brace.
func (l *callReader) isOpen(i int) bool {
	switch l.text(i) {
	case "(", "[", "{":
		return true
	default:
		return false
	}
}

// word reports whether i is an identifier matching one of the supplied words.
func (l *callReader) word(i int, words ...string) bool {
	if !l.isName(i) {
		return false
	}
	for _, w := range words {
		if l.text(i) == w {
			return true
		}
	}
	return false
}

// isReserved reports whether i is an unquoted reserved word for this language.
func (l *callReader) isReserved(i int) bool {
	return !l.tok(i).quoted && reservedWords[l.syntax][l.text(i)]
}

// shut returns the matching close token, bounded by hi.
func (l *callReader) shut(i, hi int) int {
	if i < 0 || i >= len(l.closing) {
		return hi
	}
	return min(l.closing[i], hi)
}

// angles returns the index after a balanced generic argument list, or zero when it is not one.
func (l *callReader) angles(i, hi int) int {
	depth := 0
	for j := i; j < hi; j++ {
		x, t := l.text(j), l.tok(j)
		switch x {
		case "<":
			depth++
		case ">":
			depth--
			if depth == 0 {
				return j + 1
			}
		case "(", "[":
			j = l.shut(j, hi)
		case "{":
			if l.syntax == CallSyntaxTypeScript {
				j = l.shut(j, hi)
			}
		default:
			if t.kind == punctToken && !typePunctuation[x] {
				return 0
			}
			if t.kind == nameToken && l.isName(j+1) && !genericTypeWords[x] && !genericTypeLookahead[l.text(j+1)] {
				return 0
			}
		}
	}
	return 0
}

// typeEnd skips one type term and follows only type connectors.
func (l *callReader) typeEnd(i, hi int) int {
	for i < hi {
		for i < hi && ((typePrefixes[l.syntax][l.text(i)] && (l.tok(i+1).kind != punctToken || l.isOpen(i+1))) || typeStartTokens[l.text(i)]) {
			i++
			if l.text(i-1) == "@" {
				i++
				if l.text(i) == "(" && !l.tok(i).space {
					i = l.shut(i, hi) + 1
				}
			}
		}
		x := l.text(i)
		bracket := x == "("
		if x == "(" || x == "[" || (x == "{" && l.syntax == CallSyntaxTypeScript) {
			i = l.shut(i, hi) + 1
		} else if l.tok(i).kind == nameToken || l.tok(i).kind == literalToken || l.tok(i).kind == numberToken {
			i++
			if l.syntax == CallSyntaxDart && x == "Function" {
				i = l.functionType(i, hi)
			}
		} else {
			return i
		}
		i = l.typeSuffix(i, hi)
		isUnion := l.text(i) == "|" || l.text(i) == "&"
		isFunctionArrow := bracket && (l.text(i) == "=>" || l.text(i) == "->")
		isTypePredicate := l.syntax == CallSyntaxTypeScript && !l.tok(i).line && (l.word(i, "is") || l.word(i, "extends"))
		if !isUnion && !isFunctionArrow && !isTypePredicate {
			return i
		}
		i++
	}
	return i
}

// typeSuffix reads a type term's postfix qualifiers and returns at its next connector.
func (l *callReader) typeSuffix(i, hi int) int {
	for i < hi {
		x := l.text(i)
		switch {
		case x == "." && l.isName(i+1):
			i += 2
		case x == "<":
			if j := l.angles(i, hi); j != 0 {
				i = j
			} else {
				return i
			}
		case x == "[" && l.syntax == CallSyntaxTypeScript && !l.tok(i).line:
			i = l.shut(i, hi) + 1
		case (x == "?" || x == "!") && l.syntax != CallSyntaxTypeScript && !l.tok(i).space:
			i++
		case l.syntax == CallSyntaxDart && l.word(i, "Function"):
			i = l.functionType(i+1, hi)
		default:
			return i
		}
	}
	return i
}

// functionType skips a Dart Function type's optional type arguments and parameter list.
func (l *callReader) functionType(i, hi int) int {
	if l.text(i) == "<" {
		if j := l.angles(i, hi); j != 0 {
			i = j
		}
	}
	if l.text(i) == "(" {
		i = l.shut(i, hi) + 1
	}
	return i
}

// afterParameters recognizes a TypeScript or Dart function literal after its parameters.
func (l *callReader) afterParameters(i, hi int) int {
	if l.text(i) == "<" {
		if j := l.angles(i, hi); j != 0 {
			i = j
		}
	}
	if l.text(i) != "(" {
		return -1
	}
	j := l.shut(i, hi) + 1
	switch l.syntax {
	case CallSyntaxTypeScript:
		if l.text(j) == ":" {
			j = l.typeEnd(j+1, hi)
		}
		if j < hi && l.text(j) == "=>" {
			return j + 1
		}
	case CallSyntaxDart:
		if l.word(j, "async", "sync") {
			j++
			if l.text(j) == "*" {
				j++
			}
		}
		if j < hi && (l.text(j) == "=>" || l.text(j) == "{") {
			return j + 1
		}
	}
	return -1
}

// isFunction reports whether a token range begins with a function literal.
func (l *callReader) isFunction(i, hi int) bool {
	if i >= hi {
		return false
	}
	if l.syntax == CallSyntaxKotlin || l.syntax == CallSyntaxSwift {
		if l.syntax == CallSyntaxKotlin && l.isName(i) && l.text(i+1) == "@" {
			i += 2
		}
		return (l.text(i) == "{" && l.shut(i, hi)+1 >= hi) || (l.syntax == CallSyntaxKotlin && l.word(i, "fun"))
	}
	if l.word(i, "function") {
		return true
	}
	if l.syntax == CallSyntaxTypeScript && l.word(i, "async") {
		i++
	}
	return l.word(i, "function") || (l.isName(i) && l.text(i+1) == "=>") || l.afterParameters(i, hi) >= 0
}

// dartDeclaration returns the end of a Dart function declaration signature, or -1.
func (l *callReader) dartDeclaration(i, hi int) int {
	j := i + 1
	if l.text(j) == "<" {
		if n := l.angles(j, hi); n != 0 {
			j = n
		}
	}
	if l.text(j) == "(" && !l.tok(i).quoted {
		return l.afterParameters(j, hi)
	}
	return -1
}

// findLocalFunctions records locally declared or assigned function names for call suppression.
func (l *callReader) findLocalFunctions() {
	for i := range l.tokens {
		if !l.isName(i) || joinOperators[l.syntax][l.text(i-1)] {
			continue
		}
		switch {
		case l.syntax == CallSyntaxTypeScript && l.word(i, "function"):
			j := i + 1
			if l.text(j) == "*" {
				j++
			}
			p := i
			if l.word(i-1, "async") {
				p--
			}
			if l.isName(j) && (p == 0 || l.tok(p).line || declarationBoundaries[l.text(p-1)] || l.word(p-1, "export", "default")) {
				l.local[l.text(j)] = true
			}
		case (l.syntax == CallSyntaxKotlin || l.syntax == CallSyntaxSwift) && l.word(i, "fun", "func"):
			j := i + 1
			if l.text(j) == "<" {
				if n := l.angles(j, len(l.tokens)); n != 0 {
					j = n
				}
			}
			for l.isName(j) && l.text(j+1) == "." {
				j += 2
			}
			if l.isName(j) {
				l.local[l.text(j)] = true
			}
		case l.syntax == CallSyntaxDart && !l.isReserved(i):
			if l.dartDeclaration(i, len(l.tokens)) >= 0 && l.text(i-1) != "{" && l.text(i-1) != "," {
				l.local[l.text(i)] = true
			} else if l.text(i+1) == "=" && l.isValueFunction(i+2) {
				l.local[l.text(i)] = true
			}
		default:
			j := i + 1
			if l.text(j) == ":" && l.word(i-1, "const", "let", "var", "val") {
				j = l.typeEnd(j+1, len(l.tokens))
			}
			if l.text(j) == "=" && l.isValueFunction(j+1) {
				l.local[l.text(i)] = true
			}
		}
	}
}

// isValueFunction reports whether an initializer starts a function value.
func (l *callReader) isValueFunction(i int) bool {
	if l.syntax == CallSyntaxDart {
		if j := l.afterParameters(i, len(l.tokens)); j >= 0 {
			return true
		}
	}
	if l.syntax == CallSyntaxKotlin || l.syntax == CallSyntaxSwift {
		if l.text(i) == "{" {
			j := l.shut(i, len(l.tokens)) + 1
			return l.tok(j).line || l.text(j) != "("
		}
		return l.syntax == CallSyntaxKotlin && l.word(i, "fun")
	}
	return l.isFunction(i, len(l.tokens))
}

// chain reads one postfix expression, including calls, indexes, and deferred code ranges.
func (l *callReader) chain(i, hi int, noBlock bool) postfixChain {
	c := postfixChain{named: true, end: i}
	x := l.text(i)
	var cascade []string
	if l.isName(i) {
		c.names = []string{l.tok(i).text}
		i++
		if l.syntax == CallSyntaxKotlin && (x == "this" || x == "super") && l.text(i) == "@" {
			i += 2
		}
	} else if x == "." && l.isName(i+1) {
		c.names = []string{l.tok(i + 1).text}
		i += 2
	} else if x == "(" {
		close := l.shut(i, hi)
		if inner := l.single(i+1, close); inner != nil {
			c = *inner
		} else {
			c.named = false
			c.code = append(c.code, tokenRange{i + 1, close})
		}
		i = close + 1
	} else if x == "[" || x == "{" {
		c.named = false
		c.code = append(c.code, tokenRange{i + 1, l.shut(i, hi)})
		i = l.shut(i, hi) + 1
	} else {
		c.named = false
		i++
	}
	for i < hi {
		t, x, after := l.tok(i), l.text(i), l.text(i+1)
		if joinOperators[l.syntax][x] {
			if (x == ".." || x == "?..") && cascade == nil {
				cascade = append([]string(nil), c.names...)
			}
			if (x == ".." || x == "?..") && len(c.calls) == 0 {
				c.names = append([]string(nil), cascade...)
			}
			j := i + 1
			if after == "#" {
				j++
			}
			if l.isName(j) {
				c.names = append(c.names, l.tok(j).text)
				i = j + 1
			} else if l.tok(j).kind == numberToken {
				i = j + 1
			} else if x == "?." && (after == "(" || after == "[") {
				i++
			} else {
				break
			}
		} else if x == "!!" || (x == "!" && l.syntax != CallSyntaxKotlin && !t.line && (joinOperators[l.syntax][after] || after == "(" || after == "[")) {
			i++
		} else if x == "?" && l.syntax == CallSyntaxSwift && !t.space && (after == "(" || after == "[") && !l.tok(i+1).space {
			i++
		} else if x == "<" {
			j := l.angles(i, hi)
			if j == 0 {
				break
			}
			follow := l.text(j) == "(" || l.text(j) == "." || l.text(j) == "?." || l.text(j) == "::" || (l.text(j) == "{" && (l.syntax == CallSyntaxKotlin || l.syntax == CallSyntaxSwift) && !noBlock)
			if !follow {
				break
			}
			i = j
		} else if x == "::" {
			c.named = false
			c.names = nil
			i += 2
		} else if x == "(" && !(t.line && (l.syntax == CallSyntaxKotlin || l.syntax == CallSyntaxSwift)) {
			c.calls = append(c.calls, callPart{name: append([]string(nil), c.names...), groups: []tokenRange{{i, l.shut(i, hi)}}})
			c.names = nil
			i = l.shut(i, hi) + 1
		} else if x == "[" && !t.line {
			c.indexes = append(c.indexes, tokenRange{i + 1, l.shut(i, hi)})
			i = l.shut(i, hi) + 1
		} else if x == "{" && (l.syntax == CallSyntaxKotlin || l.syntax == CallSyntaxSwift) && !noBlock && (len(c.names) > 0 || len(c.calls) > 0) {
			if len(c.names) > 0 || len(c.calls) == 0 {
				c.calls = append(c.calls, callPart{name: append([]string(nil), c.names...)})
				c.names = nil
			}
			c.calls[len(c.calls)-1].groups = append(c.calls[len(c.calls)-1].groups, tokenRange{i, l.shut(i, hi)})
			i = l.shut(i, hi) + 1
			for l.syntax == CallSyntaxSwift && l.isName(i) && l.text(i+1) == ":" && l.text(i+2) == "{" {
				c.calls[len(c.calls)-1].groups = append(c.calls[len(c.calls)-1].groups, tokenRange{i + 2, l.shut(i+2, hi)})
				i = l.shut(i+2, hi) + 1
			}
		} else if l.syntax == CallSyntaxKotlin && l.isName(i) && after == "@" && !l.tok(i+1).space && l.text(i+2) == "{" {
			i += 2
		} else if cascade != nil && x == "=" {
			j := i + 1
			for j < hi && !cascadeTerminators[l.text(j)] {
				if l.isOpen(j) {
					j = l.shut(j, hi) + 1
				} else {
					j++
				}
			}
			c.code = append(c.code, tokenRange{i + 1, j})
			i = j
		} else {
			break
		}
	}
	c.end = i
	return c
}

// single returns the chain when a bracketed range holds only one chain, or nil. It remembers the ranges that hold none, because scan reads nested brackets again.
func (l *callReader) single(lo, hi int) *postfixChain {
	key := tokenRange{lo, hi}
	if l.notSingle[key] {
		return nil
	}
	chain := l.singleUncached(lo, hi)
	if chain == nil {
		l.notSingle[key] = true
	}
	return chain
}

// singleUncached reads a bracketed range and returns its sole postfix chain.
func (l *callReader) singleUncached(lo, hi int) *postfixChain {
	i := lo
	for l.word(i, "await", "try", "new", "const") {
		old := l.text(i)
		i++
		if old == "try" && (l.text(i) == "?" || l.text(i) == "!") {
			i++
		}
	}
	if i >= hi || l.isFunction(i, hi) || !(l.isName(i) || l.text(i) == "(" || l.text(i) == ".") || (l.isReserved(i) && !l.tok(i).quoted) {
		return nil
	}
	c := l.chain(i, hi, false)
	j := c.end
	if (l.text(j) == "!" || l.text(j) == "?") && j+1 == hi {
		j++
	}
	if l.word(j, "as", "satisfies") {
		j++
		if l.text(j) == "?" || l.text(j) == "!" {
			j++
		}
		j = l.typeEnd(j, hi)
	}
	if j >= hi && c.named && (len(c.calls) > 0 || len(c.names) > 0) {
		return &c
	}
	return nil
}

// expression classifies one chain and scans its callbacks or unlisted argument code.
func (l *callReader) expression(i, hi int, noBlock bool) int {
	c := l.chain(i, hi, noBlock)
	for _, r := range c.code {
		l.scan(r.start, r.end, "")
	}
	if len(c.calls) == 0 {
		for _, r := range c.indexes {
			l.scan(r.start, r.end, "")
		}
		return max(c.end, i+1)
	}
	names := append([]string(nil), c.calls[0].name...)
	plain := c.named && len(names) == 1
	if c.named && len(names) > 0 && (names[0] == "this" || names[0] == "self") {
		names = names[1:]
	}
	name := ""
	if c.named && len(names) > 0 {
		name = strings.Join(names, ".")
	} else if !c.named && len(names) > 0 {
		name = names[len(names)-1]
	}
	bareExpect := l.syntax == CallSyntaxTypeScript && plain && name == "expect" && len(c.calls) == 1
	if name == "" || name == "super" || (plain && l.local[name]) || bareExpect {
		for _, r := range append(append([]tokenRange{}, c.indexes...), l.callArgumentRanges(c.calls)...) {
			l.scan(r.start, r.end, "")
		}
		return max(c.end, i+1)
	}
	if !l.seen[name] {
		l.seen[name] = true
		l.listed = append(l.listed, name)
	}
	for _, call := range c.calls {
		for _, r := range call.groups {
			if l.text(r.start) == "{" {
				l.scan(r.start+1, r.end, "")
			} else {
				l.callbacks(r.start+1, r.end)
			}
		}
	}
	return max(c.end, i+1)
}

// callArgumentRanges returns the interior ranges of a chain's call groups.
func (l *callReader) callArgumentRanges(calls []callPart) []tokenRange {
	var out []tokenRange
	for _, c := range calls {
		for _, r := range c.groups {
			out = append(out, tokenRange{r.start + 1, r.end})
		}
	}
	return out
}

// callbacks scans only function literals passed directly as call arguments.
func (l *callReader) callbacks(lo, hi int) {
	start, i := lo, lo
	for i <= hi {
		if i == hi || l.text(i) == "," {
			j := start
			label := callbackLabels[l.syntax]
			if l.isName(j) && l.text(j+1) == label {
				j += 2
			}
			if j < i && l.isFunction(j, i) {
				l.scan(j, i, "")
			}
			start = i + 1
		}
		if l.text(i) == "<" && l.angles(i, hi) != 0 {
			i = l.angles(i, hi)
		} else if l.isOpen(i) {
			i = l.shut(i, hi) + 1
		} else {
			i++
		}
	}
}

// scan walks statements in [lo, hi), advancing by the token classified in step.
func (l *callReader) scan(lo, hi int, body string) {
	i, operand := lo, false
	for i < hi {
		j, next := l.step(i, lo, hi, body, operand && !l.tok(i).line)
		i = max(j, i+1)
		operand = next
	}
}

// block scans the statements inside a brace-delimited body and returns its end.
func (l *callReader) block(i, hi int) int {
	close := l.shut(i, hi)
	body := ""
	if l.types[i] {
		body = "type"
	}
	if l.syntax == CallSyntaxTypeScript && body == "" {
		body = "object"
	}
	l.scan(i+1, close, body)
	return close + 1
}

// step classifies one token and returns the next index plus whether it begins an operand.
func (l *callReader) step(i, lo, hi int, body string, operand bool) (int, bool) {
	t, x := l.tok(i), l.text(i)
	if body != "" && l.syntax == CallSyntaxTypeScript && (i == lo || l.text(i-1) == "," || (body == "type" && (t.line || l.text(i-1) == ";" || l.text(i-1) == "}"))) {
		if j := l.tsMember(i, hi, body); j != 0 {
			return j, false
		}
	}
	if t.kind == nameToken {
		if !t.quoted {
			if j, ok := l.keyword(i, hi, x, body, operand); ok {
				return j, false
			}
		}
		if l.syntax == CallSyntaxKotlin && x != "this" && x != "super" && l.text(i+1) == "@" && !l.tok(i+1).space {
			return i + 2, false
		}
		if l.syntax == CallSyntaxKotlin && operand {
			return i + 1, false
		}
		return l.expression(i, hi, false), true
	}
	if x == "(" {
		if j := l.afterParameters(i, hi); j >= 0 {
			l.parameters(i+1, l.shut(i, hi))
			return j, false
		}
		return l.expression(i, hi, false), true
	}
	if x == "{" {
		return l.block(i, hi), false
	}
	if x == "[" || t.kind == literalToken || t.kind == numberToken || (x == "." && l.syntax == CallSyntaxSwift) {
		return l.expression(i, hi, false), true
	}
	if x == "@" {
		j := i + 2
		for (l.text(j) == "." || l.text(j) == ":") && l.isName(j+1) && !l.tok(j).space {
			j += 2
		}
		if l.text(j) == "(" && !l.tok(j).space {
			return l.shut(j, hi) + 1, false
		}
		return j, false
	}
	if x == "#" && l.syntax == CallSyntaxSwift {
		if l.word(i+1, "if", "elseif", "else", "endif") {
			j := i + 2
			for j < hi && !l.tok(j).line {
				j++
			}
			return j, false
		}
		if l.text(i+2) == "(" {
			return l.shut(i+2, hi) + 1, false
		}
		return i + 2, false
	}
	if x == "::" {
		return i + 2, false
	}
	return i + 1, false
}

// parameters skips parameter names and types while scanning default-value expressions.
func (l *callReader) parameters(lo, hi int) {
	for i := lo; i < hi; {
		if l.text(i) == ":" && l.syntax != CallSyntaxDart {
			i = l.typeEnd(i+1, hi)
		} else if l.text(i) == "=" {
			j := i + 1
			for j < hi && l.text(j) != "," {
				if l.isOpen(j) {
					j = l.shut(j, hi) + 1
				} else {
					j++
				}
			}
			l.scan(i+1, min(j, hi), "")
			i = j
		} else if (l.text(i) == "{" || l.text(i) == "[") && (l.syntax == CallSyntaxTypeScript || l.syntax == CallSyntaxDart) {
			l.parameters(i+1, l.shut(i, hi))
			i = l.shut(i, hi) + 1
		} else if l.text(i) == "(" {
			i = l.shut(i, hi) + 1
		} else {
			i++
		}
	}
}

// signature skips a declaration's type parameters, parameters, and return type.
func (l *callReader) signature(j, hi int) int {
	if l.text(j) == "<" {
		if n := l.angles(j, hi); n != 0 {
			j = n
		}
	}
	if l.text(j) == "(" {
		l.parameters(j+1, l.shut(j, hi))
		j = l.shut(j, hi) + 1
	}
	for l.syntax == CallSyntaxSwift && l.word(j, "async", "throws", "rethrows") {
		j++
		if l.text(j) == "(" {
			j = l.shut(j, hi) + 1
		}
	}
	want := ":"
	if l.syntax == CallSyntaxSwift {
		want = "->"
	}
	if l.text(j) == want {
		j = l.typeEnd(j+1, hi)
	}
	if l.word(j, "where") {
		for j < hi && l.text(j) != "{" {
			j++
		}
	}
	return j
}

// tsMember recognizes a TypeScript method or property signature in a type or object body.
func (l *callReader) tsMember(i, hi int, body string) int {
	j := i
	for (memberModifiers[l.text(j)] || l.text(j) == "*" || l.text(j) == "#") && !memberSignatureStops[l.text(j+1)] {
		j++
	}
	key := j
	if l.word(j, "if", "while", "for", "switch", "when", "catch", "function") {
		return 0
	}
	if l.text(j) == "[" {
		j = l.shut(j, hi) + 1
	} else if l.tok(j).kind == nameToken || l.tok(j).kind == literalToken || l.tok(j).kind == numberToken {
		j++
	} else {
		return 0
	}
	if l.text(j) == "?" || l.text(j) == "!" {
		j++
	}
	k := j
	if l.text(j) == "<" {
		if n := l.angles(j, hi); n != 0 {
			k = n
		}
	}
	if l.text(k) == "(" {
		end := l.shut(k, hi) + 1
		if l.text(end) == ":" {
			end = l.typeEnd(end+1, hi)
		}
		if body == "type" || (l.text(end) == "{" && !l.tok(end).line) {
			if l.text(key) == "[" {
				l.scan(key+1, l.shut(key, hi), "")
			}
			l.parameters(k+1, l.shut(k, hi))
			return end
		}
	}
	if body == "type" && l.text(j) == ":" {
		return l.typeEnd(j+1, hi)
	}
	return 0
}

// keyword handles reserved words and dispatches language-specific declaration forms.
func (l *callReader) keyword(i, hi int, x, body string, operand bool) (int, bool) {
	lang, after := l.syntax, l.text(i+1)
	if after == ":" && l.isReserved(i) && lang != CallSyntaxKotlin && x != "in" {
		return i + 1, true
	}
	isAsType := x == "as" && operand
	isTypeTest := x == "is"
	isSatisfiesType := x == "satisfies" && operand && lang == CallSyntaxTypeScript
	if isAsType || isTypeTest || isSatisfiesType {
		if lang == CallSyntaxTypeScript && x == "is" {
			return 0, false
		}
		j := i + 1
		if l.text(j) == "?" || l.text(j) == "!" {
			j++
		}
		return l.typeEnd(j, hi), true
	}
	if controlWords[x] && l.isReserved(i) && lang != CallSyntaxSwift {
		if after == "(" {
			j := l.shut(i+1, hi)
			l.scan(i+2, j, "")
			return j + 1, true
		}
		return i + 1, true
	}
	if (x == "case" && (lang == CallSyntaxDart || (lang == CallSyntaxSwift && body != "type"))) || (x == "catch" && lang == CallSyntaxSwift) {
		return l.pattern(i+1, hi), true
	}
	if (x == "const" || x == "let" || x == "var" || x == "val") && lang != CallSyntaxDart && l.isReserved(i) {
		return l.binding(i+1, hi), true
	}
	switch lang {
	case CallSyntaxTypeScript:
		if j, ok := l.typescriptKeyword(i, hi, x, after, operand); ok {
			return j, true
		}
	case CallSyntaxKotlin:
		if j, ok := l.kotlinKeyword(i, hi, x, after, body); ok {
			return j, true
		}
	case CallSyntaxSwift:
		if j, ok := l.swiftKeyword(i, hi, x, after, body, operand); ok {
			return j, true
		}
	case CallSyntaxDart:
		if j, ok := l.dartKeyword(i, hi, x, after); ok {
			return j, true
		}
	}
	if l.isReserved(i) {
		return i + 1, true
	}
	return 0, false
}

// typescriptKeyword consumes TypeScript declarations, types, and contextual keywords.
func (l *callReader) typescriptKeyword(i, hi int, x, after string, operand bool) (int, bool) {
	if (x == "of" || x == "in") && operand {
		return i + 1, true
	}
	if x == "async" {
		return i + 1, l.word(i+1, "function") || l.isFunction(i+1, hi)
	}
	if x == "function" {
		j := i + 1
		if l.text(j) == "*" {
			j++
		}
		if l.isName(j) {
			j++
		}
		return l.signature(j, hi), true
	}
	if x == "class" {
		j := i + 1
		if l.isName(j) && after != "extends" && after != "implements" {
			j++
		}
		if l.text(j) == "<" {
			if n := l.angles(j, hi); n != 0 {
				j = n
			}
		}
		return l.markBody(j, hi), true
	}
	if x == "interface" && l.isName(i+1) {
		j := i + 1
		for j < hi && l.text(j) != "{" {
			j++
		}
		return l.shut(j, hi) + 1, true
	}
	if x == "type" && l.isName(i+1) && (l.text(i+2) == "=" || l.text(i+2) == "<") {
		j := i + 2
		if l.text(j) == "<" {
			if n := l.angles(j, hi); n != 0 {
				j = n
			}
		}
		return l.typeEnd(j+1, hi), true
	}
	return 0, false
}

// kotlinKeyword consumes Kotlin function, type, accessor, and label declarations.
func (l *callReader) kotlinKeyword(i, hi int, x, after, body string) (int, bool) {
	if x == "fun" {
		j := i + 1
		if l.text(j) == "<" {
			if n := l.angles(j, hi); n != 0 {
				j = n
			}
		}
		for l.isName(j) {
			j++
			if l.text(j) == "<" {
				if n := l.angles(j, hi); n != 0 {
					j = n
				}
			}
			if l.text(j) != "." {
				break
			}
			j++
		}
		return l.signature(j, hi), true
	}
	if x == "class" || x == "interface" || x == "object" {
		return l.kotlinType(i+1, hi), true
	}
	if x == "init" && after == "{" {
		return i + 1, true
	}
	if (x == "get" || x == "set" || x == "constructor") && body == "type" && after == "(" {
		j := l.shut(i+1, hi) + 1
		if x == "constructor" || kotlinMemberEnds[l.text(j)] {
			return l.signature(i+1, hi), true
		}
	}
	if x == "return" && after == "@" {
		return i + 3, true
	}
	return 0, false
}

// swiftKeyword consumes Swift declarations, statement headers, and modifiers.
func (l *callReader) swiftKeyword(i, hi int, x, after, body string, operand bool) (int, bool) {
	if x == "func" || x == "subscript" {
		j := i + 1
		if x == "func" {
			j++
		}
		return l.signature(j, hi), true
	}
	if x == "init" && body == "type" && !operand {
		j := i + 1
		if after == "?" || after == "!" {
			j++
		}
		return l.signature(j, hi), true
	}
	if swiftTypes[x] || (x == "actor" && l.isName(i+1)) {
		if l.word(i+1, "func", "var", "let") {
			return i + 1, true
		}
		return l.markBody(i+1, hi), true
	}
	if x == "case" {
		j := i + 1
		for j < hi && !l.tok(j).line {
			if l.text(j) == "(" {
				j = l.shut(j, hi) + 1
			} else {
				j++
			}
		}
		return j, true
	}
	if swiftStatementKeywords[x] {
		return l.swiftStatement(i, hi), true
	}
	if x == "repeat" && after == "{" {
		j := l.block(i+1, hi)
		if l.word(j, "while") {
			return j + 1, true
		}
		return j, true
	}
	if swiftAccessors[x] && (after == "{" || after == "(") {
		j := i + 1
		if after == "(" {
			j = l.shut(j, hi) + 1
		}
		if l.text(j) == "{" && (body != "" || after == "{") {
			return j, true
		}
	}
	if x == "private" || x == "unowned" || x == "nonisolated" {
		if after == "(" {
			return l.shut(i+1, hi) + 1, true
		}
		if l.isName(i + 1) {
			return i + 1, true
		}
	}
	if swiftModifiers[x] && l.isName(i+1) {
		return i + 1, true
	}
	return 0, false
}

// swiftStatement scans a Swift condition header and returns its body brace.
func (l *callReader) swiftStatement(i, hi int) int {
	j := i + 1
	for j < hi && l.text(j) != "{" {
		if l.text(j) == "(" || l.text(j) == "[" {
			j = l.shut(j, hi) + 1
		} else {
			j++
		}
	}
	l.scan(i+1, j, "")
	return j
}

// dartKeyword consumes Dart function types and function declarations.
func (l *callReader) dartKeyword(i, hi int, x, after string) (int, bool) {
	if x == "Function" && (after == "(" || after == "<") {
		return l.functionType(i+1, hi), true
	}
	if l.isReserved(i) {
		return 0, false
	}
	j := l.dartDeclaration(i, hi)
	if j < 0 {
		return 0, false
	}
	k := i + 1
	if after == "<" {
		if n := l.angles(k, hi); n != 0 {
			k = n
		}
	}
	if l.text(i-1) != "{" && l.text(i-1) != "," || l.text(j) == "{" {
		l.parameters(k+1, l.shut(k, hi))
	}
	return j, true
}

// pattern skips a Dart or Swift pattern and returns the first token after it.
func (l *callReader) pattern(i, hi int) int {
	for i < hi {
		x := l.text(i)
		if patternStops[x] || l.word(i, "in", "where", "when") {
			return i
		}
		if x == "(" || x == "[" {
			i = l.shut(i, hi) + 1
		} else {
			i++
		}
	}
	return i
}

// binding skips a variable's name and type, returning at its initializer.
func (l *callReader) binding(i, hi int) int {
	if bindingStarts[l.text(i)] {
		l.scan(i+1, l.shut(i, hi), "")
		i = l.shut(i, hi) + 1
	} else if l.isName(i) {
		i++
		for l.syntax == CallSyntaxKotlin && l.text(i) == "." && l.isName(i+1) {
			i += 2
		}
	}
	if l.text(i) == "!" && l.text(i+1) == ":" {
		i++
	}
	if l.text(i) == ":" {
		i = l.typeEnd(i+1, hi)
	}
	if l.syntax == CallSyntaxTypeScript && l.word(i, "of", "in") {
		i++
	}
	if l.syntax == CallSyntaxKotlin && l.word(i, "get", "set") && l.text(i+1) == "(" {
		i = l.signature(i+1, hi)
	}
	return i
}

// markBody finds and marks a type declaration's brace-delimited body.
func (l *callReader) markBody(j, hi int) int {
	for j < hi && l.text(j) != "{" {
		if l.text(j) == "(" || l.text(j) == "[" {
			j = l.shut(j, hi) + 1
		} else {
			j++
		}
	}
	l.types[j] = true
	return j
}

// kotlinType skips a Kotlin type header and marks its body when present.
func (l *callReader) kotlinType(j, hi int) int {
	if l.isName(j) && !l.isReserved(j) {
		j++
	}
	if l.text(j) == "<" {
		if n := l.angles(j, hi); n != 0 {
			j = n
		}
	}
	if l.word(j, "constructor") {
		j++
	}
	if l.text(j) == "(" && !l.tok(j).line {
		l.parameters(j+1, l.shut(j, hi))
		j = l.shut(j, hi) + 1
	}
	if l.text(j) == ":" {
		for l.text(j) == ":" || l.text(j) == "," {
			j = l.typeEnd(j+1, hi)
			if l.text(j) == "(" {
				l.scan(j+1, l.shut(j, hi), "")
				j = l.shut(j, hi) + 1
			}
			if l.word(j, "by") {
				j = l.expression(j+1, hi, true)
			}
		}
	}
	if l.text(j) == "{" {
		l.types[j] = true
	}
	return j
}
