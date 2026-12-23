package docs_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/docs"
	"github.com/HoangNguyen0403/testguard/pkg/models"
)

func TestExplainKnownRule(t *testing.T) {
	doc, found := docs.Explain("GUARD-DART-SEED-ECHO")
	if !found {
		t.Fatalf("expected rule GUARD-DART-SEED-ECHO to be found")
	}
	if doc.ID != "GUARD-DART-SEED-ECHO" {
		t.Errorf("expected ID to be GUARD-DART-SEED-ECHO, got %s", doc.ID)
	}
	if doc.Severity != models.SeverityWarning {
		t.Errorf("expected severity Warning, got %s", doc.Severity)
	}
	if doc.Title == "" || doc.Remediation == "" {
		t.Errorf("expected complete documentation for GUARD-DART-SEED-ECHO")
	}
}

func TestListAllRules(t *testing.T) {
	catalog := docs.AllRules()
	if len(catalog) == 0 {
		t.Fatalf("expected non-empty rule catalog")
	}
}

// TestZeroRuleDocumentsBothVerdicts pins the two-verdict documentation: the
// severity ladder and every text a reader sees from `testguard explain`.
func TestZeroRuleDocumentsBothVerdicts(t *testing.T) {
	doc, found := docs.Explain("GUARD-UNIV-ZERO")
	if !found {
		t.Fatalf("expected rule GUARD-UNIV-ZERO to be found")
	}
	if doc.Severity != models.SeverityBlocker {
		t.Errorf("expected highest severity Blocker, got %s", doc.Severity)
	}
	if len(doc.AlsoReports) != 1 || doc.AlsoReports[0] != models.SeverityAdvisory {
		t.Errorf("expected AlsoReports [Advisory], got %v", doc.AlsoReports)
	}
	if got := doc.SeverityLabel(); got != "Blocker, Advisory" {
		t.Errorf("expected severity label %q, got %q", "Blocker, Advisory", got)
	}
	if doc.Title != "Empty Test / No Check Found" {
		t.Errorf("unexpected title %q", doc.Title)
	}
	wantDescription := "Blocker: the test body has no statements, and the file shows that the test runs. Advisory: no check was recognised in the test, or in the helpers of the same file that TestGuard can follow, one level deep; or the test is empty, but nothing in the file shows that it runs. The note names the calls to look at first. Tests that the file marks as skipped are left out; in Go, t.Skip is an ordinary statement and does not count as a mark."
	if doc.Description != wantDescription {
		t.Errorf("unexpected description %q", doc.Description)
	}
	wantWhy := "An empty body checks nothing; at most, the setup around the test can fail. A note is weaker: the check may sit in a call that TestGuard did not follow, or the test may only show that nothing fails on the way."
	if doc.WhyItMatters != wantWhy {
		t.Errorf("unexpected why-it-matters %q", doc.WhyItMatters)
	}
	wantRemediation := "Fill in the empty test or delete it. For a note, look at the named calls: if they check the result, nothing to do; otherwise add a check."
	if doc.Remediation != wantRemediation {
		t.Errorf("unexpected remediation %q", doc.Remediation)
	}
	if doc.GoodExample != "test('adds', () { expect(add(1, 2), 3); });" {
		t.Errorf("unexpected good example %q", doc.GoodExample)
	}
	wantBad := "test('adds', () {}); // empty: Blocker\ntest('adds', () { add(1, 2); }); // no check found: Advisory"
	if doc.BadExample != wantBad {
		t.Errorf("unexpected bad example %q", doc.BadExample)
	}
}

// TestSeverityLabelWithoutLowerSeverities pins that a rule reporting one
// severity renders exactly that severity.
func TestSeverityLabelWithoutLowerSeverities(t *testing.T) {
	doc, found := docs.Explain("GUARD-UNIV-SKIP")
	if !found {
		t.Fatalf("expected rule GUARD-UNIV-SKIP to be found")
	}
	if got := doc.SeverityLabel(); got != string(doc.Severity) {
		t.Errorf("expected severity label %q, got %q", doc.Severity, got)
	}
	if len(doc.AlsoReports) != 0 {
		t.Errorf("expected no lower severities, got %v", doc.AlsoReports)
	}
}

// TestAllRulesSortedByID pins the `testguard rules` output order. The catalog is
// a map, so an unsorted projection would change order between runs and break
// diff-based review of the rendered table.
func TestAllRulesSortedByID(t *testing.T) {
	catalog := docs.AllRules()
	for i := 1; i < len(catalog); i++ {
		if catalog[i-1].ID >= catalog[i].ID {
			t.Fatalf("catalog order is not stable: %s appears before %s", catalog[i-1].ID, catalog[i].ID)
		}
	}
}
