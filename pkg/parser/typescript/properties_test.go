package typescript_test

import (
	"testing"

	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// TestPropertyTests checks that a property test's returned value counts as its
// check: neither form gets the "no check found" note.
func TestPropertyTests(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{
			name: "concise arrow",
			src:  "test.prop([fc.string(), fc.string()])('contains the second', (a, b) => (a + b).includes(b))",
			want: 1,
		},
		{
			name: "other property arguments",
			src:  "it.prop('schema with array', [Schema.String], ([text]) => typeof text === 'string')",
			want: 1,
		},
		{
			name: "word behind effect",
			src:  "it.effect.prop([fc.nat()])('is positive', (n) => n >= 0)",
			want: 1,
		},
		{
			name: "block with a return",
			src:  "test.prop([fc.nat()])('is even', (n) => {\n  return n % 2 === 0\n})",
			want: 1,
		},
		{
			name: "return of a bracketed expression over lines",
			src:  "test.prop([fc.nat()])('is a number', (n) => {\n  return (\n    a &&\n    b\n  )\n})",
			want: 1,
		},
		{
			name: "return in a nested function only",
			src:  "test.prop([fc.nat()])('is even', (n) => {\n  const f = () => { return true }\n  f()\n})",
			want: 0,
		},
		{
			name: "block without a return",
			src:  "test.prop([fc.nat()])('runs', (n) => {\n  run(n)\n})",
			want: 0,
		},
		{
			name: "no prop word at all",
			src:  "it.effect('x', () => run())",
			want: 0,
		},
		{
			name: "function inside a call",
			src:  "it.effect.prop('p', [S], Effect.fn(function* ([a]) { return a > 0 }))",
			want: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units, err := ts.NewAdapter().LocateTests([]byte(tc.src), "case.test.ts")
			if err != nil {
				t.Fatalf("LocateTests: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("got %d tests, want 1\nsource:\n%s", len(units), tc.src)
			}
			if got := len(units[0].Assertions); got != tc.want {
				t.Fatalf("got %d checks, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}
