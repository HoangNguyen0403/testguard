package parser

import "strings"

// CallSyntax names the language whose call forms ListCalls reads.
type CallSyntax int

const (
	CallSyntaxTypeScript CallSyntax = iota + 1
	CallSyntaxDart
	CallSyntaxKotlin
	CallSyntaxSwift
)

// ListCalls lists each call once in source order. The code must be masked (see Mask).
// A chain counts under its first call's name; this and self are dropped. Arguments are read
// only when they are functions, and same-code function declarations are not listed (their
// bodies are still read). A bare expect(...) in TypeScript is not listed.
func ListCalls(code string, syntax CallSyntax) []string {
	l := newCallReader(code, syntax)
	l.scan(0, len(l.tokens), "")
	return l.listed
}

type tokenKind uint8

const (
	nameToken tokenKind = iota
	literalToken
	numberToken
	punctToken
)

// readerToken stores token spelling; line and space mark preceding whitespace, and quoted marks quoted names.
type readerToken struct {
	kind   tokenKind
	text   string
	line   bool
	space  bool
	quoted bool
}

type tokenRange struct{ start, end int }

// callPart stores one invocation's callee-name parts and its argument groups.
type callPart struct {
	name   []string
	groups []tokenRange
}

// postfixChain is one postfix expression: names, calls, code ranges, indexes, and its end.
type postfixChain struct {
	named   bool
	names   []string
	calls   []callPart
	code    []tokenRange
	indexes []tokenRange
	end     int
}

// callReader holds tokens and bracket pairs plus per-scan type-body, local-function, and seen-call state.
type callReader struct {
	syntax    CallSyntax
	tokens    []readerToken
	closing   []int
	types     map[int]bool
	local     map[string]bool
	seen      map[string]bool
	notSingle map[tokenRange]bool
	listed    []string
}

var reservedWords = map[CallSyntax]map[string]bool{
	CallSyntaxTypeScript: wordSet("if else for while do switch case default break continue return throw try catch finally new delete typeof instanceof in void yield await function class extends implements import export const let var enum"),
	CallSyntaxDart:       wordSet("if else for while do switch case default break continue return rethrow try catch finally new in is as void yield await final const var late class extends with enum async sync"),
	CallSyntaxKotlin:     wordSet("if else for while do when try catch finally return throw break continue class interface object fun val var by in is as typealias"),
	CallSyntaxSwift:      wordSet("if else guard while repeat for in switch case default fallthrough do catch try defer return throw break continue class struct enum protocol extension import let var func deinit subscript where as is await throws rethrows inout typealias"),
}

var multiPunctuation = map[CallSyntax][]string{
	CallSyntaxTypeScript: {"...", "===", "!==", "=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?."},
	CallSyntaxDart:       {"...", "?..", "..", "=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?."},
	CallSyntaxKotlin:     {"===", "!==", "..<", "..", "->", "==", "!=", "<=", ">=", "&&", "||", "?.", "?:", "!!", "::"},
	CallSyntaxSwift:      {"...", "===", "!==", "..<", "->", "==", "!=", "<=", ">=", "&&", "||", "??", "?."},
}

var joinOperators = map[CallSyntax]map[string]bool{
	CallSyntaxTypeScript: wordSet(". ?."),
	CallSyntaxDart:       wordSet(". ?. .. ?.."),
	CallSyntaxKotlin:     wordSet(". ?."),
	CallSyntaxSwift:      wordSet(". ?."),
}

var callbackLabels = map[CallSyntax]string{
	CallSyntaxSwift:  ":",
	CallSyntaxDart:   ":",
	CallSyntaxKotlin: "=",
}

var controlWords = wordSet("if while for switch when catch")
var memberModifiers = wordSet("async get set static public private protected readonly override abstract declare accessor")

// typePunctuation contains connectors and markers accepted while recognizing generic types.
var typePunctuation = wordSet(", . ? | & => -> : * @ !")

// genericTypeWords are contextual words allowed inside generic type arguments.
var genericTypeWords = wordSet("readonly keyof typeof in out any some extends infer unique suspend Function is inout")

// genericTypeLookahead contains words that may legally follow a generic type name.
var genericTypeLookahead = wordSet("extends in is Function")

// typePrefixes lists language-specific modifiers that can precede a type term.
var typePrefixes = map[CallSyntax]map[string]bool{
	CallSyntaxTypeScript: wordSet("readonly keyof typeof unique infer asserts new"),
	CallSyntaxKotlin:     wordSet("suspend"),
	CallSyntaxSwift:      wordSet("inout some any isolated borrowing consuming sending"),
}

// declarationBoundaries mark positions where a local function declaration may begin.
var declarationBoundaries = wordSet("; { }")

// cascadeTerminators end the right-hand code range of a Dart cascade assignment.
var cascadeTerminators = wordSet(".. ?.. ; , ) ] }")

// memberSignatureStops distinguish a modifier from the start of a member signature.
var memberSignatureStops = wordSet("( : = , } ? <")
var kotlinMemberEnds = wordSet("= { :")
var swiftTypes = wordSet("class struct enum protocol extension")
var swiftStatementKeywords = wordSet("if guard while switch for")
var swiftAccessors = wordSet("get set willSet didSet")
var swiftModifiers = wordSet("some any async static final open public internal fileprivate")
var patternStops = wordSet(": = => { ) ] }")
var bindingStarts = wordSet("{ [ (")

// typeStartTokens are punctuation prefixes that begin a type term.
var typeStartTokens = wordSet("| & - @")

// wordSet builds a lookup set from a whitespace-separated list of words.
func wordSet(words string) map[string]bool {
	set := make(map[string]bool)
	for _, word := range strings.Fields(words) {
		set[word] = true
	}
	return set
}
