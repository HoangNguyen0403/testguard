package typescript_test

import (
	"strings"
	"testing"

	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// TestJSXSourceKeepsEveryTest reads one TSX or template shape per case and
// proves the scan is neither truncated nor shifted: the body holds the shape,
// then an assertion, and a second test follows. A tag, template or string that
// is read wrongly swallows everything behind it, so the second test disappears.
func TestJSXSourceKeepsEveryTest(t *testing.T) {
	cases := []struct{ name, body string }{
		{
			"comment between attributes",
			"render(<Pool // the pool's fee\n/* it's > here */ fee={1} />);",
		},
		{
			"comment in a nested fragment",
			"render(<A b={<>{/* the rule's sheet */}</>} />);",
		},
		{
			"apostrophe in the text of an attribute element",
			`render(<A text={<b>Don't</b>} more={<p title="it's">it's {<i>isn't</i>}</p>} />);`,
		},
		{
			"type argument in an element",
			"render(<A>{node as React.ReactElement<any>}</A>);",
		},
		{
			"nested type arguments in an element",
			"render(<A>{props as Partial<React.HTMLAttributes<HTMLElement>>}</A>);",
		},
		{
			"generic call in an element",
			"render(<A>{f<string>(1)} it's</A>);",
		},
		{
			"typed map with apostrophe text",
			"render(<A>{(list as Array<Item>).map((x) => <li>{x}'s</li>)}</A>);",
		},
		{
			"generic function type",
			"type F = { f: <T>(value: T) => T }; render(<A>it's</A>);",
		},
		{
			"generic call signature",
			"interface Call { <T>(value: T): T }\nrender(<A>it's</A>);",
		},
		{
			"generic const parameter",
			"type G = <const T>(value: T) => T; render(<A>it's</A>);",
		},
		{
			"element with parentheses after the name",
			"render(ok ? <b>(don't)</b> : <i>(isn't)</i>);",
		},
		{
			"backslash in attribute strings",
			`render(<A path="C:\" other='\' />);`,
		},
		{
			"regex and block comment in an attribute expression",
			`render(<A pattern={/['"}]/} on={() => { /* } it's */ return "}"; }} />);`,
		},
		{
			"template with a nested template in an attribute",
			"render(<A s={" + tick + "head ${" + tick + "inner ${depth}" + tick + "} ${ {a: 1} } it's" + tick + "} />);",
		},
		{
			"less-than in element text",
			`render(<A>{a <b ? 'x' : "it's"}</A>);`,
		},
		{
			"attribute string over two lines",
			"render(<A title=\"it's\nlong\" />);",
		},
		{
			"elements nested in attribute expressions",
			`render(<A a={<B b={<C c={<D>it's</D>}>isn't</C>}>don't</B>}>can't</A>);`,
		},
		{
			"element in a template in an attribute",
			"render(<Panel caption={" + tick + "${<Badge>Don't hide</Badge>}" + tick + "} />);",
		},
		{
			"element in a template outside an attribute",
			"const html = " + tick + "<p>${renderToString(<Badge>Don't hide</Badge>)}</p>" + tick + ";",
		},
		{
			"template in a template in an attribute of an element with an apostrophe",
			"render(<A title={" + tick + "a ${" + tick + "b ${c}" + tick + "} d" + tick + "}>it's</A>);",
		},
		{
			"template and expression over several lines",
			"const s = " + tick + "first\n${render(<A>\n  it's\n</A>)}\nlast" + tick + ";",
		},
		{
			"escaped backticks around an interpolation",
			tick + "\\" + tick + "${a}\\" + tick + tick + ";",
		},
		{
			"escaped brace after a dollar",
			tick + "$\\{a}" + tick + ";",
		},
		{
			"lone dollar in a template",
			tick + "$" + tick + ";",
		},
		{
			"element behind void",
			"render(<Panel>{void <Badge>Don't hide</Badge>}</Panel>);",
		},
		{
			"comment in type parameters",
			"type Factory = <T /* value type */>(value: T) => T; render(<A>it's</A>);",
		},
		{
			"regex the lexer cannot recognize in a template",
			"const s = " + tick + "${f(() => { if (x) /[)]/.exec(y) })}" + tick + ";",
		},
		{
			"regex the lexer cannot recognize in a template behind a spread",
			"const s = " + tick + "${[.../[)]/.exec(s)]}" + tick + ";",
		},
		{
			"regex the lexer cannot recognize behind a spread",
			"const m = [.../[)]/.exec(s)];",
		},
		{
			"property name spelled like a keyword",
			"const t = obj.void<limit; render(<A>it's</A>);",
		},
		{
			"default property",
			"const t = opts.default<limit; render(<A>it's</A>);",
		},
		{
			"comment after extends",
			"type F = <T extends/* note */string>(x: T) => x; render(<A>it's</A>);",
		},
		{
			"line separator and a comment before the closing angle",
			"type F = <T // note\u2028>(x: T) => T; render(<A>it's</A>);",
		},
		{
			"non-null value divided in an attribute",
			"render(<Bar width={size! / 2} />);",
		},
		{
			"two non-null values divided in an attribute",
			`render(<Bar pct={(done! / all!) * 100} href="/x" />);`,
		},
		{
			"non-null value divided in element text",
			"render(<p>{total! / 2}</p>);",
		},
		{
			"non-null element divided",
			"const r = a[0]! / b / c;",
		},
		{
			"non-null call divided with a slash string",
			"const r = f()! / 2 + '/';",
		},
		{
			"non-null method call divided with an apostrophe string",
			`const r = m.get('a')! / 2 + "'";`,
		},
		{
			"not operator before a regular expression",
			`if (ok && !/['"]/.test(s)) {}`,
		},
		{
			"not operator after return",
			`return !/['"]/.test(s);`,
		},
		{
			"not operator on the line after a call",
			"foo()\n!/['\"]/.test(s) && bar()",
		},
		{
			"element behind a compound assignment",
			"h += <b>it's</b>;",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantTwoTests(t, "case.test.tsx", withSecondTest(tc.body))
		})
	}
}

// TestRowsInPlainTSKeepsEveryTest reads rows in a file without JSX, where there
// is no element to hold the brace depth, so `${...}` and brackets must count on
// their own.
func TestRowsInPlainTSKeepsEveryTest(t *testing.T) {
	cases := []struct{ name, body string }{
		{
			"nested templates with an apostrophe",
			"const s = " + tick + "a ${b} it's ${" + tick + "inner ${c}" + tick + "}" + tick + ";",
		},
		{
			"non-null values divided in a template",
			"const s = " + tick + "${w! / 2}/${h! / 2}" + tick + ";",
		},
		{
			"regular expression behind a compound assignment",
			`pattern += /['"]/.source;`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantTwoTests(t, "case.test.ts", withSecondTest(tc.body))
		})
	}
}

// withSecondTest puts a body inside a first test and appends a second test, so
// a truncated scan loses it.
func withSecondTest(body string) string {
	return "it('first', () => {\n" + body + "\n  expect(1).toBe(1);\n});\n" +
		"it('second', () => {\n  expect(2).toBe(2);\n});\n"
}

// wantTwoTests proves the scan is neither truncated nor shifted: the source
// holds two tests with one assertion each, and the second one starts on the
// line its offset names.
func wantTwoTests(t *testing.T, name, src string) {
	t.Helper()
	units := locateSourceAs(t, name, src)
	if len(units) != 2 {
		t.Fatalf("got %d tests, want 2: %+v", len(units), units)
	}
	for i, unit := range units {
		if len(unit.Assertions) != 1 {
			t.Errorf("test %d (%q) has %d assertions, want 1", i, unit.Name, len(unit.Assertions))
		}
	}
	secondLine := 1 + strings.Count(src[:strings.Index(src, "it('second'")], "\n")
	if units[1].StartLine != secondLine {
		t.Errorf("second test starts on line %d, want %d", units[1].StartLine, secondLine)
	}
}

// TestJSXSourceFailsWhenUnterminated pins the fail-closed behaviour: a truncated
// tag, string, template or type-argument list is a scan error, never a shorter
// test list.
func TestJSXSourceFailsWhenUnterminated(t *testing.T) {
	cases := []struct{ name, src string }{
		{"tag without an end", "render(<A"},
		{"attribute string without an end", `render(<A title="x)`},
		{"comment in a tag without an end", "render(<A b={1} /* note)"},
		{"attribute expression without an end", "render(<A b={"},
		{"template without an end", "const s = " + tick + "abc;"},
		{"interpolation without an end", "const s = " + tick + "a${x"},
		{"type arguments without an end", "render(<A< b={1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ts.NewAdapter().LocateTests([]byte(tc.src), "broken.test.tsx"); err == nil {
				t.Fatal("expected a parse error")
			}
		})
	}
}
