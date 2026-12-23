package dart_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/parser/dart"
)

func TestLocateTestsEmptyBody(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{
			name:   "empty block callback",
			source: "void main() {\n  test('a', () {});\n}\n",
			want:   true,
		},
		{
			name:   "empty async widget callback",
			source: "void main() {\n  testWidgets('a', (tester) async {});\n}\n",
			want:   true,
		},
		{
			name:   "line comment only",
			source: "void main() {\n  test('a', () {\n    // later\n  });\n}\n",
			want:   true,
		},
		{
			name:   "nested block comment only",
			source: "void main() {\n  test('a', () {\n    /* outer /* inner */ outer */\n  });\n}\n",
			want:   true,
		},
		{
			name:   "whitespace only",
			source: "void main() {\n  test('a', () {\n\n  });\n}\n",
			want:   true,
		},
		{
			name:   "string only",
			source: "void main() {\n  test('a', () {\n    'only a string';\n  });\n}\n",
			want:   false,
		},
		{
			name:   "expression callback",
			source: "void main() {\n  test('a', () => render());\n}\n",
			want:   false,
		},
		{
			name:   "checked body",
			source: "void main() {\n  test('a', () {\n    expect(1, 1);\n  });\n}\n",
			want:   false,
		},
		{
			name:   "empty body skipped",
			source: "void main() {\n  test('a', () {}, skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "d7 comment disguising skip does not skip empty body",
			source: "void main() {\n  test('d7', () {}, /* skip: true */ tags: 'x');\n}\n",
			want:   true,
		},
	}
	adapter := dart.NewAdapter()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			units, err := adapter.LocateTests([]byte(tc.source), "cases_test.dart")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("expected 1 test unit, got %d", len(units))
			}
			if units[0].EmptyBody != tc.want {
				t.Errorf("expected empty_body %v, got %v", tc.want, units[0].EmptyBody)
			}
		})
	}
}

func TestLocateTestsNeverRuns(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{
			name:   "skip true on the test",
			source: "void main() {\n  test('a', () {}, skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "skip string on the test",
			source: "void main() {\n  test('a', () {}, skip: 'later');\n}\n",
			want:   true,
		},
		{
			name:   "skip adjacent string literals",
			source: "void main() {\n  test('a', () {}, skip: 'la' 'ter');\n}\n",
			want:   true,
		},
		{
			name:   "skip true before a comment",
			source: "void main() {\n  test('a', () {}, skip: true /* marker */);\n}\n",
			want:   true,
		},
		{
			name:   "empty skip string",
			source: "void main() {\n  test('a', () {}, skip: '');\n}\n",
			want:   true,
		},
		{
			name:   "interpolated skip string",
			source: "void main() {\n  test('a', () {}, skip: 'later ${reason}');\n}\n",
			want:   true,
		},
		{
			name:   "skip false",
			source: "void main() {\n  test('a', () { render(); }, skip: false);\n}\n",
			want:   false,
		},
		{
			name:   "skip condition",
			source: "void main() {\n  test('a', () { render(); }, skip: isWindows);\n}\n",
			want:   false,
		},
		{
			name:   "skip conditional literal",
			source: "void main() {\n  test('a', () { render(); }, skip: isWindows ? 'a' : null);\n}\n",
			want:   false,
		},
		{
			name:   "skip true combined with a condition",
			source: "void main() {\n  test('a', () { render(); }, skip: true && isCI);\n}\n",
			want:   false,
		},
		{
			name:   "skip is not read from a nested call",
			source: "void main() {\n  test('a', () { render(); }, options(skip: true));\n}\n",
			want:   false,
		},
		{
			name:   "skip named argument of another call",
			source: "void main() {\n  test('a', () { render(); }, options(1, skip: true));\n}\n",
			want:   false,
		},
		{
			name:   "d1 comment before skip name",
			source: "void main() {\n  test('d1', () {}, /* issue 123 */ skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "d2 comment inside skip name",
			source: "void main() {\n  test('d2', () {}, skip /* issue 123 */: true);\n}\n",
			want:   true,
		},
		{
			name:   "d3 line comment before skip name",
			source: "void main() {\n  test('d3', () {},\n    // https://github.com/x/y/issues/1\n    skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "d4 group line comment before skip name",
			source: "void main() {\n  group('g', () { test('d4', () {}); },\n    // broken since 3.0\n    skip: 'later');\n}\n",
			want:   true,
		},
		{
			name:   "d5 trailing line comment after skip",
			source: "void main() {\n  test('d5', () {}, skip: true, // flaky\n  );\n}\n",
			want:   true,
		},
		{
			name:   "d6 comment after skip colon",
			source: "void main() {\n  test('d6', () {}, skip: /* why */ 'later');\n}\n",
			want:   true,
		},
		{
			name:   "skip true before a line comment",
			source: "void main() {\n  test('a', () {}, skip: true // see #12\n  );\n}\n",
			want:   true,
		},
		{
			name:   "skip string before a block comment",
			source: "void main() {\n  test('a', () {}, skip: 'why' /* later */ );\n}\n",
			want:   true,
		},
		{
			name:   "skip true followed by a space",
			source: "void main() {\n  test('a', () {}, skip: true );\n}\n",
			want:   true,
		},
		{
			name:   "skip string before a line break",
			source: "void main() {\n  test('a', () {}, skip: 'why'\n  );\n}\n",
			want:   true,
		},
		{
			name:   "skip literals split by comments",
			source: "void main() {\n  test('a', () {}, skip: 'a ' /* x */ 'b' /* y */ , );\n}\n",
			want:   true,
		},
		{
			name:   "skipped group with a trailing line comment",
			source: "void main() {\n  group('g', () { test('a', () {}); }, skip: true // x\n  );\n}\n",
			want:   true,
		},
		{
			name:   "skip false before a line comment",
			source: "void main() {\n  test('a', () { render(); }, skip: false // no\n  );\n}\n",
			want:   false,
		},
		{
			name:   "skip identifier with true prefix",
			source: "void main() {\n  test('a', () { render(); }, skip: trueOnWeb );\n}\n",
			want:   false,
		},
		{
			name:   "skip ternary",
			source: "void main() {\n  test('a', () { render(); }, skip: onWeb ? 'web' : null );\n}\n",
			want:   false,
		},
		{
			name:   "d7 comment disguising skip",
			source: "void main() {\n  test('d7', () { render(); }, /* skip: true */ tags: 'x');\n}\n",
			want:   false,
		},
		{
			name:   "tags is not skip",
			source: "void main() {\n  test('a', () { render(); }, tags: 'slow');\n}\n",
			want:   false,
		},
		{
			name:   "solo is not skip",
			source: "void main() {\n  test('a', () { render(); }, solo: true);\n}\n",
			want:   false,
		},
		{
			name:   "skipped group",
			source: "void main() {\n  group('g', () {\n    test('a', () {});\n  }, skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "skipped group titled by an expression",
			source: "void main() {\n  group(CartBloc, () {\n    test('a', () {});\n  }, skip: 'later');\n}\n",
			want:   true,
		},
		{
			name:   "skipped group with skip before the callback",
			source: "void main() {\n  group('g', skip: true, () {\n    test('a', () {});\n  });\n}\n",
			want:   true,
		},
		{
			name:   "test in a group inside a skipped group",
			source: "void main() {\n  group('outer', () {\n    group('inner', () {\n      test('a', () {});\n    }, skip: true);\n  });\n}\n",
			want:   true,
		},
		{
			name:   "test in a skipped outer group",
			source: "void main() {\n  group('outer', () {\n    group('inner', () {\n      test('a', () {});\n    });\n  }, skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "test in a skipped group with an arrow callback",
			source: "void main() {\n  group('arrow', () => test('a', () {}), skip: true);\n}\n",
			want:   true,
		},
		{
			name:   "group without skip",
			source: "void main() {\n  group('g', () {\n    test('a', () { render(); });\n  });\n}\n",
			want:   false,
		},
		{
			name:   "library level skip",
			source: "@Skip('later')\nimport 'package:test/test.dart';\n\nvoid main() {\n  test('a', () {});\n}\n",
			want:   true,
		},
		{
			name:   "library level skip after another annotation",
			source: "@Tags(['a'])\n@Skip('later')\nvoid main() {\n  test('a', () {});\n}\n",
			want:   true,
		},
		{
			name:   "annotation after a declaration is not library level",
			source: "void main() {\n  test('a', () { render(); });\n}\n\n@Skip('later')\nclass Foo {}\n",
			want:   false,
		},
		{
			name:   "skip after import is not library level",
			source: "import 'package:test/test.dart';\n@Skip('later')\nvoid main() {\n  test('a', () {});\n}\n",
			want:   false,
		},
		{
			name:   "prefixed library skip after library annotation",
			source: "@unit.TestOn('vm')\n@unit.Skip('later')\nlibrary;\nimport 'package:test/test.dart' as unit;\nvoid main() { unit.test('a', () {}); }\n",
			want:   true,
		},
		{
			name:   "longer annotation name is not library skip",
			source: "@Skipped('x')\nvoid main() {\n  test('a', () {});\n}\n",
			want:   false,
		},
		{
			name:   "other prefixed skip-like annotation is not library skip",
			source: "@other.SkipWhile('y')\nvoid main() {\n  test('a', () {});\n}\n",
			want:   false,
		},
	}
	adapter := dart.NewAdapter()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			units, err := adapter.LocateTests([]byte(tc.source), "cases_test.dart")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("expected 1 test unit, got %d", len(units))
			}
			if units[0].NeverRuns != tc.want {
				t.Errorf("expected never_runs %v, got %v", tc.want, units[0].NeverRuns)
			}
		})
	}
}

func TestLocateTestsCalls(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "expression body",
			source: "void main() {\n  test('a', () => render());\n}\n",
			want:   []string{"render"},
		},
		{
			name:   "widget pump",
			source: "void main() {\n  testWidgets('a', (tester) async {\n    await tester.pumpWidget(const App());\n  });\n}\n",
			want:   []string{"tester.pumpWidget"},
		},
		{
			name:   "skip false still lists the calls",
			source: "void main() {\n  test('a', () {\n    render();\n  }, skip: false);\n}\n",
			want:   []string{"render"},
		},
		{
			name:   "comments do not add calls",
			source: "void main() {\n  test('a', () {\n    // check() later\n    render(); /* open() */\n  });\n}\n",
			want:   []string{"render"},
		},
		{
			name:   "string only lists nothing",
			source: "void main() {\n  test('a', () {\n    'only a string';\n  });\n}\n",
			want:   nil,
		},
		{
			name:   "a recognised check leaves calls empty",
			source: "void main() {\n  test('a', () {\n    render();\n    expect(1, 1);\n  });\n}\n",
			want:   nil,
		},
	}
	adapter := dart.NewAdapter()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			units, err := adapter.LocateTests([]byte(tc.source), "cases_test.dart")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("expected 1 test unit, got %d", len(units))
			}
			got := units[0].Calls
			if len(got) != len(tc.want) {
				t.Fatalf("expected calls %v, got %v", tc.want, got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("expected calls %v and order, got %v", tc.want, got)
					return
				}
			}
		})
	}
}

// TestLocateTestsVerdictsLeaveBlocTestAlone keeps blocTest outside the
// zero-assertion verdicts: it checks through expect:, so the new fields stay
// empty.
func TestLocateTestsVerdictsLeaveBlocTestAlone(t *testing.T) {
	source := []byte(`
void main() {
  blocTest<CounterBloc, int>(
    'emits nothing',
    build: () => CounterBloc(),
    act: (bloc) => bloc.add(Increment()),
    expect: () => <int>[],
  );
}
`)
	units, err := dart.NewAdapter().LocateTests(source, "counter_bloc_test.dart")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("expected 1 test unit, got %d", len(units))
	}
	unit := units[0]
	if unit.Kind != "bloc" {
		t.Fatalf("expected kind bloc, got %q", unit.Kind)
	}
	if unit.EmptyBody || unit.NeverRuns || unit.Calls != nil {
		t.Errorf("expected blocTest facts to stay empty, got empty_body=%v never_runs=%v calls=%v",
			unit.EmptyBody, unit.NeverRuns, unit.Calls)
	}
}

// TestLocateTestsSkipKeepsDiscoveryUnchanged proves the new skip reading does
// not touch what the adapter already reports: a test in a skipped group is
// still discovered with the same raw body, scope and assertions.
func TestLocateTestsSkipKeepsDiscoveryUnchanged(t *testing.T) {
	source := []byte(`
void main() {
  group('CartBloc', () {
    test('adds an item', () {
      expect(cart.items, hasLength(1));
    });
  }, skip: 'later');
}
`)
	units, err := dart.NewAdapter().LocateTests(source, "cart_bloc_test.dart")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("expected 1 test unit, got %d", len(units))
	}
	unit := units[0]
	if unit.Name != "adds an item" {
		t.Errorf("expected name %q, got %q", "adds an item", unit.Name)
	}
	if unit.Scope != "CartBloc" {
		t.Errorf("expected scope %q, got %q", "CartBloc", unit.Scope)
	}
	if len(unit.Assertions) != 1 || unit.Assertions[0] != "expect" {
		t.Errorf("expected the expect assertion, got %v", unit.Assertions)
	}
	if !unit.NeverRuns {
		t.Errorf("expected never_runs for a test in a skipped group")
	}
	if unit.EmptyBody {
		t.Errorf("expected no empty body for a test with a statement")
	}
}
