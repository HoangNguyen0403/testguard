package reporter_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/reporter"
)

// noteAt builds a no_check_found note with the given unfollowed calls.
func noteAt(path string, line int, calls ...string) models.Violation {
	recorded := make([]string, len(calls))
	copy(recorded, calls)
	return models.Violation{
		RuleID:     "GUARD-UNIV-ZERO",
		Severity:   models.SeverityAdvisory,
		FilePath:   path,
		LineNumber: line,
		Column:     1,
		Message:    "No check found in test.",
		Evidence:   &models.Evidence{Verdict: models.VerdictNoCheckFound, UnfollowedCalls: recorded},
	}
}

// noteReport builds a complete report from the given findings.
func noteReport(findings ...models.Violation) *models.ScanReport {
	report := models.NewScanReport()
	report.Analysis.Status = "complete"
	report.Analysis.Reason = "analyzed"
	report.Findings = findings
	return report
}

// renderNoteReport renders the report once and returns the terminal output.
func renderNoteReport(t *testing.T, report *models.ScanReport, opts reporter.TerminalOptions) (string, int) {
	t.Helper()
	var buf bytes.Buffer
	exitCode, err := reporter.NewTerminalReporter(&buf).RenderWithOptions(report, opts)
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	return buf.String(), exitCode
}

// requireLine fails when want is not one full line of out.
func requireLine(t *testing.T, out, want string) {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if line == want {
			return
		}
	}
	t.Errorf("expected line %q in output, got:\n%s", want, out)
}

// sectionFrom returns the block from heading up to the next blank line.
func sectionFrom(t *testing.T, out, heading string) string {
	t.Helper()
	start := strings.Index(out, heading)
	if start < 0 {
		t.Fatalf("expected heading %q in output, got:\n%s", heading, out)
	}
	block := out[start:]
	if end := strings.Index(block, "\n\n"); end >= 0 {
		return block[:end]
	}
	return block
}

func TestNoteGroupsByCallSet(t *testing.T) {
	report := noteReport(
		noteAt("a_test.go", 10, "render", "load"),
		noteAt("a_test.go", 20, "load", "render"),
		noteAt("b_test.go", 30, "render"),
		noteAt("c_test.go", 40, "load", "render"),
	)

	out, exitCode := renderNoteReport(t, report, reporter.TerminalOptions{})
	if exitCode != 0 {
		t.Errorf("expected notes to keep exit code 0, got %d", exitCode)
	}
	requireLine(t, out, "📝 NO CHECK FOUND: 4 test(s) in 2 group(s)")
	requireLine(t, out, "These tests may still check something in a call that was not fully followed. They never change the exit code.")
	requireLine(t, out, "      3  load, render")
	requireLine(t, out, "         a_test.go:10")
	requireLine(t, out, "      1  render")
	requireLine(t, out, "         b_test.go:30")
}

func TestNoteGroupsOrderTiesByCallList(t *testing.T) {
	report := noteReport(
		noteAt("d_test.go", 1, "a", "b", "c", "e"),
		noteAt("c_test.go", 1, "a", "b", "c", "d"),
		noteAt("b_test.go", 1, "a", "c"),
		noteAt("a_test.go", 1, "a"),
	)

	out, _ := renderNoteReport(t, report, reporter.TerminalOptions{})
	want := strings.Join([]string{
		"📝 NO CHECK FOUND: 4 test(s) in 4 group(s)",
		"These tests may still check something in a call that was not fully followed. They never change the exit code.",
		"      1  a",
		"         a_test.go:1",
		"      1  a, b, c and 1 more",
		"         c_test.go:1",
		"      1  a, b, c and 1 more",
		"         d_test.go:1",
		"      1  a, c",
		"         b_test.go:1",
		"",
	}, "\n")
	if !strings.Contains(out, want) {
		t.Errorf("expected groups ordered by their full call list, got:\n%s", out)
	}
}

func TestNoteGroupFirstLocation(t *testing.T) {
	report := noteReport(
		noteAt("z_test.go", 5, "render"),
		noteAt("a_test.go", 40, "render"),
		noteAt("a_test.go", 12, "render"),
	)

	out, _ := renderNoteReport(t, report, reporter.TerminalOptions{})
	requireLine(t, out, "      3  render")
	requireLine(t, out, "         a_test.go:12")
}

func TestNoteGroupsCappedWithRemainingCount(t *testing.T) {
	findings := make([]models.Violation, 0, 12)
	for i := range 12 {
		findings = append(findings, noteAt("x_test.go", i+1, fmt.Sprintf("call%d", i)))
	}

	out, _ := renderNoteReport(t, noteReport(findings...), reporter.TerminalOptions{MaxDisplay: 2})
	requireLine(t, out, "📝 NO CHECK FOUND: 12 test(s) in 12 group(s)")
	requireLine(t, out, "... and 10 more group(s). Every test is listed in .testguard/report.md")
}

func TestNoteGroupsExportFailureSuppressesArtifactClaim(t *testing.T) {
	report := noteReport(
		noteAt("a_test.go", 1, "render"),
		noteAt("b_test.go", 2, "load"),
	)
	report.Analysis.Status = "error"
	report.Analysis.Reason = "output_failure"
	report.ExitCode = 2

	out, exitCode := renderNoteReport(t, report, reporter.TerminalOptions{MaxDisplay: 1})
	if exitCode != 2 {
		t.Errorf("expected exit code 2, got %d", exitCode)
	}
	requireLine(t, out, "... and 1 more group(s). No report was written.")
	if strings.Contains(out, "Every test is listed") {
		t.Errorf("failed export must not be advertised as a written artifact, got:\n%s", out)
	}
}

func TestNoteGroupWithoutCalls(t *testing.T) {
	report := noteReport(
		noteAt("a_test.go", 3),
		noteAt("b_test.go", 4),
	)

	out, _ := renderNoteReport(t, report, reporter.TerminalOptions{})
	requireLine(t, out, "📝 NO CHECK FOUND: 2 test(s) in 1 group(s)")
	requireLine(t, out, "      2  (no calls)")
	requireLine(t, out, "         a_test.go:3")
}

func TestNoteSectionInSummaryMode(t *testing.T) {
	report := noteReport(
		noteAt("a_test.go", 1, "uniquecall"),
		noteAt("b_test.go", 2, "uniquecall"),
	)

	out, _ := renderNoteReport(t, report, reporter.TerminalOptions{SummaryOnly: true})
	requireLine(t, out, "📝 NO CHECK FOUND: 2 test(s) in 1 group(s)")
	if strings.Contains(out, "These tests may still check") {
		t.Errorf("summary mode must print only the section header, got:\n%s", out)
	}
	if strings.Contains(out, "uniquecall") {
		t.Errorf("summary mode must not list groups, got:\n%s", out)
	}
}

func TestNotesOnlyReport(t *testing.T) {
	report := noteReport(
		noteAt("a_test.go", 1, "render"),
		noteAt("b_test.go", 2, "render"),
	)

	out, exitCode := renderNoteReport(t, report, reporter.TerminalOptions{})
	if exitCode != 0 {
		t.Errorf("expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(out, "💡 2 Advisory(ies)") {
		t.Errorf("expected the status line to count notes as advisories, got:\n%s", out)
	}
	requireLine(t, out, "📝 NO CHECK FOUND: 2 test(s) in 1 group(s)")
	if strings.Contains(out, "KEY FINDINGS") {
		t.Errorf("notes must not appear under key findings, got:\n%s", out)
	}
	if strings.Contains(out, "TOP RULE VIOLATIONS") {
		t.Errorf("expected no rule section when every finding is a note, got:\n%s", out)
	}
	if strings.Contains(out, "All tests adhere") {
		t.Errorf("a report holding notes must not claim the tests are clean, got:\n%s", out)
	}
}

func TestNotesNextToBlockerAndWarning(t *testing.T) {
	blocker := models.Violation{
		RuleID:     "GUARD-UNIV-ZERO",
		Severity:   models.SeverityBlocker,
		FilePath:   "a_test.go",
		LineNumber: 3,
		Message:    "Test is empty: its body has no statements.",
	}
	warning := models.Violation{
		RuleID:     "GUARD-UNIV-SKIP",
		Severity:   models.SeverityWarning,
		FilePath:   "b_test.go",
		LineNumber: 8,
		Message:    "Skipped test.",
	}
	report := noteReport(
		blocker,
		warning,
		noteAt("c_test.go", 11, "render"),
		noteAt("d_test.go", 12, "render"),
		noteAt("e_test.go", 13, "load"),
	)
	report.ExitCode = 1

	out, exitCode := renderNoteReport(t, report, reporter.TerminalOptions{
		MaxDisplay: 1,
		ReportPath: ".testguard/report.md",
	})
	if exitCode != 1 {
		t.Errorf("expected exit code 1, got %d", exitCode)
	}

	rules := sectionFrom(t, out, "🔥 TOP RULE VIOLATIONS:")
	requireLine(t, rules, "  • GUARD-UNIV-SKIP                    1 occurrence(s)")
	requireLine(t, rules, "  • GUARD-UNIV-ZERO                    1 occurrence(s)")

	requireLine(t, out, "... and 1 more issue(s) written to .testguard/report.md")
	requireLine(t, out, "📝 NO CHECK FOUND: 3 test(s) in 2 group(s)")

	start := strings.Index(out, "🔍 KEY FINDINGS")
	if start < 0 {
		t.Fatalf("expected a key findings section, got:\n%s", out)
	}
	findings := out[start:]
	if end := strings.Index(findings, "... and 1 more issue(s)"); end >= 0 {
		findings = findings[:end]
	}
	if !strings.Contains(findings, "Test is empty: its body has no statements.") {
		t.Errorf("expected the Blocker under key findings, got:\n%s", findings)
	}
	if strings.Contains(findings, "No check found in test.") {
		t.Errorf("notes must not appear under key findings, got:\n%s", findings)
	}
}

// TestNotesSectionSpacingAfterFindings pins the single blank line that follows
// a cut key-findings list, so the notes heading cannot run into it.
func TestNotesSectionSpacingAfterFindings(t *testing.T) {
	// The finder's fix label depends on NO_COLOR; pin the plain rendering.
	t.Setenv("NO_COLOR", "1")

	blocker := func(path string, line int) models.Violation {
		return models.Violation{
			RuleID:     "GUARD-UNIV-ZERO",
			Severity:   models.SeverityBlocker,
			FilePath:   path,
			LineNumber: line,
			Message:    "Test is empty.",
			Suggestion: "Write the test.",
		}
	}

	t.Run("cut list", func(t *testing.T) {
		report := noteReport(
			blocker("a_test.go", 3),
			blocker("b_test.go", 4),
			noteAt("c_test.go", 5, "render"),
		)
		out, _ := renderNoteReport(t, report, reporter.TerminalOptions{MaxDisplay: 1})
		want := "... and 1 more issue(s) written to .testguard/report.md\n\n📝 NO CHECK FOUND: 1 test(s) in 1 group(s)\n"
		if !strings.Contains(out, want) {
			t.Errorf("expected one blank line between the cut list and the notes heading, got:\n%s", out)
		}
		if strings.Contains(out, "\n\n\n") {
			t.Errorf("expected exactly one blank line, got:\n%s", out)
		}
	})

	t.Run("cut list, export failed", func(t *testing.T) {
		report := noteReport(
			blocker("a_test.go", 3),
			blocker("b_test.go", 4),
			noteAt("c_test.go", 5, "render"),
		)
		report.Analysis.Status = "error"
		report.Analysis.Reason = "output_failure"
		out, _ := renderNoteReport(t, report, reporter.TerminalOptions{MaxDisplay: 1})
		want := "... and 1 more issue(s) not exported.\n\n📝 NO CHECK FOUND: 1 test(s) in 1 group(s)\n"
		if !strings.Contains(out, want) {
			t.Errorf("expected one blank line after the not-exported line, got:\n%s", out)
		}
		if strings.Contains(out, "\n\n\n") {
			t.Errorf("expected exactly one blank line, got:\n%s", out)
		}
	})

	t.Run("uncut list", func(t *testing.T) {
		report := noteReport(blocker("a_test.go", 3), noteAt("b_test.go", 5, "render"))
		out, _ := renderNoteReport(t, report, reporter.TerminalOptions{MaxDisplay: 10})
		want := "  Fix: Write the test.\n\n📝 NO CHECK FOUND: 1 test(s) in 1 group(s)\n"
		if !strings.Contains(out, want) {
			t.Errorf("expected the finding's blank line to separate it from the notes heading, got:\n%s", out)
		}
		if strings.Contains(out, "... and") {
			t.Errorf("expected no cut line for an uncut list, got:\n%s", out)
		}
		if strings.Contains(out, "\n\n\n") {
			t.Errorf("expected no second blank line, got:\n%s", out)
		}
	})

	t.Run("no notes", func(t *testing.T) {
		report := noteReport(blocker("a_test.go", 3), blocker("b_test.go", 4))
		out, _ := renderNoteReport(t, report, reporter.TerminalOptions{MaxDisplay: 1})
		if !strings.HasSuffix(out, "... and 1 more issue(s) written to .testguard/report.md\n") {
			t.Errorf("expected no extra output after a cut list without notes, got:\n%s", out)
		}
	})
}

func TestReportRenderingIsByteIdentical(t *testing.T) {
	findings := []models.Violation{
		noteAt("a_test.go", 1, "render", "load"),
		noteAt("b_test.go", 2, "load", "render"),
		noteAt("c_test.go", 3, "render"),
	}
	for i := range 7 {
		findings = append(findings, models.Violation{
			RuleID:     fmt.Sprintf("GUARD-TIE-%d", i),
			Severity:   models.SeverityAdvisory,
			FilePath:   fmt.Sprintf("tie_%d_test.go", i),
			LineNumber: 1,
			Message:    "Tied finding.",
		})
	}
	report := noteReport(findings...)

	first, _ := renderNoteReport(t, report, reporter.TerminalOptions{})
	for attempt := range 20 {
		next, _ := renderNoteReport(t, report, reporter.TerminalOptions{})
		if next != first {
			t.Fatalf("render %d differs from the first rendering:\nfirst:\n%s\nnext:\n%s", attempt, first, next)
		}
	}

	rules := sectionFrom(t, first, "🔥 TOP RULE VIOLATIONS:")
	previous := -1
	for i := range 5 {
		ruleID := fmt.Sprintf("GUARD-TIE-%d", i)
		at := strings.Index(rules, ruleID)
		if at <= previous {
			t.Fatalf("expected %s after the previous tied rule, got:\n%s", ruleID, rules)
		}
		previous = at
	}
	if strings.Contains(rules, "GUARD-TIE-5") {
		t.Errorf("expected at most five rules, got:\n%s", rules)
	}
}
