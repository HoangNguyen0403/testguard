package models_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/models"
)

func TestSuppressionParser(t *testing.T) {
	source := `
void main() {
  // testguard:ignore GUARD-DART-SEED-ECHO reason: legacy test
  test('echo test', () {
    expect(1, equals(1));
  });

  test('normal test', () {
    expect(2, equals(2));
  });
}
`

	suppressions := models.ParseSuppressions(source)
	if len(suppressions) != 1 {
		t.Fatalf("expected 1 suppression, got %d", len(suppressions))
	}

	if suppressions[0].RuleID != "GUARD-DART-SEED-ECHO" {
		t.Errorf("expected rule GUARD-DART-SEED-ECHO, got %s", suppressions[0].RuleID)
	}

	// Suppression on line 3 suppresses violations on line 3 and line 4 (the immediately following test)
	if !models.IsSuppressed(suppressions, "GUARD-DART-SEED-ECHO", 4) {
		t.Errorf("expected violation on line 4 to be suppressed")
	}

	if models.IsSuppressed(suppressions, "GUARD-DART-SEED-ECHO", 8) {
		t.Errorf("expected violation on line 8 NOT to be suppressed")
	}
}

func TestSuppressionRange(t *testing.T) {
	const (
		zeroRule = "GUARD-UNIV-ZERO"
		skipRule = "GUARD-UNIV-SKIP"
	)
	records := models.ParseSuppressions(`line one
// testguard:ignore GUARD-UNIV-ZERO reason: covered by the acceptance run
@Test
fun emptyTest() {
}
`)

	cases := []struct {
		name     string
		ruleID   string
		from, to int
		want     bool
	}{
		{"directive inside the range", zeroRule, 1, 4, true},
		{"directive above the range", zeroRule, 3, 4, false},
		{"range ends on the directive", zeroRule, 2, 2, true},
		{"range ends before it", zeroRule, 0, 1, false},
		{"another rule", skipRule, 1, 4, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := models.IsSuppressedInRange(records, tc.ruleID, tc.from, tc.to); got != tc.want {
				t.Errorf("expected %v for %s on lines %d to %d, got %v", tc.want, tc.ruleID, tc.from, tc.to, got)
			}
		})
	}
}

func TestSuppressionRangeHonoursAll(t *testing.T) {
	records := models.ParseSuppressions("// testguard:ignore ALL reason: whole file is a fixture\n")

	if !models.IsSuppressedInRange(records, "GUARD-UNIV-ZERO", 1, 2) {
		t.Errorf("expected an ALL directive to cover any rule")
	}
	if models.IsSuppressedInRange(records, "GUARD-UNIV-ZERO", 2, 3) {
		t.Errorf("expected the range to end before line 3")
	}
}
