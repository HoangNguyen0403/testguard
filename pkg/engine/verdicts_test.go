package engine_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/engine"
	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	"github.com/HoangNguyen0403/testguard/pkg/parser/dart"
	"github.com/HoangNguyen0403/testguard/pkg/parser/golang"
	"github.com/HoangNguyen0403/testguard/pkg/parser/kotlin"
	"github.com/HoangNguyen0403/testguard/pkg/parser/swift"
	"github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// pinnedCase is one expected GUARD-UNIV-ZERO verdict at a declaration line.
type pinnedCase struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Verdict string `json:"verdict"`
	// Discovered may only be false: a skipped test or a callback passed by name
	// that the adapter does not report as a unit at all.
	Discovered *bool    `json:"discovered"`
	Calls      []string `json:"calls"`
}

// pinnedExpectation is one language's expected.json.
type pinnedExpectation struct {
	AnalyzedTests int          `json:"analyzed_tests"`
	Cases         []pinnedCase `json:"cases"`
}

// pinnedAdapters maps each language to the adapter that must locate its units,
// so every case is proved through that language's own adapter and not only
// through the engine's report.
var pinnedAdapters = map[string]func() parser.LanguageAdapter{
	"go":         func() parser.LanguageAdapter { return golang.NewAdapter() },
	"typescript": func() parser.LanguageAdapter { return typescript.NewAdapter() },
	"dart":       func() parser.LanguageAdapter { return dart.NewAdapter() },
	"kotlin":     func() parser.LanguageAdapter { return kotlin.NewAdapter() },
	"swift":      func() parser.LanguageAdapter { return swift.NewAdapter() },
}

// pinnedKindVerdicts ties each kind to the verdicts it may carry, so a fixture
// shape cannot quietly change what it proves.
var pinnedKindVerdicts = map[string][]string{
	"empty":                  {"empty_test"},
	"comment_only":           {"empty_test"},
	"string_only":            {"no_check_found"},
	"note":                   {"no_check_found"},
	"expression_body":        {"no_check_found"},
	"options_object":         {"no_check_found"},
	"destructured_parameter": {"no_check_found"},
	"braced_return_type":     {"no_check_found"},
	"uncertain_type":         {"no_check_found"},
	"callback_by_name":       {"no_check_found", "none"},
	"suite_runner":           {"none"},
	"checked":                {"none"},
	"skipped":                {"none"},
	"not_a_test":             {"none"},
}

// pinnedLanguageVerdicts narrows a kind for one language: Go has no skipped
// declaration to point at, so a test calling t.Skip earns a note there.
var pinnedLanguageVerdicts = map[string]map[string][]string{
	"go": {"skipped": {"no_check_found"}},
}

// pinnedKindRequirements is the kind table a language must cover.
var pinnedKindRequirements = map[string][]string{
	"go":         {"empty", "comment_only", "string_only", "checked", "note", "skipped", "suite_runner"},
	"typescript": {"empty", "comment_only", "string_only", "checked", "note", "skipped", "expression_body", "callback_by_name", "options_object", "destructured_parameter", "braced_return_type"},
	"dart":       {"empty", "comment_only", "string_only", "checked", "note", "skipped", "expression_body", "callback_by_name"},
	"kotlin":     {"empty", "comment_only", "string_only", "checked", "note", "skipped", "expression_body"},
	"swift":      {"empty", "comment_only", "string_only", "checked", "note", "skipped", "not_a_test", "uncertain_type"},
}

// allowedPinnedVerdicts returns the verdicts a kind may carry in a language.
func allowedPinnedVerdicts(kind, language string) ([]string, bool) {
	if narrowed, ok := pinnedLanguageVerdicts[language][kind]; ok {
		return narrowed, true
	}
	verdicts, ok := pinnedKindVerdicts[kind]
	return verdicts, ok
}

// TestPinnedVerdicts ties every fixture kind to its verdict: each case must be
// found by its language's own adapter, and the engine must report exactly the
// verdict, severity and calls the expectation names.
func TestPinnedVerdicts(t *testing.T) {
	root := filepath.Join("testdata", "verdicts")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("expected pinned verdict fixtures under %s: %v", root, err)
	}
	directories := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		language := entry.Name()
		directories[language] = true
		if _, known := pinnedKindRequirements[language]; !known {
			t.Errorf("pinned verdict directory %q has no required kinds in this test", language)
		}
	}
	for language := range pinnedKindRequirements {
		if !directories[language] {
			t.Errorf("missing pinned verdict directory %q under %s", language, root)
			continue
		}
		adapterFor, known := pinnedAdapters[language]
		if !known {
			t.Errorf("required language %q has no adapter in this test", language)
			continue
		}
		t.Run(language, func(t *testing.T) {
			checkPinnedLanguage(t, filepath.Join(root, language), language, adapterFor())
		})
	}
}

// checkPinnedLanguage proves one language's cases through its adapter and
// against the engine's report.
func checkPinnedLanguage(t *testing.T, dir, language string, adapter parser.LanguageAdapter) {
	t.Helper()
	expectation := readPinnedExpectation(t, dir)
	validatePinnedExpectation(t, expectation, language)

	cases := make(map[string]pinnedCase, len(expectation.Cases))
	for _, want := range expectation.Cases {
		cases[pinnedKey(want.Path, want.Line)] = want
		checkPinnedUnit(t, dir, language, adapter, want)
	}
	checkEveryUnitIsPinned(t, dir, language, adapter, cases)
	checkPinnedReport(t, dir, expectation)
}

// checkPinnedUnit loads one fixture through the adapter and checks what the
// adapter reports at the case's line.
func checkPinnedUnit(t *testing.T, dir, language string, adapter parser.LanguageAdapter, want pinnedCase) {
	t.Helper()
	key := pinnedKey(want.Path, want.Line)
	path := filepath.Join(dir, filepath.FromSlash(want.Path))
	content, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("case %s: %v", key, err)
		return
	}
	if !pinnedLineExists(content, want.Line) {
		t.Errorf("case %s points at a blank line or past the end of %s", key, want.Path)
		return
	}
	units, err := adapter.LocateTests(content, path)
	if err != nil {
		t.Errorf("case %s: the %s adapter failed: %v", key, language, err)
		return
	}
	unit, found := pinnedUnitAt(units, want.Line)
	checkPinnedKind(t, want, language, unit, found)
}

// checkPinnedKind checks that a kind is reported the way its verdict needs: an
// empty body for an empty test, no empty body for a note, assertions for a
// checked test, and no unit where nothing runs.
func checkPinnedKind(t *testing.T, want pinnedCase, language string, unit parser.TestUnit, found bool) {
	t.Helper()
	key := pinnedKey(want.Path, want.Line)
	discovered := want.Discovered == nil || *want.Discovered

	switch want.Kind {
	case "not_a_test":
		if found {
			t.Errorf("case %s (kind not_a_test) must have no unit, got %+v", key, unit)
		}
	case "callback_by_name":
		checkUnreportedOrNote(t, key, want.Kind, unit, found, discovered)
	case "skipped":
		if language == "go" {
			if !found {
				t.Errorf("case %s (kind skipped) must have a unit", key)
			}
			return
		}
		if !discovered {
			if found {
				t.Errorf("case %s (kind skipped) says no unit, got %+v", key, unit)
			}
			return
		}
		if !found {
			t.Errorf("case %s (kind skipped) must have a unit", key)
			return
		}
		if !unit.NeverRuns {
			t.Errorf("case %s (kind skipped) must report a test that never runs", key)
		}
	case "suite_runner":
		if !found {
			t.Errorf("case %s (kind suite_runner) must have a unit", key)
			return
		}
		if unit.Kind != "suite_runner" {
			t.Errorf("case %s (kind suite_runner) got unit kind %q", key, unit.Kind)
		}
	case "checked":
		if !found {
			t.Errorf("case %s (kind checked) must have a unit", key)
			return
		}
		if len(unit.Assertions) == 0 {
			t.Errorf("case %s (kind checked) must report assertions", key)
		}
	case "empty", "comment_only":
		if !found {
			t.Errorf("case %s (kind %s) must have a unit", key, want.Kind)
			return
		}
		if !unit.EmptyBody {
			t.Errorf("case %s (kind %s) must report an empty body", key, want.Kind)
		}
	default:
		checkUnreportedOrNote(t, key, want.Kind, unit, found, true)
	}
}

// checkUnreportedOrNote requires either no unit at the line, when the case says
// so, or a unit that does not claim an empty body. It reports whether a unit was
// required and found.
func checkUnreportedOrNote(t *testing.T, key, kind string, unit parser.TestUnit, found, discovered bool) bool {
	t.Helper()
	if !discovered {
		if found {
			t.Errorf("case %s (kind %s) says no unit, got %+v", key, kind, unit)
		}
		return false
	}
	if !found {
		t.Errorf("case %s (kind %s) must have a unit", key, kind)
		return false
	}
	if unit.EmptyBody {
		t.Errorf("case %s (kind %s) must not report an empty body", key, kind)
	}
	return true
}

// checkEveryUnitIsPinned fails when the adapter reports a unit no case names, so
// nothing in a fixture is judged without being pinned.
func checkEveryUnitIsPinned(t *testing.T, dir, language string, adapter parser.LanguageAdapter, cases map[string]pinnedCase) {
	t.Helper()
	files, err := pinnedFixtureFiles(dir, adapter)
	if err != nil {
		t.Errorf("could not list the %s fixtures in %s: %v", language, dir, err)
		return
	}
	for _, rel := range files {
		content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("case fixture %s: %v", rel, err)
			continue
		}
		units, err := adapter.LocateTests(content, filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("the %s adapter failed on %s: %v", language, rel, err)
			continue
		}
		for _, unit := range units {
			if _, ok := cases[pinnedKey(rel, unit.StartLine)]; !ok {
				t.Errorf("unit %s at %s line %d has no pinned case", unit.Name, rel, unit.StartLine)
			}
		}
	}
}

// pinnedFixtureFiles lists the fixture files a case may point at.
func pinnedFixtureFiles(dir string, adapter parser.LanguageAdapter) ([]string, error) {
	extensions := make(map[string]bool, len(adapter.FileExtensions()))
	for _, ext := range adapter.FileExtensions() {
		extensions[strings.ToLower(ext)] = true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !extensions[strings.ToLower(filepath.Ext(entry.Name()))] {
			continue
		}
		files = append(files, entry.Name())
	}
	return files, nil
}

// checkPinnedReport compares the engine's GUARD-UNIV-ZERO findings with the
// pinned verdicts.
func checkPinnedReport(t *testing.T, dir string, expectation pinnedExpectation) {
	t.Helper()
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
	key := pinnedKey(want.Path, want.Line)
	wantSeverity := models.SeverityAdvisory
	if want.Verdict == string(models.VerdictEmptyTest) {
		wantSeverity = models.SeverityBlocker
	}
	if got.Severity != wantSeverity {
		t.Errorf("case %s: expected severity %s, got %s", key, wantSeverity, got.Severity)
	}
	if string(got.Evidence.Verdict) != want.Verdict {
		t.Errorf("case %s: expected verdict %q, got %q", key, want.Verdict, got.Evidence.Verdict)
	}
	calls := got.Evidence.UnfollowedCalls
	if len(calls) != len(want.Calls) {
		t.Fatalf("case %s: expected calls %v, got %v", key, want.Calls, calls)
	}
	for i := range want.Calls {
		if calls[i] != want.Calls[i] {
			t.Errorf("case %s: expected calls %v and order, got %v", key, want.Calls, calls)
			return
		}
	}
}

// pinnedUnitAt returns the unit the adapter reports at line.
func pinnedUnitAt(units []parser.TestUnit, line int) (parser.TestUnit, bool) {
	for _, unit := range units {
		if unit.StartLine == line {
			return unit, true
		}
	}
	return parser.TestUnit{}, false
}

// pinnedLineExists reports whether line exists in content and is not blank.
func pinnedLineExists(content []byte, line int) bool {
	lines := strings.Split(string(content), "\n")
	if line < 1 || line > len(lines) {
		return false
	}
	return strings.TrimSpace(lines[line-1]) != ""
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
// interpret loosely: a kind with a verdict it cannot carry, a case without the
// unit its kind needs, or a language that stopped pinning a kind.
func validatePinnedExpectation(t *testing.T, expectation pinnedExpectation, language string) {
	t.Helper()
	if len(expectation.Cases) == 0 {
		t.Errorf("expected.json for %s has no cases", language)
	}
	seen := make(map[string]bool, len(expectation.Cases))
	presentKinds := make(map[string]bool)
	for _, c := range expectation.Cases {
		key := pinnedKey(c.Path, c.Line)
		verdicts, known := allowedPinnedVerdicts(c.Kind, language)
		if !known {
			t.Errorf("case %s uses unknown kind %q", key, c.Kind)
		} else if !containsString(verdicts, c.Verdict) {
			t.Errorf("case %s (kind %s) cannot carry verdict %q; allowed: %v", key, c.Kind, c.Verdict, verdicts)
		}
		if c.Discovered != nil {
			if *c.Discovered {
				t.Errorf("case %s says discovered true; only false may be pinned", key)
			}
			if c.Kind != "skipped" && c.Kind != "callback_by_name" {
				t.Errorf("case %s (kind %s) may not say discovered false", key, c.Kind)
			}
			if c.Verdict != "none" {
				t.Errorf("case %s says no unit but expects verdict %q", key, c.Verdict)
			}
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

// containsString reports whether values holds want.
func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
