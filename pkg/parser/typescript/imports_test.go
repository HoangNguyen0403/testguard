package typescript

import (
	"reflect"
	"testing"
)

func TestImportedNames(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []importedName
	}{
		{"default import", `import a from 'mod'`,
			[]importedName{{module: "mod", name: "default", local: "a"}}},
		{"braces and as", `import { a, b as c } from 'mod'`,
			[]importedName{{module: "mod", name: "a", local: "a"}, {module: "mod", name: "b", local: "c"}}},
		{"default plus braces", `import d, { a } from 'mod'`,
			[]importedName{{module: "mod", name: "default", local: "d"}, {module: "mod", name: "a", local: "a"}}},
		{"namespace", `import * as ns from 'mod'`,
			[]importedName{{module: "mod", name: "*", local: "ns"}}},
		{"whole clause is a type import", `import type { X } from 'mod'`, nil},
		{"default type import", `import type X from 'mod'`, nil},
		{"single type specifier", `import { type X, y } from 'mod'`,
			[]importedName{{module: "mod", name: "y", local: "y"}}},
		{"single type specifier renamed", `import { type X as Y, z as w } from 'mod'`,
			[]importedName{{module: "mod", name: "z", local: "w"}}},
		{"over several lines", "import {\n  a,\n  b as c,\n} from 'mod'",
			[]importedName{{module: "mod", name: "a", local: "a"}, {module: "mod", name: "b", local: "c"}}},
		{"module path without quotes", "import a from \"./dir/mod.js\"",
			[]importedName{{module: "./dir/mod.js", name: "default", local: "a"}}},
		{"side-effect import", `import './setup'`, nil},
		{"dynamic import", `import('x')`, nil},
		{"import.meta", `import.meta.url`, nil},
		{"test renamed", `import { test as setup } from '@playwright/test'`,
			[]importedName{{module: "@playwright/test", name: "test", local: "setup"}}},
		{"two declarations in source order", "import b from 'two'\nimport { a } from 'one'",
			[]importedName{{module: "two", name: "default", local: "b"}, {module: "one", name: "a", local: "a"}}},
		{"export from is not an import", `export { x } from 'mod'`, nil},
		{"a later local binding is not an import", "import a from 'mod'\nconst b = a",
			[]importedName{{module: "mod", name: "default", local: "a"}}},
		{"required default", `const a = require('mod')`,
			[]importedName{{module: "mod", name: "default", local: "a"}}},
		{"required with let", `let a = require('mod')`,
			[]importedName{{module: "mod", name: "default", local: "a"}}},
		{"required with var", `var a = require('mod')`,
			[]importedName{{module: "mod", name: "default", local: "a"}}},
		{"required default behind strict", `const a = require('assert').strict`,
			[]importedName{{module: "assert", name: "default", local: "a"}}},
		{"required names", `const { a, b: c } = require('mod')`,
			[]importedName{{module: "mod", name: "a", local: "a"}, {module: "mod", name: "b", local: "c"}}},
		{"required names behind strict", `const { equal } = require('node:assert').strict`,
			[]importedName{{module: "node:assert", name: "equal", local: "equal"}}},
		{"required pattern skips other entries", `const { a = 1, [k]: v, ...rest, b: c } = require('mod')`,
			[]importedName{{module: "mod", name: "b", local: "c"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := importedNames(NewLexer(tc.src).Tokenize())
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("importedNames(%q) = %#v, want %#v", tc.src, got, tc.want)
			}
		})
	}
}

func TestLoadsModule(t *testing.T) {
	modules := map[string]bool{"node:test": true, "mocha": true, "tape": true, "tap": true, "uvu": true}
	cases := []struct {
		name string
		src  string
		want bool
	}{
		{"import default", "import test from 'node:test'", true},
		{"side-effect import", "import 'mocha'", true},
		{"from and module on two lines", "import {\n  test,\n} from\n  'node:test'", true},
		{"require names over several lines", "const {\n  test,\n} = require('node:test')", true},
		{"a second require on the line", `var fs = require('fs'), test = require('tape')`, true},
		{"await import", "const { test } = await import('node:test')", true},
		{"behind a block comment", "/* x */ const test = require('node:test')", true},
		{"after a string with an escaped quote", `const s = 'it\'s'; const test = require('tape')`, true},
		{"after a regular expression with a quote", `const re = /'/; const test = require('tape')`, true},
		{"import equals require", `import t = require("tap")`, true},
		{"an unterminated template is unreadable", "const s = `abc", true},

		{"a line comment", "// import test from 'node:test'", false},
		{"a block comment with an unstarred line", "/*\nconst test = require('node:test')\n*/", false},
		{"a string", `const code = "import test from 'node:test'"`, false},
		{"a template over several lines", "const s = `\nrequire('tape')\n`", false},
		{"require.resolve", "require.resolve('mocha')", false},
		{"jest.mock", "jest.mock('tap')", false},
		{"a module below another name", "import { equal } from 'uvu/assert'", false},
		{"a name imported from a file", "import tap from './tap.js'", false},
		{"a name passed to require", "require(mocha)", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := LoadsModule([]byte(tc.src), "x.ts", modules); got != tc.want {
				t.Fatalf("LoadsModule(%q) = %v, want %v", tc.src, got, tc.want)
			}
		})
	}
}
