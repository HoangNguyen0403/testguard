package typescript_test

import (
	"strings"
	"testing"

	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// TestJSXSourceKeepsEveryTest reads one TSX shape per case and proves the scan
// is neither truncated nor shifted: the body holds the shape, then an
// assertion, and a second test follows. A tag or string that is read wrongly
// swallows everything behind it, so the second test disappears.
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
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := "it('first', () => {\n" + tc.body + "\n  expect(1).toBe(1);\n});\n" +
				"it('second', () => {\n  expect(2).toBe(2);\n});\n"
			units := locateSourceAs(t, "case.test.tsx", src)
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
		})
	}
}

// TestJSXSourceFailsWhenUnterminated pins the fail-closed behaviour: a truncated
// tag, string or comment is a scan error, never a shorter test list.
func TestJSXSourceFailsWhenUnterminated(t *testing.T) {
	cases := []struct{ name, src string }{
		{"tag without an end", "render(<A"},
		{"attribute string without an end", `render(<A title="x)`},
		{"comment in a tag without an end", "render(<A b={1} /* note)"},
		{"attribute expression without an end", "render(<A b={"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ts.NewAdapter().LocateTests([]byte(tc.src), "broken.test.tsx"); err == nil {
				t.Fatal("expected a parse error")
			}
		})
	}
}
