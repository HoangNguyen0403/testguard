package dart

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

var (
	actRegex       = regexp.MustCompile(`(?s)\bact\s*:\s*\([^)]*\)\s*(?:=>|\{)\s*(.*?)(?:,\s*\w+\s*:|\}\s*,|\);)`)
	expectRegex    = regexp.MustCompile(`(?s)\bexpect\s*:\s*\(\)\s*=>\s*(\[.*?\])\s*,`)
	assertionRegex = regexp.MustCompile(`\b(expect|expectLater|verify|verifyNever|verifyInOrder|verifyZeroInteractions|verifyNoMoreInteractions|fail|expectAsync[0-6]|expectAsyncUntil[0-6])\s*\(`)
)

// MetaBlocStateType is the TestUnit.Meta key holding the state type argument S from blocTest<B, S>.
const MetaBlocStateType = "bloc_state_type"

// Adapter implements the parser.LanguageAdapter for Dart.
type Adapter struct{}

// NewAdapter creates a new Dart LanguageAdapter.
func NewAdapter() *Adapter {
	return &Adapter{}
}

func (a *Adapter) ID() string {
	return "dart"
}

func (a *Adapter) FileExtensions() []string {
	return []string{".dart"}
}

func (a *Adapter) IsGenerated(filePath string, header []byte) bool {
	if strings.HasSuffix(filePath, ".g.dart") ||
		strings.HasSuffix(filePath, ".freezed.dart") ||
		strings.HasSuffix(filePath, ".gr.dart") {
		return true
	}
	if bytes.Contains(header, []byte("GENERATED CODE")) ||
		bytes.Contains(header, []byte("DO NOT MODIFY BY HAND")) {
		return true
	}
	return false
}

// LocateTests scans Dart calls and builds their test units.
func (a *Adapter) LocateTests(source []byte, filePath string) ([]parser.TestUnit, error) {
	src := string(source)
	masked := maskCommentsAndStrings(src)
	assertingHelpers := findAssertingHelpers(src)
	assertingMethods := findAssertingMethods(src)
	receivers := findDartReceivers(masked)
	calls, ownFunctions := scanDartCalls(src)
	groups, skippedGroups := dartGroups(calls, src)
	librarySkipped := hasLibrarySkip(src)
	lineOffsets := buildLineOffsets(src)

	var units []parser.TestUnit
	lastTestEnd := -1
	for _, call := range calls {
		if call.start < lastTestEnd {
			continue
		}
		if call.name != "test" && call.name != "testWidgets" && call.name != "blocTest" {
			continue
		}
		if call.close < 0 {
			return nil, fmt.Errorf("malformed test callback: unmatched paren in %s starting at line %d", filePath, offsetToLine(lineOffsets, call.open))
		}
		if !call.declaresTest(ownFunctions) {
			continue
		}
		if call.name == "blocTest" {
			units = append(units, blocUnit(src, filePath, call, offsetToLine(lineOffsets, call.start), groups))
		} else {
			unit, err := testUnit(src, masked, filePath, call, lineOffsets, assertingHelpers, assertingMethods, receivers, librarySkipped, skippedGroups, groups)
			if err != nil {
				return nil, err
			}
			units = append(units, unit)
		}
		lastTestEnd = call.close + 1
	}
	return units, nil
}

// dartGroups selects group calls for scope and skip inheritance.
func dartGroups(calls []dartCall, src string) ([]dartCall, []dartCall) {
	var groups, skipped []dartCall
	for _, call := range calls {
		if call.name != "group" {
			continue
		}
		if !call.dynamic || !call.dotted {
			groups = append(groups, call)
		}
		if span, ok := call.namedArgs["skip"]; ok && hasAlwaysSkip(src, span) {
			skipped = append(skipped, call)
		}
	}
	return groups, skipped
}

// buildLineOffsets indexes source lines for byte-offset lookup.
func buildLineOffsets(src string) []int {
	offsets := []int{0}
	for i := range len(src) {
		if src[i] == '\n' {
			offsets = append(offsets, i+1)
		}
	}
	return offsets
}

// offsetToLine maps a source byte offset to a one-based line number.
func offsetToLine(offsets []int, byteOffset int) int {
	low, high, line := 0, len(offsets)-1, 1
	for low <= high {
		mid := (low + high) / 2
		if offsets[mid] <= byteOffset {
			line = mid + 1
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return line
}

// blocUnit builds a TestUnit from a parsed blocTest call.
func blocUnit(src, filePath string, call dartCall, startLine int, groups []dartCall) parser.TestUnit {
	rawBody := ""
	if call.rest > 0 && call.rest <= call.close {
		rawBody = strings.TrimSpace(src[call.rest:call.close])
	}
	unit := parser.TestUnit{
		Name: call.title, FilePath: filePath, StartLine: startLine, Kind: "bloc",
		RawBody: rawBody, Assertions: []string{"blocTest.expect"},
		Scope: computeScope(groups, call.start),
	}
	if call.dynamic {
		unit.Meta = map[string]string{"title_dynamic": "true"}
	}
	if stateType := call.stateType(); stateType != "" {
		if unit.Meta == nil {
			unit.Meta = make(map[string]string)
		}
		unit.Meta[MetaBlocStateType] = stateType
	}
	if span, ok := call.namedArgs["seed"]; ok {
		unit.SeedBody = dartNamedValue(src, span)
	}
	if m := actRegex.FindStringSubmatch(rawBody); len(m) > 1 {
		unit.ActBody = strings.TrimSpace(m[1])
	}
	if m := expectRegex.FindStringSubmatch(rawBody); len(m) > 1 {
		unit.ExpectBody = strings.TrimSpace(m[1])
	}
	return unit
}

// testUnit builds a standard unit and extracts assertions or calls.
func testUnit(src, masked, filePath string, call dartCall, lineTable []int, assertingHelpers, assertingMethods map[string]bool, receivers map[string]string, librarySkipped bool, skippedGroups, groups []dartCall) (parser.TestUnit, error) {
	unit := parser.TestUnit{
		Name: call.title, FilePath: filePath, StartLine: offsetToLine(lineTable, call.start),
		EndLine: offsetToLine(lineTable, call.close), Kind: "unit",
		Scope: computeScope(groups, call.start),
	}
	if call.dynamic {
		unit.Meta = map[string]string{"title_dynamic": "true"}
	}
	if table := call.tableMeta(src); table != "" {
		if unit.Meta == nil {
			unit.Meta = make(map[string]string)
		}
		unit.Meta["table"] = table
	}
	if call.callbackLiteral {
		if call.bodyBlock {
			bodyStart := call.bodySpan[0]
			bodyEnd := call.bodySpan[1]
			if bodyEnd < bodyStart-1 {
				return parser.TestUnit{}, fmt.Errorf("malformed test callback: unmatched brace in %s starting at line %d", filePath, offsetToLine(lineTable, bodyStart-1))
			}
			unit.RawBody = src[call.callbackSpan[0] : bodyEnd+1]
			unit.EmptyBody = parser.IsBlank(src[bodyStart:bodyEnd])
			unit.EndLine = offsetToLine(lineTable, bodyEnd)
			unit.Assertions = extractDartAssertions(unit.RawBody, assertingHelpers, assertingMethods, receivers, call.title)
			if len(unit.Assertions) == 0 {
				unit.Calls = parser.ListCalls(masked[bodyStart:bodyEnd], parser.CallSyntaxDart)
			}
		} else {
			unit.RawBody = strings.TrimSpace(src[call.bodySpan[0]:call.bodySpan[1]])
			unit.Assertions = extractDartAssertions(unit.RawBody, assertingHelpers, assertingMethods, receivers, call.title)
			if len(unit.Assertions) == 0 {
				unit.Calls = parser.ListCalls(masked[call.bodySpan[0]:call.bodySpan[1]], parser.CallSyntaxDart)
			}
		}
	} else {
		unit.RawBody = strings.TrimSpace(src[call.callbackSpan[0]:call.callbackSpan[1]])
		unit.Assertions = extractDartAssertions(unit.RawBody, assertingHelpers, assertingMethods, receivers, call.title)
		if len(unit.Assertions) == 0 {
			unit.Calls = parser.ListCalls(masked[call.callbackSpan[0]:call.callbackSpan[1]], parser.CallSyntaxDart)
			if dartCallableReference(unit.RawBody) {
				unit.Calls = []string{unit.RawBody}
			}
		}
	}
	unit.NeverRuns = testNeverRuns(src, call, librarySkipped, skippedGroups)
	return unit, nil
}

func extractDartAssertions(body string, assertingHelpers, assertingMethods map[string]bool, receivers map[string]string, testName string) []string {
	var assertions []string
	type pendingRobot struct {
		name  string
		depth int
	}
	var pending []pendingRobot
	parenDepth := 0
	lastSignificant := byte(0)
	for i := 0; i < len(body); {
		next := skipCommentsAndStrings(body, i)
		if next != i {
			if body[i] != '/' {
				lastSignificant = body[i]
			}
			i = next
			continue
		}
		switch body[i] {
		case '(':
			parenDepth++
			lastSignificant = '('
			i++
			continue
		case ')':
			nextIndex := i + 1
			if len(pending) > 0 && pending[len(pending)-1].depth == parenDepth {
				candidate := pending[len(pending)-1]
				pending = pending[:len(pending)-1]
				if member, callParen, ok := anonymousRobotAssertionMember(body, i+1); ok {
					assertions = append(assertions, "receiver:"+candidate.name+"."+member)
					nextIndex = callParen
				}
			}
			if parenDepth > 0 {
				parenDepth--
			}
			lastSignificant = ')'
			i = nextIndex
			continue
		}
		if isIdentStart(body[i]) {
			start := i
			for i < len(body) && isIdentPart(body[i]) {
				i++
			}
			ident := body[start:i]
			after := skipWhitespaceAndComments(body, i)
			if after < len(body) && body[after] == '<' {
				if closeAngle := findMatchingAngleBracket(body, after); closeAngle != -1 {
					after = skipWhitespaceAndComments(body, closeAngle+1)
				}
			}
			if after < len(body) && body[after] == '.' {
				memberStart := skipWhitespaceAndComments(body, after+1)
				if memberStart < len(body) && isIdentStart(body[memberStart]) {
					k := memberStart
					for k < len(body) && isIdentPart(body[k]) {
						k++
					}
					member := body[memberStart:k]
					callPos := skipWhitespaceAndComments(body, k)
					if callPos < len(body) && body[callPos] == '(' &&
						isAssertingReceiverCall(ident, member, assertingMethods, receivers) {
						assertions = append(assertions, "receiver:"+ident+"."+member)
						i = callPos
						continue
					}
				}
			}
			if after < len(body) && body[after] == '(' {
				if isDirectAssertion(ident) {
					assertions = append(assertions, ident)
				} else if assertingHelpers[ident] && ident != testName {
					shadowRe := regexp.MustCompile(`(?:\b(?:var|final|const)\s+` + regexp.QuoteMeta(ident) + `\b|\b` + regexp.QuoteMeta(ident) + `\s*=)`)
					if !shadowRe.MatchString(stripCommentsAndStrings(body)) {
						assertions = append(assertions, "helper:"+ident)
					}
				}
				if lastSignificant != '.' && isRobotConstructorName(ident) {
					pending = append(pending, pendingRobot{name: ident, depth: parenDepth + 1})
					lastSignificant = body[i-1]
					i = after
					continue
				}
			}
			lastSignificant = body[i-1]
			continue
		}
		if body[i] != ' ' && body[i] != '\t' && body[i] != '\r' && body[i] != '\n' {
			lastSignificant = body[i]
		}
		i++
	}
	return assertions
}

func anonymousRobotAssertionMember(body string, afterClose int) (member string, callParen int, ok bool) {
	dot := skipWhitespaceAndComments(body, afterClose)
	if dot >= len(body) || body[dot] != '.' {
		return "", 0, false
	}
	memberStart := skipWhitespaceAndComments(body, dot+1)
	if memberStart >= len(body) || !isIdentStart(body[memberStart]) {
		return "", 0, false
	}
	memberEnd := memberStart
	for memberEnd < len(body) && isIdentPart(body[memberEnd]) {
		memberEnd++
	}
	member = body[memberStart:memberEnd]
	if !hasAssertionPrefix(member) {
		return "", 0, false
	}
	callParen = skipWhitespaceAndComments(body, memberEnd)
	if callParen >= len(body) || body[callParen] != '(' {
		return "", 0, false
	}
	return member, callParen, true
}

func isRobotConstructorName(name string) bool {
	if strings.HasPrefix(name, "_") {
		name = name[1:]
	}
	return len(name) >= len("Robot") &&
		strings.HasSuffix(name, "Robot") &&
		name[0] >= 'A' && name[0] <= 'Z'
}

var (
	dartClassDeclRegex        = regexp.MustCompile(`\bclass\s+([A-Za-z_$][A-Za-z0-9_$]*)`)
	dartCtorAssignRegex       = regexp.MustCompile(`\b(?:final|var|const|late|static)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)
	dartTypedAssignRegex      = regexp.MustCompile(`\b(?:final|var|const|late|static)?\s*([A-Za-z_$][A-Za-z0-9_$]*)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=`)
	dartCollectionAssignRegex = regexp.MustCompile(`\b([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)
	dartLateTypedRegex        = regexp.MustCompile(`\b(?:late|final|var|const|static)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*;`)
)

// findDartReceivers maps local variables to the class they hold when that class
// is declared in the file or named as a Robot helper. Robot-pattern tests keep
// their assertions inside the robot, so the receiver type is what lets the
// adapter see those assertions.
func findDartReceivers(masked string) map[string]string {
	if !strings.Contains(masked, "class ") && !strings.Contains(masked, "Robot") {
		return map[string]string{}
	}
	declared := make(map[string]bool)
	for _, m := range dartClassDeclRegex.FindAllStringSubmatch(masked, -1) {
		declared[m[1]] = true
	}

	receivers := make(map[string]string)
	add := func(name, class string) {
		if strings.HasSuffix(class, "Robot") || declared[class] {
			receivers[name] = class
		}
	}
	for _, m := range dartCtorAssignRegex.FindAllStringSubmatch(masked, -1) {
		add(m[1], m[2])
	}
	for _, m := range dartTypedAssignRegex.FindAllStringSubmatch(masked, -1) {
		add(m[2], m[1])
	}
	for _, m := range dartLateTypedRegex.FindAllStringSubmatch(masked, -1) {
		add(m[2], m[1])
	}
	for _, m := range dartCollectionAssignRegex.FindAllStringSubmatch(masked, -1) {
		add(m[1], m[2])
	}
	return receivers
}

// findAssertingMethods collects method and function names whose bodies contain a
// direct assertion. Dart adapters treat calls to these as assertions, which
// covers helper classes that hide expect()/verify() behind domain names.
func findAssertingMethods(src string) map[string]bool {
	methods := make(map[string]bool)
	if !strings.Contains(src, "class ") {
		return methods
	}
	n := len(src)
	for i := 0; i < n; {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		if !isIdentStart(src[i]) {
			i++
			continue
		}
		start := i
		for i < n && isIdentPart(src[i]) {
			i++
		}
		name := src[start:i]
		if forbiddenHelpers[name] || isDirectAssertion(name) {
			continue
		}
		openParen := skipWhitespaceAndComments(src, i)
		if openParen >= n || src[openParen] != '(' {
			continue
		}
		closeParen := findMatchingParen(src, openParen)
		if closeParen == -1 {
			continue
		}
		k := skipWhitespaceAndComments(src, closeParen+1)
		switch {
		case strings.HasPrefix(src[k:], "async*"):
			k = skipWhitespaceAndComments(src, k+6)
		case strings.HasPrefix(src[k:], "async") && (k+5 >= n || !isIdentPart(src[k+5])):
			k = skipWhitespaceAndComments(src, k+5)
		case strings.HasPrefix(src[k:], "sync*"):
			k = skipWhitespaceAndComments(src, k+5)
		}
		if k < n && src[k] == '{' {
			if closeBrace := findMatchingBrace(src, k); closeBrace != -1 {
				if assertionRegex.MatchString(stripCommentsAndStrings(src[k+1 : closeBrace])) {
					methods[name] = true
				}
				i = closeBrace + 1
				continue
			}
		}
		if k+1 < n && src[k] == '=' && src[k+1] == '>' {
			if semi := findSemicolon(src, k+2); semi != -1 {
				if assertionRegex.MatchString(stripCommentsAndStrings(src[k+2 : semi])) {
					methods[name] = true
				}
				i = semi + 1
				continue
			}
		}
		i = closeParen + 1
	}
	return methods
}

func hasAssertionPrefix(method string) bool {
	for _, prefix := range []string{"expect", "verify", "assert", "should", "check"} {
		if strings.HasPrefix(method, prefix) {
			return true
		}
	}
	return false
}

func isAssertingReceiverCall(receiver, method string, assertingMethods map[string]bool, receivers map[string]string) bool {
	if hasAssertionPrefix(method) {
		return true
	}
	class, known := receivers[receiver]
	if !known {
		return false
	}
	if strings.HasSuffix(class, "Robot") {
		return true
	}
	return assertingMethods[method]
}

var forbiddenHelpers = map[string]bool{
	"if":                       true,
	"for":                      true,
	"while":                    true,
	"switch":                   true,
	"catch":                    true,
	"else":                     true,
	"return":                   true,
	"case":                     true,
	"default":                  true,
	"break":                    true,
	"continue":                 true,
	"do":                       true,
	"try":                      true,
	"finally":                  true,
	"throw":                    true,
	"rethrow":                  true,
	"assert":                   true,
	"new":                      true,
	"const":                    true,
	"var":                      true,
	"final":                    true,
	"late":                     true,
	"class":                    true,
	"mixin":                    true,
	"extension":                true,
	"enum":                     true,
	"typedef":                  true,
	"import":                   true,
	"export":                   true,
	"part":                     true,
	"library":                  true,
	"with":                     true,
	"on":                       true,
	"as":                       true,
	"is":                       true,
	"in":                       true,
	"main":                     true,
	"test":                     true,
	"testWidgets":              true,
	"blocTest":                 true,
	"group":                    true,
	"setUp":                    true,
	"setUpAll":                 true,
	"tearDown":                 true,
	"tearDownAll":              true,
	"expect":                   true,
	"expectLater":              true,
	"verify":                   true,
	"verifyNever":              true,
	"verifyInOrder":            true,
	"verifyZeroInteractions":   true,
	"verifyNoMoreInteractions": true,
	"fail":                     true,
	"expectAsync0":             true,
	"expectAsync1":             true,
	"expectAsync2":             true,
	"expectAsync3":             true,
	"expectAsync4":             true,
	"expectAsync5":             true,
	"expectAsync6":             true,
	"expectAsyncUntil0":        true,
	"expectAsyncUntil1":        true,
	"expectAsyncUntil2":        true,
	"expectAsyncUntil3":        true,
	"expectAsyncUntil4":        true,
	"expectAsyncUntil5":        true,
	"expectAsyncUntil6":        true,
}

func isDirectAssertion(name string) bool {
	switch name {
	case "expect", "expectLater", "verify", "verifyNever", "verifyInOrder",
		"verifyZeroInteractions", "verifyNoMoreInteractions", "fail",
		"expectAsync0", "expectAsync1", "expectAsync2", "expectAsync3", "expectAsync4", "expectAsync5", "expectAsync6",
		"expectAsyncUntil0", "expectAsyncUntil1", "expectAsyncUntil2", "expectAsyncUntil3", "expectAsyncUntil4", "expectAsyncUntil5", "expectAsyncUntil6":
		return true
	default:
		return false
	}
}

func isValidHelperName(name string) bool {
	return name != "" && !forbiddenHelpers[name]
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// skipCommentsAndStrings advances past any run of comments and string
// literals starting at i and returns the first index that starts neither.
func skipCommentsAndStrings(src string, i int) int {
	n := len(src)
	for i < n {
		next := skipDartLexeme(src, i)
		if next == i {
			return i
		}
		i = next
	}
	return i
}

// skipDartLexeme returns the index just past the comment or string literal
// that starts at i, or i itself when src[i] opens neither. Dart string
// literals are interpolation-aware so a literal such as
// '${m['}']} end' stays a single lexeme.
func skipDartLexeme(src string, i int) int {
	n := len(src)
	if i >= n {
		return i
	}
	if i+1 < n && src[i] == '/' && src[i+1] == '/' {
		i += 2
		for i < n && src[i] != '\n' {
			i++
		}
		return i
	}
	if i+1 < n && src[i] == '/' && src[i+1] == '*' {
		return skipDartBlockComment(src, i)
	}
	if (src[i] == 'r' || src[i] == 'R') && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"') {
		return scanDartString(src, i+1, true)
	}
	if src[i] == '\'' || src[i] == '"' || src[i] == '`' {
		return scanDartString(src, i, false)
	}
	return i
}

// skipDartBlockComment returns the index just past the block comment starting
// at start. Dart block comments nest.
func skipDartBlockComment(src string, start int) int {
	n := len(src)
	depth := 1
	i := start + 2
	for i < n {
		if i+1 < n && src[i] == '/' && src[i+1] == '*' {
			depth++
			i += 2
			continue
		}
		if i+1 < n && src[i] == '*' && src[i+1] == '/' {
			depth--
			i += 2
			if depth == 0 {
				return i
			}
			continue
		}
		i++
	}
	return n
}

// scanDartString returns the index just past the string literal whose opening
// quote sits at quoteStart. Raw literals ignore escapes and interpolation;
// plain literals skip ${...} interpolations so quotes and braces nested inside
// them neither terminate the literal nor leak into the surrounding code.
// Unterminated single-line literals stop at the newline, matching Dart's rule
// that a non-triple literal cannot span lines.
func scanDartString(src string, quoteStart int, isRaw bool) int {
	n := len(src)
	if quoteStart >= n {
		return quoteStart
	}
	quote := src[quoteStart]
	delim := 1
	if quoteStart+2 < n && src[quoteStart+1] == quote && src[quoteStart+2] == quote {
		delim = 3
	}
	allowInterpolation := !isRaw && quote != '`'
	i := quoteStart + delim
	for i < n {
		if !isRaw && src[i] == '\\' {
			i += 2
			continue
		}
		if delim == 3 {
			if i+2 < n && src[i] == quote && src[i+1] == quote && src[i+2] == quote {
				return i + 3
			}
		} else if src[i] == quote {
			return i + 1
		}
		if allowInterpolation && src[i] == '$' && i+1 < n {
			if src[i+1] == '{' {
				i = skipDartInterpolation(src, i+1)
				continue
			}
			if isIdentStart(src[i+1]) {
				i += 2
				for i < n && isIdentPart(src[i]) {
					i++
				}
				continue
			}
		}
		if delim == 1 && src[i] == '\n' {
			return i
		}
		i++
	}
	return n
}

// skipDartInterpolation returns the index just past the brace that closes the
// ${...} interpolation opened at openBrace. Nested braces, comments and string
// literals inside the interpolation are skipped.
func skipDartInterpolation(src string, openBrace int) int {
	n := len(src)
	depth := 0
	for i := openBrace; i < n; {
		next := skipDartLexeme(src, i)
		if next != i {
			i = next
			continue
		}
		switch src[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
		i++
	}
	return n
}

// maskCommentsAndStrings returns src with every comment and string literal
// blanked while preserving byte offsets: comments become spaces, literal
// contents become filler that cannot form identifiers or delimiters, and line
// breaks survive. Callers locate declarations on the masked copy, then slice
// names and bodies out of the original source.
func maskCommentsAndStrings(src string) string {
	buf := []byte(src)
	n := len(src)
	for i := 0; i < n; {
		next := skipDartLexeme(src, i)
		if next == i {
			i++
			continue
		}
		blankDartLexeme(buf, src, i, next, ' ', 'x')
		i = next
	}
	return string(buf)
}

// blankDartLexeme overwrites the comment or string literal spanning
// src[start:end] inside buf, keeping quote delimiters, raw-string prefixes and
// line breaks intact so offsets and line numbers stay stable.
func blankDartLexeme(buf []byte, src string, start, end int, commentFiller, stringFiller byte) {
	if start < 0 || end > len(src) || start >= end {
		return
	}
	if src[start] == '/' {
		for k := start; k < end; k++ {
			if buf[k] != '\n' && buf[k] != '\r' {
				buf[k] = commentFiller
			}
		}
		return
	}
	open := start
	if buf[open] == 'r' || buf[open] == 'R' {
		open++
	}
	if open >= end {
		return
	}
	delim := 1
	if open+2 < end && buf[open+1] == buf[open] && buf[open+2] == buf[open] {
		delim = 3
	}
	contentStart := open + delim
	contentEnd := end
	if contentEnd-delim >= contentStart && buf[contentEnd-delim] == buf[open] {
		contentEnd -= delim
	}
	for k := contentStart; k < contentEnd; k++ {
		if buf[k] != '\n' && buf[k] != '\r' {
			buf[k] = stringFiller
		}
	}
}

func skipWhitespaceAndComments(src string, i int) int {
	n := len(src)
	for i < n {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		if src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r' {
			i++
			continue
		}
		break
	}
	return i
}

func skipWhitespaceAndOnlyComments(src string, i int) int {
	n := len(src)
	for i < n {
		if i+1 < n && src[i] == '/' && src[i+1] == '/' {
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < n && src[i] == '/' && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i += 2
			continue
		}
		if src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r' {
			i++
			continue
		}
		break
	}
	return i
}

type dartGroup struct {
	title string
	start int
	end   int
}

// readDartStringLiteral reads the string literal opening at start and returns
// its raw content together with the index just past the closing delimiter. It
// reports ("", start) when no terminated literal starts there, and understands
// raw and triple-quoted forms.
func readDartStringLiteral(src string, start int) (string, int) {
	n := len(src)
	if start >= n {
		return "", start
	}

	isRaw := false
	i := start
	if (src[i] == 'r' || src[i] == 'R') && i+1 < n && (src[i+1] == '\'' || src[i+1] == '"') {
		isRaw = true
		i++
	}

	if i >= n || (src[i] != '\'' && src[i] != '"') {
		return "", start
	}

	quote := src[i]
	delim := 1
	if i+2 < n && src[i+1] == quote && src[i+2] == quote {
		delim = 3
	}
	end := scanDartString(src, i, isRaw)
	contentStart := i + delim
	contentEnd := end - delim
	if contentEnd < contentStart || contentEnd >= len(src) || src[contentEnd] != quote {
		return "", start
	}
	if delim == 3 && (contentEnd+2 >= len(src) || src[contentEnd+1] != quote || src[contentEnd+2] != quote) {
		return "", start
	}
	return src[contentStart:contentEnd], end
}

// computeScope joins enclosing group titles from outermost to innermost.
func computeScope(groups []dartCall, testOffset int) string {
	var enclosing []string
	for _, group := range groups {
		if group.start < testOffset && testOffset < group.close {
			enclosing = append(enclosing, group.title)
		}
	}
	return strings.Join(enclosing, " > ")
}

// findMatchingParen returns the index of the closing paren matching openParen,
// skipping comments and interpolation-aware string literals.
func findMatchingParen(src string, openParen int) int {
	if openParen < 0 || openParen >= len(src) || src[openParen] != '(' {
		return -1
	}
	depth := 0
	n := len(src)
	for i := openParen; i < n; {
		next := skipDartLexeme(src, i)
		if next != i {
			i = next
			continue
		}
		if src[i] == '(' {
			depth++
		} else if src[i] == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

// findMatchingBrace returns the index of the closing brace matching openBrace,
// skipping comments and interpolation-aware string literals.
func findMatchingBrace(src string, openBrace int) int {
	if openBrace < 0 || openBrace >= len(src) || src[openBrace] != '{' {
		return -1
	}
	depth := 0
	n := len(src)
	for i := openBrace; i < n; {
		next := skipDartLexeme(src, i)
		if next != i {
			i = next
			continue
		}
		switch src[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

func findMatchingAngleBracket(src string, openAngle int) int {
	if openAngle < 0 || openAngle >= len(src) || src[openAngle] != '<' {
		return -1
	}
	depth := 0
	n := len(src)
	for i := openAngle; i < n; {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		if src[i] == '<' {
			depth++
		} else if src[i] == '>' {
			depth--
			if depth == 0 {
				return i
			}
		} else if src[i] == ';' || src[i] == '{' || src[i] == '}' {
			return -1
		}
		i++
	}
	return -1
}

func findSemicolon(src string, start int) int {
	n := len(src)
	for i := start; i < n; {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		if src[i] == ';' {
			return i
		}
		i++
	}
	return -1
}

// stripComments removes comments from code while preserving string literals
// verbatim, so callers can search code without matching comment text.
func stripComments(code string) string {
	var buf strings.Builder
	buf.Grow(len(code))
	for i := 0; i < len(code); {
		next := skipDartLexeme(code, i)
		if next == i {
			buf.WriteByte(code[i])
			i++
			continue
		}
		if code[i] == '/' {
			i = next
			continue
		}
		buf.WriteString(code[i:next])
		i = next
	}
	return buf.String()
}

// stripCommentsAndStrings removes comments and blanks string literal contents
// with spaces so callers can detect identifiers and calls without matching
// text that only appears inside literals.
func stripCommentsAndStrings(code string) string {
	stripped := stripComments(code)
	buf := []byte(stripped)
	for i := 0; i < len(stripped); {
		next := skipDartLexeme(stripped, i)
		if next == i {
			i++
			continue
		}
		blankDartLexeme(buf, stripped, i, next, ' ', ' ')
		i = next
	}
	return string(buf)
}

func findAssertingHelpers(src string) map[string]bool {
	assertingHelpers := make(map[string]bool)
	n := len(src)
	if n == 0 {
		return assertingHelpers
	}

	closing := make([]int, n)
	for idx := range closing {
		closing[idx] = -1
	}
	var parenStack []int
	var braceStack []int
	for i := 0; i < n; {
		next := skipCommentsAndStrings(src, i)
		if next != i {
			i = next
			continue
		}
		switch src[i] {
		case '(':
			parenStack = append(parenStack, i)
		case ')':
			if len(parenStack) > 0 {
				open := parenStack[len(parenStack)-1]
				parenStack = parenStack[:len(parenStack)-1]
				closing[open] = i
			}
		case '{':
			braceStack = append(braceStack, i)
		case '}':
			if len(braceStack) > 0 {
				open := braceStack[len(braceStack)-1]
				braceStack = braceStack[:len(braceStack)-1]
				closing[open] = i
			}
		}
		i++
	}

	var scanRange func(start, end int)
	scanRange = func(start, end int) {
		for i := start; i < end; {
			next := skipCommentsAndStrings(src, i)
			if next != i {
				i = next
				continue
			}

			if src[i] == '{' {
				closeBrace := closing[i]
				if closeBrace != -1 && closeBrace < end {
					i = closeBrace + 1
					continue
				}
				i++
				continue
			}

			if src[i] == '(' {
				parenClose := closing[i]
				if parenClose != -1 && parenClose < end {
					k := skipWhitespaceAndComments(src, parenClose+1)
					if strings.HasPrefix(src[k:], "async*") {
						k = skipWhitespaceAndComments(src, k+6)
					} else if strings.HasPrefix(src[k:], "async") && (k+5 >= n || !isIdentPart(src[k+5])) {
						k = skipWhitespaceAndComments(src, k+5)
					} else if strings.HasPrefix(src[k:], "sync*") {
						k = skipWhitespaceAndComments(src, k+5)
					}
					if k < end && src[k] == '{' {
						openBrace := k
						closeBrace := closing[openBrace]
						if closeBrace != -1 && closeBrace < end {
							scanRange(openBrace+1, closeBrace)
							i = closeBrace + 1
							continue
						}
					}
				}
			}

			if isIdentStart(src[i]) {
				identStart := i
				for i < end && isIdentPart(src[i]) {
					i++
				}
				name := src[identStart:i]

				j := skipWhitespaceAndComments(src, i)
				if j < end && src[j] == '<' {
					if k := findMatchingAngleBracket(src, j); k != -1 && k < end {
						j = skipWhitespaceAndComments(src, k+1)
					}
				}
				if j < end && src[j] == '(' {
					parenClose := closing[j]
					if parenClose != -1 && parenClose < end {
						k := skipWhitespaceAndComments(src, parenClose+1)
						if strings.HasPrefix(src[k:], "async*") {
							k = skipWhitespaceAndComments(src, k+6)
						} else if strings.HasPrefix(src[k:], "async") && (k+5 >= n || !isIdentPart(src[k+5])) {
							k = skipWhitespaceAndComments(src, k+5)
						} else if strings.HasPrefix(src[k:], "sync*") {
							k = skipWhitespaceAndComments(src, k+5)
						}

						if k < end && src[k] == '{' {
							openBrace := k
							closeBrace := closing[openBrace]
							if closeBrace != -1 && closeBrace < end {
								body := src[openBrace : closeBrace+1]
								if isValidHelperName(name) && assertionRegex.MatchString(stripCommentsAndStrings(body)) {
									assertingHelpers[name] = true
								}
								scanRange(openBrace+1, closeBrace)
								i = closeBrace + 1
								continue
							}
						} else if k+1 < end && src[k] == '=' && src[k+1] == '>' {
							arrowStart := k + 2
							semiIdx := findSemicolon(src, arrowStart)
							if semiIdx != -1 && semiIdx < end {
								body := src[arrowStart:semiIdx]
								if isValidHelperName(name) && assertionRegex.MatchString(stripCommentsAndStrings(body)) {
									assertingHelpers[name] = true
								}
								i = semiIdx + 1
								continue
							}
						} else {
							scanRange(j+1, parenClose)
							i = parenClose + 1
							continue
						}
					}
				}
				continue
			}
			i++
		}
	}

	scanRange(0, n)
	return assertingHelpers
}
