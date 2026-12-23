package typescript

import (
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

// argRange is one top-level argument of a test or describe call.
type argRange struct {
	start int
	end   int
}

// tokenRange is a span of tokens; end is exclusive.
type tokenRange struct {
	start int
	end   int
}

// maskTokens builds the text the call lister reads. Every byte outside a token,
// and every literal or JSX tag, is blanked; offsets and line breaks stay.
func maskTokens(src string, tokens []Token) string {
	masked := []byte(src)
	for i := range masked {
		if masked[i] != '\n' && masked[i] != '\r' {
			masked[i] = ' '
		}
	}
	for _, tok := range tokens {
		if masksToken(tok) {
			continue
		}
		copy(masked[tok.Offset:], tok.Value)
	}
	return string(masked)
}

// masksToken reports whether a token hides text the lister must not read: a
// literal, a regular expression, or a whole JSX tag with its attributes.
func masksToken(tok Token) bool {
	switch tok.Type {
	case TokenString, TokenTemplate, TokenRegex:
		return true
	}
	return tok.Type == TokenPunct && len(tok.Value) > 2 &&
		strings.HasPrefix(tok.Value, "<") && strings.HasSuffix(tok.Value, ">")
}

// argumentsAfterTitle returns the top-level arguments that follow the title's
// comma.
func argumentsAfterTitle(tokens []Token, matcher tokenMatcher, openIdx, closeIdx, commaIdx int) []argRange {
	var ranges []argRange
	start := commaIdx + 1
	for _, comma := range topLevelArgCommas(tokens, matcher, openIdx, closeIdx) {
		if comma <= commaIdx {
			continue
		}
		ranges = append(ranges, argRange{start: start, end: comma})
		start = comma + 1
	}
	if start < closeIdx {
		ranges = append(ranges, argRange{start: start, end: closeIdx})
	}
	return ranges
}

// findCallback returns the argument holding the test's function literal.
func findCallback(tokens []Token, args []argRange, matcher tokenMatcher) (argRange, bool) {
	for _, arg := range args {
		if isFunctionLiteralAt(tokens, arg.start, arg.end, matcher) {
			return arg, true
		}
	}
	return argRange{}, false
}

// callbackBodyStart returns the index of the callback's first body token: the
// opening brace, or the first token of an expression body.
func callbackBodyStart(tokens []Token, arg argRange, matcher tokenMatcher) (int, bool) {
	start := arg.start
	if start >= arg.end {
		return 0, false
	}
	if tokens[start].Value == "async" {
		start++
	}
	if start >= arg.end {
		return 0, false
	}
	if tokens[start].Value == "function" {
		i := start + 1
		if i < arg.end && tokens[i].Value == "*" {
			i++
		}
		if i < arg.end && tokens[i].Type == TokenIdent {
			i++
		}
		if i >= arg.end || tokens[i].Value != "(" {
			return 0, false
		}
		close := matcher.closing(i)
		if close == -1 || close >= arg.end {
			return 0, false
		}
		i = close + 1
		if i < arg.end && tokens[i].Value == ":" {
			body, ok := skipReturnType(matcher, tokens, i, false)
			if !ok || body >= arg.end {
				return 0, false
			}
			i = body
		}
		return i, true
	}
	if tokens[start].Value == "(" {
		close := matcher.closing(start)
		if close == -1 || close >= arg.end {
			return 0, false
		}
		i := close + 1
		if i < arg.end && tokens[i].Value == ":" {
			body, ok := skipReturnType(matcher, tokens, i, true)
			if !ok || body >= arg.end {
				return 0, false
			}
			i = body
		}
		if i >= arg.end || tokens[i].Value != "=>" {
			return 0, false
		}
		return i + 1, true
	}
	if tokens[start].Type == TokenIdent && start+1 < arg.end && tokens[start+1].Value == "=>" {
		return start + 2, true
	}
	return 0, false
}

// emptyBlockBody reports whether the callback has a block body that holds
// nothing. Comments produce no tokens, so they do not count.
func emptyBlockBody(tokens []Token, arg argRange, matcher tokenMatcher) bool {
	body, ok := callbackBodyStart(tokens, arg, matcher)
	if !ok || body >= arg.end || tokens[body].Value != "{" {
		return false
	}
	close := matcher.closing(body)
	if close == -1 || close >= arg.end {
		return false
	}
	return close == body+1
}

// returnsValue reports whether the function returns a value: an arrow without
// a block returns its body, and a block returns the first `return` that holds
// one anywhere in the function's own block. Nested brackets are stepped over.
func returnsValue(tokens []Token, callback argRange, matcher tokenMatcher) bool {
	body, ok := callbackBodyStart(tokens, callback, matcher)
	if !ok || body >= callback.end {
		return false
	}
	if tokens[body].Value != "{" {
		return true
	}
	close := matcher.closing(body)
	if close == -1 || close >= callback.end {
		return false
	}
	for k := body + 1; k < close; k++ {
		switch tokens[k].Value {
		case "(", "[", "{":
			nested := matcher.closing(k)
			if nested == -1 {
				return false
			}
			k = nested
		case "return":
			return k+1 < close && tokens[k+1].Value != ";" && tokens[k+1].Value != "}"
		}
	}
	return false
}

// callsForUncheckedTest lists the calls of a test that recognised no check.
func callsForUncheckedTest(tokens []Token, masked string, args []argRange, matcher tokenMatcher) []string {
	if callback, ok := findCallback(tokens, args, matcher); ok {
		body, ok := callbackBodyStart(tokens, callback, matcher)
		if !ok || body >= callback.end {
			return nil
		}
		if tokens[body].Value == "{" {
			close := matcher.closing(body)
			if close == -1 || close >= callback.end || close == body+1 {
				return nil
			}
			return parser.ListCalls(masked[tokens[body].Offset+1:tokens[close].Offset], parser.CallSyntaxTypeScript)
		}
		return parser.ListCalls(masked[tokens[body].Offset:tokens[callback.end].Offset], parser.CallSyntaxTypeScript)
	}

	arg, ok := callbackArgument(tokens, args)
	if !ok {
		return nil
	}
	if name, ok := plainCallName(tokens, arg); ok {
		return []string{name}
	}
	return parser.ListCalls(masked[tokens[arg.start].Offset:tokens[arg.end].Offset], parser.CallSyntaxTypeScript)
}

// callbackArgument picks the argument that stands in place of the callback when
// no function literal is passed: the first one that is not an options object.
func callbackArgument(tokens []Token, args []argRange) (argRange, bool) {
	for _, arg := range args {
		if arg.start < arg.end && tokens[arg.start].Value != "{" {
			return arg, true
		}
	}
	if len(args) > 0 {
		return args[len(args)-1], true
	}
	return argRange{}, false
}

// plainCallName returns the qualified name an argument holds, such as
// `shared` in `it('x', shared)` or `suite.shared`.
func plainCallName(tokens []Token, arg argRange) (string, bool) {
	if arg.start >= arg.end || tokens[arg.start].Type != TokenIdent {
		return "", false
	}
	name := tokens[arg.start].Value
	i := arg.start + 1
	for i+1 < arg.end && (tokens[i].Value == "." || tokens[i].Value == "?.") &&
		tokens[i+1].Type == TokenIdent {
		name += "." + tokens[i+1].Value
		i += 2
	}
	if i != arg.end {
		return "", false
	}
	return name, true
}

// skippedCallRanges returns the spans of every group call that never runs its
// tests: a skip, fixme or todo modifier, an xdescribe/xcontext name, or an
// options object that marks the group skipped. Groups are recognised exactly as
// scopeRootIndex recognises them.
func (f *fileContext) skippedCallRanges() []tokenRange {
	tokens, matcher := f.tokens, f.matcher
	var ranges []tokenRange
	for i := range tokens {
		tok := tokens[i]
		prev := ""
		if i > 0 {
			prev = tokens[i-1].Value
		}
		if (tok.Value == "xdescribe" || tok.Value == "xcontext") &&
			prev != "." && prev != "?." && prev != "function" {
			openIdx, ok, _ := callArgs(tokens, i, scopeCallModifiers, nil, matcher)
			if ok {
				if closeIdx := matcher.closing(openIdx); closeIdx != -1 {
					ranges = append(ranges, tokenRange{start: i, end: closeIdx})
				}
			}
			continue
		}
		startIdx, openIdx, ok := f.scopeRootIndex(i)
		if !ok {
			continue
		}
		closeIdx := matcher.closing(openIdx)
		if closeIdx == -1 {
			continue
		}
		if chainHasSkip(tokens, startIdx, openIdx) || argsSkipOption(tokens, openIdx, closeIdx, matcher) {
			ranges = append(ranges, tokenRange{start: startIdx, end: closeIdx})
		}
	}
	return ranges
}

// chainHasSkip reports whether the chain between a callable and its arguments
// carries a skip, fixme or todo modifier.
func chainHasSkip(tokens []Token, rootIdx, openIdx int) bool {
	depth := 0
	for j := rootIdx + 1; j < openIdx && j < len(tokens); j++ {
		switch tokens[j].Value {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		}
		if depth != 0 {
			continue
		}
		switch tokens[j].Value {
		case "skip", "fixme", "todo":
			return true
		}
	}
	return false
}

// argsSkipOption reports whether any top-level options object of the call
// marks it skipped.
func argsSkipOption(tokens []Token, openIdx, closeIdx int, matcher tokenMatcher) bool {
	start := openIdx + 1
	for _, comma := range topLevelArgCommas(tokens, matcher, openIdx, closeIdx) {
		if objectSkips(tokens, start, comma, matcher) {
			return true
		}
		start = comma + 1
	}
	return objectSkips(tokens, start, closeIdx, matcher)
}

// objectSkips reports whether the object literal spanning [start, end) has a
// top-level skip or todo key set to true or to a non-empty string.
func objectSkips(tokens []Token, start, end int, matcher tokenMatcher) bool {
	if start >= end || end > len(tokens) || tokens[start].Value != "{" {
		return false
	}
	close := matcher.closing(start)
	if close < 0 || close > end {
		return false
	}
	skip, todo := false, false
	propertyStart := start + 1
	for _, comma := range topLevelArgCommas(tokens, matcher, start, close) {
		skip, todo = applySkipProperty(tokens, propertyStart, comma, skip, todo)
		propertyStart = comma + 1
	}
	skip, todo = applySkipProperty(tokens, propertyStart, close, skip, todo)
	return skip || todo
}

// applySkipProperty returns both option states after one property; spreads and unknown computed keys clear both.
func applySkipProperty(tokens []Token, start, end int, skip, todo bool) (bool, bool) {
	if start >= end {
		return skip, todo
	}
	if tokens[start].Value == "..." ||
		(tokens[start].Value == "." && start+2 < end && tokens[start+1].Value == "." && tokens[start+2].Value == ".") {
		return false, false
	}
	keyIndex, colonIndex, valueIndex := start, start+1, start+2
	if tokens[start].Value == "[" {
		if start+2 >= end || tokens[start+1].Type != TokenString || tokens[start+2].Value != "]" {
			return false, false
		}
		keyIndex, colonIndex, valueIndex = start+1, start+3, start+4
	}
	key := skipOptionKey(tokens[keyIndex])
	if key == "" {
		return skip, todo
	}
	value := valueIndex+1 == end && colonIndex < end && tokens[colonIndex].Value == ":" && marksSkippedValue(tokens[valueIndex])
	if key == "skip" {
		skip = value
	} else {
		todo = value
	}
	return skip, todo
}

// skipOptionKey returns the skip or todo property name, or an empty string.
func skipOptionKey(tok Token) string {
	if tok.Type == TokenIdent && (tok.Value == "skip" || tok.Value == "todo") {
		return tok.Value
	}
	if tok.Type == TokenString && len(tok.Value) >= 2 {
		key := tok.Value[1 : len(tok.Value)-1]
		if key == "skip" || key == "todo" {
			return key
		}
	}
	return ""
}

// marksSkippedValue reports whether a value skips: true or a non-empty string.
func marksSkippedValue(tok Token) bool {
	if tok.Value == "true" {
		return true
	}
	if tok.Type == TokenString && len(tok.Value) > 2 {
		return true
	}
	if tok.Type == TokenTemplate && len(tok.Value) > 2 && !strings.Contains(tok.Value, "${") {
		return true
	}
	return false
}

// insideRanges reports whether token index i stands inside any range.
func insideRanges(ranges []tokenRange, i int) bool {
	for _, r := range ranges {
		if i > r.start && i < r.end {
			return true
		}
	}
	return false
}
