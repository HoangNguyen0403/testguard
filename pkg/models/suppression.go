package models

import (
	"regexp"
	"strings"
)

var (
	// Matches: // testguard:ignore RULE-ID reason: ... or /* testguard:ignore [RULE-ID] ... */ or # testguard:ignore RULE-ID
	suppressRegex = regexp.MustCompile(`(?i)(?://|#|/\*)\s*testguard:ignore\s*\[?([A-Z0-9_-]+)\]?\s*(?:reason:\s*(.*?))?(?:\*/|$)`)
)

// SuppressionRecord represents an in-code rule suppression directive.
type SuppressionRecord struct {
	RuleID     string
	LineNumber int
	Reason     string
}

// ParseSuppressions scans a source code string line-by-line and extracts all suppression comments.
func ParseSuppressions(source string) []SuppressionRecord {
	var records []SuppressionRecord
	lines := strings.Split(source, "\n")

	for i, line := range lines {
		matches := suppressRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			ruleID := strings.ToUpper(strings.TrimSpace(matches[1]))
			reason := ""
			if len(matches) > 2 {
				reason = strings.TrimSpace(matches[2])
			}

			records = append(records, SuppressionRecord{
				RuleID:     ruleID,
				LineNumber: i + 1,
				Reason:     reason,
			})
		}
	}

	return records
}

// IsSuppressed checks whether a given rule violation at a specific line is covered by an in-code suppression.
func IsSuppressed(records []SuppressionRecord, ruleID string, violationLine int) bool {
	// Directive suppresses current line or the immediately following test line
	return IsSuppressedInRange(records, ruleID, violationLine-1, violationLine)
}

// IsSuppressedInRange reports whether a directive for ruleID stands on any line
// from fromLine to toLine. A directive for ALL covers every rule.
func IsSuppressedInRange(records []SuppressionRecord, ruleID string, fromLine, toLine int) bool {
	upperRule := strings.ToUpper(ruleID)
	for _, rec := range records {
		if rec.RuleID != upperRule && rec.RuleID != "ALL" {
			continue
		}
		if rec.LineNumber >= fromLine && rec.LineNumber <= toLine {
			return true
		}
	}
	return false
}
