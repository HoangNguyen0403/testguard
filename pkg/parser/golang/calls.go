package golang

import "go/ast"

// callEntry is one listed call; handle records that it received the test handle.
type callEntry struct {
	name   string
	handle bool
}

// callLister collects the calls a test body makes that TestGuard does not
// follow. It resolves the test handle by declaration object, so a name reused
// in a disjoint scope is never mistaken for the handle.
type callLister struct {
	ctx     importContext
	handles map[*ast.Object]bool
	suite   *ast.Object
	calls   []callEntry
}

// unfollowedCalls lists the calls of a test that recognised no check, in source
// order, after dropping the calls TestGuard follows (predeclared functions,
// conversions and methods of the test handle) and, when any listed call
// received the test handle, the calls that did not. A test with a recognised
// check needs no explanation, so its list stays empty.
func unfollowedCalls(fn *ast.FuncDecl, params []*ast.Object, recvParam *ast.Object, ctx importContext, assertions []string) []string {
	if len(assertions) > 0 {
		return nil
	}
	lister := &callLister{ctx: ctx, handles: make(map[*ast.Object]bool), suite: recvParam}
	for _, param := range params {
		if param != nil {
			lister.handles[param] = true
		}
	}
	lister.walk(fn.Body)
	return lister.names()
}

// walk lists the calls of node; a function literal is entered instead so its
// body contributes calls of its own.
func (l *callLister) walk(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.FuncLit:
			l.walkBody(v)
			return false
		case *ast.CallExpr:
			l.visit(v)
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

// visit applies the listing rule to one call expression.
func (l *callLister) visit(call *ast.CallExpr) {
	links := chainLinks(call)
	head := links[len(links)-1]
	target := unwrapIndex(head.Fun)

	if l.recordNamedSubtest(head, target) {
		return
	}
	if fnLit, ok := target.(*ast.FuncLit); ok {
		l.walkBody(fnLit)
		l.walkChainArgs(links)
		return
	}
	if l.isUnlisted(target) {
		// Not listed itself, but the calls in its arguments are the body's own.
		l.walkChainArgs(links)
		return
	}
	l.record(links, target)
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

// recordNamedSubtest lists the function a subtest runs by name, which counts as
// receiving the test handle, and reports whether it handled the call.
func (l *callLister) recordNamedSubtest(head *ast.CallExpr, target ast.Expr) bool {
	sel, ok := target.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Run" || len(head.Args) < 2 || !l.isHandleExpr(sel.X) {
		return false
	}
	arg := unwrapParen(head.Args[1])
	switch arg.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		l.calls = append(l.calls, callEntry{name: dottedName(arg), handle: true})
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
			return false
		}
		// panic is listed so a guard that aborts the test is visible.
		if v.Name == "panic" {
			return false
		}
		return isBuiltinFunc(v.Name) || isPredeclaredTypeName(v.Name)
	}
	return isTypeExpression(target)
}

// record lists one call, keeps the callbacks of every link in its chain, and
// notes whether any link received the test handle.
func (l *callLister) record(links []*ast.CallExpr, target ast.Expr) {
	receivesHandle := false
	for _, link := range links {
		for _, arg := range link.Args {
			if l.isHandleExpr(arg) {
				receivesHandle = true
			}
		}
	}
	l.calls = append(l.calls, callEntry{name: dottedName(target), handle: receivesHandle})
	// links are outermost first, so walking them backwards reads the chain from
	// its first call and keeps the callbacks in source order.
	for i := len(links) - 1; i >= 0; i-- {
		for _, arg := range links[i].Args {
			if fnLit, ok := unwrapParen(arg).(*ast.FuncLit); ok {
				l.walkBody(fnLit)
			}
		}
	}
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

// isHandleExpr reports whether expr is the test handle itself, including the
// testing handle a suite exposes as s.T().
func (l *callLister) isHandleExpr(expr ast.Expr) bool {
	switch v := unwrapParen(expr).(type) {
	case *ast.Ident:
		return isTestingParamArg(v, l.handles, nil)
	case *ast.CallExpr:
		return l.isSuiteHandleCall(v)
	}
	return false
}

// isSuiteHandleSelector reports whether sel is s.T on the suite receiver.
func (l *callLister) isSuiteHandleSelector(sel *ast.SelectorExpr) bool {
	if sel.Sel.Name != "T" {
		return false
	}
	ident, ok := unwrapParen(sel.X).(*ast.Ident)
	return ok && ident.Obj != nil && ident.Obj == l.suite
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
	switch v := unwrapIndex(expr).(type) {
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
