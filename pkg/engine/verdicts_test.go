package engine_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/engine"
	"github.com/HoangNguyen0403/testguard/pkg/models"
)

// pinnedCase is one expected GUARD-UNIV-ZERO verdict at a declaration line.
type pinnedCase struct {
	Path    string   `json:"path"`
	Line    int      `json:"line"`
	Kind    string   `json:"kind"`
	Verdict string   `json:"verdict"`
	Calls   []string `json:"calls"`
}

// pinnedExpectation is one language's expected.json.
type pinnedExpectation struct {
	AnalyzedTests int          `json:"analyzed_tests"`
	Cases         []pinnedCase `json:"cases"`
}

var pinnedLanguages = map[string]bool{
	"go": true, "typescript": true, "dart": true, "kotlin": true, "swift": true,
}

var pinnedVerdicts = map[string]bool{
	"empty_test": true, "no_check_found": true, "none": true,
}

// pinnedKinds are the fixture shapes a language may pin. not_a_test is a
// declaration that looks like a test but that no runner executes.
var pinnedKinds = map[string]bool{
	"empty": true, "comment_only": true, "string_only": true, "checked": true,
	"note": true, "skipped": true, "not_a_test": true, "expression_body": true,
	"callback_by_name": true, "options_object": true,
	"destructured_parameter": true, "braced_return_type": true,
}

// pinnedKindRequirements is the kind table a language must cover.
var pinnedKindRequirements = map[string][]string{
	"go":         {"empty", "comment_only", "string_only", "checked", "note", "skipped"},
	"typescript": {"empty", "comment_only", "string_only", "checked", "note", "skipped", "expression_body", "callback_by_name", "options_object", "destructured_parameter", "braced_return_type"},
	"dart":       {"empty", "comment_only", "string_only", "checked", "note", "skipped", "expression_body"},
	"kotlin":     {"empty", "comment_only", "string_only", "checked", "note", "skipped", "expression_body"},
	"swift":      {"empty", "comment_only", "string_only", "checked", "note", "skipped", "not_a_test"},
}

// TestPinnedVerdicts pins the verdict, severity and unfollowed calls of every
// fixture under testdata/verdicts, so a change in how a test is judged shows up
// as a named failure instead of a silently different report.
func TestPinnedVerdicts(t *testing.T) {
	root := filepath.Join("testdata", "verdicts")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("expected pinned verdict fixtures under %s: %v", root, err)
	}
	directories := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		directories++
		language := entry.Name()
		if !pinnedLanguages[language] {
			t.Errorf("pinned verdict directory %q is not one of the five languages", language)
			continue
		}
		t.Run(language, func(t *testing.T) {
			checkPinnedLanguage(t, filepath.Join(root, language), language)
		})
	}
	if directories == 0 {
		t.Fatalf("expected at least one pinned verdict directory under %s", root)
	}
}

// checkPinnedLanguage scans one language directory and compares it with its
// expected.json.
func checkPinnedLanguage(t *testing.T, dir, language string) {
	t.Helper()
	expectation := readPinnedExpectation(t, dir)
	validatePinnedExpectation(t, expectation, language)

	res, err := engine.New().Run(engine.Options{TargetPaths: []string{dir}})
	if err != nil {
		t.Fatalf("unexpected error scanning %s: %v", dir, err)
	}
	report := res.Report
	if report.Analysis.Status != "complete" {
		t.Errorf("expected a complete analysis, got %q", report.Analysis.Status)
	}
	if report.Analysis.AnalyzedTests != expectation.AnalyzedTests {
		t.Errorf("expected %d analysed tests, got %d", expectation.AnalyzedTests, report.Analysis.AnalyzedTests)
	}

	analyzed := make(map[string]bool, len(report.Scope.Files))
	for _, file := range report.Scope.Files {
		analyzed[relativeToCase(dir, file)] = true
	}

	findings := make(map[string][]models.Violation)
	for _, finding := range report.Findings {
		if finding.RuleID != "GUARD-UNIV-ZERO" {
			continue
		}
		key := pinnedKey(relativeToCase(dir, finding.FilePath), finding.LineNumber)
		findings[key] = append(findings[key], finding)
	}

	pinned := make(map[string]bool, len(expectation.Cases))
	for _, want := range expectation.Cases {
		key := pinnedKey(want.Path, want.Line)
		pinned[key] = true
		got := findings[key]
		if want.Verdict == "none" {
			if len(got) > 0 {
				t.Errorf("case %s (kind %s) must have no finding, got %+v", key, want.Kind, got)
			}
			if !analyzed[want.Path] {
				t.Errorf("case %s file %s was not analysed", key, want.Path)
			}
			continue
		}
		if len(got) == 0 {
			t.Errorf("case %s (kind %s) has no GUARD-UNIV-ZERO finding", key, want.Kind)
			continue
		}
		if len(got) > 1 {
			t.Errorf("case %s (kind %s) has %d findings, want one", key, want.Kind, len(got))
			continue
		}
		if got[0].Evidence == nil {
			t.Errorf("case %s (kind %s) has a finding without evidence", key, want.Kind)
			continue
		}
		checkPinnedFinding(t, want, got[0])
	}
	for key, got := range findings {
		if !pinned[key] {
			t.Errorf("GUARD-UNIV-ZERO finding at %s has no pinned case: %+v", key, got)
		}
	}
}

// checkPinnedFinding compares one finding with its pinned verdict.
func checkPinnedFinding(t *testing.T, want pinnedCase, got models.Violation) {
	t.Helper()
	wantSeverity := models.SeverityAdvisory
	if want.Verdict == "empty_test" {
		wantSeverity = models.SeverityBlocker
	}
	if got.Severity != wantSeverity {
		t.Errorf("case %s: expected severity %s, got %s", pinnedKey(want.Path, want.Line), wantSeverity, got.Severity)
	}
	if string(got.Evidence.Verdict) != want.Verdict {
		t.Errorf("case %s: expected verdict %q, got %q", pinnedKey(want.Path, want.Line), want.Verdict, got.Evidence.Verdict)
	}
	calls := got.Evidence.UnfollowedCalls
	if len(calls) != len(want.Calls) {
		t.Fatalf("case %s: expected calls %v, got %v", pinnedKey(want.Path, want.Line), want.Calls, calls)
	}
	for i := range want.Calls {
		if calls[i] != want.Calls[i] {
			t.Errorf("case %s: expected calls %v and order, got %v", pinnedKey(want.Path, want.Line), want.Calls, calls)
			return
		}
	}
}

// pinnedKey identifies a finding by file and declaration line.
func pinnedKey(path string, line int) string {
	return path + " line " + strconv.Itoa(line)
}

// readPinnedExpectation loads expected.json, rejecting fields the test does not
// know so a typo cannot quietly stop pinning anything.
func readPinnedExpectation(t *testing.T, dir string) pinnedExpectation {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatalf("expected an expected.json in %s: %v", dir, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var expectation pinnedExpectation
	if err := decoder.Decode(&expectation); err != nil {
		t.Fatalf("expected.json in %s is not valid: %v", dir, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("expected.json in %s has content after the expectation", dir)
	}
	return expectation
}

// validatePinnedExpectation rejects an expectation the test could otherwise
// interpret loosely.
func validatePinnedExpectation(t *testing.T, expectation pinnedExpectation, language string) {
	t.Helper()
	if len(expectation.Cases) == 0 {
		t.Errorf("expected.json for %s has no cases", language)
	}
	seen := make(map[string]bool, len(expectation.Cases))
	presentKinds := make(map[string]bool)
	for _, c := range expectation.Cases {
		key := pinnedKey(c.Path, c.Line)
		if !pinnedKinds[c.Kind] {
			t.Errorf("case %s uses unknown kind %q", key, c.Kind)
		}
		if !pinnedVerdicts[c.Verdict] {
			t.Errorf("case %s uses unknown verdict %q", key, c.Verdict)
		}
		if seen[key] {
			t.Errorf("two cases for %s", key)
		}
		seen[key] = true
		presentKinds[c.Kind] = true
		switch {
		case c.Verdict == "no_check_found" && c.Calls == nil:
			t.Errorf("case %s (kind %s) needs a calls list; write [] when there is nothing to list", key, c.Kind)
		case c.Verdict != "no_check_found" && c.Calls != nil:
			t.Errorf("case %s (kind %s) must not carry a calls list for verdict %q", key, c.Kind, c.Verdict)
		}
	}
	for _, kind := range pinnedKindRequirements[language] {
		if !presentKinds[kind] {
			t.Errorf("language %s has no %q case", language, kind)
		}
	}
}
