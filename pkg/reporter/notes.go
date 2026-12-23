package reporter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/models"
)

// maxNoteGroupNames is how many unfollowed calls a group name spells out.
const maxNoteGroupNames = 3

// noteGroup holds every note that shares one exact set of unfollowed calls.
type noteGroup struct {
	calls []string // sorted and deduplicated
	key   string   // calls joined with a separator no call name contains
	tests int
	path  string // first location: smallest path, then smallest line
	line  int
}

// isNote reports whether a finding is a note: a test in which no check was
// recognised, so its certainty depends on calls the analyzer did not follow.
func isNote(v models.Violation) bool {
	return v.Evidence != nil && v.Evidence.Verdict == models.VerdictNoCheckFound
}

// partitionNotes splits findings into notes and every other finding, including
// warnings and advisories that are not notes.
func partitionNotes(findings []models.Violation) (notes, others []models.Violation) {
	notes = make([]models.Violation, 0, len(findings))
	others = make([]models.Violation, 0, len(findings))
	for _, v := range findings {
		if isNote(v) {
			notes = append(notes, v)
			continue
		}
		others = append(others, v)
	}
	return notes, others
}

// groupNotes buckets notes by their exact set of calls, so every note lands in
// exactly one group and the group sizes add up to len(notes).
func groupNotes(notes []models.Violation) []noteGroup {
	byKey := make(map[string]*noteGroup, len(notes))
	for _, v := range notes {
		calls := uniqueSorted(v.Evidence.UnfollowedCalls)
		key := strings.Join(calls, "\x00")
		group, seen := byKey[key]
		if !seen {
			byKey[key] = &noteGroup{calls: calls, key: key, path: v.FilePath, line: v.LineNumber}
			group = byKey[key]
		}
		group.tests++
		if v.FilePath < group.path || (v.FilePath == group.path && v.LineNumber < group.line) {
			group.path = v.FilePath
			group.line = v.LineNumber
		}
	}

	groups := make([]noteGroup, 0, len(byKey))
	for _, group := range byKey {
		groups = append(groups, *group)
	}
	// Keys are unique, so the order is total and every rendering is identical.
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].tests != groups[j].tests {
			return groups[i].tests > groups[j].tests
		}
		return groups[i].key < groups[j].key
	})
	return groups
}

// uniqueSorted returns the calls sorted and deduplicated, so two notes naming
// the same calls in a different order land in the same group.
func uniqueSorted(calls []string) []string {
	if len(calls) == 0 {
		return nil
	}
	sorted := append([]string(nil), calls...)
	sort.Strings(sorted)
	unique := sorted[:1]
	for _, call := range sorted[1:] {
		if call != unique[len(unique)-1] {
			unique = append(unique, call)
		}
	}
	return unique
}

// groupName shortens a group's calls to fit one terminal line.
func groupName(calls []string) string {
	if len(calls) == 0 {
		return "(no calls)"
	}
	named := calls
	if len(named) > maxNoteGroupNames {
		named = named[:maxNoteGroupNames]
	}
	name := strings.Join(named, ", ")
	if rest := len(calls) - len(named); rest > 0 {
		name += fmt.Sprintf(" and %d more", rest)
	}
	return name
}

// writeNoteGroups renders the grouped notes section. printf and println are the
// caller's error-tracking writers, so one failed write surfaces in one place.
func writeNoteGroups(printf func(string, ...interface{}), println func(...interface{}), groups []noteGroup, tests int, opts TerminalOptions, exportFailed bool) {
	printf("📝 NO CHECK FOUND: %d test(s) in %d group(s)\n", tests, len(groups))
	if !opts.SummaryOnly {
		printf("These tests may still check something in a call that was not fully followed. They never change the exit code.\n")
		for i, group := range groups {
			if i >= opts.MaxDisplay {
				remaining := len(groups) - i
				if exportFailed {
					printf("... and %d more group(s). No report was written.\n", remaining)
				} else {
					printf("... and %d more group(s). Every test is listed in %s\n", remaining, opts.ReportPath)
				}
				break
			}
			printf("%7d  %s\n", group.tests, groupName(group.calls))
			printf("         %s:%d\n", group.path, group.line)
		}
	}
	println()
}
