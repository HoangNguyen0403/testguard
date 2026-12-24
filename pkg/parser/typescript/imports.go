package typescript

// LoadsModule reports whether source loads one of modules. The tokens decide,
// so a comment, a string or a template is no evidence. A file that cannot be
// read counts, so that the scan reports it.
func LoadsModule(source []byte, filePath string, modules map[string]bool) bool {
	tokens, err := tokenizeFile(string(source), filePath)
	if err != nil {
		return true
	}
	for i, tok := range tokens {
		if tok.Type == TokenString && i > 0 && loadsFrom(tokens, i-1) && modules[unquoteArg("", tok)] {
			return true
		}
	}
	return false
}

// loadsFrom reports whether the token at i stands in front of a module name:
// a from keyword, an import keyword, or the parenthesis of require or import.
func loadsFrom(tokens []Token, i int) bool {
	switch tokens[i].Value {
	case "from", "import":
		return true
	case "(":
		return i > 0 && (tokens[i-1].Value == "require" || tokens[i-1].Value == "import")
	}
	return false
}

// importedName is one binding an import declaration introduces: the module it
// comes from, the name the module exports, and the local name the file uses.
// A default import has name "default"; a namespace import has name "*".
type importedName struct {
	module string
	name   string
	local  string
}

// importedNames lists the bindings of every import declaration in source
// order. Side-effect imports, dynamic import(), import.meta and type-only
// imports — a whole clause or a single specifier — are left out.
func importedNames(tokens []Token) []importedName {
	n := len(tokens)
	var names []importedName
	depth := 0
	for i := 0; i < n; i++ {
		switch tokens[i].Value {
		case "{":
			depth++
		case "}":
			if depth > 0 {
				depth--
			}
		}
		if tokens[i].Value == "require" {
			// A require in a block binds where it stands; only the file's own
			// requires bind for every test.
			if depth == 0 {
				names = append(names, requireBindings(tokens, i)...)
			}
			continue
		}
		if tokens[i].Value != "import" || tokens[i].Type != TokenIdent {
			continue
		}
		if i > 0 && (tokens[i-1].Value == "." || tokens[i-1].Value == "?.") {
			continue
		}
		curr := i + 1
		if curr >= n {
			continue
		}
		// import('x') and import.meta bind nothing.
		if tokens[curr].Value == "(" || tokens[curr].Value == "." {
			continue
		}
		// import './setup' binds nothing.
		if tokens[curr].Type == TokenString || tokens[curr].Type == TokenTemplate {
			continue
		}
		// import type X / import type { X }: the whole clause is a type.
		if tokens[curr].Value == "type" && curr+1 < n &&
			tokens[curr+1].Value != "from" && tokens[curr+1].Value != "," {
			continue
		}

		var clause []importedName
		if tokens[curr].Type == TokenIdent && tokens[curr].Value != "*" && tokens[curr].Value != "{" {
			clause = append(clause, importedName{name: "default", local: tokens[curr].Value})
			curr++
			if curr < n && tokens[curr].Value == "," {
				curr++
			}
		}
		if curr+2 < n && tokens[curr].Value == "*" && tokens[curr+1].Value == "as" &&
			tokens[curr+2].Type == TokenIdent {
			clause = append(clause, importedName{name: "*", local: tokens[curr+2].Value})
			curr += 3
		}
		if curr < n && tokens[curr].Value == "{" {
			curr++
			for curr < n && tokens[curr].Value != "}" {
				if tokens[curr].Value == "," {
					curr++
					continue
				}
				// { type X } and { type X as Y } import a type; { type as t }
				// imports the binding named "type".
				if tokens[curr].Value == "type" && curr+1 < n {
					spec := tokens[curr+1]
					if (spec.Type == TokenIdent || spec.Type == TokenKeyword) &&
						spec.Value != "as" && spec.Value != "from" {
						curr += 2
						if curr+1 < n && tokens[curr].Value == "as" &&
							(tokens[curr+1].Type == TokenIdent || tokens[curr+1].Type == TokenKeyword) {
							curr += 2
						}
						continue
					}
				}
				name := tokens[curr].Value
				local := name
				if curr+2 < n && tokens[curr+1].Value == "as" &&
					(tokens[curr+2].Type == TokenIdent || tokens[curr+2].Type == TokenKeyword) {
					local = tokens[curr+2].Value
					curr += 2
				}
				clause = append(clause, importedName{name: name, local: local})
				curr++
			}
			if curr < n {
				curr++ // the closing brace
			}
		}

		// A clause without from and a module path binds nothing.
		if curr >= n || tokens[curr].Value != "from" || curr+1 >= n {
			continue
		}
		moduleTok := tokens[curr+1]
		if moduleTok.Type != TokenString && moduleTok.Type != TokenTemplate {
			continue
		}
		module := unquoteArg("", moduleTok)
		for _, imp := range clause {
			imp.module = module
			names = append(names, imp)
		}
		i = curr + 1
	}
	return names
}

// fixturesModules lists the test modules whose callbacks receive fixtures in
// their first parameter instead of the test object.
var fixturesModules = map[string]bool{
	"@playwright/test": true,
	"vitest":           true,
}

// fixturesFile reports whether a file takes its tests from a module that hands
// fixtures to the test function.
func fixturesFile(imports []importedName) bool {
	for _, imp := range imports {
		if fixturesModules[imp.module] {
			return true
		}
	}
	return false
}

// requireBindings reads the names a require call binds in front of it:
// const x = require('m') binds the module as a default, and
// const { a, b: c } = require('m') binds its names. A trailing .strict changes
// nothing, and every other entry of a pattern is skipped.
func requireBindings(tokens []Token, i int) []importedName {
	if i < 3 || i+2 >= len(tokens) || tokens[i-1].Value != "=" {
		return nil
	}
	if tokens[i+1].Value != "(" || tokens[i+2].Type != TokenString {
		return nil
	}
	module := unquoteArg("", tokens[i+2])
	if tokens[i-2].Type == TokenIdent && declaresName(tokens, i-3) {
		return []importedName{{module: module, name: "default", local: tokens[i-2].Value}}
	}
	if tokens[i-2].Value != "}" {
		return nil
	}
	open := openingBrace(tokens, i-2)
	if open == -1 {
		return nil
	}
	closeIdx := i - 2
	var names []importedName
	depth := 0
	for k := open + 1; k < closeIdx; k++ {
		switch tokens[k].Value {
		case "(", "[", "{":
			depth++
			continue
		case ")", "]", "}":
			depth--
			continue
		}
		if depth != 0 || tokens[k].Type != TokenIdent {
			continue
		}
		if prev := tokens[k-1].Value; prev != "{" && prev != "," {
			continue
		}
		next := ""
		if k+1 <= closeIdx {
			next = tokens[k+1].Value
		}
		switch next {
		case ",", "}":
			names = append(names, importedName{module: module, name: tokens[k].Value, local: tokens[k].Value})
		case ":":
			// name: local keeps both names; a nested or defaulted value does not.
			if k+2 >= closeIdx || tokens[k+2].Type != TokenIdent {
				continue
			}
			if k+3 < closeIdx && tokens[k+3].Value != "," {
				continue
			}
			names = append(names, importedName{module: module, name: tokens[k].Value, local: tokens[k+2].Value})
		}
	}
	return names
}

// openingBrace returns the index of the brace that opens the pattern closed at
// closeIdx.
func openingBrace(tokens []Token, closeIdx int) int {
	depth := 0
	for k := closeIdx; k >= 0; k-- {
		switch tokens[k].Value {
		case "}":
			depth++
		case "{":
			depth--
			if depth == 0 {
				return k
			}
		}
	}
	return -1
}
