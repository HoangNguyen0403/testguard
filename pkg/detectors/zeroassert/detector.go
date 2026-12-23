package zeroassert

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

const (
	ruleID = "GUARD-UNIV-ZERO"
	// maxNamedCalls bounds how many calls a message names before summarising the
	// rest; the evidence keeps every call regardless.
	maxNamedCalls = 3

	emptyMessage = "Test '%s' is empty: its body has no statements."
	noteMessage  = "No check found in test '%s'."
	notFollowed  = "No check found in test '%s'. Not fully followed: %s."
	emptyAdvice  = "Write the test or delete it. If it is empty on purpose, put `// testguard:ignore GUARD-UNIV-ZERO reason: ...` on the line above."
	noteAdvice   = "If the test already checks what it should, nothing to do. Otherwise add a check"
	noteFallback = noteAdvice + "."
)

// Detector flags test units that contain no recognised check.
type Detector struct{}

// New creates a new zero-assertion detector.
func New() *Detector {
	return &Detector{}
}

// Check evaluates test units and reports one finding per test without a
// recognised check: a Blocker when its body is empty, a note otherwise.
func (d *Detector) Check(units []parser.TestUnit) []models.Violation {
	var violations []models.Violation
	for _, unit := range units {
		// Only standard unit tests can lack checks; blocTest implicitly has expect:
		if unit.Kind != "unit" || len(unit.Assertions) > 0 || unit.NeverRuns {
			continue
		}
		violations = append(violations, violationFor(unit))
	}
	return violations
}

// violationFor builds the finding for one test without a recognised check.
func violationFor(unit parser.TestUnit) models.Violation {
	calls := unit.Calls
	if calls == nil {
		calls = []string{}
	}
	violation := models.Violation{
		RuleID:     ruleID,
		Severity:   models.SeverityAdvisory,
		FilePath:   unit.FilePath,
		LineNumber: unit.StartLine,
		Column:     1,
		Message:    fmt.Sprintf(noteMessage, unit.Name),
		Suggestion: noteSuggestion(unit.FilePath),
		Evidence: &models.Evidence{
			Verdict:         models.VerdictNoCheckFound,
			UnfollowedCalls: calls,
		},
	}
	if unit.EmptyBody {
		violation.Severity = models.SeverityBlocker
		violation.Message = fmt.Sprintf(emptyMessage, unit.Name)
		violation.Suggestion = emptyAdvice
		violation.Evidence.Verdict = models.VerdictEmptyTest
		return violation
	}
	if len(unit.Calls) > 0 {
		violation.Message = fmt.Sprintf(notFollowed, unit.Name, namedCalls(unit.Calls))
	}
	return violation
}

// namedCalls renders at most maxNamedCalls calls, summarising the remainder.
func namedCalls(calls []string) string {
	named := calls
	remaining := 0
	if len(named) > maxNamedCalls {
		named = named[:maxNamedCalls]
		remaining = len(calls) - maxNamedCalls
	}
	joined := strings.Join(named, ", ")
	if remaining > 0 {
		return fmt.Sprintf("%s and %d more", joined, remaining)
	}
	return joined
}

// noteSuggestion names a concrete check for the language the file belongs to.
func noteSuggestion(filePath string) string {
	if example := checkExample(strings.ToLower(filepath.Ext(filePath))); example != "" {
		return fmt.Sprintf("%s, for example %s.", noteAdvice, example)
	}
	return noteFallback
}

// checkExample returns a check-shaped example for ext, or "" when unknown.
func checkExample(ext string) string {
	switch ext {
	case ".go":
		return "if got != want { t.Errorf(...) }"
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".mts", ".cts":
		return "expect(result).toBe(...)"
	case ".dart":
		return "expect(result, ...)"
	case ".kt":
		return "assertEquals(expected, result)"
	case ".swift":
		return "XCTAssertEqual(result, ...) or #expect(result == ...)"
	}
	return ""
}
