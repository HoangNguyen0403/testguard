package typescript

import (
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

// testObjectChecks lists the members of the object a test function receives
// that check a value. Planning, ending and logging run a test instead of
// checking it, and a mock is a tool the test uses, so they stay out.
var testObjectChecks = map[string]bool{
	"is": true, "not": true, "deepEqual": true, "notDeepEqual": true,
	"like": true, "throws": true, "throwsAsync": true, "notThrows": true,
	"notThrowsAsync": true, "true": true, "false": true, "truthy": true,
	"falsy": true, "regex": true, "notRegex": true, "snapshot": true,
	"fail": true, "equal": true, "notEqual": true, "strictEqual": true,
	"notStrictEqual": true, "deepStrictEqual": true, "notDeepStrictEqual": true,
	"partialDeepStrictEqual": true, "same": true, "notSame": true,
	"strictSame": true, "strictNotSame": true, "match": true, "notMatch": true,
	"doesNotMatch": true, "has": true, "hasStrict": true, "notHas": true,
	"ok": true, "notOk": true, "notok": true, "error": true, "ifError": true,
	"ifErr": true, "rejects": true, "doesNotReject": true, "resolves": true,
	"resolveMatch": true, "resolveMatchSnapshot": true, "matchSnapshot": true,
	"fileSnapshot": true, "matchOnly": true, "matchOnlyStrict": true,
	"matchStrict": true, "hasOwnProp": true, "hasOwnProps": true, "emits": true,
	"type": true, "doesNotThrow": true, "alike": true, "unlike": true,
	"absent": true, "exception": true, "execution": true, "equals": true,
	"deepEquals": true, "deepLooseEqual": true, "notDeepLooseEqual": true,
	"looseEqual": true, "looseNotEqual": true, "isEqual": true, "isNot": true,
	"isNotEqual": true, "isNotDeepEqual": true, "isDeeply": true,
	"isNotDeeply": true,
}

// testObjectNames collects the names the file gives to the object a test
// function receives. The names hold for the whole file: a helper reads the same
// object, so the checks in its body count too.
func (f *fileContext) testObjectNames(calls []testCall) map[string]bool {
	names := map[string]bool{}
	passed := map[string]bool{}
	for _, call := range calls {
		// A test from a table receives its data first, not the test object.
		if call.table {
			continue
		}
		args := argumentsAfterTitle(f.tokens, f.matcher, call.openIdx, call.closeIdx, call.commaIdx)
		if fn, ok := functionArgument(f.tokens, args, f.matcher); ok {
			f.addFirstParameter(fn, names)
			continue
		}
		if arg, ok := callbackArgument(f.tokens, args); ok && arg.end == arg.start+1 {
			passed[f.tokens[arg.start].Value] = true
		}
	}

	// One pass finds the others: functions passed by name, macros, tspl
	// bindings and sub tests. A sub test stands behind the test that names its
	// object, so its name is known by then.
	tokens := f.tokens
	for i := 0; i < len(tokens); i++ {
		switch tokens[i].Value {
		case "function":
			j := i + 1
			if j < len(tokens) && tokens[j].Value == "*" {
				j++
			}
			if j < len(tokens) && tokens[j].Type == TokenIdent && passed[tokens[j].Value] {
				f.addFirstParameter(argRange{start: i, end: len(tokens)}, names)
			}
		case ".":
			if i+1 < len(tokens) && tokens[i+1].Value == "macro" {
				f.addMacroParameter(i, names)
			}
		}
		if declaresName(tokens, i) && i+1 < len(tokens) && tokens[i+1].Type == TokenIdent {
			name := tokens[i+1].Value
			if bindsTspl(tokens, i) {
				addTestObjectName(names, name)
			} else if passed[name] {
				rhs := declarationValueStart(tokens, i+2, f.matcher)
				if rhs > 0 && isFunctionLiteralAt(tokens, rhs, len(tokens), f.matcher) {
					f.addFirstParameter(argRange{start: rhs, end: len(tokens)}, names)
				}
			}
		}
		f.addSubTestNames(i, names)
	}
	return names
}

// addFirstParameter records the plain name a function literal gives its first
// parameter. A pattern is no plain name; its members are checks of their own.
func (f *fileContext) addFirstParameter(fn argRange, names map[string]bool) {
	idx, ok := firstParameterIndex(f.tokens, fn.start, fn.end)
	if !ok || f.tokens[idx].Type != TokenIdent {
		return
	}
	addTestObjectName(names, f.tokens[idx].Value)
}

// addTestObjectName records name as a test object. A name of underscores alone
// is a library, as lodash's `_`, never the object a test receives.
func addTestObjectName(names map[string]bool, name string) {
	if name == "" || strings.Trim(name, "_") == "" {
		return
	}
	names[name] = true
}

// firstParameterIndex returns the first token of the first parameter of the
// function literal starting at start: the name behind the arrow of a one-name
// arrow, or the first token behind the parenthesis.
func firstParameterIndex(tokens []Token, start, limit int) (int, bool) {
	s := start
	if s < limit && tokens[s].Value == "async" {
		s++
	}
	if s < limit && tokens[s].Value == "function" {
		s++
		if s < limit && tokens[s].Value == "*" {
			s++
		}
		if s < limit && tokens[s].Type == TokenIdent {
			s++
		}
	}
	if s >= limit {
		return 0, false
	}
	if tokens[s].Type == TokenIdent {
		if s+1 < limit && tokens[s+1].Value == "=>" {
			return s, true
		}
		return 0, false
	}
	if tokens[s].Value != "(" || s+1 >= limit || tokens[s+1].Value == ")" {
		return 0, false
	}
	return s + 1, true
}

// bindsTspl reports whether the declaration at i binds a tspl call, as in
// const p = tspl(t, { plan: 2 }). It reads two tokens past the name, so every
// other declaration costs one comparison.
func bindsTspl(tokens []Token, i int) bool {
	return i+4 < len(tokens) && tokens[i+2].Value == "=" &&
		tokens[i+3].Value == "tspl" && tokens[i+4].Value == "("
}

// addMacroParameter records the first parameter of the macro behind the `.macro`
// at dot: the function it wraps, or the exec method of the object it wraps.
func (f *fileContext) addMacroParameter(dot int, names map[string]bool) {
	tokens, matcher := f.tokens, f.matcher
	open, ok := callParen(tokens, dot+2, matcher)
	if !ok {
		return
	}
	closeIdx := matcher.closing(open)
	if closeIdx == -1 {
		return
	}
	if isFunctionLiteralAt(tokens, open+1, closeIdx, matcher) {
		f.addFirstParameter(argRange{start: open + 1, end: closeIdx}, names)
		return
	}
	// A macro object holds exec at its top level; a nested object is another
	// macro's, and its own exec would cost a walk per level.
	start, limit := open+1, closeIdx
	if start < limit && tokens[start].Value == "{" {
		if next := matcher.closing(start); next != -1 {
			start, limit = start+1, next
		}
	}
	for k := start; k+1 < limit; k++ {
		switch tokens[k].Value {
		case "(", "[", "{":
			if next := matcher.closing(k); next != -1 && next < limit {
				k = next
			}
			continue
		}
		if tokens[k].Value == "exec" && tokens[k+1].Value == "(" && k+2 < limit &&
			tokens[k+2].Type == TokenIdent {
			addTestObjectName(names, tokens[k+2].Value)
			return
		}
	}
}

// addSubTestNames records the first parameter of a sub-test's function when the
// token at i names a test object: t.test('sub', (st) => ...).
func (f *fileContext) addSubTestNames(i int, names map[string]bool) {
	tokens, matcher := f.tokens, f.matcher
	if i+2 >= len(tokens) || !names[tokens[i].Value] {
		return
	}
	if i > 0 && (tokens[i-1].Value == "." || tokens[i-1].Value == "?.") {
		return
	}
	if (tokens[i+1].Value != "." && tokens[i+1].Value != "?.") || tokens[i+2].Value != "test" {
		return
	}
	open, ok := callParen(tokens, i+3, matcher)
	if !ok {
		return
	}
	closeIdx := matcher.closing(open)
	if closeIdx == -1 {
		return
	}
	commas := topLevelArgCommas(tokens, matcher, open, closeIdx)
	if len(commas) == 0 {
		return
	}
	args := argumentsAfterTitle(tokens, matcher, open, closeIdx, commas[0])
	if fn, ok := functionArgument(tokens, args, matcher); ok {
		f.addFirstParameter(fn, names)
	}
}

// parameterCheckNames returns the check names a test takes out of its object
// through a destructured first parameter, such as ({ is, ok }) => ...
func (f *fileContext) parameterCheckNames(args []argRange) map[string]bool {
	callback, ok := findCallback(f.tokens, args, f.matcher)
	if !ok {
		return nil
	}
	idx, ok := firstParameterIndex(f.tokens, callback.start, callback.end)
	if !ok || f.tokens[idx].Value != "{" {
		return nil
	}
	var names map[string]bool
	for _, name := range patternNames(f.tokens, f.matcher, idx) {
		if !testObjectChecks[name] {
			continue
		}
		if names == nil {
			names = map[string]bool{}
		}
		names[name] = true
	}
	return names
}

// patternNames returns the plain members of the object pattern opened at open.
// A member renamed with a colon binds another name, so it is left out.
func patternNames(tokens []Token, matcher tokenMatcher, open int) []string {
	closeIdx := matcher.closing(open)
	if closeIdx == -1 {
		return nil
	}
	var names []string
	for k := open + 1; k < closeIdx; k++ {
		switch tokens[k].Value {
		case "(", "[", "{":
			if next := matcher.closing(k); next != -1 && next < closeIdx {
				k = next
			}
			continue
		}
		if tokens[k].Type != TokenIdent {
			continue
		}
		if prev := tokens[k-1].Value; prev != "{" && prev != "," {
			continue
		}
		next := ""
		if k+1 < closeIdx {
			next = tokens[k+1].Value
		}
		if next != ":" {
			names = append(names, tokens[k].Value)
		}
	}
	return names
}

// testObjectCheckEnd reports a check on the object a test function receives at
// token i: the matcher name and the parenthesis pair that holds its arguments.
func testObjectCheckEnd(tokens []Token, matcher tokenMatcher, i int, objects map[string]bool, planned bool) (string, int, int, bool) {
	n := len(tokens)
	if !objects[tokens[i].Value] || i+2 >= n {
		return "", 0, 0, false
	}
	if tokens[i+1].Value != "." && tokens[i+1].Value != "?." {
		return "", 0, 0, false
	}
	member := tokens[i+2]
	if member.Type != TokenIdent && member.Type != TokenKeyword {
		return "", 0, 0, false
	}
	name := member.Value
	known := name == "assert" || testObjectChecks[name] || name == "pass" && planned
	if !known {
		return "", 0, 0, false
	}
	idx := i + 3
	if name == "assert" && idx < n && tokens[idx].Value == "." {
		// assert.<member>(...) checks through the member; register adds one.
		if idx+1 >= n || (tokens[idx+1].Type != TokenIdent && tokens[idx+1].Type != TokenKeyword) {
			return "", 0, 0, false
		}
		name = tokens[idx+1].Value
		if name == "register" {
			return "", 0, 0, false
		}
		idx += 2
	}
	open, ok := callParen(tokens, idx, matcher)
	if !ok {
		return "", 0, 0, false
	}
	closeIdx := matcher.closing(open)
	if closeIdx == -1 {
		return "", 0, 0, false
	}
	return name, open, closeIdx, true
}

// hasPlan reports whether the body announces its number of checks: a plan on
// the test object that asks for at least one check, or a call of tspl that
// hands one out. Either must stand in a function body, so a plan in a branch
// promises nothing.
func hasPlan(tokens []Token, objects map[string]bool) bool {
	var blocks []bool    // one entry per open brace: does it open a branch, loop or try block?
	var callees []string // one entry per open parenthesis: the token in front of it
	closed := ""         // the token in front of the parenthesis most recently closed
	for i := 0; i+1 < len(tokens); i++ {
		prev := ""
		if i > 0 {
			prev = tokens[i-1].Value
		}
		switch tokens[i].Value {
		case "(":
			callees = append(callees, prev)
			continue
		case ")":
			if n := len(callees); n > 0 {
				closed = callees[n-1]
				callees = callees[:n-1]
			}
			continue
		case "{":
			// A bare block and a case block are no function body.
			blocks = append(blocks, behindHeader(prev, closed) ||
				prev == ";" || prev == "{" || prev == "}" || prev == ":")
			closed = ""
			continue
		case "}":
			if n := len(blocks); n > 0 {
				blocks = blocks[:n-1]
			}
			continue
		}
		// A plan a branch header hands out, as in if (p) t.plan(1), stands in
		// no function body either.
		if len(blocks) > 0 && blocks[len(blocks)-1] || behindHeader(prev, closed) {
			continue
		}
		if tokens[i].Value == "tspl" && tokens[i+1].Value == "(" && tsplPlansChecks(tokens, i+1) {
			return true
		}
		if !objects[tokens[i].Value] || i+3 >= len(tokens) {
			continue
		}
		if (tokens[i+1].Value == "." || tokens[i+1].Value == "?.") &&
			tokens[i+2].Value == "plan" && tokens[i+3].Value == "(" && countIsNotZero(tokens, i+3) {
			return true
		}
	}
	return false
}

// countIsNotZero reports whether the call opened at open counts checks: a plan
// of zero promises that the test checks nothing.
func countIsNotZero(tokens []Token, open int) bool {
	return open+1 < len(tokens) && tokens[open+1].Value != "0"
}

// tsplPlansChecks reports whether the tspl call opened at open asks for checks:
// its options hold no plan of zero.
func tsplPlansChecks(tokens []Token, open int) bool {
	for k := open + 1; k+1 < len(tokens) && tokens[k].Value != ")"; k++ {
		if tokens[k].Value == "plan" && tokens[k+1].Value == ":" && !countIsNotZero(tokens, k+1) {
			return false
		}
	}
	return true
}

// behindHeader reports whether the token at prev sits right behind a branch or
// loop header: the parenthesis of its header, or the word that opens the body.
// callee is the token in front of that parenthesis, for a header such as if (x).
func behindHeader(prev, callee string) bool {
	switch prev {
	case "else", "try", "do", "finally", "catch":
		return true
	case ")":
		switch callee {
		case "if", "for", "await", "while", "switch", "catch", "with":
			return true
		}
	}
	return false
}

// UnitAssertions returns the checks a test body makes, read with the facts the
// unit carries: the check names its file imports and the names of the object
// the test function receives.
func UnitAssertions(unit parser.TestUnit, tokens []Token) []AssertionInfo {
	src := unit.RawBody
	if len(src) == 0 || len(tokens) == 0 {
		return nil
	}
	matcher := newTokenMatcher(tokens)
	facts := analyzeFacts(src, matcher, namesInMeta(unit.Meta["imported_checks"]), namesInMeta(unit.Meta["test_objects"]), nil, nil)
	return findAssertions(src, matcher, 0, len(src), facts)
}

// UnitHasPlan reports whether a test body announces its number of checks.
func UnitHasPlan(unit parser.TestUnit, tokens []Token) bool {
	return hasPlan(tokens, namesInMeta(unit.Meta["test_objects"]))
}

// namesInMeta reads a comma-separated Meta value.
func namesInMeta(value string) map[string]bool {
	if value == "" {
		return nil
	}
	names := map[string]bool{}
	for _, name := range strings.Split(value, ",") {
		if name != "" {
			names[name] = true
		}
	}
	return names
}
