package golang

import "go/ast"

// callEntry is one listed call; handle records that it receives the test handle.
type callEntry struct {
	name   string
	handle bool
}

// callLister collects the calls a test body makes that TestGuard does not
// follow. It resolves the test handle, the variables that carry it and the
// local functions it binds by declaration object, in source order, so a name
// reused in a disjoint scope is never taken for one from another.
type callLister struct {
	ctx      importContext
	handles  map[*ast.Object]bool
	carriers map[*ast.Object]bool
	literals map[*ast.Object]bool
	suite    *ast.Object
	calls    []callEntry
}

// unfollowedCalls lists the calls of a test that recognised no check, in source
// order, after dropping the calls TestGuard follows: predeclared functions,
// conversions, methods of the test handle, function literals read where they
// stand, local functions whose literal stands in this body, and calls that have
// no name at all. When any listed call receives the test handle, the listed
// calls that do not are left out as well. A test with a recognised check needs
// no explanation, so its list stays empty.
func unfollowedCalls(fn *ast.FuncDecl, params []*ast.Object, recvParam *ast.Object, ctx importContext, assertions []string) []string {
	if len(assertions) > 0 {
		return nil
	}
	lister := &callLister{
		ctx:      ctx,
		handles:  make(map[*ast.Object]bool),
		carriers: make(map[*ast.Object]bool),
		literals: make(map[*ast.Object]bool),
		suite:    recvParam,
	}
	for _, param := range params {
		if param != nil {
			lister.handles[param] = true
		}
	}
	lister.walk(fn.Body)
	return lister.names()
}

// walk lists the calls of node in source order. A function literal is entered,
// a range hands its variables what the ranged expression hands on, and an
// assignment reads the left side first, then the right side, and binds last, so
// a variable holds only what was true at that point.
func (l *callLister) walk(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.FuncLit:
			l.walkBody(v)
			return false
		case *ast.CallExpr:
			l.visit(v)
			return false
		case *ast.AssignStmt:
			l.bind(v.Rhs, v.Lhs)
			return false
		case *ast.DeclStmt:
			l.bindDecl(v.Decl)
			return false
		case *ast.RangeStmt:
			l.walk(v.X)
			l.bindVar(v.Key, v.X)
			l.bindVar(v.Value, v.X)
			if v.Body != nil {
				l.walk(v.Body)
			}
			return false
		}
		return true
	})
}

// walkBody enters a function literal, adopting its testing-typed parameters as
// handles for its own scope.
func (l *callLister) walkBody(fnLit *ast.FuncLit) {
	if fnLit.Type != nil && fnLit.Type.Params != nil {
		for _, field := range fnLit.Type.Params.List {
			if !isTestingType(field.Type, l.ctx, "T", "TB") {
				continue
			}
			for _, name := range field.Names {
				if name.Obj != nil {
					l.handles[name.Obj] = true
				}
			}
		}
	}
	l.walk(fnLit.Body)
}

// bind reads the left side of an assignment, then its right side, then binds
// each variable to what its expression hands on. One expression may feed several
// variables, which then all carry the same thing.
func (l *callLister) bind(rhs, lhs []ast.Expr) {
	l.preRegisterLiterals(rhs, lhs)
	for _, expr := range lhs {
		l.walk(expr)
	}
	for _, expr := range rhs {
		l.walk(expr)
	}
	if len(rhs) == 1 {
		for _, target := range lhs {
			l.bindVar(target, rhs[0])
		}
		return
	}
	for i, expr := range rhs {
		if i >= len(lhs) {
			return
		}
		l.bindVar(lhs[i], expr)
	}
}

// preRegisterLiterals records the function literals an assignment binds before
// their bodies are read, so a local function that calls itself is already known
// to be local.
func (l *callLister) preRegisterLiterals(rhs, lhs []ast.Expr) {
	isLiteral := func(expr ast.Expr) bool {
		_, ok := unwrapParen(expr).(*ast.FuncLit)
		return ok
	}
	mark := func(target ast.Expr) {
		if ident, ok := unwrapParen(target).(*ast.Ident); ok && ident.Obj != nil {
			l.literals[ident.Obj] = true
		}
	}
	if len(rhs) == 1 {
		if isLiteral(rhs[0]) {
			for _, target := range lhs {
				mark(target)
			}
		}
		return
	}
	for i, expr := range rhs {
		if i >= len(lhs) {
			return
		}
		if isLiteral(expr) {
			mark(lhs[i])
		}
	}
}

// bindDecl applies the assignment rule to a var declaration.
func (l *callLister) bindDecl(decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok {
		return
	}
	for _, spec := range gen.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		names := make([]ast.Expr, 0, len(value.Names))
		for _, name := range value.Names {
			names = append(names, name)
		}
		l.bind(value.Values, names)
	}
}

// bindVar records what a variable holds: the handle itself, a function literal
// whose body has been read, or a carrier that hands the handle on.
func (l *callLister) bindVar(target, expr ast.Expr) {
	ident, ok := unwrapParen(target).(*ast.Ident)
	if !ok || ident.Obj == nil || expr == nil {
		return
	}
	value := unwrapParen(expr)
	if _, ok := value.(*ast.FuncLit); ok {
		l.literals[ident.Obj] = true
		return
	}
	if l.isHandleExpr(value) {
		l.handles[ident.Obj] = true
		return
	}
	if l.handsOn(value) {
		l.carriers[ident.Obj] = true
	}
}

// visit lists one call.
func (l *callLister) visit(call *ast.CallExpr) {
	l.listCall(call, false)
}

// listCall lists one call. A call that builds a subtest function receives the
// handle, because the subtest runs with it.
func (l *callLister) listCall(call *ast.CallExpr, subtestFunc bool) {
	if !subtestFunc && l.recordSubtest(call) {
		return
	}
	links := chainLinks(call)
	head := links[len(links)-1]
	target := unwrapIndex(head.Fun)
	if fnLit, ok := target.(*ast.FuncLit); ok {
		l.walkBody(fnLit)
		l.walkChainArgs(links)
		return
	}
	if l.isLocalFunction(target) || l.isUnlisted(target) || dottedName(target) == "" {
		// Left out, but the calls in its arguments are the body's own.
		l.walkChainArgs(links)
		return
	}
	l.walkReceivers(target)
	l.record(links, target)
	if subtestFunc {
		l.calls[len(l.calls)-1].handle = true
	}
}

// recordSubtest handles a t.Run, s.T().Run or s.Run call: the call is left out,
// its name argument is read, and the function it runs is read or listed.
func (l *callLister) recordSubtest(call *ast.CallExpr) bool {
	sel, ok := unwrapParen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Run" || !l.isSubtestReceiver(sel.X) {
		return false
	}
	if len(call.Args) > 0 {
		l.walk(call.Args[0])
	}
	if len(call.Args) > 1 {
		l.recordSubtestFunc(call.Args[1])
	}
	return true
}

// isSubtestReceiver reports whether the receiver of Run runs the test: the
// handle, s.T() in a suite, or the suite receiver itself.
func (l *callLister) isSubtestReceiver(expr ast.Expr) bool {
	return l.isHandleExpr(expr) || l.isSuiteIdent(asIdent(expr))
}

// recordSubtestFunc lists the function a subtest runs, or reads it when it is
// a literal. A named function and a call that builds one receive the handle.
func (l *callLister) recordSubtestFunc(expr ast.Expr) {
	switch v := unwrapIndex(expr).(type) {
	case *ast.FuncLit:
		l.walkBody(v)
	case *ast.CallExpr:
		l.listCall(v, true)
	default:
		if l.isLocalFunction(v) {
			// Its body was read where the literal was declared.
			return
		}
		if name := dottedName(v); name != "" {
			l.calls = append(l.calls, callEntry{name: name, handle: true})
			return
		}
		l.walk(v)
	}
}

// walkChainArgs reads the arguments of every call in a chain, whose own calls
// are the test's calls even when nothing in the chain is listed.
func (l *callLister) walkChainArgs(links []*ast.CallExpr) {
	for _, link := range links {
		for _, arg := range link.Args {
			l.walk(arg)
		}
	}
}

// walkLiteralArgs reads the function literals a listed call is given, which run
// as part of the test; a call used only as an argument stays unlisted.
func (l *callLister) walkLiteralArgs(links []*ast.CallExpr) {
	for i := len(links) - 1; i >= 0; i-- {
		for _, arg := range links[i].Args {
			if fnLit, ok := unwrapParen(arg).(*ast.FuncLit); ok {
				l.walkBody(fnLit)
			}
		}
	}
}

// walkReceivers reads the calls in the expression a chain starts at, when that
// start is not a name, at any depth, before the chain's own call is listed.
func (l *callLister) walkReceivers(target ast.Expr) {
	expr := bareName(target)
	for {
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok {
			break
		}
		expr = bareName(sel.X)
	}
	if isChainStart(expr) {
		return
	}
	l.walk(expr)
}

// isChainStart reports whether expr names a chain's start: an identifier, a
// selector chain, an index into one, or a call.
func isChainStart(expr ast.Expr) bool {
	switch unwrapIndex(expr).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.CallExpr:
		return true
	}
	return false
}

// isUnlisted reports whether a call is fully followed and so not listed.
func (l *callLister) isUnlisted(target ast.Expr) bool {
	switch v := target.(type) {
	case *ast.SelectorExpr:
		return l.isHandleExpr(v.X) || l.isSuiteHandleSelector(v)
	case *ast.Ident:
		if v.Obj != nil {
			// go/parser resolves the types a file declares, both at file scope
			// and in the body, so a resolved type name makes the call a
			// conversion.
			return v.Obj.Kind == ast.Typ
		}
		// panic is listed so a guard that aborts the test is visible.
		if v.Name == "panic" {
			return false
		}
		return isBuiltinFunc(v.Name) || isPredeclaredTypeName(v.Name)
	}
	return isTypeExpression(target)
}

// record lists one call and notes whether it receives the test handle: an
// argument of any call in its chain hands it on, its chain starts at a carrier,
// or it calls a method of the suite receiver.
func (l *callLister) record(links []*ast.CallExpr, target ast.Expr) {
	receives := l.carrierIn(target) || l.callsSuiteMethod(target)
	for _, link := range links {
		for _, arg := range link.Args {
			if l.handsOn(arg) {
				receives = true
			}
		}
	}
	l.calls = append(l.calls, callEntry{name: dottedName(target), handle: receives})
	l.walkLiteralArgs(links)
}

// names keeps the first occurrence of every call, and when any listed call
// received the test handle, only the calls that did.
func (l *callLister) names() []string {
	anyHandle := false
	for _, entry := range l.calls {
		anyHandle = anyHandle || entry.handle
	}
	seen := make(map[string]bool, len(l.calls))
	names := make([]string, 0, len(l.calls))
	for _, entry := range l.calls {
		if entry.name == "" || (anyHandle && !entry.handle) || seen[entry.name] {
			continue
		}
		seen[entry.name] = true
		names = append(names, entry.name)
	}
	return names
}

// isHandleExpr reports whether expr is the test handle: its own *testing.T, a
// variable set from it, or the handle a suite exposes as s.T().
func (l *callLister) isHandleExpr(expr ast.Expr) bool {
	switch v := unwrapParen(expr).(type) {
	case *ast.Ident:
		return l.isHandleIdent(v)
	case *ast.CallExpr:
		return l.isSuiteHandleCall(v)
	}
	return false
}

// isHandleIdent reports whether ident names the test handle.
func (l *callLister) isHandleIdent(ident *ast.Ident) bool {
	return ident != nil && ident.Obj != nil && l.handles[ident.Obj]
}

// isCarrierIdent reports whether ident names a variable that carries the handle.
func (l *callLister) isCarrierIdent(ident *ast.Ident) bool {
	return ident != nil && ident.Obj != nil && l.carriers[ident.Obj]
}

// isSuiteIdent reports whether ident is the receiver of the suite method.
func (l *callLister) isSuiteIdent(ident *ast.Ident) bool {
	return ident != nil && ident.Obj != nil && ident.Obj == l.suite
}

// carrierIn reports whether expr is a carrier, or starts at one.
func (l *callLister) carrierIn(expr ast.Expr) bool {
	switch v := bareName(expr).(type) {
	case *ast.Ident:
		return l.isCarrierIdent(v)
	case *ast.SelectorExpr:
		return l.carrierIn(v.X)
	}
	return false
}

// callsSuiteMethod reports whether target calls one of the suite receiver's own
// methods, which run with the handle; a call on one of its fields does not.
func (l *callLister) callsSuiteMethod(target ast.Expr) bool {
	sel, ok := target.(*ast.SelectorExpr)
	return ok && l.isSuiteIdent(asIdent(sel.X))
}

// isLocalFunction reports whether expr names a function literal that stands in
// this test body, whose body has therefore been read already.
func (l *callLister) isLocalFunction(expr ast.Expr) bool {
	ident, ok := unwrapParen(expr).(*ast.Ident)
	return ok && ident.Obj != nil && l.literals[ident.Obj]
}

// handsOn reports whether expr passes the handle or a carrier on. A function
// literal is a scope of its own; the receiver of a call of one of the handle's
// own methods is exempt, while a method value of the handle is passed on.
func (l *callLister) handsOn(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		switch v := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			return l.callHandsOn(v, &found)
		case *ast.SelectorExpr:
			// A field of the suite is not the suite itself.
			if l.isSuiteIdent(asIdent(v.X)) {
				return false
			}
		case *ast.Ident:
			if l.isHandleIdent(v) || l.isCarrierIdent(v) || l.isSuiteIdent(v) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// callHandsOn reports whether a call passes the handle on, and reports false to
// stop the walk when it has already accounted for the call's children.
func (l *callLister) callHandsOn(call *ast.CallExpr, found *bool) bool {
	sel, ok := unwrapParen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return true
	}
	if l.isHandleExpr(sel.X) {
		for _, arg := range call.Args {
			if l.handsOn(arg) {
				*found = true
				return false
			}
		}
		return false
	}
	if l.isSuiteIdent(asIdent(sel.X)) {
		*found = true
		return false
	}
	return true
}

// isSuiteHandleSelector reports whether sel is s.T on the suite receiver.
func (l *callLister) isSuiteHandleSelector(sel *ast.SelectorExpr) bool {
	return sel.Sel.Name == "T" && l.isSuiteIdent(asIdent(sel.X))
}

// asIdent returns the identifier expr names, if it names one.
func asIdent(expr ast.Expr) *ast.Ident {
	ident, _ := unwrapParen(expr).(*ast.Ident)
	return ident
}

// isSuiteHandleCall reports whether call is s.T() on the suite receiver.
func (l *callLister) isSuiteHandleCall(call *ast.CallExpr) bool {
	sel, ok := unwrapParen(call.Fun).(*ast.SelectorExpr)
	return ok && l.isSuiteHandleSelector(sel)
}

// chainLinks returns the calls of a method chain, outermost first.
func chainLinks(call *ast.CallExpr) []*ast.CallExpr {
	links := []*ast.CallExpr{call}
	expr := unwrapIndex(call.Fun)
	for {
		switch v := expr.(type) {
		case *ast.SelectorExpr:
			expr = unwrapIndex(v.X)
		case *ast.TypeAssertExpr:
			expr = unwrapIndex(v.X)
		case *ast.CallExpr:
			links = append(links, v)
			expr = unwrapIndex(v.Fun)
		default:
			return links
		}
	}
}

// dottedName renders a call target with its qualifier, or the bare method name
// when the receiver has no name of its own.
func dottedName(expr ast.Expr) string {
	switch v := bareName(expr).(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		if prefix := dottedName(v.X); prefix != "" {
			return prefix + "." + v.Sel.Name
		}
		return v.Sel.Name
	}
	return ""
}

// bareName removes parentheses, generic instantiation and type assertions, none
// of which is part of the name a call is listed under.
func bareName(expr ast.Expr) ast.Expr {
	for {
		switch v := unwrapIndex(expr).(type) {
		case *ast.TypeAssertExpr:
			expr = v.X
		default:
			return v
		}
	}
}

// unwrapIndex removes parentheses and generic instantiation, neither of which
// changes the name a call is listed under.
func unwrapIndex(expr ast.Expr) ast.Expr {
	expr = unwrapParen(expr)
	for {
		switch v := expr.(type) {
		case *ast.IndexExpr:
			expr = unwrapParen(v.X)
		case *ast.IndexListExpr:
			expr = unwrapParen(v.X)
		default:
			return expr
		}
	}
}

// isPredeclaredTypeName reports whether name is a predeclared type usable in a
// conversion.
func isPredeclaredTypeName(name string) bool {
	switch name {
	case "bool", "byte", "rune", "error", "any", "string",
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"float32", "float64", "complex64", "complex128":
		return true
	}
	return false
}

// isTypeExpression reports whether target is a composite type expression used
// as a conversion.
func isTypeExpression(target ast.Expr) bool {
	switch unwrapParen(target).(type) {
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType,
		*ast.InterfaceType, *ast.StarExpr, *ast.StructType:
		return true
	}
	return false
}
