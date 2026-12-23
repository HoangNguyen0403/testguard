package typescript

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
	for i := 0; i < n; i++ {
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
