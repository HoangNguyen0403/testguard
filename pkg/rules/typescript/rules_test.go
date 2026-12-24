package typescript_test

import (
	"os"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
	"github.com/HoangNguyen0403/testguard/pkg/rules/typescript"
)

func TestNestJsControllerEchoRule(t *testing.T) {
	// Inline echo
	unit1 := parser.TestUnit{
		Name:      "findAll should return list",
		FilePath:  "src/users/users.controller.spec.ts",
		StartLine: 25,
		RawBody:   "jest.spyOn(service, 'findAll').mockResolvedValue(result);\nexpect(await controller.findAll()).toBe(result);",
	}

	checker := typescript.NewNestControllerEchoRule()
	violations1 := checker.Evaluate(unit1)
	if len(violations1) != 1 {
		t.Fatalf("expected 1 controller echo violation for inline, got %d", len(violations1))
	}
	if violations1[0].RuleID != "GUARD-NEST-01" {
		t.Errorf("expected GUARD-NEST-01, got %s", violations1[0].RuleID)
	}

	// Assigned result form (AC4)
	unit2 := parser.TestUnit{
		Name:      "echoes the stub through an assigned result",
		FilePath:  "src/orders/orders.controller.spec.ts",
		StartLine: 19,
		RawBody: `
    const orders = [{ id: 1 }];
    service.findAll.mockResolvedValue(orders);
    const result = await controller.findAll();
    expect(result).toEqual(orders);
`,
	}
	violations2 := checker.Evaluate(unit2)
	if len(violations2) != 1 {
		t.Fatalf("expected 1 controller echo violation for assigned result, got %d", len(violations2))
	}
	if violations2[0].RuleID != "GUARD-NEST-01" {
		t.Errorf("expected GUARD-NEST-01, got %s", violations2[0].RuleID)
	}
	if violations2[0].LineNumber != 19 {
		t.Errorf("expected LineNumber 19, got %d", violations2[0].LineNumber)
	}

	// Negative case: controller modifies or transforms result
	unit3 := parser.TestUnit{
		Name:      "transforms result",
		FilePath:  "src/orders/orders.controller.spec.ts",
		StartLine: 35,
		RawBody: `
    const orders = [{ id: 1 }];
    service.findAll.mockResolvedValue(orders);
    const result = await controller.findAll();
    expect(result).toEqual([{ id: 1, processed: true }]);
`,
	}
	if len(checker.Evaluate(unit3)) != 0 {
		t.Errorf("expected no violation when return value differs from mock")
	}
}

func TestNestJsUnmockedDbModuleRule(t *testing.T) {
	checker := typescript.NewNestUnmockedDbModuleRule()

	// Positive: orders.controller.spec.ts imports TypeOrmModule.forRoot at line 12
	contentOrders, err := os.ReadFile("testdata/orders.controller.spec.ts")
	if err != nil {
		t.Fatalf("read orders.controller.spec.ts: %v", err)
	}
	vOrders := checker.EvaluateFile("src/orders/orders.controller.spec.ts", string(contentOrders), nil)
	if len(vOrders) != 1 {
		t.Fatalf("expected 1 unmocked db violation in orders.controller.spec.ts, got %d", len(vOrders))
	}
	if vOrders[0].RuleID != "GUARD-NEST-02" {
		t.Errorf("expected GUARD-NEST-02, got %s", vOrders[0].RuleID)
	}
	if vOrders[0].Severity != models.SeverityWarning {
		t.Errorf("expected Warning severity, got %s", vOrders[0].Severity)
	}
	if vOrders[0].LineNumber != 12 {
		t.Errorf("expected LineNumber 12, got %d", vOrders[0].LineNumber)
	}

	// Negative: users.integration.spec.ts (integration file, :memory:, overrideProvider)
	contentUsers, err := os.ReadFile("testdata/users.integration.spec.ts")
	if err != nil {
		t.Fatalf("read users.integration.spec.ts: %v", err)
	}
	vUsers := checker.EvaluateFile("src/users/users.integration.spec.ts", string(contentUsers), nil)
	if len(vUsers) != 0 {
		t.Errorf("expected 0 violations for integration file, got %d", len(vUsers))
	}
}

func TestSnapshotOnlyRule(t *testing.T) {
	checker := typescript.NewSnapshotOnlyRule()

	// Positive: only snapshot matcher
	unitPos := parser.TestUnit{
		Name:       "renders profile",
		FilePath:   "src/Profile.test.tsx",
		StartLine:  10,
		RawBody:    "expect(render(<Profile />)).toMatchSnapshot();",
		Assertions: []string{"expect(render(<Profile />)).toMatchSnapshot()"},
	}
	vPos := checker.Evaluate(unitPos)
	if len(vPos) != 1 {
		t.Fatalf("expected 1 snapshot-only violation, got %d", len(vPos))
	}
	if vPos[0].RuleID != "GUARD-TS-01" {
		t.Errorf("expected GUARD-TS-01, got %s", vPos[0].RuleID)
	}
	if vPos[0].Severity != models.SeverityAdvisory {
		t.Errorf("expected Advisory severity, got %s", vPos[0].Severity)
	}

	// Negative: has snapshot and behavioral assertion
	unitNeg := parser.TestUnit{
		Name:       "renders profile",
		FilePath:   "src/Profile.test.tsx",
		StartLine:  10,
		RawBody:    "expect(screen.getByText('Alice')).toBeVisible();\nexpect(render(<Profile />)).toMatchSnapshot();",
		Assertions: []string{"toBeVisible", "toMatchSnapshot"},
	}
	if len(checker.Evaluate(unitNeg)) != 0 {
		t.Errorf("expected 0 violations when behavioral assertion is present")
	}

	// Negative: E2E file
	unitE2E := parser.TestUnit{
		Name:       "visual comparison in e2e",
		FilePath:   "e2e/home.e2e.ts",
		StartLine:  10,
		RawBody:    "expect(page).toMatchSnapshot();",
		Assertions: []string{"toMatchSnapshot"},
	}
	if len(checker.Evaluate(unitE2E)) != 0 {
		t.Errorf("expected 0 violations for E2E file")
	}
}

func TestFloatingAssertRule(t *testing.T) {
	checker := typescript.NewFloatingAssertRule()

	tests := []struct {
		name     string
		body     string
		expected int
		line     int
	}{
		{
			name:     "un-awaited resolves",
			body:     "expect(fetchUser('a')).resolves.toEqual({ id: 'a' });",
			expected: 1,
			line:     22,
		},
		{
			name:     "awaited assertion",
			body:     "await expect(fetchUser('a')).resolves.toEqual({ id: 'a' });",
			expected: 0,
		},
		{
			name:     "returned assertion",
			body:     "return expect(fetchUser('a')).resolves.toEqual({ id: 'a' });",
			expected: 0,
		},
		{
			name:     "variable called rejects",
			body:     "expect(rejects).toHaveLength(2)",
			expected: 0,
		},
		{
			name:     "function called resolves inside expect",
			body:     "expect(await resolves('t')).toBe(true)",
			expected: 0,
		},
		{
			name:     "object property called resolves",
			body:     "expect({ resolves: 1 }).toEqual(x)",
			expected: 0,
		},
		{
			name:     "multi-line chain behind an async callback",
			body:     "expect(async () => {\n  await create(ctx)\n}).rejects.toThrow(/lifespan/)",
			expected: 1,
			line:     22,
		},
		{
			name:     "awaited multi-line chain behind an async callback",
			body:     "await expect(async () => {\n  await create(ctx)\n}).rejects.toThrow(/lifespan/)",
			expected: 0,
		},
		{
			name:     "returned multi-line chain",
			body:     "return expect(async () => {\n  await create(ctx)\n}).rejects.toThrow(/lifespan/)",
			expected: 0,
		},
		{
			name:     "member on the next line",
			body:     "expect(p)\n  .resolves.toBe(1)",
			expected: 1,
			line:     22,
		},
		{
			name:     "statement after an awaited setup without semicolons",
			body:     "await setup()\nexpect(p).resolves.toBe(1)",
			expected: 1,
			line:     23,
		},
		{
			name:     "member chain through not",
			body:     "expect(p).not.rejects.toThrow()",
			expected: 1,
			line:     22,
		},
		{
			name:     "soft expectation",
			body:     "expect.soft(p).resolves.toBe(1)",
			expected: 1,
			line:     22,
		},
		{
			name:     "expect as an awaited Promise.all argument",
			body:     "await Promise.all([\n  expect(a).resolves.toBe(1),\n])",
			expected: 0,
		},
		{
			name:     "type arguments before the call",
			body:     "expect<number>(p).resolves.toBe(1)",
			expected: 1,
			line:     22,
		},
		{
			name:     "object type arguments before the call",
			body:     "expect<{ a: string }>(p).resolves.toBe(x)",
			expected: 1,
			line:     22,
		},
		{
			name:     "extend is not an assertion call",
			body:     "expect.extend({ rejects: () => 1 })",
			expected: 0,
		},
		{
			name:     "assigned assertion",
			body:     "const done = expect(p).resolves.toBe(1)",
			expected: 0,
		},
		{
			name:     "second element of a Promise.all array",
			body:     "await Promise.all([\n  expect(a).resolves.toBe(1),\n  expect(b).resolves.toBe(2),\n])",
			expected: 0,
		},
		{
			name:     "second element after a comment line",
			body:     "await Promise.all([\n  expect(a).resolves.toBe(1),\n  // second\n  expect(b).resolves.toBe(2),\n])",
			expected: 0,
		},
		{
			name:     "elements of an assigned array",
			body:     "const done = [\n  expect(a).resolves.toBe(1),\n  expect(b).resolves.toBe(2)\n]",
			expected: 0,
		},
		{
			name:     "second argument of a call",
			body:     "run(a,\n  expect(p).resolves.toBe(1))",
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unit := parser.TestUnit{
				Name:      tc.name,
				FilePath:  "floating.test.ts",
				StartLine: 22,
				RawBody:   tc.body,
			}
			violations := checker.Evaluate(unit)
			if len(violations) != tc.expected {
				t.Fatalf("expected %d violations, got %d: %+v", tc.expected, len(violations), violations)
			}
			for _, v := range violations {
				if v.RuleID != "GUARD-TS-FLOATING-ASSERT" || v.Severity != models.SeverityWarning {
					t.Errorf("unexpected violation identity: %s %s", v.RuleID, v.Severity)
				}
				if v.LineNumber != tc.line {
					t.Errorf("expected line %d, got %d", tc.line, v.LineNumber)
				}
			}
		})
	}
}

func TestCatchOnlyRule(t *testing.T) {
	checker := typescript.NewCatchOnlyRule()

	// Positive: all assertions inside catch, try has no fail()
	unitPos := parser.TestUnit{
		Name:      "swallowed error path",
		FilePath:  "weak.test.ts",
		StartLine: 14,
		RawBody: `
    try {
      await fetchUser('missing');
    } catch (e) {
      expect(e).toBeInstanceOf(Error);
    }
`,
	}
	vPos := checker.Evaluate(unitPos)
	if len(vPos) != 1 {
		t.Fatalf("expected 1 catch-only violation, got %d", len(vPos))
	}
	if vPos[0].RuleID != "GUARD-TS-CATCH-ONLY" {
		t.Errorf("expected GUARD-TS-CATCH-ONLY, got %s", vPos[0].RuleID)
	}

	// Negative: try has fail()
	unitFail := parser.TestUnit{
		Name:      "guarded error path",
		FilePath:  "valid.test.ts",
		StartLine: 14,
		RawBody: `
    try {
      await fetchUser('missing');
      fail('expected throw');
    } catch (e) {
      expect(e).toBeInstanceOf(Error);
    }
`,
	}
	if len(checker.Evaluate(unitFail)) != 0 {
		t.Errorf("expected 0 violations when try has fail()")
	}
}

func TestConditionalAssertRule(t *testing.T) {
	checker := typescript.NewConditionalAssertRule()

	// Positive: assertion only inside if
	unitPos := parser.TestUnit{
		Name:      "conditional assertion",
		FilePath:  "weak.test.ts",
		StartLine: 26,
		RawBody: `
    const r = parse('x');
    if (r) {
      expect(r.kind).toBe('x');
    }
`,
	}
	vPos := checker.Evaluate(unitPos)
	if len(vPos) != 1 {
		t.Fatalf("expected 1 conditional assert violation, got %d", len(vPos))
	}
	if vPos[0].RuleID != "GUARD-TS-CONDITIONAL-ASSERT" {
		t.Errorf("expected GUARD-TS-CONDITIONAL-ASSERT, got %s", vPos[0].RuleID)
	}

	// Negative: assertion outside condition
	unitNeg := parser.TestUnit{
		Name:      "unconditional assertion",
		FilePath:  "valid.test.ts",
		StartLine: 26,
		RawBody: `
    const r = parse('x');
    expect(r).toBeDefined();
    if (r) {
      expect(r.kind).toBe('x');
    }
`,
	}
	if len(checker.Evaluate(unitNeg)) != 0 {
		t.Errorf("expected 0 violations when unconditional assertion exists")
	}
}

func TestExistenceOnlyRule(t *testing.T) {
	checker := typescript.NewExistenceOnlyRule()

	// Positive: only toBeDefined()
	unitPos := parser.TestUnit{
		Name:      "existence only",
		FilePath:  "weak.test.ts",
		StartLine: 9,
		RawBody: `
    const r = add(1, 2);
    expect(r).toBeDefined();
`,
	}
	vPos := checker.Evaluate(unitPos)
	if len(vPos) != 1 {
		t.Fatalf("expected 1 existence-only violation, got %d", len(vPos))
	}
	if vPos[0].RuleID != "GUARD-TS-EXISTENCE-ONLY" {
		t.Errorf("expected GUARD-TS-EXISTENCE-ONLY, got %s", vPos[0].RuleID)
	}

	// Negative: value check
	unitNeg := parser.TestUnit{
		Name:      "value check",
		FilePath:  "valid.test.ts",
		StartLine: 9,
		RawBody: `
    const r = add(1, 2);
    expect(r).toBe(3);
`,
	}
	if len(checker.Evaluate(unitNeg)) != 0 {
		t.Errorf("expected 0 violations when value check is used")
	}

	// assert.ok around a string-content predicate pins content, so it is not
	// existence-only (ponytail pi-extension/test/extension.test.js:96-97).
	contentChecks := []struct {
		name string
		body string
	}{
		{
			name: "assert.ok direct includes",
			body: `
    assert.ok(r.systemPrompt.includes("PONYTAIL MODE ACTIVE"));
`,
		},
		{
			name: "assert.ok negated includes with message",
			body: `
    assert.ok(!r.systemPrompt.includes("undefined"), "prompt leaked undefined");
`,
		},
		{
			name: "assert.ok textual separator escape is non-empty",
			body: `assert.ok(r.systemPrompt.includes("\u2028"));`,
		},
		{
			name: "assert.ok content after separator continuation is non-empty",
			body: "assert.ok(r.systemPrompt.includes(\"\\\u2028content\"));",
		},
	}
	for _, tc := range contentChecks {
		unit := parser.TestUnit{
			Name:      tc.name,
			FilePath:  "extension.test.js",
			StartLine: 88,
			RawBody:   tc.body,
		}
		if v := checker.Evaluate(unit); len(v) != 0 {
			t.Errorf("%s: expected 0 violations for content predicate, got %d", tc.name, len(v))
		}
	}

	// The credit is shape-bound: everything below is still existence-only.
	stillExistence := []struct {
		name string
		body string
	}{
		{
			name: "assert.ok bare result",
			body: `
    const r = add(1, 2);
    assert.ok(r);
`,
		},
		{
			name: "assert.ok bare field",
			body: `
    assert.ok(r.systemPrompt);
`,
		},
		{
			name: "assert.ok bare result with message",
			body: `
    const r = add(1, 2);
    assert.ok(r, "must be set");
`,
		},
		{
			name: "assert.ok generic call wrapping includes",
			body: `
    assert.ok(validate(r.systemPrompt.includes("PONYTAIL MODE ACTIVE")));
`,
		},
		{
			name: "assert.ok vacuous empty substring",
			body: `
    assert.ok(r.systemPrompt.includes(""));
`,
		},
		{
			name: "assert.ok string literal only",
			body: `
    assert.ok("must be set");
`,
		},
		{
			name: "chai ok getter stays truthiness",
			body: `
    expect(r.systemPrompt).to.be.ok;
`,
		},
		{
			// Truthiness of the disjunction can hold while the substring check
			// is false or never evaluated.
			name: "assert.ok OR short-circuit around includes",
			body: `
    assert.ok(!!r || r.systemPrompt.includes("PONYTAIL MODE ACTIVE"));
`,
		},
		{
			name: "assert.ok assignment around includes",
			body: `
    assert.ok((flag = r.systemPrompt.includes("PONYTAIL MODE ACTIVE")));
`,
		},
		{
			name: "assert.ok ternary around includes",
			body: `
    assert.ok(flag ? r.systemPrompt.includes("a") : r.systemPrompt.includes("b"));
`,
		},
		{
			// A JS line continuation is stripped at runtime, so this literal is
			// the empty string even though the raw token carries characters.
			name: "assert.ok line-continuation-only literal is runtime empty",
			body: "assert.ok(r.systemPrompt.includes(\"\\\n\"));",
		},
		{
			// ECMAScript strips an escaped U+2028 line separator at runtime.
			name: "assert.ok U+2028-continuation-only literal is runtime empty",
			body: "assert.ok(r.systemPrompt.includes(\"\\\u2028\"));",
		},
		{
			// ECMAScript strips an escaped U+2029 paragraph separator at runtime.
			name: "assert.ok U+2029-continuation-only literal is runtime empty",
			body: "assert.ok(r.systemPrompt.includes(\"\\\u2029\"));",
		},
	}
	for _, tc := range stillExistence {
		unit := parser.TestUnit{
			Name:      tc.name,
			FilePath:  "weak.test.ts",
			StartLine: 88,
			RawBody:   tc.body,
		}
		if v := checker.Evaluate(unit); len(v) != 1 {
			t.Errorf("%s: expected 1 existence-only violation, got %d", tc.name, len(v))
		}
	}
}

func TestSelfMockRule(t *testing.T) {
	checker := typescript.NewSelfMockRule()

	// Positive: asserts mock it just configured
	unitPos := parser.TestUnit{
		Name:      "asserts the mock it just configured",
		FilePath:  "weak.test.ts",
		StartLine: 33,
		RawBody: `
    const repo = { find: jest.fn().mockReturnValue(42) };
    expect(repo.find()).toBe(42);
`,
	}
	vPos := checker.Evaluate(unitPos)
	if len(vPos) != 1 {
		t.Fatalf("expected 1 self-mock violation, got %d", len(vPos))
	}
	if vPos[0].RuleID != "GUARD-TS-SELF-MOCK" {
		t.Errorf("expected GUARD-TS-SELF-MOCK, got %s", vPos[0].RuleID)
	}

	// Negative: mock passed to SUT
	unitNeg := parser.TestUnit{
		Name:      "mock passed to SUT",
		FilePath:  "valid.test.ts",
		StartLine: 33,
		RawBody: `
    const repo = { find: jest.fn().mockReturnValue(42) };
    const service = new UserService(repo);
    const user = service.getUser();
    expect(user.id).toBe(42);
`,
	}
	if len(checker.Evaluate(unitNeg)) != 0 {
		t.Errorf("expected 0 violations when SUT uses mock")
	}
}

func TestMockedSutRule(t *testing.T) {
	checker := typescript.NewMockedSutRule()

	// Positive: jest.mock('./userService') in userService.test.ts without 2nd arg
	srcPos := `
		import { UserService } from './userService';
		jest.mock('./userService');
	`
	vPos := checker.EvaluateFile("src/services/userService.test.ts", srcPos, nil)
	if len(vPos) != 1 {
		t.Fatalf("expected 1 mocked sut violation, got %d", len(vPos))
	}
	if vPos[0].RuleID != "GUARD-TS-MOCKED-SUT" {
		t.Errorf("expected GUARD-TS-MOCKED-SUT, got %s", vPos[0].RuleID)
	}

	// Negative: mock of external dependency
	srcNeg := `
		import { UserService } from './userService';
		jest.mock('./userRepository');
	`
	if len(checker.EvaluateFile("src/services/userService.test.ts", srcNeg, nil)) != 0 {
		t.Errorf("expected 0 violations when mocking dependency")
	}

	// Negative: mock with factory 2nd arg
	srcFactory := `
		import { UserService } from './userService';
		jest.mock('./userService', () => ({ UserService: jest.fn() }));
	`
	if len(checker.EvaluateFile("src/services/userService.test.ts", srcFactory, nil)) != 0 {
		t.Errorf("expected 0 violations when 2nd arg factory is provided")
	}
}

func TestWeakTestProbeIntegration(t *testing.T) {
	content, err := os.ReadFile("testdata/weak.test.ts")
	if err != nil {
		t.Fatalf("read weak.test.ts: %v", err)
	}

	adapter := ts.NewAdapter()
	units, err := adapter.LocateTests(content, "testdata/weak.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}

	if len(units) != 10 {
		t.Fatalf("expected 10 units, got %d", len(units))
	}

	rules := []struct {
		eval func(parser.TestUnit) []models.Violation
	}{
		{eval: typescript.NewSnapshotOnlyRule().Evaluate},
		{eval: typescript.NewFloatingAssertRule().Evaluate},
		{eval: typescript.NewCatchOnlyRule().Evaluate},
		{eval: typescript.NewConditionalAssertRule().Evaluate},
		{eval: typescript.NewExistenceOnlyRule().Evaluate},
		{eval: typescript.NewSelfMockRule().Evaluate},
	}

	unitFindings := make(map[string][]string)
	for _, unit := range units {
		for _, r := range rules {
			for _, v := range r.eval(unit) {
				unitFindings[unit.Name] = append(unitFindings[unit.Name], v.RuleID)
			}
		}
	}

	expectedFindings := map[string][]string{
		"bare expect without matcher":         nil,
		"existence only":                      {"GUARD-TS-EXISTENCE-ONLY"},
		"swallowed error path":                {"GUARD-TS-CATCH-ONLY"},
		"floating async assertion":            {"GUARD-TS-FLOATING-ASSERT"},
		"conditional assertion":               {"GUARD-TS-CONDITIONAL-ASSERT"},
		"asserts the mock it just configured": {"GUARD-TS-SELF-MOCK"},
		"focused test left behind":            nil,
		"suppressed empty test":               nil,
		"parameterised %i":                    nil,
		"template literal name":               nil,
	}

	for name, expected := range expectedFindings {
		actual := unitFindings[name]
		if len(actual) != len(expected) {
			t.Errorf("unit %q expected findings %v, got %v", name, expected, actual)
			continue
		}
		for i := range expected {
			if actual[i] != expected[i] {
				t.Errorf("unit %q expected finding %s, got %s", name, expected[i], actual[i])
			}
		}
	}
}

func TestOrdersControllerSpecProbe(t *testing.T) {
	content, err := os.ReadFile("testdata/orders.controller.spec.ts")
	if err != nil {
		t.Fatalf("read orders.controller.spec.ts: %v", err)
	}

	adapter := ts.NewAdapter()
	units, err := adapter.LocateTests(content, "testdata/orders.controller.spec.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}

	// File-level GUARD-NEST-02
	dbChecker := typescript.NewNestUnmockedDbModuleRule()
	fileViolations := dbChecker.EvaluateFile("testdata/orders.controller.spec.ts", string(content), units)
	if len(fileViolations) != 1 {
		t.Fatalf("expected 1 GUARD-NEST-02 finding, got %d", len(fileViolations))
	}
	if fileViolations[0].RuleID != "GUARD-NEST-02" || fileViolations[0].LineNumber != 12 {
		t.Errorf("expected GUARD-NEST-02 at line 12, got %s at line %d", fileViolations[0].RuleID, fileViolations[0].LineNumber)
	}

	// Unit-level GUARD-NEST-01
	echoChecker := typescript.NewNestControllerEchoRule()
	var echoViolations []models.Violation
	for _, u := range units {
		echoViolations = append(echoViolations, echoChecker.Evaluate(u)...)
	}
	if len(echoViolations) != 2 {
		t.Fatalf("expected 2 GUARD-NEST-01 findings, got %d", len(echoViolations))
	}
	if echoViolations[0].RuleID != "GUARD-NEST-01" || echoViolations[0].LineNumber != 19 {
		t.Errorf("expected GUARD-NEST-01 at line 19, got %s at line %d", echoViolations[0].RuleID, echoViolations[0].LineNumber)
	}
	if echoViolations[1].RuleID != "GUARD-NEST-01" || echoViolations[1].LineNumber != 26 {
		t.Errorf("expected GUARD-NEST-01 at line 26, got %s at line %d", echoViolations[1].RuleID, echoViolations[1].LineNumber)
	}
}

func TestPrecisionProbeNoFindings(t *testing.T) {
	content, err := os.ReadFile("testdata/precision.test.tsx")
	if err != nil {
		t.Fatalf("read precision.test.tsx: %v", err)
	}

	adapter := ts.NewAdapter()
	units, err := adapter.LocateTests(content, "testdata/precision.test.tsx")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}

	if len(units) != 19 {
		t.Fatalf("expected 19 units, got %d", len(units))
	}

	// Verify JSX unit assertion count
	foundJsxUnit := false
	for _, u := range units {
		if u.Name == "jsx text with an apostrophe before the next test" {
			foundJsxUnit = true
			if len(u.Assertions) != 1 {
				t.Errorf("expected 1 assertion for jsx text unit, got %d: %v", len(u.Assertions), u.Assertions)
			}
		}
	}
	if !foundJsxUnit {
		t.Errorf("did not find 'jsx text with an apostrophe before the next test' unit")
	}

	// All unit-level rules
	unitRules := []struct {
		name string
		eval func(parser.TestUnit) []models.Violation
	}{
		{"GUARD-NEST-01", typescript.NewNestControllerEchoRule().Evaluate},
		{"GUARD-TS-01", typescript.NewSnapshotOnlyRule().Evaluate},
		{"GUARD-TS-FLOATING-ASSERT", typescript.NewFloatingAssertRule().Evaluate},
		{"GUARD-TS-CATCH-ONLY", typescript.NewCatchOnlyRule().Evaluate},
		{"GUARD-TS-CONDITIONAL-ASSERT", typescript.NewConditionalAssertRule().Evaluate},
		{"GUARD-TS-EXISTENCE-ONLY", typescript.NewExistenceOnlyRule().Evaluate},
		{"GUARD-TS-SELF-MOCK", typescript.NewSelfMockRule().Evaluate},
	}

	var allViolations []models.Violation
	for _, u := range units {
		for _, r := range unitRules {
			v := r.eval(u)
			if len(v) > 0 {
				t.Errorf("unexpected violation from %s on correct unit %q: %+v", r.name, u.Name, v)
				allViolations = append(allViolations, v...)
			}
		}
	}

	// File-level rules
	dbRule := typescript.NewNestUnmockedDbModuleRule()
	allViolations = append(allViolations, dbRule.EvaluateFile("testdata/precision.test.tsx", string(content), units)...)

	mockedSutRule := typescript.NewMockedSutRule()
	allViolations = append(allViolations, mockedSutRule.EvaluateFile("testdata/precision.test.tsx", string(content), units)...)

	sleepRule := typescript.NewReactSleepRule()
	allViolations = append(allViolations, sleepRule.EvaluateFile(units, string(content))...)

	if len(allViolations) != 0 {
		t.Fatalf("expected 0 findings on precision probe, got %d: %+v", len(allViolations), allViolations)
	}
}

func TestJsxApostropheRuleIntegration(t *testing.T) {
	content, err := os.ReadFile("testdata/jsx_apostrophe.test.tsx")
	if err != nil {
		t.Fatalf("read jsx_apostrophe.test.tsx: %v", err)
	}

	adapter := ts.NewAdapter()
	units, err := adapter.LocateTests(content, "testdata/jsx_apostrophe.test.tsx")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}

	if len(units) != 3 {
		t.Fatalf("expected 3 units, got %d", len(units))
	}

	if units[0].Name != "renders the signup prompt without asserting" || len(units[0].Assertions) != 0 {
		t.Errorf("unit[0] expected 0 assertions, got %d: %v", len(units[0].Assertions), units[0].Assertions)
	}
	if units[1].Name != "asserts the heading" || len(units[1].Assertions) != 1 {
		t.Errorf("unit[1] expected 1 assertion, got %d: %v", len(units[1].Assertions), units[1].Assertions)
	}
	if units[2].Name != "asserts the button" || len(units[2].Assertions) != 1 {
		t.Errorf("unit[2] expected 1 assertion, got %d: %v", len(units[2].Assertions), units[2].Assertions)
	}
}

func TestReactArbitrarySleepRule(t *testing.T) {
	unit := parser.TestUnit{
		Name:      "renders user details",
		FilePath:  "components/UserProfile.test.tsx",
		StartLine: 35,
		Kind:      "unit",
		RawBody:   "render(<UserProfile />);\nawait new Promise((r) => setTimeout(r, 1000));\nexpect(screen.getByText('User')).toBeInTheDocument();",
	}

	checker := typescript.NewReactSleepRule()
	violations := checker.EvaluateFile([]parser.TestUnit{unit}, unit.RawBody)

	if len(violations) != 1 {
		t.Fatalf("expected 1 arbitrary sleep violation, got %d", len(violations))
	}
	if violations[0].RuleID != "GUARD-REACT-02" {
		t.Errorf("expected GUARD-REACT-02, got %s", violations[0].RuleID)
	}
	if violations[0].Severity != models.SeverityWarning {
		t.Errorf("expected Warning severity, got %s", violations[0].Severity)
	}
	if !containsWord(violations[0].Message, "setTimeout called with delay '1000'") {
		t.Errorf("expected message to mention delay 1000, got %s", violations[0].Message)
	}
}

func TestReactSleepRule_EvaluateFile(t *testing.T) {
	tests := []struct {
		name               string
		fileSrc            string
		units              []parser.TestUnit
		expectedViolations int
	}{
		{
			name: "single unit with positive setTimeout delay",
			fileSrc: `it('sleeps', async () => {
				await new Promise(r => setTimeout(r, 1000));
				expect(true).toBe(true);
			});`,
			units: []parser.TestUnit{
				{
					Name:      "sleeps",
					FilePath:  "sleep.test.ts",
					StartLine: 1,
					Kind:      "unit",
					RawBody: `it('sleeps', async () => {
				await new Promise(r => setTimeout(r, 1000));
				expect(true).toBe(true);
			});`,
				},
			},
			expectedViolations: 1,
		},
		{
			name: "setTimeout with 0 delay is ignored (event loop tick)",
			fileSrc: `it('ticks', async () => {
				await new Promise(r => setTimeout(r, 0));
				expect(true).toBe(true);
			});`,
			units: []parser.TestUnit{
				{
					Name:      "ticks",
					FilePath:  "tick.test.ts",
					StartLine: 1,
					Kind:      "unit",
					RawBody: `it('ticks', async () => {
				await new Promise(r => setTimeout(r, 0));
				expect(true).toBe(true);
			});`,
				},
			},
			expectedViolations: 0,
		},
		{
			name: "file using jest.useFakeTimers() is ignored",
			fileSrc: `jest.useFakeTimers();
			it('fakes', async () => {
				setTimeout(() => {}, 5000);
				expect(true).toBe(true);
			});`,
			units: []parser.TestUnit{
				{
					Name:      "fakes",
					FilePath:  "fake.test.ts",
					StartLine: 2,
					Kind:      "unit",
					RawBody: `it('fakes', async () => {
				setTimeout(() => {}, 5000);
				expect(true).toBe(true);
			});`,
				},
			},
			expectedViolations: 0,
		},
		{
			name: "setTimeout inside mock implementation is ignored",
			fileSrc: `it('mocks delay', () => {
				const mock = jest.fn().mockImplementation(() => {
					setTimeout(() => {}, 500);
				});
				expect(true).toBe(true);
			});`,
			units: []parser.TestUnit{
				{
					Name:      "mocks delay",
					FilePath:  "mock.test.ts",
					StartLine: 1,
					Kind:      "unit",
					RawBody: `it('mocks delay', () => {
				const mock = jest.fn().mockImplementation(() => {
					setTimeout(() => {}, 500);
				});
				expect(true).toBe(true);
			});`,
				},
			},
			expectedViolations: 0,
		},
		{
			name: "setTimeout inside class definition is ignored",
			fileSrc: `it('class timer', () => {
				class FakeService {
					delay() {
						setTimeout(() => {}, 300);
					}
				}
				expect(true).toBe(true);
			});`,
			units: []parser.TestUnit{
				{
					Name:      "class timer",
					FilePath:  "class.test.ts",
					StartLine: 1,
					Kind:      "unit",
					RawBody: `it('class timer', () => {
				class FakeService {
					delay() {
						setTimeout(() => {}, 300);
					}
				}
				expect(true).toBe(true);
			});`,
				},
			},
			expectedViolations: 0,
		},
	}

	checker := typescript.NewReactSleepRule()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			violations := checker.EvaluateFile(tc.units, tc.fileSrc)
			if len(violations) != tc.expectedViolations {
				t.Fatalf("expected %d violations, got %d", tc.expectedViolations, len(violations))
			}
		})
	}
}

func containsWord(s, substr string) bool {
	return strings.Contains(s, substr)
}

// TestConditionalAssertBranchTotality pins branch-exhaustiveness handling: a
// conditional only hides an assertion when some reachable path asserts nothing.
func TestConditionalAssertBranchTotality(t *testing.T) {
	checker := typescript.NewConditionalAssertRule()

	tests := []struct {
		name     string
		body     string
		expected int
		line     int
	}{
		{
			name: "exhaustive if else both assert",
			body: `
    const result = parse(input);
    if (result.ok) {
      expect(result.value).toEqual(42);
    } else {
      expect(result.error.code).toBe('INVALID');
    }
`,
			expected: 0,
		},
		{
			name: "if else if else chain all assert",
			body: `
    const n = classify(input);
    if (n === 1) {
      expect(one(n)).toBe('one');
    } else if (n === 2) {
      expect(two(n)).toBe('two');
    } else {
      expect(other(n)).toBe('other');
    }
`,
			expected: 0,
		},
		{
			name: "switch with default every clause asserts",
			body: `
    switch (kind) {
      case 'a':
        expect(handle('a')).toBe(1);
        break;
      case 'b':
        expect(handle('b')).toBe(2);
        break;
      default:
        expect(handle('other')).toBe(0);
    }
`,
			expected: 0,
		},
		{
			name: "ternary with both branches asserting",
			body: `
    const label = ok ? expect(make('a')).toBe('a') : expect(make('b')).toBe('b');
`,
			expected: 0,
		},
		{
			name: "if else where else asserts nothing",
			body: `
    const r = parse('x');
    if (r) {
      expect(r.kind).toBe('x');
    } else {
      recordMissing('x');
    }
`,
			expected: 1,
			line:     7,
		},
		{
			name: "switch without default",
			body: `
    switch (kind) {
      case 'a':
        expect(handle('a')).toBe(1);
        break;
      case 'b':
        expect(handle('b')).toBe(2);
    }
`,
			expected: 1,
			line:     6,
		},
		{
			name: "ternary asserting one branch only",
			body: `
    const r = parse('x');
    r ? expect(r.kind).toBe('x') : undefined;
`,
			expected: 1,
			line:     7,
		},
		{
			name: "short circuit guarded assertion",
			body: `
    const r = parse('x');
    r && expect(r.kind).toBe('x');
`,
			expected: 1,
			line:     7,
		},
		{
			name: "single if without else",
			body: `
    const r = parse('x');
    if (r) {
      expect(r.kind).toBe('x');
    }
`,
			expected: 1,
			line:     7,
		},
		{
			name: "if else where else throws",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      throw new Error('expected ok');
    }
`,
			expected: 0,
		},
		{
			name: "if else where else calls fail",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      fail('expected ok');
    }
`,
			expected: 0,
		},
		{
			name: "if else where else calls expect.fail",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      expect.fail('expected ok');
    }
`,
			expected: 0,
		},
		{
			name: "if else where else calls assert.fail",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      assert.fail('expected ok');
    }
`,
			expected: 0,
		},
		{
			name: "if else where else calls expect.unreachable",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      expect.unreachable('expected ok');
    }
`,
			expected: 0,
		},
		{
			name: "switch default throws",
			body: `
    switch (kind) {
      case 'a':
        expect(handle('a')).toBe(1);
        break;
      case 'b':
        expect(handle('b')).toBe(2);
        break;
      default:
        throw new Error('unexpected kind');
    }
`,
			expected: 0,
		},
		{
			name: "ternary arms assert or fail",
			body: `
    const r = parse('x');
    r.ok ? expect(r.value).toBe('x') : fail('expected ok');
`,
			expected: 0,
		},
		{
			name: "nested conditional throw stays partial",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      if (r.retry) {
        throw new Error('retry');
      }
    }
`,
			expected: 1,
			line:     7,
		},
		{
			name: "nested exhaustive failure branches are total",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      if (r.kind === 'a') {
        throw new Error('kind a');
      } else {
        throw new Error('kind b');
      }
    }
`,
			expected: 0,
		},
		{
			name: "nested if with one failing path stays partial",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      if (r.kind === 'a') {
        throw new Error('kind a');
      } else {
        recordMissing(r);
      }
    }
`,
			expected: 1,
			line:     7,
		},
		{
			name: "throw inside try block stays partial",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      try {
        throw new Error('boom');
      } catch (e) {}
    }
`,
			expected: 1,
			line:     7,
		},
		{
			name: "fail inside call argument stays partial",
			body: `
    const r = parse('x');
    if (r.ok) {
      expect(r.value).toBe('x');
    } else {
      [1].some((n) => fail(n));
    }
`,
			expected: 1,
			line:     7,
		},
		{
			name: "ternary without semicolons leaves the next check alone",
			body: `
    const tail = trailingSlash ? '/' : ''
    expect(link(tail)).toBe('/a/')
`,
			expected: 0,
		},
		{
			name: "ternary operators on their own lines leave the next check alone",
			body: `
    const tail = trailingSlash
      ? '/'
      : ''
    expect(link(tail)).toBe('/a/')
`,
			expected: 0,
		},
		{
			name: "ternary argument before a callback leaves its checks alone",
			body: `
    run(fast ? 1 : 2, () => { expect(x).toBe(1) })
`,
			expected: 0,
		},
		{
			name: "ternary with one arm asserting and a following statement",
			body: `
    const r = flag ? expect(a()).toBe(1) : undefined
    record(r)
`,
			expected: 1,
			line:     6,
		},
		{
			name: "an assertion only in the arm behind the colon",
			body: `
    const r = flag ? undefined : expect(b()).toBe(2)
    record(r)
`,
			expected: 1,
			line:     6,
		},
		{
			name: "ternary with both arms asserting and no semicolon",
			body: `
    const r = flag ? expect(a()).toBe(1) : expect(b()).toBe(2)
`,
			expected: 0,
		},
		{
			name: "ternary arm ending in a type annotation",
			body: `
    const v = cond ? a : b as Foo<Bar>
    expect(v).toBe(1)
`,
			expected: 0,
		},
		{
			name: "ternary arm ending in a nested type annotation",
			body: `
    const v = cond ? a : b as Foo<Bar<Baz>>
    expect(v).toBe(1)
`,
			expected: 0,
		},
		{
			name: "ternary arm ending in an arrow body of a type",
			body: `
    const pick = flag ? () => one : () => two as Foo<Bar>
    expect(pick()()).toBe(1)
`,
			expected: 0,
		},
		{
			name: "type after a comparison in the same ternary",
			body: `
    const v = flag ? i < 3 : b as Foo<Bar>
    expect(v).toBe(1)
`,
			expected: 0,
		},
		{
			name: "comparison over two lines stays one expression",
			body: `
    const r = flag ? expect(a >
      b).toBe(true) : undefined
    record(r)
`,
			expected: 1,
			line:     6,
		},
		{
			name: "multi-line ternary leaves a following if check on its line",
			body: `
    const x = flag
      ? a
      : b
    if (x) {
      expect(x).toBe('a')
    }
`,
			expected: 1,
			line:     9,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unit := parser.TestUnit{
				Name:      tc.name,
				FilePath:  "conditional.test.ts",
				StartLine: 5,
				RawBody:   tc.body,
			}
			violations := checker.Evaluate(unit)
			if len(violations) != tc.expected {
				t.Fatalf("expected %d violations, got %d: %+v", tc.expected, len(violations), violations)
			}
			for _, v := range violations {
				if v.RuleID != "GUARD-TS-CONDITIONAL-ASSERT" || v.Severity != models.SeverityWarning {
					t.Errorf("unexpected violation identity: %s %s", v.RuleID, v.Severity)
				}
				if v.LineNumber != tc.line {
					t.Errorf("expected line %d, got %d", tc.line, v.LineNumber)
				}
			}
		})
	}
}

// TestSelfMockRuleTokenAccuracy pins that comment text, string literals and
// shadowed parameters never count as a direct invocation of a mock.
func TestSelfMockRuleTokenAccuracy(t *testing.T) {
	checker := typescript.NewSelfMockRule()

	tests := []struct {
		name     string
		body     string
		expected int
	}{
		{
			name: "commented invocation is not a call",
			body: `
    const callback = vi.fn();
    // callback();
    emitter.subscribe(callback);
    emitter.emit('ready');
    expect(callback).toHaveBeenCalledWith('ready');
`,
			expected: 0,
		},
		{
			name: "quoted invocation is not a call",
			body: `
    const callback = vi.fn();
    const documentation = 'callback()';
    emitter.subscribe(callback);
    emitter.emit(documentation);
    expect(callback).toHaveBeenCalledWith(documentation);
`,
			expected: 0,
		},
		{
			name: "shadowed parameter is not the mock",
			body: `
    const callback = vi.fn();
    function invokeTwice(callback) {
      callback();
    }
    emitter.subscribe(callback);
    expect(callback).toHaveBeenCalledTimes(1);
`,
			expected: 0,
		},
		{
			name: "mock invoked only by the system under test",
			body: `
    const callback = vi.fn();
    const emitter = new Emitter(callback);
    emitter.emit('ready');
    expect(callback).toHaveBeenCalledWith('ready');
`,
			expected: 0,
		},
		{
			name: "direct invocation then call verification",
			body: `
    const save = jest.fn();
    save('x');
    expect(save).toHaveBeenCalledWith('x');
`,
			expected: 1,
		},
		{
			name: "assigned result of a direct mock call",
			body: `
    const compute = vi.fn(() => 42);
    const result = compute();
    expect(result).toBe(42);
`,
			expected: 1,
		},
		{
			// The adapter's RawBody includes the test callback wrapper.
			name: "direct invocation inside the callback wrapper",
			body: `() => {
    const save = jest.fn();
    save('x');
    expect(save).toHaveBeenCalledWith('x');
  }`,
			expected: 1,
		},
		{
			name: "object property mock called in the assertion",
			body: `
    const repo = { find: jest.fn().mockReturnValue(42) };
    expect(repo.find()).toBe(42);
`,
			expected: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unit := parser.TestUnit{
				Name:      tc.name,
				FilePath:  "selfmock.test.ts",
				StartLine: 4,
				RawBody:   tc.body,
			}
			violations := checker.Evaluate(unit)
			if len(violations) != tc.expected {
				t.Fatalf("expected %d violations, got %d: %+v", tc.expected, len(violations), violations)
			}
			for _, v := range violations {
				if v.RuleID != "GUARD-TS-SELF-MOCK" || v.Severity != models.SeverityWarning {
					t.Errorf("unexpected violation identity: %s %s", v.RuleID, v.Severity)
				}
				if v.LineNumber != 4 {
					t.Errorf("expected line 4, got %d", v.LineNumber)
				}
			}
		})
	}
}

// TestSelfMockRuleConciseCallbackAttribution pins that a mock invoked from a
// concise arrow callback body belongs to the component or system under test,
// never to the test scope, while genuine direct invocations on either side of
// the callback stay attributable. Span bounding is exercised through nested,
// parenthesized, comma-sequence, and ASI-separated forms so a fix cannot
// simply ignore every test that contains an arrow.
func TestSelfMockRuleConciseCallbackAttribution(t *testing.T) {
	checker := typescript.NewSelfMockRule()

	tests := []struct {
		name     string
		body     string
		expected int
	}{
		{
			name: "vue computed callback invocation",
			body: `
    const spy = jest.fn();
    const total = computed(() => spy());
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "vue effect callback invocation",
			body: `
    const spy = jest.fn();
    effect(() => spy());
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "nested call inside concise callback",
			body: `
    const spy = jest.fn();
    onMounted(() => wrap(spy()));
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "parenthesized concise expression",
			body: `
    const spy = jest.fn();
    onMounted(() => (spy()));
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "comma sequence concise expression",
			body: `
    const spy = jest.fn();
    onMounted(() => (0, spy()));
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "nested concise arrow callback",
			body: `
    const spy = jest.fn();
    onMounted(() => schedule(() => spy()));
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "object property mock inside concise callback",
			body: `
    const repo = { find: jest.fn() };
    onMounted(() => repo.find());
    expect(repo.find).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "braced callback invocation still ignored",
			body: `
    const spy = jest.fn();
    watch(() => { spy(); });
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "nested braced callback invocation still ignored",
			body: `
    const spy = jest.fn();
    watch(() => { schedule(() => { spy(); }); });
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "binary operator continuation across line break",
			body: `
    const spy = jest.fn();
    const callback = () => 1 +
      spy();
    consume(callback);
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "call result invocation is not a concise IIFE",
			body: `
    const spy = jest.fn();
    register(() => spy())();
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "nested function type direct initializer",
			body: `
    const spy = vi.fn();
    const cb: () => () => void = spy();
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "immediately invoked concise callback call",
			body: `
    const spy = vi.fn();
    (() => spy()).call(undefined);
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "immediately invoked concise callback apply",
			body: `
    const spy = vi.fn();
    (() => spy()).apply(undefined, []);
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "immediately invoked concise callback optional call",
			body: `
    const spy = vi.fn();
    (() => spy())?.();
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "immediately invoked nested grouped concise callback",
			body: `
    const spy = vi.fn();
    (((() => spy())))();
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "deferred callback unary not continues across line break",
			body: `
    const spy = vi.fn();
    const callback = () => !
      spy();
    consume(callback);
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "deferred callback typeof continues across line break",
			body: `
    const spy = vi.fn();
    const callback = () => typeof
      spy();
    consume(callback);
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "deferred callback void continues across line break",
			body: `
    const spy = vi.fn();
    const callback = () => void
      spy();
    consume(callback);
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "deferred callback bitwise not continues across line break",
			body: `
    const spy = vi.fn();
    const callback = () => ~
      spy();
    consume(callback);
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "deferred callback await continues across line break",
			body: `
    const spy = vi.fn();
    const callback = async () => await
      spy();
    consume(callback);
    expect(spy).toHaveBeenCalled();
`,
			expected: 0,
		},
		{
			name: "direct call after ASI prefix not expression",
			body: `
    const spy = vi.fn()
    const callback = () => 0
    !spy()
    expect(spy).toHaveBeenCalled()
`,
			expected: 1,
		},
		{
			name: "direct call after ASI typeof expression",
			body: `
    const spy = vi.fn()
    const callback = () => 0
    typeof spy()
    expect(spy).toHaveBeenCalled()
`,
			expected: 1,
		},
		{
			name: "direct call after ASI void expression",
			body: `
    const spy = vi.fn()
    const callback = () => 0
    void spy()
    expect(spy).toHaveBeenCalled()
`,
			expected: 1,
		},
		{
			name: "typed initializer is not a deferred body",
			body: `
    const spy = vi.fn();
    const callback: () => void = spy();
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "immediately invoked concise callback",
			body: `
    const spy = vi.fn();
    ;(() => spy())();
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "direct call before concise callback",
			body: `
    const spy = jest.fn();
    spy();
    onMounted(() => spy());
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "direct call after concise callback",
			body: `
    const spy = jest.fn();
    onMounted(() => spy());
    spy();
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "direct call after ASI newline boundary",
			body: `
    const spy = jest.fn()
    onMounted(() => spy())
    spy()
    expect(spy).toHaveBeenCalled()
`,
			expected: 1,
		},
		{
			name: "direct call after standalone concise arrow ASI boundary",
			body: `
    const spy = jest.fn()
    const handler = () => spy()
    spy()
    expect(spy).toHaveBeenCalled()
`,
			expected: 1,
		},
		{
			name: "direct argument before callback",
			body: `
    const spy = jest.fn();
    register(spy(), () => spy());
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "direct argument after callback",
			body: `
    const spy = jest.fn();
    register(() => spy(), spy());
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "direct call after comma arguments then ASI newline",
			body: `
    const spy = jest.fn()
    register(() => spy(), spy())
    spy()
    expect(spy).toHaveBeenCalled()
`,
			expected: 1,
		},
		{
			name: "direct call in object literal argument",
			body: `
    const spy = jest.fn();
    register(() => spy(), { onDone: spy() });
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
		{
			name: "direct call before braced callback",
			body: `
    const spy = jest.fn();
    spy();
    watch(() => { spy(); });
    expect(spy).toHaveBeenCalled();
`,
			expected: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unit := parser.TestUnit{
				Name:      tc.name,
				FilePath:  "selfmock-callback.test.ts",
				StartLine: 4,
				RawBody:   tc.body,
			}
			violations := checker.Evaluate(unit)
			if len(violations) != tc.expected {
				t.Fatalf("expected %d violations, got %d: %+v", tc.expected, len(violations), violations)
			}
			for _, v := range violations {
				if v.RuleID != "GUARD-TS-SELF-MOCK" || v.Severity != models.SeverityWarning {
					t.Errorf("unexpected violation identity: %s %s", v.RuleID, v.Severity)
				}
				if v.LineNumber != 4 {
					t.Errorf("expected line 4, got %d", v.LineNumber)
				}
			}
		})
	}
}

// TestRawBodyLineAttribution pins that statement-level diagnostics count lines
// from the first byte of RawBody. A declaration whose title or callback wrapper
// spans several lines shifts RawBody's origin below the declaration line, so
// using StartLine would misattribute every finding above its real line and
// break line-scoped 'testguard:ignore' comments; whole-test findings stay on
// the declaration line.
func TestRawBodyLineAttribution(t *testing.T) {
	// The declaration occupies lines 10-13 (multi-line title and callback
	// wrapper), so the first RawBody byte sits on line 14.
	meta := map[string]string{"body_start_line": "14"}

	conditional := parser.TestUnit{
		Name:      "multi-line titled conditional",
		FilePath:  "attribution.test.ts",
		StartLine: 10,
		Meta:      meta,
		RawBody: `
    const r = parse('x');
    if (r) {
      expect(r.kind).toBe('x');
    }
`,
	}
	violations := typescript.NewConditionalAssertRule().Evaluate(conditional)
	if len(violations) != 1 {
		t.Fatalf("expected 1 conditional assertion violation, got %d: %+v", len(violations), violations)
	}
	if violations[0].RuleID != "GUARD-TS-CONDITIONAL-ASSERT" || violations[0].LineNumber != 16 {
		t.Fatalf("expected GUARD-TS-CONDITIONAL-ASSERT at line 16, got %s at %d", violations[0].RuleID, violations[0].LineNumber)
	}

	floating := parser.TestUnit{
		Name:      "multi-line titled floating assertion",
		FilePath:  "attribution.test.ts",
		StartLine: 10,
		Meta:      meta,
		RawBody: `
    expect(load('x')).resolves.toBe(1);
`,
	}
	violations = typescript.NewFloatingAssertRule().Evaluate(floating)
	if len(violations) != 1 {
		t.Fatalf("expected 1 floating assertion violation, got %d: %+v", len(violations), violations)
	}
	if violations[0].RuleID != "GUARD-TS-FLOATING-ASSERT" || violations[0].LineNumber != 15 {
		t.Fatalf("expected GUARD-TS-FLOATING-ASSERT at line 15, got %s at %d", violations[0].RuleID, violations[0].LineNumber)
	}

	catchOnly := parser.TestUnit{
		Name:      "multi-line titled catch-only assertions",
		FilePath:  "attribution.test.ts",
		StartLine: 10,
		Meta:      meta,
		RawBody: `
    try {
      await load('x');
    } catch (e) {
      expect(e).toBeDefined();
    }
`,
	}
	violations = typescript.NewCatchOnlyRule().Evaluate(catchOnly)
	if len(violations) != 1 {
		t.Fatalf("expected 1 catch-only violation, got %d: %+v", len(violations), violations)
	}
	if violations[0].RuleID != "GUARD-TS-CATCH-ONLY" || violations[0].LineNumber != 15 {
		t.Fatalf("expected GUARD-TS-CATCH-ONLY at line 15, got %s at %d", violations[0].RuleID, violations[0].LineNumber)
	}

	sleep := parser.TestUnit{
		Name:      "multi-line titled fixed sleep",
		FilePath:  "attribution.test.tsx",
		StartLine: 10,
		Kind:      "unit",
		Meta:      meta,
		RawBody: `
    await new Promise((r) => setTimeout(r, 1000));
`,
	}
	violations = typescript.NewReactSleepRule().EvaluateFile([]parser.TestUnit{sleep}, sleep.RawBody)
	if len(violations) != 1 {
		t.Fatalf("expected 1 arbitrary sleep violation, got %d: %+v", len(violations), violations)
	}
	if violations[0].RuleID != "GUARD-REACT-02" || violations[0].LineNumber != 15 {
		t.Fatalf("expected GUARD-REACT-02 at line 15, got %s at %d", violations[0].RuleID, violations[0].LineNumber)
	}

	// Without the adapter fact the declaration line stays the origin, which is
	// the pre-existing behaviour every earlier fixture asserts.
	fallback := conditional
	fallback.Meta = nil
	violations = typescript.NewConditionalAssertRule().Evaluate(fallback)
	if len(violations) != 1 || violations[0].LineNumber != 12 {
		t.Fatalf("expected fallback origin to report line 12, got %+v", violations)
	}
}

// TestTrustBoundaryProbeNoFindings guards the parent's adversarial file: each
// test is correct, so every rule must stay silent.
func TestTrustBoundaryProbeNoFindings(t *testing.T) {
	content, err := os.ReadFile("testdata/trust_boundary.test.ts")
	if err != nil {
		t.Fatalf("read trust_boundary.test.ts: %v", err)
	}

	adapter := ts.NewAdapter()
	units, err := adapter.LocateTests(content, "testdata/trust_boundary.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	if len(units) != 3 {
		t.Fatalf("expected 3 units, got %d", len(units))
	}

	rules := []struct {
		name string
		eval func(parser.TestUnit) []models.Violation
	}{
		{"GUARD-NEST-01", typescript.NewNestControllerEchoRule().Evaluate},
		{"GUARD-TS-01", typescript.NewSnapshotOnlyRule().Evaluate},
		{"GUARD-TS-FLOATING-ASSERT", typescript.NewFloatingAssertRule().Evaluate},
		{"GUARD-TS-CATCH-ONLY", typescript.NewCatchOnlyRule().Evaluate},
		{"GUARD-TS-CONDITIONAL-ASSERT", typescript.NewConditionalAssertRule().Evaluate},
		{"GUARD-TS-EXISTENCE-ONLY", typescript.NewExistenceOnlyRule().Evaluate},
		{"GUARD-TS-SELF-MOCK", typescript.NewSelfMockRule().Evaluate},
	}

	for _, u := range units {
		for _, r := range rules {
			if v := r.eval(u); len(v) > 0 {
				t.Errorf("unexpected %s on correct unit %q: %+v", r.name, u.Name, v)
			}
		}
	}
}

// TestImportedChecksInRules checks that a unit whose file imports a check by
// name is read with that check credited, so the rules see it as an assertion.
func TestImportedChecksInRules(t *testing.T) {
	imported := map[string]string{"imported_checks": "strictEqual"}

	t.Run("an unconditional check behind an if", func(t *testing.T) {
		unit := parser.TestUnit{
			Name: "same value", FilePath: "checks.test.ts", StartLine: 4, Meta: imported,
			RawBody: `
    strictEqual(add(1, 2), 3);
    if (flag) {
      expect(flag).toBe(true);
    }
`,
		}
		if v := typescript.NewConditionalAssertRule().Evaluate(unit); len(v) != 0 {
			t.Fatalf("expected no conditional finding, got %+v", v)
		}
	})

	t.Run("existence alone is not existence only", func(t *testing.T) {
		unit := parser.TestUnit{
			Name: "defined and equal", FilePath: "checks.test.ts", StartLine: 9, Meta: imported,
			RawBody: `
    const r = add(1, 2);
    expect(r).toBeDefined();
    strictEqual(r, 3);
`,
		}
		if v := typescript.NewExistenceOnlyRule().Evaluate(unit); len(v) != 0 {
			t.Fatalf("expected no existence-only finding, got %+v", v)
		}
	})

	t.Run("an imported check only behind an if", func(t *testing.T) {
		unit := parser.TestUnit{
			Name: "conditional equality", FilePath: "checks.test.ts", StartLine: 14, Meta: imported,
			RawBody: `
    const r = add(1, 2);
    if (flag) {
      strictEqual(r, 3);
    }
`,
		}
		v := typescript.NewConditionalAssertRule().Evaluate(unit)
		if len(v) != 1 || v[0].RuleID != "GUARD-TS-CONDITIONAL-ASSERT" {
			t.Fatalf("expected one conditional finding, got %+v", v)
		}
	})
}

// locateUnit returns the single test of a source, with the parser facts the
// rules read from its unit.
func locateUnit(t *testing.T, src string) parser.TestUnit {
	t.Helper()
	units, err := ts.NewAdapter().LocateTests([]byte(src), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("got %d tests, want 1\nsource:\n%s", len(units), src)
	}
	return units[0]
}

// ruleCount runs one rule over the single test of a parsed source.
func ruleCount(t *testing.T, src string, evaluate func(parser.TestUnit) []models.Violation) int {
	t.Helper()
	return len(evaluate(locateUnit(t, src)))
}

// TestCatchOnlyAnnouncedPlan checks that a plan on the test object silences the
// catch-only rule, and that a test whose checks only report failures is left
// alone.
func TestCatchOnlyAnnouncedPlan(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"plan", "it('t', (t) => {\n  t.plan(1)\n  try { await f() } catch (e) { t.is(e.message, 'x') }\n})", 0},
		{"plan of zero", "it('t', (t) => {\n  t.plan(0)\n  try { await f() } catch (e) { t.is(e.message, 'x') }\n})", 1},
		{"plan of zero inside try", "it('t', (t) => {\n  try { f(); t.plan(0) } catch (e) { t.is(e.message, 'x') }\n})", 1},
		{"no plan", "it('t', (t) => {\n  try { await f() } catch (e) { t.is(e.message, 'x') }\n})", 1},
		{"fail", "it('t', (t) => {\n  try { await f() } catch (e) { t.fail(e) }\n})", 0},
		{"error", "it('t', (t) => {\n  try { await f() } catch (e) { t.error(e) }\n})", 0},
		{"ifError", "it('t', (t) => {\n  try { await f() } catch (e) { t.ifError(e) }\n})", 0},
		{"ifErr", "it('t', (t) => {\n  try { await f() } catch (e) { t.ifErr(e) }\n})", 0},
		{"one real check", "it('t', (t) => {\n  try { await f() } catch (e) { t.fail(e); t.is(e.message, 'x') }\n})", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleCount(t, tc.src, typescript.NewCatchOnlyRule().Evaluate); got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestConditionalAssertAnnouncedPlan checks the same silence for the
// conditional-assert rule.
func TestConditionalAssertAnnouncedPlan(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"plan", "it('t', (t) => {\n  t.plan(1)\n  if (r) { t.is(a, b) }\n})", 0},
		{"no plan", "it('t', (t) => {\n  if (r) { t.is(a, b) }\n})", 1},
		{"only failures", "it('t', (t) => {\n  if (r) { t.fail('bad') }\n})", 0},
		{"a plan inside a branch", "it('t', (t) => {\n  if (on) { t.plan(1); t.is(a, b) }\n})", 1},
		{"a plan of zero checks", "it('t', (t) => {\n  t.plan(0)\n  if (r) { t.is(a, b) }\n})", 1},
		{"a tspl call inside a branch", "it('t', (t) => {\n  if (on) { const p = tspl(t, { plan: 1 }); p.is(a, b) }\n})", 1},
		{"a plan in a typed function body", "it('t', function (t: Test): Promise<void> {\n  t.plan(1)\n  if (r) { t.is(a, b) }\n})", 0},
		{"a plan behind an if header", "it('t', (t) => {\n  if (p) t.plan(1)\n  if (q) { t.is(a, b) }\n})", 1},
		{"a plan behind an else", "it('t', (t) => {\n  if (q) { t.is(a, b) } else t.plan(1)\n})", 1},
		{"a plan in a bare block", "it('t', (t) => {\n  if (on) { { t.plan(1) } t.equal(f(), 1) }\n})", 1},
		{"a plan in a case block", "it('t', (t) => {\n  switch (x) { case 1: { t.plan(1); t.is(a, b) } }\n})", 1},
		{"a tspl plan of zero", "it('t', (t) => {\n  const p = tspl(t, { plan: 0 })\n  if (r) { p.is(a, b) }\n})", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleCount(t, tc.src, typescript.NewConditionalAssertRule().Evaluate); got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestConditionalAssertTypeChecks checks that a check the compiler makes is no
// conditional assertion, and that a plan in a sub-test's own body is a plan.
func TestConditionalAssertTypeChecks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"tstyche in a branch", "it('t', () => {\n  if (node.type === 'heading') { expect(node.children).type.toBe<A[]>() }\n})", 0},
		{"expectTypeOf in a branch", "it('t', () => {\n  if (on) { expectTypeOf(x).toEqualTypeOf<Foo>() }\n})", 0},
		{"a subject holding type members", "it('t', () => {\n  if (x) { expect(node.type.name).toBe('a') }\n})", 1},
		{"a type check silences the whole test", "it('t', () => {\n  expectTypeOf(x).toEqualTypeOf<Foo>()\n  if (on) { expect(x).toBe(1) }\n})", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleCount(t, tc.src, typescript.NewConditionalAssertRule().Evaluate); got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestConditionalAssertSubTestPlan checks that a plan written in a sub-test's
// body silences the rule for that sub-test.
func TestConditionalAssertSubTestPlan(t *testing.T) {
	src := "it('t', (t) => { t.test('s', (st) => { st.plan(1); if (on) { st.is(a, b) } }) })"
	units, err := ts.NewAdapter().LocateTests([]byte(src), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	var got int
	for _, unit := range units {
		got += len(typescript.NewConditionalAssertRule().Evaluate(unit))
	}
	if got != 0 {
		t.Fatalf("got %d findings, want 0 over %d tests\nsource:\n%s", got, len(units), src)
	}
}

// TestConditionalAssertBranchClosed checks that a branch which passes, or fails
// through done/reject, completes the condition.
func TestConditionalAssertBranchClosed(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"pass closes the else", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { t.pass() }\n})", 0},
		{"no else", "it('t', (t) => {\n  if (r) { t.is(a, b) }\n})", 1},
		{"done with an error", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { done(err) }\n})", 0},
		{"done without an argument", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { done() }\n})", 1},
		{"done of null", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { done(null) }\n})", 1},
		{"done of undefined", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { done(undefined) }\n})", 1},
		{"done of null with more arguments", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { done(null, 'x') }\n})", 1},
		{"reject with an error", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { reject(err) }\n})", 0},
		{"plain pass closes nothing", "it('t', (t) => {\n  if (r) { t.is(a, b) } else { pass() }\n})", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleCount(t, tc.src, typescript.NewConditionalAssertRule().Evaluate); got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestSnapshotOnlyObjectMatchers checks that a snapshot taken through the test
// object counts, while uvu's assert.snapshot stays a text comparison.
func TestSnapshotOnlyObjectMatchers(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"snapshot", "it('t', (t) => { t.snapshot(a, b) })", 1},
		{"matchSnapshot", "it('t', (t) => { t.matchSnapshot(a) })", 1},
		{"resolveMatchSnapshot", "it('t', (t) => { t.resolveMatchSnapshot(a) })", 1},
		{"fileSnapshot", "it('t', (t) => { t.fileSnapshot(a) })", 1},
		{"a value check", "it('t', (t) => { t.equal(a, b) })", 0},
		{"uvu assert.snapshot", "test('t', () => { assert.snapshot(a, b) })", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleCount(t, tc.src, typescript.NewSnapshotOnlyRule().Evaluate); got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestExistenceOnlyComparisons checks that a comparison as the whole first
// argument is a value check, not mere existence.
func TestExistenceOnlyComparisons(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"truthy", "it('t', (t) => { t.truthy(a) })", 1},
		{"ok with a comparison", "it('t', (t) => { t.ok(a === b) })", 0},
		{"ok with a member comparison", "it('t', (t) => { t.ok(x.length > 0) })", 0},
		{"ok with instanceof", "it('t', (t) => { t.ok(e instanceof Error) })", 0},
		{"ok with type arguments", "it('t', (t) => { t.ok(get<User>(x)) })", 1},
		{"ok with a comparison in a short circuit", "it('t', (t) => { t.ok(a || b === 1) })", 1},
		{"ok with a comparison behind and", "it('t', (t) => { t.ok(a && b > 0) })", 1},
		{"ok with a comparison in a ternary", "it('t', (t) => { t.ok(a ? b === 1 : c) })", 1},
		{"toBeTruthy with a comparison", "it('t', () => { expect(a === b).toBeTruthy() })", 0},
		{"toBeTruthy alone", "it('t', () => { expect(a).toBeTruthy() })", 1},
		{"toBeDefined alone", "it('t', () => { expect(a).toBeDefined() })", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ruleCount(t, tc.src, typescript.NewExistenceOnlyRule().Evaluate); got != tc.want {
				t.Fatalf("got %d findings, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}
