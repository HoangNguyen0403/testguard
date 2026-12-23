package clone_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/detectors/clone"
	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	"github.com/HoangNguyen0403/testguard/pkg/parser/golang"
)

func TestClone_DifferentScopeNoFinding(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "shows the panel",
		FilePath:  "panel.test.ts",
		Scope:     "when admin",
		StartLine: 6,
		RawBody:   "render(<Panel />); expect(screen.getByRole('button', { name: 'Delete' })).toBeVisible();",
	}
	test2 := parser.TestUnit{
		Name:      "shows the panel",
		FilePath:  "panel.test.ts",
		Scope:     "when owner",
		StartLine: 14,
		RawBody:   "render(<Panel />); expect(screen.getByRole('button', { name: 'Delete' })).toBeVisible();",
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})
	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for identical bodies in different scopes, got %d (%+v)", len(violations), violations)
	}
}

func TestClone_SameScopeWarning(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "shows the panel",
		FilePath:  "panel.test.ts",
		Scope:     "when admin",
		StartLine: 6,
		RawBody:   "render(<Panel />); expect(screen.getByRole('button', { name: 'Delete' })).toBeVisible();",
	}
	test2 := parser.TestUnit{
		Name:      "shows the panel duplicate",
		FilePath:  "panel.test.ts",
		Scope:     "when admin",
		StartLine: 14,
		RawBody:   "render(<Panel />); expect(screen.getByRole('button', { name: 'Delete' })).toBeVisible();",
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation for identical bodies in same scope, got %d", len(violations))
	}
	if violations[0].RuleID != "GUARD-UNIV-01" {
		t.Errorf("expected GUARD-UNIV-01, got %s", violations[0].RuleID)
	}
	if violations[0].Severity != models.SeverityWarning {
		t.Errorf("expected SeverityWarning for GUARD-UNIV-01, got %v", violations[0].Severity)
	}
}

func TestClone_TableMetadataControlsBodyDuplicates(t *testing.T) {
	base := parser.TestUnit{
		Name: "same body", FilePath: "table.test.ts", StartLine: 1,
		RawBody: "expect(value).toBeDefined();",
	}
	tests := []struct {
		name        string
		firstTable  string
		secondTable string
		want        int
	}{
		{"different tables", "([1])", "([2])", 0},
		{"same table", "([1])", "([1])", 1},
		{"table versus plain", "([1])", "", 0},
		{"two plain tests", "", "", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first, second := base, base
			first.StartLine, second.StartLine = 1, 2
			if tt.firstTable != "" {
				first.Meta = map[string]string{"table": tt.firstTable}
			}
			if tt.secondTable != "" {
				second.Meta = map[string]string{"table": tt.secondTable}
			}
			violations := clone.New().Check([]parser.TestUnit{first, second})
			if len(violations) != tt.want {
				t.Fatalf("found %d violations, want %d: %+v", len(violations), tt.want, violations)
			}
		})
	}
}

func TestClone_DifferingOnlyByLiteralsNoFinding(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "adds small numbers",
		FilePath:  "calc.test.ts",
		Scope:     "add boundaries",
		StartLine: 21,
		RawBody:   "expect(add(1, 2)).toBe(3);",
	}
	test2 := parser.TestUnit{
		Name:      "adds zero",
		FilePath:  "calc.test.ts",
		Scope:     "add boundaries",
		StartLine: 24,
		RawBody:   "expect(add(0, 0)).toBe(0);",
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})
	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for 2 units differing only by literals, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test1",
		FilePath:  "auth_test.dart",
		StartLine: 10,
		RawBody:   "expect(auth.login('foo', 'bar'), equals(true));",
	}

	test2 := parser.TestUnit{
		Name:      "test2",
		FilePath:  "auth_test.dart",
		StartLine: 25,
		RawBody:   "expect(auth.login('foo', 'bar'), equals(true));",
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})

	if len(violations) != 1 {
		t.Fatalf("expected 1 clone violation, got %d", len(violations))
	}

	if violations[0].RuleID != "GUARD-UNIV-01" {
		t.Errorf("expected GUARD-UNIV-01, got %s", violations[0].RuleID)
	}
	if violations[0].Severity != models.SeverityWarning {
		t.Errorf("expected SeverityWarning for GUARD-UNIV-01, got %v", violations[0].Severity)
	}
	if !strings.Contains(violations[0].Message, "identical execution tokens") {
		t.Errorf("expected identical execution tokens message, got: %s", violations[0].Message)
	}
}

func TestDetectExactClones_DistinctBoundaryValuesNoFinding(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_zero_boundary",
		FilePath:  "calc_test.go",
		StartLine: 10,
		RawBody:   "res := Calc(0); assert.Equal(t, 0, res);",
	}

	test2 := parser.TestUnit{
		Name:      "test_negative_boundary",
		FilePath:  "calc_test.go",
		StartLine: 20,
		RawBody:   "res := Calc(-1); assert.Equal(t, 0, res);",
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for distinct boundary values differing only in literals, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_WhitespaceInsideStringsNotExact(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_double_space",
		FilePath:  "format_test.go",
		StartLine: 10,
		RawBody:   `assert.Equal(t, "a  b", actual);`,
	}

	test2 := parser.TestUnit{
		Name:      "test_single_space",
		FilePath:  "format_test.go",
		StartLine: 20,
		RawBody:   `assert.Equal(t, "a b", actual);`,
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for 2 units differing only in string literals, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_CommentsDifferExact(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_comment_1",
		FilePath:  "math_test.dart",
		StartLine: 10,
		RawBody: `
		// Arrange and Act
		expect(calculator.add(10, 20), equals(30));
		`,
	}

	test2 := parser.TestUnit{
		Name:      "test_comment_2",
		FilePath:  "math_test.dart",
		StartLine: 25,
		RawBody: `
		/* Different comment style */
		expect(calculator.add(10, 20), equals(30));
		`,
	}

	detector := clone.New()
	violations := detector.Check([]parser.TestUnit{test1, test2})

	if len(violations) != 1 {
		t.Fatalf("expected 1 exact clone violation, got %d", len(violations))
	}
	if !strings.Contains(violations[0].Message, "identical execution tokens") {
		t.Errorf("expected identical execution tokens message, got: %s", violations[0].Message)
	}
}

func TestDetectExactClonesFromParsedGoTests(t *testing.T) {
	source := []byte(`package service

import "testing"

func TestAlpha(t *testing.T) {
	x := 42
	if x != 42 {
		t.Fatal("fail")
	}
}

func TestBeta(t *testing.T) {
	x := 42
	if x != 42 {
		t.Fatal("fail")
	}
}
`)
	adapter := golang.NewAdapter()
	units, err := adapter.LocateTests(source, "service_test.go")
	if err != nil {
		t.Fatalf("unexpected adapter error: %v", err)
	}
	if len(units) != 2 {
		t.Fatalf("expected 2 located Go tests, got %d", len(units))
	}

	detector := clone.New()
	violations := detector.Check(units)

	if len(violations) != 1 {
		t.Fatalf("expected 1 exact clone violation despite different test names, got %d (%+v)", len(violations), violations)
	}
	if violations[0].RuleID != "GUARD-UNIV-01" {
		t.Errorf("expected GUARD-UNIV-01, got %s", violations[0].RuleID)
	}
	if violations[0].Severity != models.SeverityWarning {
		t.Errorf("expected SeverityWarning for GUARD-UNIV-01, got %v", violations[0].Severity)
	}
	if !strings.Contains(violations[0].Message, "identical execution tokens") {
		t.Errorf("expected identical execution tokens, got: %s", violations[0].Message)
	}
}

func TestDetectExactClonesFromParsedGoTestsDistinctLiterals(t *testing.T) {
	source := []byte(`package service

import "testing"

func TestAlpha(t *testing.T) {
	x := 42
	if x != 42 {
		t.Fatal("fail")
	}
}

func TestBeta(t *testing.T) {
	x := 7
	if x != 7 {
		t.Fatal("fail")
	}
}
`)
	adapter := golang.NewAdapter()
	units, err := adapter.LocateTests(source, "service_test.go")
	if err != nil {
		t.Fatalf("unexpected adapter error: %v", err)
	}

	violations := clone.New().Check(units)
	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for distinct literals under AC4, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectStructuralRepetition(t *testing.T) {
	var tests []parser.TestUnit
	for i := 1; i <= 5; i++ {
		tests = append(tests, parser.TestUnit{
			Name:      "repetition_case",
			FilePath:  "pricing_test.go",
			StartLine: i * 10,
			RawBody:   fmt.Sprintf("var input = %d\nresult := Calc(input)\nexpected := %d\nassert.Equal(t, expected, result)", i*100, i*100),
		})
	}

	detector := clone.New()
	violations := detector.Check(tests)

	hasRepetition := false
	for _, v := range violations {
		if v.RuleID == "GUARD-UNIV-02" {
			hasRepetition = true
			if strings.Contains(v.Message, "AST structure") {
				t.Errorf("message should not claim AST structure: %s", v.Message)
			}
		}
	}

	if !hasRepetition {
		t.Errorf("expected GUARD-UNIV-02 to be triggered for 5 repetitive tests")
	}
}

func TestDetectExactClones_DartIncrementOperatorIdentity(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_prefix_increment",
		FilePath:  "counter_test.dart",
		StartLine: 10,
		RawBody:   "expect(a + ++b, equals(2));",
	}

	test2 := parser.TestUnit{
		Name:      "test_postfix_increment",
		FilePath:  "counter_test.dart",
		StartLine: 20,
		RawBody:   "expect(a++ + b, equals(2));",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("operator-distinct bodies must not be reported as clones, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_JavaScriptASINotExact(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_return_newline",
		FilePath:  "flow_test.js",
		StartLine: 10,
		RawBody:   "return\nvalue;",
	}

	test2 := parser.TestUnit{
		Name:      "test_return_inline",
		FilePath:  "flow_test.js",
		StartLine: 20,
		RawBody:   "return value;",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for ASI newline variants under AC4, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_SignedBoundarySpacingInsensitive(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_spaced_negative_boundary",
		FilePath:  "calc_test.go",
		StartLine: 10,
		RawBody:   "res := Calc(- 1); assert.Equal(t, 0, res);",
	}

	test2 := parser.TestUnit{
		Name:      "test_zero_boundary",
		FilePath:  "calc_test.go",
		StartLine: 20,
		RawBody:   "res := Calc(0); assert.Equal(t, 0, res);",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for literal sign spacing under AC4, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_RawAndEscapedLiteralsNotExact(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_raw_string",
		FilePath:  "literal_test.go",
		StartLine: 10,
		RawBody:   "assert.Equal(t, `line1\\nline2`, actual)",
	}

	test2 := parser.TestUnit{
		Name:      "test_escaped_string",
		FilePath:  "literal_test.go",
		StartLine: 20,
		RawBody:   "assert.Equal(t, \"line1\\nline2\", actual)",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for raw/escaped literal variants under AC4, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_GoCommentsDoNotChangeExactness(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_line_comment",
		FilePath:  "calc_test.go",
		StartLine: 10,
		RawBody:   "// arrange\nres := Calc(2)\nassert.Equal(t, 4, res)",
	}

	test2 := parser.TestUnit{
		Name:      "test_block_comment",
		FilePath:  "calc_test.go",
		StartLine: 20,
		RawBody:   "/* arrange */\nres := Calc(2)\nassert.Equal(t, 4, res)",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 1 {
		t.Fatalf("expected 1 exact clone violation, got %d (%+v)", len(violations), violations)
	}
	if violations[0].Severity != models.SeverityWarning {
		t.Errorf("expected SeverityWarning for GUARD-UNIV-01, got %v", violations[0].Severity)
	}
	if !strings.Contains(violations[0].Message, "identical execution tokens") {
		t.Errorf("comments must not change executable tokens, got: %s", violations[0].Message)
	}
}

func TestDetectExactClones_JavaScriptBlockCommentNewlineNotExact(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_return_comment_newline",
		FilePath:  "flow_test.js",
		StartLine: 10,
		RawBody:   "return /*\n*/ value;",
	}

	test2 := parser.TestUnit{
		Name:      "test_return_inline",
		FilePath:  "flow_test.js",
		StartLine: 20,
		RawBody:   "return value;",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for comment-carried newline variant under AC4, got %d (%+v)", len(violations), violations)
	}
}

func TestDetectExactClones_JavaScriptInlineBlockCommentStillExact(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_inline_comment",
		FilePath:  "flow_test.js",
		StartLine: 10,
		RawBody:   "return /* inline */ value;",
	}

	test2 := parser.TestUnit{
		Name:      "test_no_comment",
		FilePath:  "flow_test.js",
		StartLine: 20,
		RawBody:   "return value;",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 1 {
		t.Fatalf("expected 1 exact clone violation, got %d (%+v)", len(violations), violations)
	}
	if violations[0].Severity != models.SeverityWarning {
		t.Errorf("expected SeverityWarning for GUARD-UNIV-01, got %v", violations[0].Severity)
	}
	if !strings.Contains(violations[0].Message, "identical execution tokens") {
		t.Errorf("single-line comment without a line terminator must remain execution-identical, got: %s", violations[0].Message)
	}
}

func TestDetectExactClones_StructurallyDifferentControl(t *testing.T) {
	test1 := parser.TestUnit{
		Name:      "test_positive_path",
		FilePath:  "calc_test.go",
		StartLine: 10,
		RawBody:   "res := Calc(3)\nassert.Equal(t, 6, res)",
	}

	test2 := parser.TestUnit{
		Name:      "test_negative_path",
		FilePath:  "calc_test.go",
		StartLine: 20,
		RawBody:   "res := Calc(4)\nassert.NotEqual(t, 6, res)",
	}

	violations := clone.New().Check([]parser.TestUnit{test1, test2})

	if len(violations) != 0 {
		t.Errorf("structurally different bodies must not be reported as clones, got %d (%+v)", len(violations), violations)
	}
}

func TestCloneRouting_FiveByteIdenticalBodies(t *testing.T) {
	var tests []parser.TestUnit
	for i := 1; i <= 5; i++ {
		tests = append(tests, parser.TestUnit{
			Name:      fmt.Sprintf("test_%d", i),
			FilePath:  "pricing_test.go",
			StartLine: i * 10,
			RawBody:   "renderHeader(); expect(logo);",
		})
	}

	violations := clone.New().Check(tests)
	duplicateCount := 0
	repetitionCount := 0
	for _, v := range violations {
		if v.RuleID == "GUARD-UNIV-01" && strings.Contains(v.Message, "Duplicate test body") {
			duplicateCount++
		}
		if v.RuleID == "GUARD-UNIV-02" {
			repetitionCount++
		}
	}

	if duplicateCount != 4 {
		t.Errorf("expected 4 Duplicate test body violations, got %d", duplicateCount)
	}
	if repetitionCount != 0 {
		t.Errorf("expected 0 UNIV-02 repetition violations, got %d", repetitionCount)
	}
}

func TestCloneRouting_FourBodiesDifferingOnlyInStringLiteral(t *testing.T) {
	var tests []parser.TestUnit
	titles := []string{"apple", "banana", "cherry", "date"}
	for i, title := range titles {
		tests = append(tests, parser.TestUnit{
			Name:      fmt.Sprintf("test_%s", title),
			FilePath:  "fruit_test.go",
			StartLine: (i + 1) * 10,
			RawBody:   fmt.Sprintf("renderHeader(%q)\nconst header = getHeader()\nexpect(header).toBeVisible()\ncleanup()", title),
		})
	}

	violations := clone.New().Check(tests)
	univ02Count := 0
	for _, v := range violations {
		if v.RuleID == "GUARD-UNIV-02" {
			univ02Count++
			if v.LineNumber != 40 {
				t.Errorf("expected UNIV-02 on 4th test (line 40), got line %d", v.LineNumber)
			}
		}
	}

	if univ02Count != 1 {
		t.Errorf("expected 1 UNIV-02 violation on the 4th, got %d", univ02Count)
	}
}

func TestCloneRouting_TwoIdenticalPlusOneLiteralVariant(t *testing.T) {
	tests := []parser.TestUnit{
		{
			Name:      "test_a",
			FilePath:  "auth_test.go",
			StartLine: 10,
			RawBody:   `res := Login("admin", "secret"); assert.True(t, res);`,
		},
		{
			Name:      "test_b",
			FilePath:  "auth_test.go",
			StartLine: 20,
			RawBody:   `res := Login("admin", "secret"); assert.True(t, res);`,
		},
		{
			Name:      "test_c",
			FilePath:  "auth_test.go",
			StartLine: 30,
			RawBody:   `res := Login("guest", "secret"); assert.True(t, res);`,
		},
	}

	violations := clone.New().Check(tests)
	duplicateCount := 0
	similarCount := 0
	for _, v := range violations {
		if v.RuleID == "GUARD-UNIV-01" {
			if strings.Contains(v.Message, "Duplicate test body") {
				duplicateCount++
			} else if strings.Contains(v.Message, "Similar test structure") {
				similarCount++
			}
		}
	}

	if duplicateCount != 1 {
		t.Errorf("expected 1 Duplicate test body violation, got %d", duplicateCount)
	}
	if similarCount != 0 {
		t.Errorf("expected 0 Similar test structure violations under AC4, got %d", similarCount)
	}
	if len(violations) != 1 {
		t.Errorf("expected exactly 1 violation total under AC4, got %d", len(violations))
	}
}

func TestStructuralRepetition_ConciseValidatorBodiesExempt(t *testing.T) {
	samples := []string{
		"expect(isValidEmail('a@b.com'), isTrue);",
		"expect(isValidEmail('bad'), isFalse);",
		"expect(emailPattern.hasMatch('a@b.com'), isTrue);",
		"expect(emailPattern.hasMatch('bad'), isFalse);",
	}
	var tests []parser.TestUnit
	for i, body := range samples {
		tests = append(tests, parser.TestUnit{
			Name:      fmt.Sprintf("validator_case_%d", i),
			FilePath:  "email_validator_test.dart",
			StartLine: (i + 1) * 10,
			RawBody:   body,
		})
	}

	for _, v := range clone.New().Check(tests) {
		if v.RuleID == "GUARD-UNIV-02" {
			t.Fatalf("concise one-line validator tests must not trigger GUARD-UNIV-02: %+v", v)
		}
	}
}
