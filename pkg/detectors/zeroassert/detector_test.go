package zeroassert_test

import (
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/detectors/zeroassert"
	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

// checkOne runs the detector over a single unit and returns its only finding.
func checkOne(t *testing.T, unit parser.TestUnit) models.Violation {
	t.Helper()
	violations := zeroassert.New().Check([]parser.TestUnit{unit})
	if len(violations) != 1 {
		t.Fatalf("expected exactly 1 violation, got %d (%+v)", len(violations), violations)
	}
	return violations[0]
}

func TestDetectZeroAssertion(t *testing.T) {
	unitEmptyBody := parser.TestUnit{
		Name:      "empty_test",
		FilePath:  "cart_test.go",
		StartLine: 12,
		Kind:      "unit",
		EmptyBody: true,
	}

	unitWithoutAssert := parser.TestUnit{
		Name:       "unasserted_test",
		FilePath:   "math_test.dart",
		StartLine:  10,
		Kind:       "unit",
		Assertions: []string{},
	}

	unitWithAssert := parser.TestUnit{
		Name:       "asserted_test",
		FilePath:   "math_test.dart",
		StartLine:  20,
		Kind:       "unit",
		Assertions: []string{"expect"},
	}

	detector := zeroassert.New()
	violations := detector.Check([]parser.TestUnit{unitEmptyBody, unitWithoutAssert, unitWithAssert})

	if len(violations) != 2 {
		t.Fatalf("expected 2 violations, got %d", len(violations))
	}

	empty := violations[0]
	if empty.RuleID != "GUARD-UNIV-ZERO" {
		t.Errorf("expected rule GUARD-UNIV-ZERO, got %s", empty.RuleID)
	}
	if empty.Severity != models.SeverityBlocker {
		t.Errorf("expected Blocker severity for an empty body, got %s", empty.Severity)
	}
	if empty.Evidence == nil || empty.Evidence.Verdict != models.VerdictEmptyTest {
		t.Fatalf("expected empty_test evidence, got %+v", empty.Evidence)
	}
	if empty.Evidence.UnfollowedCalls == nil || len(empty.Evidence.UnfollowedCalls) != 0 {
		t.Errorf("expected an empty non-nil call list, got %#v", empty.Evidence.UnfollowedCalls)
	}
	if empty.LineNumber != 12 || empty.Column != 1 {
		t.Errorf("expected the finding at line 12 column 1, got line %d column %d", empty.LineNumber, empty.Column)
	}

	note := violations[1]
	if note.RuleID != "GUARD-UNIV-ZERO" {
		t.Errorf("expected rule GUARD-UNIV-ZERO, got %s", note.RuleID)
	}
	if note.Severity != models.SeverityAdvisory {
		t.Errorf("expected Advisory severity for a non-empty test, got %s", note.Severity)
	}
	if note.Evidence == nil || note.Evidence.Verdict != models.VerdictNoCheckFound {
		t.Fatalf("expected no_check_found evidence, got %+v", note.Evidence)
	}
	if note.Evidence.UnfollowedCalls == nil || len(note.Evidence.UnfollowedCalls) != 0 {
		t.Errorf("expected an empty non-nil call list, got %#v", note.Evidence.UnfollowedCalls)
	}
}

func TestZeroAssertMessages(t *testing.T) {
	cases := []struct {
		name    string
		unit    parser.TestUnit
		want    string
		wantSev models.Severity
	}{
		{
			name:    "empty",
			unit:    parser.TestUnit{Name: "TestEmpty", Kind: "unit", EmptyBody: true},
			want:    "Test 'TestEmpty' is empty: its body has no statements.",
			wantSev: models.SeverityBlocker,
		},
		{
			name:    "note without calls",
			unit:    parser.TestUnit{Name: "TestQuiet", Kind: "unit"},
			want:    "No check found in test 'TestQuiet'.",
			wantSev: models.SeverityAdvisory,
		},
		{
			name:    "note with one call",
			unit:    parser.TestUnit{Name: "TestOne", Kind: "unit", Calls: []string{"render"}},
			want:    "No check found in test 'TestOne'. Not fully followed: render.",
			wantSev: models.SeverityAdvisory,
		},
		{
			name:    "note with three calls",
			unit:    parser.TestUnit{Name: "TestThree", Kind: "unit", Calls: []string{"a", "b", "c"}},
			want:    "No check found in test 'TestThree'. Not fully followed: a, b, c.",
			wantSev: models.SeverityAdvisory,
		},
		{
			name:    "note with four calls",
			unit:    parser.TestUnit{Name: "TestFour", Kind: "unit", Calls: []string{"a", "b", "c", "d"}},
			want:    "No check found in test 'TestFour'. Not fully followed: a, b, c and 1 more.",
			wantSev: models.SeverityAdvisory,
		},
		{
			name:    "note with five calls",
			unit:    parser.TestUnit{Name: "TestFive", Kind: "unit", Calls: []string{"a", "b", "c", "d", "e"}},
			want:    "No check found in test 'TestFive'. Not fully followed: a, b, c and 2 more.",
			wantSev: models.SeverityAdvisory,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := checkOne(t, tc.unit)
			if v.Message != tc.want {
				t.Errorf("expected message %q, got %q", tc.want, v.Message)
			}
			if v.Severity != tc.wantSev {
				t.Errorf("expected severity %s, got %s", tc.wantSev, v.Severity)
			}
		})
	}
}

func TestZeroAssertKeepsEveryCallInEvidence(t *testing.T) {
	unit := parser.TestUnit{
		Name:  "TestMany",
		Kind:  "unit",
		Calls: []string{"alpha", "beta", "gamma", "delta", "epsilon"},
	}

	v := checkOne(t, unit)
	if v.Evidence == nil {
		t.Fatalf("expected evidence on the finding")
	}
	want := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	if strings.Join(v.Evidence.UnfollowedCalls, ",") != strings.Join(want, ",") {
		t.Errorf("expected all calls %v in evidence, got %v", want, v.Evidence.UnfollowedCalls)
	}
}

func TestZeroAssertIgnoresSkippedTests(t *testing.T) {
	cases := []struct {
		name string
		unit parser.TestUnit
	}{
		{
			name: "skipped empty test",
			unit: parser.TestUnit{Name: "TestSkipped", Kind: "unit", EmptyBody: true, NeverRuns: true},
		},
		{
			name: "skipped test with calls",
			unit: parser.TestUnit{Name: "TestSkippedCalls", Kind: "unit", NeverRuns: true, Calls: []string{"render"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := zeroassert.New().Check([]parser.TestUnit{tc.unit}); len(got) != 0 {
				t.Errorf("expected no finding for a skipped test, got %+v", got)
			}
		})
	}
}

func TestZeroAssertIgnoresOtherKinds(t *testing.T) {
	units := []parser.TestUnit{
		{Name: "bloc", Kind: "bloc", EmptyBody: true},
		{Name: "widget", Kind: "widget", EmptyBody: true},
		{Name: "table", Kind: "table", EmptyBody: true},
		{Name: "file", Kind: "file", EmptyBody: true},
	}

	if got := zeroassert.New().Check(units); len(got) != 0 {
		t.Errorf("expected no finding for non-unit kinds, got %+v", got)
	}
}

func TestZeroAssertAdviceByLanguage(t *testing.T) {
	const base = "If the test already checks what it should, nothing to do. Otherwise add a check"
	cases := []struct {
		path string
		want string
	}{
		{"cart_test.go", base + ", for example if got != want { t.Errorf(...) }."},
		{"cart.test.ts", base + ", for example expect(result).toBe(...)."},
		{"cart.test.tsx", base + ", for example expect(result).toBe(...)."},
		{"cart.test.js", base + ", for example expect(result).toBe(...)."},
		{"cart.test.jsx", base + ", for example expect(result).toBe(...)."},
		{"cart.test.mjs", base + ", for example expect(result).toBe(...)."},
		{"cart.test.cjs", base + ", for example expect(result).toBe(...)."},
		{"cart.test.mts", base + ", for example expect(result).toBe(...)."},
		{"cart.test.cts", base + ", for example expect(result).toBe(...)."},
		{"cart_test.dart", base + ", for example expect(result, ...)."},
		{"CartTest.kt", base + ", for example assertEquals(expected, result)."},
		{"CartTests.swift", base + ", for example XCTAssertEqual(result, ...) or #expect(result == ...)."},
		{"CART_TEST.GO", base + ", for example if got != want { t.Errorf(...) }."},
		{"cart_spec.rb", base + "."},
		{"cart_test", base + "."},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			v := checkOne(t, parser.TestUnit{Name: "TestCart", FilePath: tc.path, Kind: "unit"})
			if v.Suggestion != tc.want {
				t.Errorf("expected suggestion %q, got %q", tc.want, v.Suggestion)
			}
		})
	}
}

func TestZeroAssertEmptySuggestion(t *testing.T) {
	v := checkOne(t, parser.TestUnit{Name: "TestCart", FilePath: "cart_test.go", Kind: "unit", EmptyBody: true})
	want := "Write the test or delete it. If it is empty on purpose, put `// testguard:ignore GUARD-UNIV-ZERO reason: ...` on the line above."
	if v.Suggestion != want {
		t.Errorf("expected suggestion %q, got %q", want, v.Suggestion)
	}
}
