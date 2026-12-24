package typescript_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
	"github.com/HoangNguyen0403/testguard/pkg/rules/typescript"
)

func TestStaticPinningRule(t *testing.T) {
	rule := typescript.NewStaticPinningRule()

	tests := []struct {
		name     string
		unit     parser.TestUnit
		wantWarn bool
	}{
		{
			name: "print(GQL) string matching triggers warning",
			unit: parser.TestUnit{
				Name:      "orders query document contains required fields",
				FilePath:  "src/graphql/orders.test.ts",
				StartLine: 12,
				RawBody: `
const docStr = print(GET_ORDERS_QUERY);
expect(docStr).toContain("orderNumber");
expect(docStr).toContain("totalAmount");
`,
			},
			wantWarn: true,
		},
		{
			name: ".loc.source.body static matching triggers warning",
			unit: parser.TestUnit{
				Name:      "user query matches schema snapshot",
				FilePath:  "src/queries/user.test.ts",
				StartLine: 8,
				RawBody: `
expect(USER_QUERY.loc.source.body).toMatch(/userId/);
`,
			},
			wantWarn: true,
		},
		{
			name: "Object.keys translation json iteration triggers warning",
			unit: parser.TestUnit{
				Name:      "all translation keys are valid strings",
				FilePath:  "src/locales/i18n.test.ts",
				StartLine: 5,
				RawBody: `
Object.keys(enTranslations).forEach(key => {
    expect(typeof enTranslations[key]).toBe("string");
});
`,
			},
			wantWarn: true,
		},
		{
			name: "Dynamic query builder with arguments does not trigger",
			unit: parser.TestUnit{
				Name:      "builds marketplace query with discount filters",
				FilePath:  "src/queries/builder.test.ts",
				StartLine: 10,
				RawBody: `
const query = buildMarketplaceQuery({ market: "SG", withDiscounts: true });
expect(query).toContain("discountCode");
`,
			},
			wantWarn: false,
		},
		{
			name: "Component render with query execution does not trigger",
			unit: parser.TestUnit{
				Name:      "renders order list after query",
				FilePath:  "src/components/OrderList.test.tsx",
				StartLine: 15,
				RawBody: `
render(<OrderList query={GET_ORDERS_QUERY} />);
expect(screen.getByRole("table")).toBeInTheDocument();
`,
			},
			wantWarn: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			violations := rule.Evaluate(tc.unit)
			if tc.wantWarn {
				if len(violations) == 0 {
					t.Fatalf("expected violation, got 0")
				}
				v := violations[0]
				if v.RuleID != "GUARD-TS-STATIC-PINNING" {
					t.Errorf("expected RuleID GUARD-TS-STATIC-PINNING, got %s", v.RuleID)
				}
				if v.Severity != models.SeverityWarning {
					t.Errorf("expected Severity Warning, got %s", v.Severity)
				}
			} else {
				if len(violations) != 0 {
					t.Fatalf("expected 0 violations, got %d: %+v", len(violations), violations)
				}
			}
		})
	}
}

// TestStaticPinningTranslationAndGraphql checks that static pinning applies to
// translations and GraphQL only, through the words the file, the group, the
// test or the checked expression holds.
func TestStaticPinningTranslationAndGraphql(t *testing.T) {
	cases := []struct {
		name string
		path string
		src  string
		want int
	}{
		{
			"translation path",
			"src/locales/i18n.test.ts",
			"it('keeps the shape', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })",
			1,
		},
		{
			"translation name",
			"src/format.test.ts",
			"it('keeps the locale keys', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })",
			1,
		},
		{
			"translation subject",
			"src/format.test.ts",
			"it('checks the table', () => { expect(Object.keys(localeKeys).length).toBe(3) })",
			1,
		},
		{
			"no translation word",
			"src/format.test.ts",
			"it('checks the table', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })",
			0,
		},
		{
			"translation word only in the expected value",
			"src/format.test.ts",
			"it('checks the table', () => { expect(Object.keys(keys).length).toEqual(localeCount) })",
			0,
		},
		{
			"word of a translation only in the expected value",
			"src/format.test.ts",
			"it('checks the table', (t) => { t.assert.deepEqual(Object.keys(options), ['locale']) })",
			0,
		},
		{
			"word of a translation only in the expected value of assert",
			"src/format.test.ts",
			"it('checks the table', () => { assert.deepEqual(Object.keys(options), ['locale']) })",
			0,
		},
		{
			"word in the checked value only",
			"src/format.test.ts",
			"test('x', t => { t.is(locale, Object.keys(options).length) })",
			0,
		},
		{
			"word of a translation in the checked expression",
			"src/format.test.ts",
			"it('checks the table', (t) => { t.assert.deepEqual(Object.keys(translations), ['title']) })",
			1,
		},
		{
			"object keys in a GraphQL file",
			"src/graphql/orders.test.ts",
			"it('keeps the shape', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })",
			0,
		},
		{
			"print without a GraphQL argument",
			"src/schema.test.ts",
			"it('keeps the shape', () => { const s = print(ast); expect(s).toContain('id') })",
			0,
		},
		{
			"print with a GraphQL argument",
			"src/schema.test.ts",
			"it('keeps the shape', () => { const s = print(GET_USERS_QUERY); expect(s).toContain('id') })",
			1,
		},
		{
			"print over several lines",
			"src/schema.test.ts",
			"it('keeps the shape', () => {\n  const s = print(\n    GET_USERS_QUERY,\n  );\n  expect(s).toContain('id')\n})",
			1,
		},
		{
			"loc body needs no GraphQL word",
			"src/schema.test.ts",
			"it('keeps the shape', () => { expect(USER_QUERY.loc.source.body).toMatch(/id/) })",
			1,
		},
		{
			"print in a translation file without a GraphQL word",
			"src/locales/i18n.test.ts",
			"it('keeps the shape', () => { const s = print(ast); expect(s).toContain('id') })",
			0,
		},
		{
			"print directly in the check without a GraphQL word",
			"src/print.test.ts",
			"it('keeps the shape', () => { expect(print('<Panel />')).toBe('<Panel />') })",
			0,
		},
		{
			"print in the check behind a GraphQL path",
			"src/queries/user.test.ts",
			"it('keeps the shape', () => { expect(print(ast)).toContain('id') })",
			1,
		},
		{
			"translation path l10n",
			"src/l10n/en.test.ts",
			"it('keeps the shape', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })",
			1,
		},
		{
			"translation group",
			"src/format.test.ts",
			"describe('intl', () => {\n  it('keeps the shape', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })\n})",
			1,
		},
		{
			"intl inside a word is no translation",
			"src/format.test.ts",
			"it('printLine keeps keys', () => { Object.keys(en).forEach(k => { expect(typeof en[k]).toBe('string') }) })",
			0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units, err := ts.NewAdapter().LocateTests([]byte(tc.src), tc.path)
			if err != nil {
				t.Fatalf("LocateTests: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("got %d tests, want 1", len(units))
			}
			got := len(typescript.NewStaticPinningRule().Evaluate(units[0]))
			if got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}
