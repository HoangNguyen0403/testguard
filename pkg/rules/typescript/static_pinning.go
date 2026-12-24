package typescript

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

var (
	uiExecutionRegex          = regexp.MustCompile(`\b(render|renderHook|shallow|mount|screen\s*\.|fireEvent\s*\.|userEvent\s*\.)`)
	queryBuilderWithArgsRegex = regexp.MustCompile(`\b(?:build|create|generate)[A-Za-z0-9_]*(?:Query|Mutation|Subscription|Doc)\s*\(\s*[^)\s]`)
	staticGqlPrintAssignRegex = regexp.MustCompile(`(?:const|let|var)\s+([A-Za-z0-9_$]+)\s*=\s*(?:print\s*\(|[^;\n]+\.loc(?:\.source)?\.body)`)
	staticGqlSubjectRegex     = regexp.MustCompile(`(?:\bprint\s*\(|\.loc(?:\.source)?\.body\b)`)
	staticI18nRegex           = regexp.MustCompile(`Object\.keys\s*\(|typeof\s+[^)]+\[[^\]]+\]`)
	typeofRegex               = regexp.MustCompile(`typeof\s+`)
	translationRegex          = regexp.MustCompile(`(?i)i18n|l10n|locale|translation|\bintl\b`)
	graphqlRegex              = regexp.MustCompile(`(?i)gql|graphql|quer(?:y|ies)|mutation|subscription|fragment|document`)
	locBodyRegex              = regexp.MustCompile(`\.loc(?:\.source)?\.body`)
)

// StaticPinningRule detects unit tests that verify only static query strings or
// translation JSON keys without executing or mounting runtime logic.
type StaticPinningRule struct{}

// NewStaticPinningRule creates an initialized StaticPinningRule.
func NewStaticPinningRule() *StaticPinningRule {
	return &StaticPinningRule{}
}

// Evaluate checks whether a test unit only asserts static GraphQL AST or JSON keys.
func (r *StaticPinningRule) Evaluate(unit parser.TestUnit) []models.Violation {
	// Neither pattern can match without one of these words, and most tests
	// hold none of them.
	if body := unit.RawBody; !strings.Contains(body, "print") && !strings.Contains(body, ".loc") &&
		!strings.Contains(body, "Object.keys") && !strings.Contains(body, "typeof") {
		return nil
	}

	if parser.IsE2EFile(unit.FilePath, []byte(unit.RawBody)) {
		return nil
	}

	// 1. Guardrail: UI component rendering or hook mounting executes real runtime logic
	if uiExecutionRegex.MatchString(unit.RawBody) {
		return nil
	}

	// 2. Guardrail: Dynamic query builders called with arguments test query construction logic
	if queryBuilderWithArgsRegex.MatchString(unit.RawBody) {
		return nil
	}

	tokens := lexTestBody(unit)
	assertions := ts.UnitAssertions(unit, tokens)
	if len(assertions) == 0 {
		return nil
	}

	// Collect identifiers assigned from print(GQL) or .loc.source.body
	pinnedVars := make(map[string]bool)
	matches := staticGqlPrintAssignRegex.FindAllStringSubmatch(unit.RawBody, -1)
	for _, m := range matches {
		if len(m) > 1 {
			pinnedVars[m[1]] = true
		}
	}

	isPatternA := len(pinnedVars) > 0 || staticGqlSubjectRegex.MatchString(unit.RawBody)
	isPatternB := staticI18nRegex.MatchString(unit.RawBody)

	if !isPatternA && !isPatternB {
		return nil
	}

	// print(...) is GraphQL's printer only when something says so: the path,
	// what is printed, or a document body read next to it.
	if isPatternA && !graphqlRegex.MatchString(unit.FilePath) &&
		!locBodyRegex.MatchString(unit.RawBody) && !printArgumentsMatch(tokens, unit.RawBody) {
		isPatternA = false
		pinnedVars = nil
	}
	translations := translationRegex.MatchString(unit.FilePath + " " + unit.Scope + " " + unit.Name)

	// Check if every assertion in the test is a static pinning assertion
	firstAssertLine := bodyStartLine(unit)
	for i, a := range assertions {
		if i == 0 && a.Line > 0 {
			firstAssertLine = bodyStartLine(unit) + (a.Line - 1)
		}

		isPinnedAssert := false
		if isPatternA && (staticGqlSubjectRegex.MatchString(a.Raw) || staticGqlSubjectRegex.MatchString(a.Subject)) {
			isPinnedAssert = true
		} else if pinnedVars[a.Subject] {
			isPinnedAssert = true
		} else if isPatternB {
			// Object.keys and typeof pin a translation table only when the
			// test speaks of one; a word in the expected value is not it, so
			// only the compared argument speaks.
			checked := firstArgumentText(unit.RawBody, tokens, a)
			if (translations || translationRegex.MatchString(checked)) &&
				(staticI18nRegex.MatchString(checked) || typeofRegex.MatchString(checked)) {
				isPinnedAssert = true
			}
		}

		if !isPinnedAssert {
			// Test has other non-static assertions
			return nil
		}
	}

	return []models.Violation{
		{
			RuleID:     "GUARD-TS-STATIC-PINNING",
			Severity:   models.SeverityWarning,
			FilePath:   unit.FilePath,
			LineNumber: firstAssertLine,
			Column:     1,
			Message:    fmt.Sprintf("Static pinning test in '%s': assertions only verify static GraphQL AST or translation JSON schema without testing runtime logic", unit.Name),
			Suggestion: "Test the component, hook, or query-builder consuming the query/translations instead of asserting static document AST or JSON key schemas.",
		},
	}
}

// firstArgumentText returns the source of the first argument of the check's
// first call, which is all a matcher compares.
func firstArgumentText(src string, tokens []ts.Token, a ts.AssertionInfo) string {
	start, last, ok := firstArgumentRange(tokens, a)
	if !ok {
		return ""
	}
	s, e := tokens[start].Offset, tokens[last].Offset+len(tokens[last].Value)
	if s < 0 || e > len(src) || s >= e {
		return ""
	}
	return src[s:e]
}

// printArgumentsMatch reports whether a print(...) call in the body holds a
// GraphQL word. The tokens give the whole argument list, so an argument that
// runs over several lines counts.
func printArgumentsMatch(tokens []ts.Token, src string) bool {
	for i := 0; i+1 < len(tokens); i++ {
		if tokens[i].Value != "print" || tokens[i+1].Value != "(" {
			continue
		}
		closeIdx := matchingTokenIndex(tokens, i+1)
		if closeIdx == -1 {
			continue
		}
		if graphqlRegex.MatchString(src[tokens[i+1].Offset+1 : tokens[closeIdx].Offset]) {
			return true
		}
	}
	return false
}
