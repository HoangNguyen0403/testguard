package typescript

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// knownTestNames are the callable names a test runner exports itself.
var knownTestNames = map[string]bool{"it": true, "test": true, "fit": true, "specify": true}

// neverOwnNames lists the runner's own names and the hook and step names around
// them. They are never collected as own names, and nothing inside such a call
// declares a test.
var neverOwnNames = map[string]bool{
	"it": true, "test": true, "fit": true, "specify": true,
	"xit": true, "xtest": true, "xspecify": true, "bench": true, "step": true,
	"before": true, "after": true, "beforeEach": true, "afterEach": true,
	"beforeAll": true, "afterAll": true,
	// Vitest's wrappers around the test body itself.
	"aroundEach": true, "aroundAll": true,
}

// opensGroup reports whether a call of the name opens a group, where tests
// stand: a group name alone or behind a test name, or any name starting with
// describe.
func opensGroup(name string) bool {
	return groupNames[name] || strings.HasPrefix(name, "describe")
}

// groupNames lists the names whose call opens a group.
var groupNames = map[string]bool{
	"describe": true, "xdescribe": true, "fdescribe": true,
	"context": true, "xcontext": true, "fcontext": true,
	"suite": true, "group": true, "layer": true,
}

// ownNameSet maps a local name the file uses like it/test to whether the file
// shows its definition — an extend or mergeTests chain, or test/it imported
// under another name. A name shown only by one of its calls is uncertain.
type ownNameSet map[string]bool

func (s ownNameSet) add(name string, shown bool) {
	if neverOwnNames[name] || opensGroup(name) {
		return
	}
	if cur, ok := s[name]; ok && cur {
		return
	}
	s[name] = shown
}

func (s ownNameSet) has(name string) bool {
	_, ok := s[name]
	return ok
}

// testCall is one call the lister recognised as a test declaration.
type testCall struct {
	nameIdx   int // the callable's name token
	openIdx   int // the title call's opening parenthesis
	titleIdx  int
	commaIdx  int
	closeIdx  int
	operands  []tokenRange
	extraWord bool
	own       bool
	droppable bool // may be a group: an extra word or an own name
	dynTitle  bool
	textTitle bool
	property  bool // a `prop` word: the returned value is the check
	table     bool // a table: the first argument of the function is data
}

// findTestCalls collects the test declarations of a file in source order and
// the own names it collected on the way.
func (f *fileContext) findTestCalls(imports []importedName) []testCall {
	accepted := acceptCalls(f.knownNameCalls())
	f.own = f.collectOwnNames(imports, accepted)
	// A test accepted above stays one; the own calls are the ones to weigh.
	for i := range accepted {
		accepted[i].droppable = false
	}
	accepted = acceptCalls(append(accepted, f.ownNameCalls()...))
	return mergeTapCalls(accepted, f.tapObjectCalls(imports))
}

// mergeTapCalls adds the tap calls that stand outside every accepted test: a
// tap test inside another test is a part of it, while a test inside a tap test
// stays a test of its own. A tap test is never a group.
func mergeTapCalls(accepted, tapCalls []testCall) []testCall {
	if len(tapCalls) == 0 {
		return accepted
	}
	merged := accepted
	j, lastEnd := 0, -1
	for _, call := range tapCalls {
		for j < len(accepted) && accepted[j].nameIdx < call.nameIdx {
			if accepted[j].closeIdx > lastEnd {
				lastEnd = accepted[j].closeIdx
			}
			j++
		}
		if call.nameIdx < lastEnd {
			continue
		}
		merged = append(merged, call)
	}
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].nameIdx < merged[j].nameIdx })
	return merged
}

// tapObjectNames lists the local names the file binds to the tap module: its
// default export, a namespace, or the exported t, under any local name.
func tapObjectNames(imports []importedName) map[string]bool {
	objects := map[string]bool{}
	for _, imp := range imports {
		if imp.module != "tap" && imp.module != "libtap" {
			continue
		}
		switch imp.name {
		case "default", "*", "t":
			objects[imp.local] = true
		}
	}
	return objects
}

// tapObjectCalls lists the calls <object>.test(...) of a name bound to tap, in
// source order. A test inside such a call is a part of it, so the body is
// skipped.
func (f *fileContext) tapObjectCalls(imports []importedName) []testCall {
	objects := tapObjectNames(imports)
	if len(objects) == 0 {
		return nil
	}
	tokens := f.tokens
	var calls []testCall
	for i := 0; i+2 < len(tokens); i++ {
		if tokens[i].Type != TokenIdent || !objects[tokens[i].Value] {
			continue
		}
		if i > 0 && (tokens[i-1].Value == "." || tokens[i-1].Value == "?.") {
			continue
		}
		if (tokens[i+1].Value != "." && tokens[i+1].Value != "?.") || tokens[i+2].Value != "test" {
			continue
		}
		call, ok := parseTestCall(tokens, i+2, false, f.matcher)
		if !ok {
			continue
		}
		calls = append(calls, call)
		i = call.closeIdx
	}
	return calls
}

// acceptCalls keeps the calls that are tests in one pass over the calls in
// source order. A plain known call always is one. A call with an extra word or
// an own name is a group when it starts inside the last kept test or when the
// next call of any kind starts before its own end.
func acceptCalls(calls []testCall) []testCall {
	sort.SliceStable(calls, func(i, j int) bool { return calls[i].nameIdx < calls[j].nameIdx })
	kept := make([]testCall, 0, len(calls))
	lastEnd := -1
	for i := range calls {
		call := calls[i]
		if call.droppable {
			if call.nameIdx < lastEnd {
				continue
			}
			if i+1 < len(calls) && calls[i+1].nameIdx < call.closeIdx {
				continue
			}
		}
		kept = append(kept, call)
		if call.closeIdx > lastEnd {
			lastEnd = call.closeIdx
		}
	}
	return kept
}

// knownNameCalls finds the calls of it/test/fit/specify in source order. A call
// with an extra word must still show that it is no group, so it stays
// droppable.
func (f *fileContext) knownNameCalls() []testCall {
	tokens := f.tokens
	var calls []testCall
	for i, tok := range tokens {
		if !knownTestNames[tok.Value] || tok.Type != TokenIdent {
			continue
		}
		if i > 0 {
			switch tokens[i-1].Value {
			case ".", "?.", "function":
				continue
			}
		}
		call, ok := parseTestCall(tokens, i, false, f.matcher)
		if !ok {
			continue
		}
		call.droppable = call.extraWord
		calls = append(calls, call)
	}
	return calls
}

// ownNameCalls lists every call of an own name that has an accepted form.
func (f *fileContext) ownNameCalls() []testCall {
	tokens := f.tokens
	var calls []testCall
	for i, tok := range tokens {
		if tok.Type != TokenIdent || !f.own.has(tok.Value) {
			continue
		}
		if i > 0 {
			switch tokens[i-1].Value {
			case ".", "?.", "function":
				continue
			}
		}
		call, ok := parseTestCall(tokens, i, true, f.matcher)
		if !ok {
			continue
		}
		// Without a body of its own, only a name that reads as a test makes
		// the call one: dbTest('b', shared) yes, api('users', {...}) no.
		args := argumentsAfterTitle(tokens, f.matcher, call.openIdx, call.closeIdx, call.commaIdx)
		if _, hasBody := findCallback(tokens, args, f.matcher); !hasBody && !speaksOfTest(tok.Value) {
			continue
		}
		call.droppable = true
		calls = append(calls, call)
	}
	return calls
}

// parseTestCall reads a call of nameIdx as a test declaration: known
// modifiers, extra words with their own calls, then the title call. own skips
// declaredLocally, which is only asked for the known names.
func parseTestCall(tokens []Token, nameIdx int, own bool, matcher tokenMatcher) (testCall, bool) {
	n := len(tokens)
	call := testCall{nameIdx: nameIdx, own: own}
	curr, ok := skipTypeArguments(tokens, nameIdx+1, matcher)
	if !ok {
		return call, false
	}
	titleOpen := -1
	for titleOpen < 0 {
		if curr+1 < n && (tokens[curr].Value == "." || tokens[curr].Value == "?.") &&
			(tokens[curr+1].Type == TokenIdent || tokens[curr+1].Type == TokenKeyword) {
			member := tokens[curr+1].Value
			if testCallNonDeclarations[member] {
				return call, false
			}
			if takesOperand, allowed := testCallModifiers[member]; allowed {
				if member == "each" || member == "for" {
					call.table = true
				}
				curr, ok = skipTypeArguments(tokens, curr+2, matcher)
				if !ok {
					return call, false
				}
				if takesOperand {
					operandStart := curr
					curr, ok = skipModifierOperand(tokens, curr, matcher)
					if !ok {
						return call, false
					}
					call.operands = append(call.operands, tokenRange{start: operandStart, end: curr - 1})
					curr, ok = skipTypeArguments(tokens, curr, matcher)
					if !ok {
						return call, false
					}
				}
				continue
			}
			// An extra word may take type arguments and a call of its own;
			// that call is the title call when it is shaped like one.
			call.extraWord = true
			if member == "prop" {
				// A property test fails when the function returns false.
				call.property = true
			}
			curr, ok = skipTypeArguments(tokens, curr+2, matcher)
			if !ok {
				return call, false
			}
			if curr < n && tokens[curr].Value == "(" {
				closeIdx := matcher.closing(curr)
				if closeIdx == -1 {
					return call, false
				}
				if titleCallShape(tokens, curr, closeIdx, matcher) {
					titleOpen = curr
					break
				}
				call.operands = append(call.operands, tokenRange{start: curr, end: closeIdx})
				call.table = true
				curr, ok = skipTypeArguments(tokens, closeIdx+1, matcher)
				if !ok {
					return call, false
				}
			}
			continue
		}
		if curr < n && tokens[curr].Value == "(" {
			titleOpen = curr
			break
		}
		return call, false
	}

	call.openIdx = titleOpen
	call.closeIdx = matcher.closing(titleOpen)
	if call.closeIdx == -1 {
		return call, false
	}
	call.titleIdx = titleOpen + 1
	if call.titleIdx >= call.closeIdx {
		return call, false
	}
	// A method's parameter list cannot begin with a title literal.
	if call.closeIdx+1 < n && tokens[call.closeIdx+1].Value == "{" && !isTitleLiteral(tokens[call.titleIdx]) {
		return call, false
	}
	if isTitleLiteral(tokens[call.titleIdx]) {
		call.textTitle = true
		commas := topLevelArgCommas(tokens, matcher, call.openIdx, call.closeIdx)
		if len(commas) == 0 {
			return call, false
		}
		call.commaIdx = commas[0]
		// A literal followed by more tokens (`'a' + suffix`) or a template
		// with interpolation is an expression, not a literal.
		call.dynTitle = call.commaIdx != call.titleIdx+1 ||
			(tokens[call.titleIdx].Type == TokenTemplate && strings.Contains(tokens[call.titleIdx].Value, "${"))
	} else {
		if !own && declaredLocally(tokens, tokens[nameIdx].Value, matcher) {
			return call, false
		}
		commaIdx, ok := dynamicTitleCallback(tokens, call.openIdx, call.closeIdx, matcher)
		if !ok {
			return call, false
		}
		call.commaIdx = commaIdx
		call.dynTitle = true
	}
	if call.commaIdx+1 >= call.closeIdx {
		return call, false
	}
	if call.extraWord {
		if !call.textTitle {
			return call, false
		}
		args := argumentsAfterTitle(tokens, matcher, call.openIdx, call.closeIdx, call.commaIdx)
		if _, ok := functionArgument(tokens, args, matcher); !ok {
			return call, false
		}
	}
	return call, true
}

// titleCallShape reports whether the argument list spanning (openIdx, closeIdx)
// is a title call: a text title and a function literal among the other
// arguments.
func titleCallShape(tokens []Token, openIdx, closeIdx int, matcher tokenMatcher) bool {
	if openIdx+1 >= closeIdx || !isTitleLiteral(tokens[openIdx+1]) {
		return false
	}
	commas := topLevelArgCommas(tokens, matcher, openIdx, closeIdx)
	if len(commas) == 0 || commas[0]+1 >= closeIdx {
		return false
	}
	_, ok := functionArgument(tokens, argumentsAfterTitle(tokens, matcher, openIdx, closeIdx, commas[0]), matcher)
	return ok
}

// functionArgument returns the function literal among the arguments: an argument
// itself, or the first argument of a call, as in
// Effect.fnUntraced(function* () { ... }).
func functionArgument(tokens []Token, args []argRange, matcher tokenMatcher) (argRange, bool) {
	for _, arg := range args {
		if isFunctionLiteralAt(tokens, arg.start, arg.end, matcher) {
			return arg, true
		}
		if tokens[arg.start].Type != TokenIdent {
			continue
		}
		for k := arg.start + 1; k < arg.end; k++ {
			if tokens[k].Value != "(" {
				continue
			}
			closeIdx := matcher.closing(k)
			if closeIdx == arg.end-1 && isFunctionLiteralAt(tokens, k+1, closeIdx, matcher) {
				return argRange{start: k + 1, end: closeIdx}, true
			}
			if closeIdx == -1 {
				break
			}
			k = closeIdx
		}
	}
	return argRange{}, false
}

// collectOwnNames gathers the names the file uses like it/test.
func (f *fileContext) collectOwnNames(imports []importedName, accepted []testCall) ownNameSet {
	own := ownNameSet{}

	importedLikeTest := map[string]bool{}
	for _, imp := range imports {
		switch imp.name {
		case "test", "it":
			if imp.local != imp.name {
				own.add(imp.local, true)
			}
		case "*":
			// A namespace binds a module object, never a test.
		default:
			if endsLikeTestName(imp.name) || endsLikeTestName(imp.local) {
				importedLikeTest[imp.local] = true
			}
		}
	}
	// An import can name the base of an extend chain, so it comes first.
	collectExtendedDeclarations(f.tokens, f.matcher, own)
	f.collectProofNames(accepted, importedLikeTest, own)
	return own
}

// collectProofNames walks the tokens once and collects every name whose call
// shows a test. Such a call must stand where a test can stand, so the walk
// jumps over the calls of tests and hooks. It looks into a call that opens a
// group or holds a test.
func (f *fileContext) collectProofNames(accepted []testCall, importedLikeTest map[string]bool, own ownNameSet) {
	tokens := f.tokens
	for i := 0; i < len(tokens); i++ {
		name := tokens[i].Value
		if tokens[i].Type != TokenIdent || opensGroup(name) {
			continue
		}
		if i > 0 {
			switch tokens[i-1].Value {
			case ".", "?.", "function":
				continue
			}
		}
		collected := neverOwnNames[name] || own.has(name)
		if !collected && !importedLikeTest[name] && !mayShowTest(tokens, i) {
			continue
		}
		end := f.callEnd(i)
		if end == -1 || holdsTest(accepted, i, end) {
			continue
		}
		if !collected && f.showsTest(i, importedLikeTest[name]) {
			own.add(name, false)
			collected = true
		}
		if collected || importedLikeTest[name] {
			i = end
		}
	}
}

// mayShowTest is the cheap look at a name before any bracket is matched: the
// name speaks of a test, and a title, type arguments or a modifier follow.
func mayShowTest(tokens []Token, i int) bool {
	if i+2 >= len(tokens) {
		return false
	}
	switch tokens[i+1].Value {
	case "(":
		if !isTitleLiteral(tokens[i+2]) {
			return false
		}
	case "<":
		// Type arguments hide the argument list; showsTest will tell.
	case ".", "?.":
		if _, isModifier := testCallModifiers[tokens[i+2].Value]; !isModifier {
			return false
		}
	default:
		return false
	}
	return speaksOfTest(tokens[i].Value)
}

// showsTest reports whether the call at i proves that its name declares tests:
// it starts a statement and has a text title and a function literal, which must
// take fixtures unless the name is an imported one that ends like a test name.
func (f *fileContext) showsTest(i int, importedLikeTest bool) bool {
	if !startsStatement(f.tokens, i) {
		return false
	}
	call, ok := parseTestCall(f.tokens, i, true, f.matcher)
	if !ok || call.extraWord || !call.textTitle {
		return false
	}
	args := argumentsAfterTitle(f.tokens, f.matcher, call.openIdx, call.closeIdx, call.commaIdx)
	callback, ok := findCallback(f.tokens, args, f.matcher)
	return ok && (importedLikeTest || fixturesFirstParam(f.tokens, callback))
}

// callEnd returns the end of the calls behind the name at i, as in
// it.skip('a', fn), it.each([...])('a', fn) or beforeEach<Context>(fn). It
// returns -1 when nothing is called or when the call opens a group.
func (f *fileContext) callEnd(i int) int {
	tokens, end := f.tokens, -1
	for curr := i + 1; curr < len(tokens); {
		switch tok := tokens[curr]; {
		case tok.Value == "(":
			end = f.matcher.closing(curr)
			if end == -1 {
				return -1
			}
			curr = end + 1
		case tok.Value == "<":
			next, ok := skipTypeArguments(tokens, curr, f.matcher)
			if !ok {
				return end
			}
			curr = next
		case tok.Value == "." || tok.Value == "?.":
			if curr+1 < len(tokens) && opensGroup(tokens[curr+1].Value) {
				return -1
			}
			curr += 2
		case tok.Type == TokenTemplate:
			curr++
		default:
			return end
		}
	}
	return end
}

// holdsTest reports whether an accepted test starts between the tokens start
// and end. accepted is sorted by name index.
func holdsTest(accepted []testCall, start, end int) bool {
	k := sort.Search(len(accepted), func(k int) bool { return accepted[k].nameIdx > start })
	return k < len(accepted) && accepted[k].nameIdx < end
}

// speaksOfTest reports whether a name reads as a test declaration: a test word
// at the start followed by a capital letter, a digit, _ or $ (or nothing),
// "Test" anywhere, or a name that ends like It, Spec or E2e.
func speaksOfTest(name string) bool {
	for _, word := range []string{"test", "it", "spec", "e2e"} {
		rest, ok := strings.CutPrefix(name, word)
		if !ok {
			continue
		}
		if rest == "" {
			return true
		}
		first, _ := utf8.DecodeRuneInString(rest)
		if unicode.IsUpper(first) || unicode.IsDigit(first) || first == '_' || first == '$' {
			return true
		}
	}
	return strings.Contains(name, "Test") || strings.HasSuffix(name, "Spec") || endsLikeTestName(name)
}

// endsLikeTestName reports whether name ends in Test, It, E2e, e2e or E2E.
func endsLikeTestName(name string) bool {
	for _, suffix := range []string{"Test", "It", "E2e", "e2e", "E2E"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

// fixturesFirstParam reports whether a function literal's first parameter is an
// object pattern, as in ({ prisma }) => ... or async function ({ db }) {.
func fixturesFirstParam(tokens []Token, arg argRange) bool {
	idx, ok := firstParameterIndex(tokens, arg.start, arg.end)
	return ok && tokens[idx].Value == "{"
}

// expressionContinuations lists the tokens after which a line break does not
// start a new statement. A `>` at the end of a line is left out: there it closes
// a type, as in `x as Record<string, unknown>`, and the next line starts afresh.
var expressionContinuations = map[string]bool{
	".": true, "?.": true, "=>": true, "(": true, "[": true, ",": true, ":": true,
	"?": true, "=": true, "==": true, "===": true, "!=": true, "!==": true,
	"+": true, "-": true, "*": true, "/": true, "%": true, "**": true,
	"&&": true, "||": true, "??": true, "|": true, "&": true, "^": true,
	"!": true, "~": true, "<": true, "<=": true, ">=": true,
	"instanceof": true, "in": true, "of": true, "as": true, "satisfies": true,
	"return": true, "await": true, "yield": true, "new": true, "typeof": true,
	"delete": true, "void": true, "throw": true, "case": true, "else": true,
	"do": true, "function": true, "class": true, "import": true, "export": true,
	"default": true, "extends": true,
}

// startsStatement reports whether the token at i begins a statement, with or
// without a semicolon above it. A `const` behind `as` is a type, so it ends the
// statement above.
func startsStatement(tokens []Token, i int) bool {
	if i <= 0 {
		return true
	}
	prev := tokens[i-1]
	switch prev.Value {
	case ";", "{", "}", ")":
		return true
	case "const", "let", "var":
		// A declaration begins a statement; `value as const` ends one.
		return !declaresName(tokens, i-1)
	}
	if expressionContinuations[prev.Value] {
		return false
	}
	return prev.Line < tokens[i].Line
}

// collectExtendedDeclarations records const/let/var names whose value is a
// call chain that extends a test, or that starts with mergeTests(...). The file
// then shows how the name is made, so an empty test of it is a Blocker, not a
// note. Many objects have an extend method, so the name the chain starts from
// must be a test too, or the new name must at least speak of one.
func collectExtendedDeclarations(tokens []Token, matcher tokenMatcher, own ownNameSet) {
	n := len(tokens)
	for i := 0; i+1 < n; i++ {
		if !declaresName(tokens, i) {
			continue
		}
		nameTok := tokens[i+1]
		if nameTok.Type != TokenIdent {
			continue
		}
		eq := declarationValueStart(tokens, i+2, matcher)
		if eq < 0 {
			continue
		}
		base, ok := extendedChain(tokens, eq, matcher)
		if !ok {
			continue
		}
		shown := base == "mergeTests" || knownTestNames[base] || own[base]
		if shown || speaksOfTest(base) || speaksOfTest(nameTok.Value) {
			own.add(nameTok.Value, shown)
		}
	}
}

// declarationValueStart returns the index after the `=` that introduces a
// declaration's value, skipping the type annotation. It returns -1 when the
// declaration has no value.
func declarationValueStart(tokens []Token, start int, matcher tokenMatcher) int {
	for curr := start; curr < len(tokens); curr++ {
		switch tokens[curr].Value {
		case "=":
			return curr + 1
		case ";", ")", "}":
			return -1
		case "const", "let", "var":
			// Another declaration starts here: the name above has no value.
			return -1
		case "(", "[", "{":
			closeIdx := matcher.closing(curr)
			if closeIdx == -1 {
				return -1
			}
			curr = closeIdx
		case "<":
			if next, ok := skipTypeArguments(tokens, curr, matcher); ok {
				curr = next - 1
			}
		}
	}
	return -1
}

// extendedChain reports whether the value at start is a call chain with
// .extend(...) in it, or a mergeTests(...) call, and returns the name the chain
// starts from.
func extendedChain(tokens []Token, start int, matcher tokenMatcher) (string, bool) {
	if start >= len(tokens) {
		return "", false
	}
	if tokens[start].Value == "(" {
		closeIdx := matcher.closing(start)
		if closeIdx == -1 || closeIdx == start+1 {
			return "", false
		}
		return extendedChain(tokens, start+1, matcher)
	}
	if tokens[start].Type != TokenIdent && tokens[start].Type != TokenKeyword {
		return "", false
	}
	base := tokens[start].Value
	if base == "mergeTests" {
		curr, ok := skipTypeArguments(tokens, start+1, matcher)
		return base, ok && curr < len(tokens) && tokens[curr].Value == "("
	}
	curr, ok := skipTypeArguments(tokens, start+1, matcher)
	if !ok {
		return "", false
	}
	for curr+1 < len(tokens) && (tokens[curr].Value == "." || tokens[curr].Value == "?.") {
		member := tokens[curr+1].Value
		next, ok := skipTypeArguments(tokens, curr+2, matcher)
		if !ok {
			return "", false
		}
		if next >= len(tokens) || tokens[next].Value != "(" {
			return "", false
		}
		if member == "extend" {
			return base, true
		}
		closeIdx := matcher.closing(next)
		if closeIdx == -1 {
			return "", false
		}
		curr, ok = skipTypeArguments(tokens, closeIdx+1, matcher)
		if !ok {
			return "", false
		}
	}
	return "", false
}
