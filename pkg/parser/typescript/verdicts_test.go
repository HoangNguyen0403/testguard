package typescript_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

func locateTestSource(t *testing.T, path, src string) []parser.TestUnit {
	t.Helper()
	units, err := ts.NewAdapter().LocateTests([]byte(src), path)
	if err != nil {
		t.Fatalf("LocateTests(%s): %v", path, err)
	}
	return units
}

func TestLocateTests_EmptyBody(t *testing.T) {
	tests := []struct {
		name string
		path string
		src  string
		unit string
		want bool
	}{
		{
			name: "empty arrow",
			src:  `it('empty arrow', () => {});`,
			unit: "empty arrow", want: true,
		},
		{
			name: "empty async function",
			src:  `it('empty function', async function () {});`,
			unit: "empty function", want: true,
		},
		{
			name: "comment only",
			src:  "it('comment only', () => {\n  // later\n});",
			unit: "comment only", want: true,
		},
		{
			name: "string only",
			src:  `it('string only', () => { 'only a string' });`,
			unit: "string only", want: false,
		},
		{
			name: "expression body",
			src:  `it('expression', () => render());`,
			unit: "expression", want: false,
		},
		{
			name: "statement body",
			src:  `it('statement', () => { render() });`,
			unit: "statement", want: false,
		},
		{
			name: "options before callback",
			src:  `it('options first', { timeout: 10 }, () => {});`,
			unit: "options first", want: true,
		},
		{
			name: "options after callback",
			src:  `it('options last', () => {}, { timeout: 10 });`,
			unit: "options last", want: true,
		},
		{
			name: "destructured parameter",
			src:  `test('destructured', ({ page }) => {});`,
			unit: "destructured", want: true,
		},
		{
			name: "braced return type",
			src:  `it('braced return type', (): { a: string } => {});`,
			unit: "braced return type", want: true,
		},
		{
			name: "braced return type with body",
			src:  `it('braced return type body', (): { a: string } => { return build() });`,
			unit: "braced return type body", want: false,
		},
		{
			name: "options without callback",
			src:  `it('options only', { timeout: 10 });`,
			unit: "options only", want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			if path == "" {
				path = "case.test.ts"
			}
			units := locateTestSource(t, path, tt.src)
			unit := findUnit(t, units, tt.unit)
			if unit.EmptyBody != tt.want {
				t.Fatalf("unit %q: EmptyBody = %v, want %v", tt.unit, unit.EmptyBody, tt.want)
			}
		})
	}
}

func TestLocateTests_NeverRuns(t *testing.T) {
	tests := []struct {
		name string
		src  string
		unit string
		want bool
	}{
		{
			name: "describe skip",
			src:  `describe.skip('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "describe fixme",
			src:  `describe.fixme('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "describe todo",
			src:  `describe.todo('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "xdescribe",
			src:  `xdescribe('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "xcontext",
			src:  `xcontext('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "context skip",
			src:  `context.skip('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "suite skip",
			src:  `suite.skip('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "test describe skip",
			src:  `test.describe.skip('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "describe skip each",
			src:  `describe.skip.each([1])('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "own skip true",
			src:  `it('empty', { skip: true }, () => {});`,
			unit: "empty", want: true,
		},
		{
			name: "own skip string",
			src:  `it('empty', { skip: 'later' }, () => {});`,
			unit: "empty", want: true,
		},
		{
			name: "own todo true",
			src:  `it('empty', { todo: true }, () => {});`,
			unit: "empty", want: true,
		},
		{
			name: "own todo string",
			src:  `it('empty', { todo: 'later' }, () => {});`,
			unit: "empty", want: true,
		},
		{
			name: "template skip",
			src:  "it('empty', { skip: `later` }, () => {});",
			unit: "empty", want: true,
		},
		{
			name: "quoted skip key",
			src:  `it('empty', { 'skip': true }, () => {});`,
			unit: "empty", want: true,
		},
		{
			name: "describe options first",
			src:  `describe('g', { skip: true }, () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "describe options string",
			src:  `describe('g', { skip: 'later' }, () => { it('empty', () => {}); });`,
			unit: "empty", want: true,
		},
		{
			name: "describe options last",
			src:  `describe('g', () => { it('empty', () => {}); }, { todo: true });`,
			unit: "empty", want: true,
		},
		{
			name: "skip false",
			src:  `it('empty', { skip: false }, () => {});`,
			unit: "empty", want: false,
		},
		{
			name: "skip condition",
			src:  `it('empty', { skip: condition }, () => {});`,
			unit: "empty", want: false,
		},
		{
			name: "skip conditional string",
			src:  `it('empty', { skip: isWindows ? 'a' : null }, () => {});`,
			unit: "empty", want: false,
		},
		{
			name: "nested skip",
			src:  `it('empty', { meta: { skip: true } }, () => {});`,
			unit: "empty", want: false,
		},
		{
			name: "skipIf",
			src:  `it.skipIf(true)('empty', () => {});`,
			unit: "empty", want: false,
		},
		{
			name: "runIf",
			src:  `it.runIf(true)('empty', () => {});`,
			unit: "empty", want: false,
		},
		{
			name: "describe skipIf",
			src:  `describe.skipIf(true)('g', () => { it('empty', () => {}); });`,
			unit: "empty", want: false,
		},
		{
			name: "skip call in group body",
			src:  `describe('g', () => { test.skip(); it('empty', () => {}); });`,
			unit: "empty", want: false,
		},
		{
			name: "test after skipped group",
			src:  `describe.skip('g', () => { it('skipped', () => {}); }); it('empty', () => {});`,
			unit: "empty", want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			units := locateTestSource(t, "case.test.ts", tt.src)
			unit := findUnit(t, units, tt.unit)
			if unit.NeverRuns != tt.want {
				t.Fatalf("unit %q: NeverRuns = %v, want %v", tt.unit, unit.NeverRuns, tt.want)
			}
		})
	}
}

func TestLocateTests_SkipOptionValueMustBeALiteral(t *testing.T) {
	tests := []struct {
		name string
		src  string
		unit string
	}{
		{
			name: "comparison",
			src:  `it('a', { skip: 'win32' === process.platform }, () => {});`,
			unit: "a",
		},
		{
			name: "logical",
			src:  `it('a', { skip: true && isCI }, () => {});`,
			unit: "a",
		},
		{
			name: "key inside a value",
			src:  `it('a', { retry: isCI ? skip : true }, () => {});`,
			unit: "a",
		},
		{
			name: "group",
			src:  `describe('g', { skip: 'win32' === process.platform }, () => { it('a', () => {}); });`,
			unit: "a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unit := findUnit(t, locateTestSource(t, "case.test.ts", tt.src), tt.unit)
			if unit.NeverRuns {
				t.Fatalf("unit %q: NeverRuns = true, want false: only a literal skips", tt.unit)
			}
			if !unit.EmptyBody {
				t.Fatalf("unit %q: EmptyBody = false, want true", tt.unit)
			}
		})
	}
}

func TestLocateTests_SkipOptionUnknownValuesDoNotSkip(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"empty skip reason", `it('t', { skip: '' }, () => { render() })`},
		{"template skip reason", "it('t', { skip: `${reason}` }, () => { render() })"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unit := findUnit(t, locateTestSource(t, "case.test.ts", tt.src), "t")
			if unit.NeverRuns {
				t.Fatalf("unit %q: NeverRuns = true, want false", unit.Name)
			}
		})
	}
}
func TestLocateTests_UnicodeSource(t *testing.T) {
	src := "\uFEFFit('a', () => { render() })"
	units := locateTestSource(t, "case.test.ts", src)
	if len(units) != 1 {
		t.Fatalf("got %d units, want one", len(units))
	}
	if len(units[0].Calls) != 1 || units[0].Calls[0] != "render" {
		t.Fatalf("Calls = %v, want [render]", units[0].Calls)
	}

	unit := findUnit(t, locateTestSource(t, "case.test.ts", "it('a', () => { // comment\u2028 record()\n })"), "a")
	if unit.EmptyBody {
		t.Fatal("EmptyBody = true after a Unicode line separator")
	}
	if len(unit.Calls) != 1 || unit.Calls[0] != "record" {
		t.Fatalf("Calls = %v, want [record]", unit.Calls)
	}
}
func TestLocateTests_SkipOptionOverrides(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		want      bool
		wantEmpty bool
	}{
		{"test nested spread override", `it('a', { skip: true, ...{ skip: false } }, () => { render() })`, false, false},
		{"test unknown spread override", `it('a', { skip: true, ...opts }, () => { render() })`, false, false},
		{"test later duplicate override", `it('a', { skip: true, skip: false }, () => { render() })`, false, false},
		{"test spread before skip", `it('a', { ...opts, skip: true }, () => { render() })`, true, false},
		{"test separate todo", `it('a', { skip: false, todo: true }, () => { render() })`, true, false},
		{"describe nested spread override", `describe('g', { skip: true, ...{ skip: false } }, () => { it('a', () => { render() }) })`, false, false},
		{"describe unknown spread override", `describe('g', { skip: true, ...opts }, () => { it('a', () => { render() }) })`, false, false},
		{"describe later duplicate override", `describe('g', { skip: true, skip: false }, () => { it('a', () => { render() }) })`, false, false},
		{"describe spread before skip", `describe('g', { ...opts, skip: true }, () => { it('a', () => { render() }) })`, true, false},
		{"describe separate todo", `describe('g', { skip: false, todo: true }, () => { it('a', () => { render() }) })`, true, false},
		{"test computed skip true", `it('a', { ['skip']: true }, () => {})`, true, true},
		{"describe computed skip string", `describe('g', { ['skip']: 'later' }, () => { it('a', () => {}) })`, true, true},
		{"test computed skip false overrides", `it('a', { skip: true, ['skip']: false }, () => { render() })`, false, false},
		{"test dynamic computed key resets", `it('a', { skip: true, [key]: false }, () => { render() })`, false, false},
		{"test computed other key does not skip", `it('a', { ['other']: true }, () => {})`, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unit := findUnit(t, locateTestSource(t, "case.test.ts", tt.src), "a")
			if unit.NeverRuns != tt.want {
				t.Fatalf("NeverRuns = %v, want %v", unit.NeverRuns, tt.want)
			}
			if unit.EmptyBody != tt.wantEmpty {
				t.Fatalf("EmptyBody = %v, want %v", unit.EmptyBody, tt.wantEmpty)
			}
		})
	}
}
func TestLocateTests_NeverRunsKeepsScope(t *testing.T) {
	units := locateTestSource(t, "case.test.ts",
		`describe.skip('outer', () => { describe('inner', () => { it('empty', () => {}); }); });`)
	unit := findUnit(t, units, "empty")
	if !unit.NeverRuns {
		t.Fatalf("expected the test to never run")
	}
	if unit.Scope != "outer > inner" {
		t.Fatalf("Scope = %q, want %q", unit.Scope, "outer > inner")
	}
}

func TestLocateTests_Calls(t *testing.T) {
	computed := "it('should chained computeds dirtyLevel update with first computed effect', () => {\n" +
		"  const v = ref(0)\n" +
		"  const c1 = computed(() => { if (v.value === 0) { v.value = 1 } return v.value })\n" +
		"  const c2 = computed(() => c1.value)\n" +
		"  c3.value\n" +
		"});"

	tests := []struct {
		name string
		path string
		src  string
		unit string
		want []string
	}{
		{
			name: "expression body",
			src:  `it('a', () => render());`,
			unit: "a", want: []string{"render"},
		},
		{
			name: "block body keeps one of each call",
			src:  `it('a', () => { render(); render(); log.info('x') });`,
			unit: "a", want: []string{"render", "log.info"},
		},
		{
			name: "unicode call name",
			src:  `it('t', () => { größe(x) })`,
			unit: "t", want: []string{"größe"},
		},
		{
			name: "non-breaking space before call",
			src:  "it('a', () => { render\u00a0(1) })",
			unit: "a", want: []string{"render"},
		},
		{
			name: "callback by name",
			src:  `it('a', shared);`,
			unit: "a", want: []string{"shared"},
		},
		{
			name: "unicode callback name",
			src:  `it('t', größe)`,
			unit: "t", want: []string{"größe"},
		},
		{
			name: "callback by qualified name",
			src:  `it('a', suite.shared);`,
			unit: "a", want: []string{"suite.shared"},
		},
		{
			name: "options before callback",
			src:  `it('a', { timeout: 10 }, () => { render() });`,
			unit: "a", want: []string{"render"},
		},
		{
			name: "options object is not the callback",
			src:  `it('t', { timeout: 10 }, shared)`,
			unit: "t", want: []string{"shared"},
		},
		{
			name: "destructured parameter",
			src:  `test('a', ({ page }) => { open(page) });`,
			unit: "a", want: []string{"open"},
		},
		{
			name: "braced return type",
			src:  `it('a', (): { a: string } => { return build() });`,
			unit: "a", want: []string{"build"},
		},
		{
			name: "bare expect",
			src:  `it('a', () => { expect(compute(1)) });`,
			unit: "a", want: []string{"compute"},
		},
		{
			name: "recognised check keeps calls empty",
			src:  `it('a', () => { render(); expect(x).toBe(1) });`,
			unit: "a", want: nil,
		},
		{
			name: "callback argument that is a call",
			src:  `it('a', withSetup(() => { open() }));`,
			unit: "a", want: []string{"withSetup", "open"},
		},
		{
			name: "vue helper passed a function",
			src:  `test('w/ elements', async () => { await runTestWithElements(testToggleBranches) });`,
			unit: "w/ elements", want: []string{"runTestWithElements"},
		},
		{
			name: "vue computed setup",
			src:  computed,
			unit: "should chained computeds dirtyLevel update with first computed effect",
			want: []string{"ref", "computed"},
		},
		{
			name: "jsx attributes are not listed",
			path: "case.tsx",
			src:  `it('jsx', () => { const el = <Button onClick={() => save()} />; render(el) });`,
			unit: "jsx", want: []string{"render"},
		},
		{
			name: "template interpolation is not listed",
			src:  "it('tpl', () => { const s = `${load()}`; render(s) });",
			unit: "tpl", want: []string{"render"},
		},
		{
			name: "regex contents are not listed",
			src:  `it('re', () => { const pattern = /render\(\)/; render(pattern) });`,
			unit: "re", want: []string{"render"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			if path == "" {
				path = "case.test.ts"
			}
			units := locateTestSource(t, path, tt.src)
			unit := findUnit(t, units, tt.unit)
			if len(unit.Calls) != len(tt.want) {
				t.Fatalf("unit %q: Calls = %v, want %v", tt.unit, unit.Calls, tt.want)
			}
			for i := range tt.want {
				if unit.Calls[i] != tt.want[i] {
					t.Fatalf("unit %q: Calls = %v, want %v", tt.unit, unit.Calls, tt.want)
				}
			}
		})
	}
}
