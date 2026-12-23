package dart

import "strings"

// dartCall stores offsets and classifications discovered while reading one call.
type dartCall struct {
	name            string
	start           int
	open            int
	close           int
	dotted          bool
	typeArgs        string
	title           string
	dynamic         bool
	rest            int
	callbackSpan    [2]int
	bodySpan        [2]int
	bodyBlock       bool
	callbackLiteral bool
	callbackString  bool
	namedArgs       map[string][2]int
	positional      [][2]int
	hasCallback     bool
	declaration     bool
}

// scanDartCalls reads each relevant identifier and its complete call once.
func scanDartCalls(src string) ([]dartCall, map[string]bool) {
	var calls []dartCall
	ownFunctions := make(map[string]bool)
	for i := 0; i < len(src); {
		if next := skipDartLexeme(src, i); next != i {
			i = next
			continue
		}
		if !isIdentStart(src[i]) {
			i++
			continue
		}
		start := i
		for i < len(src) && isIdentPart(src[i]) {
			i++
		}
		name := src[start:i]
		if !isDartTestCall(name) {
			continue
		}
		call, ok := readDartCall(src, start, i, name)
		if !ok {
			continue
		}
		if call.declaration {
			ownFunctions[name] = true
			continue
		}
		if call.close >= 0 || name == "test" || name == "testWidgets" {
			calls = append(calls, call)
		}
		if call.close >= 0 {
			i = call.open + 1
		}
	}
	return calls, ownFunctions
}

// isDartTestCall identifies names understood by the Dart adapter.
func isDartTestCall(name string) bool {
	return name == "test" || name == "testWidgets" || name == "blocTest" || name == "group"
}

// readDartCall parses offsets, arguments, title, and callback metadata for a call.
func readDartCall(src string, start, afterName int, name string) (dartCall, bool) {
	call := dartCall{name: name, start: start, close: -1}
	prev := skipDartWhitespaceBackward(src, start-1)
	call.dotted = prev >= 0 && src[prev] == '.'
	open := skipWhitespaceAndOnlyComments(src, afterName)
	if open < len(src) && src[open] == '<' {
		if end := strictTypeArgumentEnd(src, open); end >= 0 {
			call.typeArgs = src[open+1 : end]
			open = skipWhitespaceAndOnlyComments(src, end+1)
		}
	}
	if open >= len(src) || src[open] != '(' {
		return call, false
	}
	call.open = open
	call.close = findMatchingParen(src, open)
	if call.close < 0 {
		return call, true
	}
	afterClose := skipWhitespaceAndOnlyComments(src, call.close+1)
	if afterClose > len(src) {
		afterClose = len(src)
	}
	asyncDeclaration := strings.HasPrefix(src[afterClose:], "async") &&
		(afterClose+len("async") == len(src) || !isIdentPart(src[afterClose+len("async")]))
	call.declaration = strings.HasPrefix(src[afterClose:], "{") || strings.HasPrefix(src[afterClose:], "=>") ||
		asyncDeclaration || strings.HasPrefix(src[afterClose:], "sync*")
	if call.declaration {
		return call, true
	}
	argStart, argEnd := open+1, call.close
	spans := splitDartTopLevel(src[argStart:argEnd])
	call.namedArgs = make(map[string][2]int)
	for _, span := range spans {
		abs := [2]int{argStart + span[0], argStart + span[1]}
		if key, value, ok := dartNamedArg(src, abs); ok {
			call.namedArgs[key] = value
		} else if a, b := argsTrim(src, abs); a < b {
			a = skipWhitespaceAndOnlyComments(src, a)
			if a < b {
				call.positional = append(call.positional, [2]int{a, b})
			}
		}
	}
	if len(call.positional) == 0 {
		return call, true
	}
	titleSpan := call.positional[0]
	if title, end, ok := readAdjacentDartStrings(src, titleSpan[0], titleSpan[1]); ok && end == titleSpan[1] {
		call.title = title
	} else {
		call.title = strings.TrimSpace(src[titleSpan[0]:titleSpan[1]])
		call.dynamic = true
	}
	call.rest = skipWhitespaceAndOnlyComments(src, titleSpan[1])
	if call.rest < call.close && src[call.rest] == ',' {
		call.rest++
	}
	if len(call.positional) > 1 {
		call.hasCallback = true
		call.callbackSpan = call.positional[1]
		call.bodySpan = call.callbackSpan
		call.readCallback(src)
	}
	return call, true
}

// readCallback records a callback's expression or literal body span.
func (call *dartCall) readCallback(src string) {
	start, end := call.callbackSpan[0], call.callbackSpan[1]
	start = skipWhitespaceAndOnlyComments(src, start)
	if start > end {
		return
	}
	if _, stringEnd, ok := readAdjacentDartStrings(src, start, end); ok && stringEnd == end {
		call.callbackString = true
		return
	}
	if start < end && src[start] == '<' {
		if close := strictTypeArgumentEnd(src, start); close >= 0 {
			start = skipWhitespaceAndOnlyComments(src, close+1)
		}
	}
	if start >= end || src[start] != '(' {
		return
	}
	paramsClose := findMatchingParen(src, start)
	if paramsClose < 0 || paramsClose >= end {
		return
	}
	after := skipWhitespaceAndOnlyComments(src, paramsClose+1)
	if strings.HasPrefix(src[after:], "async*") {
		after = skipWhitespaceAndOnlyComments(src, after+6)
	} else if strings.HasPrefix(src[after:], "async") && (after+5 >= end || !isIdentPart(src[after+5])) {
		after = skipWhitespaceAndOnlyComments(src, after+5)
	} else if strings.HasPrefix(src[after:], "sync*") {
		after = skipWhitespaceAndOnlyComments(src, after+5)
	}
	if after >= end || (src[after] != '{' && !strings.HasPrefix(src[after:], "=>")) {
		return
	}
	call.callbackLiteral = true
	call.bodyBlock = src[after] == '{'
	if call.bodyBlock {
		close := findMatchingBrace(src, after)
		call.bodySpan = [2]int{after + 1, close}
	} else {
		call.bodySpan = [2]int{after + 2, end}
	}
}

// declaresTest applies title, callback, dotted-call, and declaration rules.
func (call dartCall) declaresTest(ownFunctions map[string]bool) bool {
	if call.name == "group" {
		return false
	}
	if call.name == "blocTest" {
		return !call.dynamic || hasNamedArg(call, "build")
	}
	if !call.hasCallback || call.callbackString {
		return false
	}
	if call.dynamic {
		return call.callbackLiteral && !call.dotted && !ownFunctions[call.name]
	}
	return call.callbackLiteral || !call.dotted
}

// stateType returns the final generic argument, including record types.
func (call dartCall) stateType() string {
	start, parens, brackets, braces := 0, 0, 0, 0
	for i := 0; i < len(call.typeArgs); {
		if call.typeArgs[i] == '<' {
			if end := strictTypeArgumentEnd(call.typeArgs, i); end >= 0 {
				i = end + 1
				continue
			}
		}
		switch call.typeArgs[i] {
		case '(':
			parens++
		case ')':
			if parens > 0 {
				parens--
			}
		case '[':
			brackets++
		case ']':
			if brackets > 0 {
				brackets--
			}
		case '{':
			braces++
		case '}':
			if braces > 0 {
				braces--
			}
		case ',':
			if parens == 0 && brackets == 0 && braces == 0 {
				start = i + 1
			}
		}
		i++
	}
	return strings.TrimSpace(call.typeArgs[start:])
}

// dartCallableReference recognizes a bare identifier or qualified member name.
func dartCallableReference(value string) bool {
	i := 0
	for {
		if i >= len(value) || !isIdentStart(value[i]) {
			return false
		}
		for i < len(value) && isIdentPart(value[i]) {
			i++
		}
		if i == len(value) {
			return true
		}
		if value[i] != '.' {
			return false
		}
		i++
	}
}

// tableMeta keeps variant-specific tests out of clone equivalence.
func (call dartCall) tableMeta(src string) string {
	var variants []string
	for _, name := range []string{"variant", "skip", "testOn", "onPlatform"} {
		if span, ok := call.namedArgs[name]; ok {
			variants = append(variants, name+": "+strings.TrimSpace(src[span[0]:span[1]]))
		}
	}
	return strings.Join(variants, ", ")
}

// hasNamedArg reports whether a top-level named argument was read.
func hasNamedArg(call dartCall, name string) bool {
	_, ok := call.namedArgs[name]
	return ok
}

// readAdjacentDartStrings joins adjacent string literals within a source span.
func readAdjacentDartStrings(src string, start, limit int) (string, int, bool) {
	var joined strings.Builder
	count := 0
	i := skipWhitespaceAndOnlyComments(src, start)
	if i > limit {
		return "", start, false
	}
	for i < limit {
		content, end := readDartStringLiteral(src, i)
		if end <= i || end > limit {
			return "", start, false
		}
		joined.WriteString(content)
		count++
		i = skipWhitespaceAndOnlyComments(src, end)
		if i > limit {
			return "", start, false
		}
	}
	return joined.String(), i, count > 0
}

// dartNamedValue returns a named argument's expression, unwrapping () =>.
func dartNamedValue(src string, span [2]int) string {
	start, end := argsTrim(src, span)
	if strings.HasPrefix(src[start:end], "()") {
		after := skipWhitespaceAndOnlyComments(src, start+2)
		if after <= end && strings.HasPrefix(src[after:end], "=>") {
			start = skipWhitespaceAndOnlyComments(src, after+2)
		}
	}
	return strings.TrimSpace(src[start:end])
}

// dartNamedArg splits one top-level argument only when it begins with name:.
func dartNamedArg(src string, span [2]int) (string, [2]int, bool) {
	_, end := argsTrim(src, span)
	start := skipWhitespaceAndOnlyComments(src, span[0])
	i := start
	if i >= end || !isIdentStart(src[i]) {
		return "", [2]int{}, false
	}
	nameStart := i
	for i < end && isIdentPart(src[i]) {
		i++
	}
	name := src[nameStart:i]
	colon := skipWhitespaceAndOnlyComments(src, i)
	if colon >= end || src[colon] != ':' {
		return "", [2]int{}, false
	}
	valueStart := skipWhitespaceAndOnlyComments(src, colon+1)
	if valueStart > end {
		valueStart = end
	}
	return name, [2]int{valueStart, end}, true
}

// skipDartWhitespaceBackward returns the preceding non-whitespace byte index.
func skipDartWhitespaceBackward(src string, i int) int {
	for i >= 0 && (src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r') {
		i--
	}
	return i
}

// strictTypeArgumentEnd accepts only a balanced Dart type-argument list.
func strictTypeArgumentEnd(src string, open int) int {
	if open < 0 || open >= len(src) || src[open] != '<' {
		return -1
	}
	angles := 1
	var brackets []byte
	for i := open + 1; i < len(src); i++ {
		if next := skipDartLexeme(src, i); next != i {
			if src[i] == '/' {
				i = next - 1
				continue
			}
			return -1
		}
		c := src[i]
		if isIdentStart(c) {
			for i+1 < len(src) && isIdentPart(src[i+1]) {
				i++
			}
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '.' || c == ',' || c == '?' {
			continue
		}
		switch c {
		case '<':
			angles++
		case '>':
			angles--
			if angles == 0 {
				if len(brackets) == 0 {
					return i
				}
				return -1
			}
		case '(', '[', '{':
			brackets = append(brackets, c)
		case ')', ']', '}':
			if len(brackets) == 0 || (c == ')' && brackets[len(brackets)-1] != '(') ||
				(c == ']' && brackets[len(brackets)-1] != '[') || (c == '}' && brackets[len(brackets)-1] != '{') {
				return -1
			}
			brackets = brackets[:len(brackets)-1]
		default:
			return -1
		}
		if angles < 1 {
			return -1
		}
	}
	return -1
}

// splitDartTopLevel separates arguments while skipping nested syntax and type lists.
func splitDartTopLevel(src string) [][2]int {
	var spans [][2]int
	start := 0
	paren, bracket, brace := 0, 0, 0
	for i := 0; i < len(src); {
		if next := skipDartLexeme(src, i); next != i {
			i = next
			continue
		}
		switch src[i] {
		case '<':
			if end := strictTypeArgumentEnd(src, i); end >= 0 {
				next := skipWhitespaceAndOnlyComments(src, end+1)
				if next >= len(src) || strings.ContainsRune("([{.,", rune(src[next])) {
					i = end + 1
					continue
				}
			}
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		case '{':
			brace++
		case '}':
			if brace > 0 {
				brace--
			}
		case ',':
			if paren == 0 && bracket == 0 && brace == 0 {
				spans = append(spans, [2]int{start, i})
				start = i + 1
			}
		}
		i++
	}
	return append(spans, [2]int{start, len(src)})
}

// argsTrim removes surrounding ASCII whitespace from a source span.
func argsTrim(src string, span [2]int) (int, int) {
	start, end := span[0], span[1]
	for start < end && (src[start] == ' ' || src[start] == '\n' || src[start] == '\r' || src[start] == '\t') {
		start++
	}
	for end > start && (src[end-1] == ' ' || src[end-1] == '\n' || src[end-1] == '\r' || src[end-1] == '\t') {
		end--
	}
	return start, end
}
