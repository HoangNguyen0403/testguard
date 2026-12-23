package kotlin_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/engine"
	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	"github.com/HoangNguyen0403/testguard/pkg/parser/kotlin"
)

// locate parses one Kotlin source and returns the units the adapter reports.
func locate(t *testing.T, src string) []parser.TestUnit {
	t.Helper()
	units, err := kotlin.NewAdapter().LocateTests([]byte(src), "CaseTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}
	return units
}

// unitNamed returns the single unit with name.
func unitNamed(t *testing.T, units []parser.TestUnit, name string) parser.TestUnit {
	t.Helper()
	for _, unit := range units {
		if unit.Name == name {
			return unit
		}
	}
	t.Fatalf("no unit named %q in %+v", name, units)
	return parser.TestUnit{}
}

// lineOf returns the 1-based line holding want, or 0 when it is absent.
func lineOf(src, want string) int {
	for i, line := range strings.Split(src, "\n") {
		if strings.Contains(line, want) {
			return i + 1
		}
	}
	return 0
}

// callsEqual reports whether two call lists hold the same names in order.
func callsEqual(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// TestKotlinAdapter_EmptyBody pins which bodies count as empty. A block body
// with only whitespace and comments is empty; a body holding a string or a
// statement is not, and an expression body is never a block body.
func TestKotlinAdapter_EmptyBody(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want bool
	}{
		{
			name: "empty function body",
			src: `class CaseTest {
    @Test
    fun emptyOne() {
    }
}`,
			want: true,
		},
		{
			name: "line and nested block comments",
			src: `class CaseTest {
    @Test
    fun commentOnly() {
        // later
        /* outer /* inner */ still a comment */
    }
}`,
			want: true,
		},
		{
			name: "string is not empty",
			src: `class CaseTest {
    @Test
    fun stringOnly() {
        "only a string"
    }
}`,
			want: false,
		},
		{
			name: "expression body is not a block body",
			src: `class CaseTest {
    @Test
    fun expressionBody() = Unit
}`,
			want: false,
		},
		{
			name: "empty Kotest block",
			src: `class MySpec : FunSpec({
    test("empty block") {
    }
})`,
			want: true,
		},
		{
			name: "comment-only Kotest block",
			src: `class MySpec : FunSpec({
    test("comment block") {
        // later
    }
})`,
			want: true,
		},
		{
			name: "Kotest block with a call",
			src: `class MySpec : FunSpec({
    test("working block") {
        render()
    }
})`,
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units := locate(t, tc.src)
			if len(units) != 1 {
				t.Fatalf("expected 1 unit, got %+v", units)
			}
			if units[0].EmptyBody != tc.want {
				t.Errorf("EmptyBody = %v, want %v", units[0].EmptyBody, tc.want)
			}
		})
	}
}

// TestKotlinAdapter_NeverRunsClasses pins the class rules: the class that
// directly holds the test, and every @Nested class outwards, must be checked;
// a plain nested class runs even inside a disabled class, and conditional
// annotations do not disable anything.
func TestKotlinAdapter_NeverRunsClasses(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		testName string
		want     bool
	}{
		{
			name: "disabled class with an argument",
			src: `@Disabled("later")
class CaseTest {
    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "ignored class",
			src: `@Ignore
class CaseTest {
    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "package-qualified disabled class with a comment",
			src: `// The platform is not ready.
@org.junit.jupiter.api.Disabled("later") /* between annotations */
@Suppress("unused")
class CaseTest {
    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "nested inner class of a disabled class",
			src: `@Disabled("later")
class CaseTest {
    @Nested
    inner class Inner {
        @Test
        fun testOne() {
        }
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "plain nested class of a disabled class runs",
			src: `@Disabled("later")
class CaseTest {
    class Inner {
        @Test
        fun testOne() {
        }
    }
}`,
			testName: "testOne",
			want:     false,
		},
		{
			name: "annotations and inner modifier on one line",
			src: `class CaseTest {
    @Disabled("later") @Nested inner class Inner {
        @Test
        fun testOne() {
        }
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled class after a lazy member",
			src: `@Disabled("later")
class CaseTest {
    private val value by lazy { load() }

    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "class after a disabled class runs",
			src: `@Disabled("later")
class DisabledTest {
    @Test
    fun ignored() {
    }
}

class CaseTest {
    @Test
    fun testOne() {
        render()
    }
}`,
			testName: "testOne",
			want:     false,
		},
		{
			name: "conditional annotation does not disable",
			src: `@DisabledOnOs(OS.WINDOWS)
class CaseTest {
    @Test
    fun testOne() {
        render()
    }
}`,
			testName: "testOne",
			want:     false,
		},
		{
			name: "disabled interface",
			src: `@Disabled("later")
interface CaseTest {
    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled object",
			src: `@Ignore
object CaseTest {
    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "data class modifier is not an annotation boundary",
			src: `@Disabled("later")
private data class CaseTest(
    val name: String,
) {
    @Test
    fun testOne() {
    }
}`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled class with close bracket in reason",
			src: `@Disabled("a) b")
class CaseTest { @Test fun testOne() {} }`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled class with open parenthesis in reason",
			src: `@Disabled("a ( b")
class CaseTest { @Test fun testOne() {} }`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled class with open brace in reason",
			src: `@Disabled("a { b")
class CaseTest { @Test fun testOne() {} }`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled class with close bracket in reason",
			src: `@Disabled("a ] b")
class CaseTest { @Test fun testOne() {} }`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "disabled object with close bracket in reason",
			src: `@Disabled("a) b")
object CaseTest { @Test fun testOne() {} }`,
			testName: "testOne",
			want:     true,
		},
		{
			name: "@Ignored class",
			src: `@Ignored
class MySpec : FunSpec({
    test("ignored") {}
})`,
			testName: "ignored",
			want:     true,
		},
		{
			name: "qualified @Ignored class with reason",
			src: `@io.kotest.core.annotation.Ignored("later")
class MySpec : FunSpec({
    test("ignored") {}
})`,
			testName: "ignored",
			want:     true,
		},
		{
			name: "bracketed Disabled class annotation",
			src: `@[Disabled Suppress("x")]
class A { @Test fun a() {} }`,
			testName: "a",
			want:     true,
		},
		{
			name: "bracketed Nested and Disabled inner class annotations",
			src: `class A {
    @[Nested Disabled] inner class B { @Test fun a() {} }
}`,
			testName: "a",
			want:     true,
		},
		{
			name: "disabled class with a multi-line literal in a member",
			src: `@Disabled
class CaseTest {
    val a = run { """
        text
    """ }
    @Test fun inside() {}
}`,
			testName: "inside",
			want:     true,
		},
		{
			name: "disabled class with a multi-line check as the last statement",
			src: `@Disabled
class CaseTest {
    @Test
    fun earlier() {
        check("""
            text
        """) }
    @Test fun inside() {}
}`,
			testName: "inside",
			want:     true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unit := unitNamed(t, locate(t, tc.src), tc.testName)
			if unit.NeverRuns != tc.want {
				t.Errorf("NeverRuns = %v, want %v", unit.NeverRuns, tc.want)
			}
		})
	}
}

func TestKotlinAdapter_FunctionAnnotationComments(t *testing.T) {
	cases := []struct {
		name           string
		src            string
		testName       string
		wantDiscovered bool
		wantEmpty      bool
		wantNeverRuns  bool
		wantCalls      []string
	}{
		{
			name:     "k1 block comment between annotations",
			src:      `@Disabled /* later */ @Test fun k1() {}`,
			testName: "k1",
		},
		{
			name:     "k2 line comment between annotations",
			src:      "@Disabled // flaky on CI\n@Test fun k2() {}",
			testName: "k2",
		},
		{
			name:           "k3 block comment after Test",
			src:            `@Test /* case */ fun k3() { render() }`,
			testName:       "k3",
			wantDiscovered: true,
			wantCalls:      []string{"render"},
		},
		{
			name:           "k4 line comment after Test",
			src:            "@Test // GH-123\nfun k4() { render() }",
			testName:       "k4",
			wantDiscovered: true,
			wantCalls:      []string{"render"},
		},
		{
			name:           "k5 block comment before fun",
			src:            "@Test\n/* a block comment */\nfun k5() {}",
			testName:       "k5",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:           "k6 KDoc between Test and fun",
			src:            `@Test /** doc */ fun k6() {}`,
			testName:       "k6",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:           "k7 line comment text is not an annotation",
			src:            "// just a comment with @Disabled in it\n@Test fun k7() {}",
			testName:       "k7",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:           "k8 block comment text is not an annotation",
			src:            `/* @Disabled */ @Test fun k8() {}`,
			testName:       "k8",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:           "k9 KDoc text is not an annotation",
			src:            "/** A KDoc block with \"@Ignore\" in its text. */\n@Test fun k9() {}",
			testName:       "k9",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:           "multiline DisplayName before Test",
			src:            "@DisplayName(\"\"\"\na name\n\"\"\") @Test fun named() {}",
			testName:       "named",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:     "k10 line comments do not disconnect Disabled",
			src:      "@Test\n// explains the test\n@Disabled\nfun k10() {}",
			testName: "k10",
		},
		{
			name:           "comment between fun and name",
			src:            "@Test fun /* name */ k11() { render() }",
			testName:       "k11",
			wantDiscovered: true,
			wantCalls:      []string{"render"},
		},
		{
			name:           "comment between parameters and body",
			src:            "@Test fun k12() /* body */ { render() }",
			testName:       "k12",
			wantDiscovered: true,
			wantCalls:      []string{"render"},
		},
		{
			name:           "comment before expression body",
			src:            "@Test fun k13() /* equals */ = render()",
			testName:       "k13",
			wantDiscovered: true,
			wantCalls:      []string{"render"},
		},
		{
			name:     "bracketed Test and Disabled",
			src:      "@[Test Disabled] fun a() {}",
			testName: "a",
		},
		{
			name:     "bracketed Disabled with argument and Test",
			src:      `@[Disabled("x") Test] fun a() {}`,
			testName: "a",
		},
		{
			name:           "bracketed Test and DisplayName with bracket in argument",
			src:            `@[Test DisplayName("a ] b")] fun a() {}`,
			testName:       "a",
			wantDiscovered: true,
			wantEmpty:      true,
		},
		{
			name:           "single bracketed Test",
			src:            `@[Test] fun a() { render() }`,
			testName:       "a",
			wantDiscovered: true,
			wantCalls:      []string{"render"},
		},
		{
			name:           "bracketed Suppress then Test",
			src:            `@[Suppress("x")] @Test fun a() {}`,
			testName:       "a",
			wantDiscovered: true,
			wantEmpty:      true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units := locate(t, tc.src)
			var got parser.TestUnit
			found := false
			for _, unit := range units {
				if unit.Name == tc.testName {
					got = unit
					found = true
					break
				}
			}
			if found != tc.wantDiscovered {
				t.Fatalf("discovered = %v, want %v; units = %+v", found, tc.wantDiscovered, units)
			}
			if !found {
				return
			}
			if got.EmptyBody != tc.wantEmpty {
				t.Errorf("EmptyBody = %v, want %v", got.EmptyBody, tc.wantEmpty)
			}
			if got.NeverRuns != tc.wantNeverRuns {
				t.Errorf("NeverRuns = %v, want %v", got.NeverRuns, tc.wantNeverRuns)
			}
			if !callsEqual(got.Calls, tc.wantCalls) {
				t.Errorf("Calls = %v, want %v", got.Calls, tc.wantCalls)
			}
		})
	}
}

func TestKotlinAdapter_ClassWithoutBodyDoesNotCaptureFollowingClass(t *testing.T) {
	source := `@Disabled
data class Data(val a: Int)

class Next {
    @Test fun a() {}
}`
	unit := unitNamed(t, locate(t, source), "a")
	if !unit.EmptyBody || unit.NeverRuns {
		t.Errorf("following class facts = (EmptyBody %v, NeverRuns %v), want (true, false)", unit.EmptyBody, unit.NeverRuns)
	}
}

func TestKotlinAdapter_EmptyDisabledTestKeepsBothFacts(t *testing.T) {
	source := `@Disabled("later")
class CaseTest {
    @Test
    fun emptyTest() {
    }
}`
	unit := unitNamed(t, locate(t, source), "emptyTest")
	if !unit.EmptyBody || !unit.NeverRuns {
		t.Errorf("disabled empty test facts = (EmptyBody %v, NeverRuns %v), want both true", unit.EmptyBody, unit.NeverRuns)
	}
}

// TestKotlinAdapter_NeverRunsKotestBlocks pins the Kotest rules: a title that
// starts with "!", an xdescribe or xcontext around the block, and a describe
// or context whose title starts with "!" all mean the block never runs.
func TestKotlinAdapter_NeverRunsKotestBlocks(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		testName string
		want     bool
	}{
		{
			name: "title starts with a bang",
			src: `class MySpec : FunSpec({
    test("!later") {
    }
})`,
			testName: "!later",
			want:     true,
		},
		{
			name: "plain title runs",
			src: `class MySpec : FunSpec({
    test("now") {
    }
})`,
			testName: "now",
			want:     false,
		},
		{
			name: "it inside xdescribe",
			src: `class MySpec : FunSpec({
    xdescribe("group") {
        it("nested") {
        }
    }
})`,
			testName: "nested",
			want:     true,
		},
		{
			name: "it inside xcontext",
			src: `class MySpec : FunSpec({
    xcontext("group") {
        it("nested") {
        }
    }
})`,
			testName: "nested",
			want:     true,
		},
		{
			name: "it inside a bang describe",
			src: `class MySpec : FunSpec({
    describe("!group") {
        it("nested") {
        }
    }
})`,
			testName: "nested",
			want:     true,
		},
		{
			name: "it inside a plain context runs",
			src: `class MySpec : FunSpec({
    context("group") {
        it("nested") {
        }
    }
})`,
			testName: "nested",
			want:     false,
		},
		{
			name: "disabled context config",
			src: `class MySpec : FunSpec({
    context("off").config(enabled = false) {
        test("nested") {}
    }
})`,
			testName: "nested",
			want:     true,
		},
		{
			name: "disabled context config before the last argument",
			src: `class MySpec : FunSpec({
    context("off").config(enabled = false, timeout = 5.seconds) {
        test("a") {}
    }
})`,
			testName: "a",
			want:     true,
		},
		{
			name: "disabled describe config with other arguments",
			src: `class MySpec : FunSpec({
    describe("off").config(timeout = 5.seconds, enabled = false) {
        it("nested") {}
    }
})`,
			testName: "nested",
			want:     true,
		},
		{
			name: "conditional enabled config runs",
			src: `class MySpec : FunSpec({
    context("on").config(enabled = isLinux) {
        test("nested") {}
    }
})`,
			testName: "nested",
			want:     false,
		},
		{
			name: "tags config runs",
			src: `class MySpec : FunSpec({
    context("on").config(tags = setOf(Slow)) {
        test("nested") {}
    }
})`,
			testName: "nested",
			want:     false,
		},
		{
			name: "Kotest block in a disabled class",
			src: `@Disabled("later")
class MySpec : FunSpec({
    test("nested") {
    }
})`,
			testName: "nested",
			want:     true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unit := unitNamed(t, locate(t, tc.src), tc.testName)
			if unit.NeverRuns != tc.want {
				t.Errorf("NeverRuns = %v, want %v", unit.NeverRuns, tc.want)
			}
		})
	}
}

// TestKotlinAdapter_Calls pins the listing rule: calls appear once each in
// source order, literals and expression-only words are not calls, and a test
// with a recognised check keeps its calls empty.
func TestKotlinAdapter_Calls(t *testing.T) {
	cases := []struct {
		name      string
		src       string
		testName  string
		want      []string
		asserting bool
	}{
		{
			name: "one call",
			src: `class CaseTest {
    @Test
    fun testOne() {
        render()
    }
}`,
			testName: "testOne",
			want:     []string{"render"},
		},
		{
			name: "comments do not contribute calls",
			src: `class CaseTest {
    @Test
    fun a() {
        // check() later
        render() /* open() */
    }
}`,
			testName: "a",
			want:     []string{"render"},
		},
		{
			name: "string only",
			src: `class CaseTest {
    @Test
    fun testOne() {
        "only a string"
    }
}`,
			testName: "testOne",
			want:     []string{},
		},
		{
			name: "expression body with a bare value",
			src: `class CaseTest {
    @Test
    fun testOne() = Unit
}`,
			testName: "testOne",
			want:     []string{},
		},
		{
			name: "expression body with a trailing lambda",
			src: `class CaseTest {
    @Test
    fun testOne() = runTest {
        load()
    }
}`,
			testName: "testOne",
			want:     []string{"runTest", "load"},
		},
		{
			name: "OkHttp excerpt",
			src: `class CallTest {
    @Test
    fun get_HTTPS() {
        enableTls()
        get()
    }
}`,
			testName: "get_HTTPS",
			want:     []string{"enableTls", "get"},
		},
		{
			name: "recognised check keeps calls empty",
			src: `class CaseTest {
    @Test
    fun testOne() {
        assertEquals(1, value)
    }
}`,
			testName:  "testOne",
			asserting: true,
		},
		{
			name: "Kotest block with a call",
			src: `class MySpec : FunSpec({
    test("block") {
        render()
    }
})`,
			testName: "block",
			want:     []string{"render"},
		},
		{
			name: "Kotest comments do not contribute calls",
			src: `class MySpec : FunSpec({
    test("a") {
        // check() later
        render() /* open() */
    }
})`,
			testName: "a",
			want:     []string{"render"},
		},
		{
			name: "Kotest block with a check keeps calls empty",
			src: `class MySpec : FunSpec({
    test("block") {
        1 shouldBe 1
    }
})`,
			testName:  "block",
			asserting: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unit := unitNamed(t, locate(t, tc.src), tc.testName)
			if tc.asserting {
				if len(unit.Assertions) == 0 {
					t.Fatalf("expected a recognised check, got %v", unit.Assertions)
				}
				if len(unit.Calls) != 0 {
					t.Errorf("Calls = %v, want none when a check was recognised", unit.Calls)
				}
				return
			}
			if len(unit.Assertions) != 0 {
				t.Fatalf("unexpected assertions %v", unit.Assertions)
			}
			if !callsEqual(unit.Calls, tc.want) {
				t.Errorf("Calls = %v, want %v", unit.Calls, tc.want)
			}
		})
	}
}

// TestKotlinAdapter_DeclLine pins the declaration line: it is the first
// annotation line when the annotations stand above the function, and zero when
// the annotation is on the function line.
func TestKotlinAdapter_DeclLine(t *testing.T) {
	annotated := `class CaseTest {
    // comment between the annotations
    @Test
    @Throws(Exception::class)
    fun testOne() {
    }
}`
	unit := unitNamed(t, locate(t, annotated), "testOne")
	if want := lineOf(annotated, "@Test"); unit.DeclLine != want {
		t.Errorf("DeclLine = %d, want %d", unit.DeclLine, want)
	}

	sameLine := `class CaseTest {
    @Test fun testOne() {
    }
}`
	bracketInAnnotationString := `class CaseTest {
    @DisplayName("a) b")
    @Test
    fun testOne() {
    }
}`
	unit = unitNamed(t, locate(t, bracketInAnnotationString), "testOne")
	if want := lineOf(bracketInAnnotationString, "@DisplayName"); unit.DeclLine != want {
		t.Errorf("DeclLine = %d, want %d", unit.DeclLine, want)
	}

	unit = unitNamed(t, locate(t, sameLine), "testOne")
	if unit.DeclLine != 0 {
		t.Errorf("DeclLine = %d, want 0 for an annotation on the fun line", unit.DeclLine)
	}
}

// TestKotlinIgnoreLineAboveAnnotation proves through the engine that an ignore
// line above the annotations suppresses the finding, and that the same test
// without the line still reports one.
func TestKotlinIgnoreLineAboveAnnotation(t *testing.T) {
	const withoutLine = `package demo

import org.junit.Test

class IgnoreLineTest {
    @Test
    fun countedEmpty() {
    }
}
`
	const withLine = `package demo

import org.junit.Test

class IgnoreLineTest {
    // testguard:ignore GUARD-UNIV-ZERO reason: empty on purpose
    @Test
    fun countedEmpty() {
    }
}
`
	cases := []struct {
		name      string
		src       string
		wantCount int
	}{
		{name: "without the ignore line", src: withoutLine, wantCount: 1},
		{name: "with the ignore line", src: withLine, wantCount: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "IgnoreLineTest.kt")
			if err := os.WriteFile(path, []byte(tc.src), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			res, err := engine.New().Run(engine.Options{TargetPaths: []string{dir}})
			if err != nil {
				t.Fatalf("engine run: %v", err)
			}
			var findings []models.Violation
			for _, finding := range res.Report.Findings {
				if finding.RuleID == "GUARD-UNIV-ZERO" {
					findings = append(findings, finding)
				}
			}
			if len(findings) != tc.wantCount {
				t.Fatalf("got %d GUARD-UNIV-ZERO findings, want %d: %+v", len(findings), tc.wantCount, findings)
			}
			if tc.wantCount == 1 {
				if want := lineOf(tc.src, "fun countedEmpty"); findings[0].LineNumber != want {
					t.Errorf("finding line = %d, want %d", findings[0].LineNumber, want)
				}
				if findings[0].Evidence == nil || findings[0].Evidence.Verdict != models.VerdictEmptyTest {
					t.Errorf("expected empty_test evidence, got %+v", findings[0].Evidence)
				}
			}
		})
	}
}
