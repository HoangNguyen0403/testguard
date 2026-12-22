package models

// Severity represents the impact level of a test quality violation.
type Severity string

const (
	// SeverityBlocker represents broken verification that fails CI immediately.
	SeverityBlocker Severity = "Blocker"
	// SeverityWarning represents high maintenance risk or architectural boundary violation.
	SeverityWarning Severity = "Warning"
	// SeverityAdvisory represents code smell, clone, or style advisory.
	SeverityAdvisory Severity = "Advisory"
)

// Verdict names what a finding claims about a test.
type Verdict string

const (
	// VerdictEmptyTest marks a test whose body has no statements.
	VerdictEmptyTest Verdict = "empty_test"
	// VerdictNoCheckFound marks a test in which no check was recognised. The
	// test may still check something inside a call that was not fully followed.
	VerdictNoCheckFound Verdict = "no_check_found"
)

// Evidence records what the analyzer observed, so a reader can judge a finding
// that is not certain on its own.
type Evidence struct {
	Verdict Verdict `json:"verdict"`
	// UnfollowedCalls names the calls to look at first, in source order. A call
	// used only as an argument of a listed call is left out, and in Go calls
	// that have nothing to do with the test handle are left out as long as
	// another call has. It is empty, never null, when there is nothing to name.
	UnfollowedCalls []string `json:"unfollowed_calls"`
}

// Violation represents an individual test quality or boundary violation found in a source file.
type Violation struct {
	RuleID     string   `json:"rule_id"`
	Severity   Severity `json:"severity"`
	FilePath   string   `json:"file_path"`
	LineNumber int      `json:"line_number"`
	Column     int      `json:"column"`
	Message    string   `json:"message"`
	Suggestion string   `json:"suggestion"`
	// Evidence is set only by findings whose certainty depends on what the
	// analyzer could observe; a rule that does not set it omits the field.
	Evidence *Evidence `json:"evidence,omitempty"`
}
