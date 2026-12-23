package kotlin_test

import (
	"fmt"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/parser/kotlin"
)

func TestKotlinAdapter_ParameterizedAndRepeated(t *testing.T) {
	src := `
package test

import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.api.RepeatedTest
import org.junit.jupiter.api.Disabled
import org.junit.jupiter.api.Nested

class Outer {
    @ParameterizedTest
    fun paramTest(x: Int) {
        assert(x > 0)
    }

    @Nested
    class Inner {
        @RepeatedTest(5)
        fun repeated() {
            assertEquals(1, 1)
        }

        @Disabled("reason")
        @RepeatedTest(2)
        fun disabledTest() {
            fail("disabled")
        }
    }
}
`
	adapter := kotlin.NewAdapter()
	units, err := adapter.LocateTests([]byte(src), "OuterTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}

	if len(units) != 2 {
		t.Fatalf("expected 2 units, got %d", len(units))
	}

	if units[0].Name != "paramTest" || units[0].Scope != "Outer" {
		t.Errorf("unexpected unit 0: %+v", units[0])
	}
	if units[1].Name != "repeated" || units[1].Scope != "Outer > Inner" {
		t.Errorf("unexpected unit 1: %+v", units[1])
	}
}

func TestKotlinAdapter_KotestStyles(t *testing.T) {
	src := `
package test

import io.kotest.core.spec.style.FunSpec
import io.kotest.matchers.shouldBe

class MySpec : FunSpec({
    test("addition") {
        1 + 1 shouldBe 2
    }

    it("subtraction") {
        2 - 1 shouldBe 1
    }

    should("multiplication") {
        2 * 2 shouldBe 4
    }
})
`
	adapter := kotlin.NewAdapter()
	units, err := adapter.LocateTests([]byte(src), "MySpec.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}

	if len(units) != 3 {
		t.Fatalf("expected 3 units, got %d", len(units))
	}
	if units[0].Name != "addition" || len(units[0].Assertions) == 0 {
		t.Errorf("unit 0 issue: %+v", units[0])
	}
	if units[1].Name != "subtraction" || len(units[1].Assertions) == 0 {
		t.Errorf("unit 1 issue: %+v", units[1])
	}
	if units[2].Name != "multiplication" || len(units[2].Assertions) == 0 {
		t.Errorf("unit 2 issue: %+v", units[2])
	}
}

func TestKotlinAdapter_HelpersAndTurbine(t *testing.T) {
	src := `
package test

import org.junit.Test
import app.cash.turbine.test

class FlowTest {
    private fun assertCustom(x: Int) {
        assert(x > 0)
    }

    @Test
    fun testWithHelper() {
        assertCustom(10)
    }

    @Test
    fun testTurbine() = runTest {
        flow.test {
            awaitItem()
            awaitComplete()
        }
    }
}
`
	adapter := kotlin.NewAdapter()
	units, err := adapter.LocateTests([]byte(src), "FlowTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}

	if len(units) != 2 {
		t.Fatalf("expected 2 units, got %d", len(units))
	}

	if len(units[0].Assertions) == 0 {
		t.Errorf("expected testWithHelper to have assertion from helper, got 0")
	}
	if len(units[1].Assertions) == 0 {
		t.Errorf("expected testTurbine to have assertion awaitComplete, got 0")
	}
}

// Test Intent Record:
// ID: kotlin-generic-fail-reject-adjacent-comparison
// Requirements: review-corrective, recall.
// Owner: kotlin adapter; Contract: comparison expressions never count as fail assertions.
// Fault: scanning through adjacent expression statements can credit a later comparison as a generic call.
// Layer: unit; Cases: repeated newline-separated `fail < limit` expressions.
// Command: go test -count=1 ./pkg/parser/kotlin.
// Oracle: Kotlin type syntax requires a separator between completed adjacent type tokens.
// Boundaries: real Kotlin adapter; no mocks.
// TestKotlinAdapter_GenericFailAssertions pins which fail(...) spellings count
// as an explicit failure assertion. A generic or qualified fail call must not
// leave a test looking hollow, while a mention in a string/comment, a bare
// reference, or a non-invocation must not manufacture an assertion.
func TestKotlinAdapter_GenericFailAssertions(t *testing.T) {
	const wrapper = `package test

import org.junit.Test

class GenericFailTest {
    @Test
    fun failRecognition() {
%s
    }
}
`

	cases := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "plain fail call",
			body: `        fail("boom")`,
			want: true,
		},
		{
			name: "generic fail call",
			body: `        fail<Any>("boom")`,
			want: true,
		},
		{
			name: "generic fail call without arguments",
			body: `        fail<Any>()`,
			want: true,
		},
		{
			name: "nested type arguments",
			body: `        fail<Map<String, List<Int>>>("boom")`,
			want: true,
		},
		{
			name: "function type argument",
			body: `        fail<(String) -> Unit>("expected rejection")`,
			want: true,
		},
		{
			name: "nested function type argument",
			body: `        fail<Map<String, (Int) -> Unit>>("boom")`,
			want: true,
		},
		{
			name: "star projection type argument",
			body: `        fail<List<*>>("boom")`,
			want: true,
		},
		{
			name: "nested star projection type argument",
			body: `        fail<Map<String, List<*>>>("boom")`,
			want: true,
		},
		{
			name: "out projection type argument",
			body: `        fail<MutableList<out Number>>("boom")`,
			want: true,
		},
		{
			name: "in projection type argument",
			body: `        fail<MutableList<in String>>("boom")`,
			want: true,
		},
		{
			name: "backticked out is a type name",
			body: "        fail<`out`>(\"boom\")",
			want: true,
		},
		{
			name: "qualified generic call",
			body: `        someReceiver.fail<Any>("boom")`,
			want: true,
		},
		{
			name: "whitespace variation",
			body: `        fail < Any > ( "boom" )`,
			want: true,
		},
		{
			name: "comment inside type argument",
			body: `        fail<Any /* > */>("boom")`,
			want: true,
		},
		{
			name: "comment between name and call",
			body: `        fail /* generic */ <Any> /* invocation */ ( "boom" )`,
			want: true,
		},
		{
			name: "unterminated type argument",
			body: `        fail<Any("boom")`,
			want: false,
		},
		{
			name: "generic reference without invocation",
			body: `        val f = fail<Any>`,
			want: false,
		},
		{
			name: "generic reference followed by unrelated call",
			body: "        val f = fail<Any>\n        listOf(1)",
			want: false,
		},
		{
			name: "newline-separated comparisons",
			body: "        val fail = 0\n        val limit = 1\n        fail < limit\n        fail < limit\n        fail < limit",
			want: false,
		},
		{
			name: "comparison over statements",
			body: "        val fail = 1\n        val lower = fail < 2\n        val upper = 3 > (1)",
			want: false,
		},
		{
			name: "comparison ending at statement separator",
			body: `        val fail = 1; val lower = fail < limit;`,
			want: false,
		},
		{
			name: "generic reference with lambda but no invocation",
			body: `        fail<Any> { }`,
			want: false,
		},
		{
			name: "bare fail reference",
			body: `        val f = fail`,
			want: false,
		},
		{
			name: "string literal mention",
			body: `        val msg = "fail<Any>(\"boom\")"`,
			want: false,
		},
		{
			name: "line comment mention",
			body: `        // fail<Any>("boom")`,
			want: false,
		},
		{
			name: "block comment mention",
			body: `        /* fail<Any>("boom") */`,
			want: false,
		},
		{
			name: "identifier with fail prefix",
			body: `        failure<Any>("boom")`,
			want: false,
		},
		{
			name: "star after completed type token",
			body: `        fail<List<String *>>("boom")`,
			want: false,
		},
		{
			name: "variance modifier without type",
			body: `        fail<out>("boom")`,
			want: false,
		},
		{
			name: "comparison with multiplication",
			body: "        val fail = 1\n        val scaled = fail < limit * 2",
			want: false,
		},
		{
			name: "hollow test",
			body: `        val x = 1`,
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := fmt.Sprintf(wrapper, tc.body)
			units, err := kotlin.NewAdapter().LocateTests([]byte(src), "GenericFailTest.kt")
			if err != nil {
				t.Fatalf("LocateTests error: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("expected 1 unit, got %d", len(units))
			}

			got := false
			for _, a := range units[0].Assertions {
				if a == "fail" || a == ".fail" {
					got = true
					break
				}
			}
			if got != tc.want {
				t.Errorf("fail assertion credited = %v, want %v (assertions: %v)", got, tc.want, units[0].Assertions)
			}
		})
	}
}

// Test Intent Record:
// ID: kotlin-expression-bodied-asserting-helpers
// Requirements: review-corrective, recall.
// Owner: kotlin adapter; Contract: a same-file helper that asserts in an expression body earns credit for its callers.
// Fault: findAssertingHelpers only read brace bodies, so `fun helper(...) = runBlocking(...) { asserts }` was invisible and its callers looked hollow.
// Layer: unit; Cases: runBlocking expression body, direct expression assertion, helper without assertions, assertions only in literals/comments, bare reference, cross-file helper.
// Command: go test -count=1 ./pkg/parser/kotlin.
// Oracle: only an in-file helper whose own body contributes an assertion may credit a caller; the expression-body scan stops at the line break so it cannot borrow a later declaration's body.
// Boundaries: real Kotlin adapter; no mocks.
func TestKotlinAdapter_ExpressionBodiedAssertingHelpers(t *testing.T) {
	src := `package test

import kotlinx.coroutines.runBlocking
import org.junit.Test

class AppTest {
    private fun checkZip(url: String) = runBlocking(Dispatchers.IO) {
        val outFile = java.io.File(url)
        assertTrue("exists", outFile.exists())
        assertEquals(1, outFile.length())
    }

    private fun directAssert(actual: Int) = assertEquals(1, actual)

    private fun noAssertions(url: String) = runBlocking(Dispatchers.IO) {
        println(url)
    }

    private fun literalOnly(url: String) = runBlocking(Dispatchers.IO) {
        println("assertTrue(true)")
        // assertEquals(1, 1)
    }

    private fun bareReference() = checkZip

    @Test
    fun testZip() =
        checkZip("url") { file, _, _ ->
            file.close()
        }

    @Test
    fun testDirect() = directAssert(1)

    @Test
    fun testHollowHelper() = noAssertions("url")

    @Test
    fun testLiteralOnly() = literalOnly("url")

    @Test
    fun testBareReference() = bareReference()

    @Test
    fun testCrossFileHelper() = external.fileHelper("url")
}
`
	units, err := kotlin.NewAdapter().LocateTests([]byte(src), "AppTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}

	want := []struct {
		name       string
		assertions []string
		hollow     bool
	}{
		{name: "testZip", assertions: []string{"checkZip"}},
		{name: "testDirect", assertions: []string{"directAssert"}},
		{name: "testHollowHelper", hollow: true},
		{name: "testLiteralOnly", hollow: true},
		{name: "testBareReference", hollow: true},
		{name: "testCrossFileHelper", hollow: true},
	}
	if len(units) != len(want) {
		t.Fatalf("expected %d units, got %d: %+v", len(want), len(units), names(units))
	}
	for i, w := range want {
		unit := units[i]
		if unit.Name != w.name || unit.Scope != "AppTest" {
			t.Errorf("unit %d: expected name=%q scope=AppTest, got name=%q scope=%q", i, w.name, unit.Name, unit.Scope)
		}
		if w.hollow {
			if len(unit.Assertions) != 0 {
				t.Errorf("unit %q: expected no assertions, got %v", w.name, unit.Assertions)
			}
			continue
		}
		found := false
		for _, a := range unit.Assertions {
			if a == w.assertions[0] {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("unit %q: expected helper assertion %q, got %v", w.name, w.assertions[0], unit.Assertions)
		}
	}
}

// TestKotlinAdapter_DisabledClassDelegationHeaders pins delegation expressions
// in a class header: anything up to the body brace is part of the header, so a
// @Disabled class keeps its body and its tests never run.
func TestKotlinAdapter_DisabledClassDelegationHeaders(t *testing.T) {
	headers := []struct {
		name   string
		header string
	}{
		{name: "non-null assertion", header: "a!!"},
		{name: "callable reference", header: "A::b"},
		{name: "index expression", header: "a[0]"},
		{name: "cast", header: "a as A"},
		{name: "generic factory", header: "make<B, C>()"},
		{name: "chained call", header: "a.b()\n        .c()"},
		{name: "line break before the body", header: "a\n        "},
		{name: "comma after the delegate", header: "a, B"},
	}
	for _, tc := range headers {
		t.Run(tc.name, func(t *testing.T) {
			src := "@Disabled class D(a: A?) : A by " + tc.header + "{ @Test fun x() {} }"
			units, err := kotlin.NewAdapter().LocateTests([]byte(src), "DTest.kt")
			if err != nil {
				t.Fatalf("LocateTests error: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("expected 1 unit, got %d: %+v", len(units), names(units))
			}
			if units[0].Name != "x" || units[0].Scope != "D" {
				t.Errorf("expected name=x scope=D, got name=%q scope=%q", units[0].Name, units[0].Scope)
			}
			if !units[0].NeverRuns {
				t.Errorf("expected x never to run in a disabled class")
			}
		})
	}
}

// TestKotlinAdapter_DelegationEndsAtLineBreak keeps a class header from
// swallowing the next declaration when the delegate ends the line.
func TestKotlinAdapter_DelegationEndsAtLineBreak(t *testing.T) {
	src := "class D(a: A) : A by a\n@Test fun next() { assertEquals(1, 1) }"
	units, err := kotlin.NewAdapter().LocateTests([]byte(src), "DTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d: %+v", len(units), names(units))
	}
	if units[0].Name != "next" || units[0].Scope != "" {
		t.Errorf("expected name=next scope=\"\", got name=%q scope=%q", units[0].Name, units[0].Scope)
	}
}

// TestKotlinAdapter_ComposableFunctionTypeReturn reads a function type behind
// an annotation as the return type, so the helper keeps its asserting body.
func TestKotlinAdapter_ComposableFunctionTypeReturn(t *testing.T) {
	src := `class AppTest {
    fun wrapper(x: Boolean): @Composable () -> Unit = { assertTrue(x) }

    @Test
    fun testWrapped() {
        wrapper(true)
    }
}`
	units, err := kotlin.NewAdapter().LocateTests([]byte(src), "AppTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d: %+v", len(units), names(units))
	}
	got := units[0].Assertions
	if len(got) != 1 || got[0] != "wrapper" {
		t.Errorf("expected the one wrapper assertion, got %v", got)
	}
}

// TestKotlinAdapter_HelperWithWhereClause recognizes a helper constrained by a
// where clause, so its callers keep the helper's assertion.
func TestKotlinAdapter_HelperWithWhereClause(t *testing.T) {
	src := `class AppTest {
    fun <T> same(a: T, b: T) where T : Comparable<T> { assertEquals(a, b) }

    @Test
    fun testSame() {
        same(1, 1)
    }
}`
	units, err := kotlin.NewAdapter().LocateTests([]byte(src), "AppTest.kt")
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d: %+v", len(units), names(units))
	}
	got := units[0].Assertions
	if len(got) != 1 || got[0] != "same" {
		t.Errorf("expected the one same assertion, got %v", got)
	}
}

// TestKotlinAdapter_DelegationEndsAfterLiteral keeps a literal behind `by`
// from crossing the line break and taking the next declaration's brace.
func TestKotlinAdapter_DelegationEndsAfterLiteral(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		scope string
	}{
		{
			name:  "test behind the literal",
			src:   "class D(a: A) : A by a of \"x\"\n@Test fun next() { assertEquals(1, 1) }",
			scope: "",
		},
		{
			name:  "class behind the literal",
			src:   "class A(a: X) : X by a of \"x\"\nclass B { @Test fun next() { assertEquals(1, 1) } }",
			scope: "B",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units, err := kotlin.NewAdapter().LocateTests([]byte(tc.src), "DTest.kt")
			if err != nil {
				t.Fatalf("LocateTests error: %v", err)
			}
			if len(units) != 1 {
				t.Fatalf("expected 1 unit, got %d: %+v", len(units), names(units))
			}
			if units[0].Name != "next" || units[0].Scope != tc.scope {
				t.Errorf("expected name=next scope=%q, got name=%q scope=%q", tc.scope, units[0].Name, units[0].Scope)
			}
		})
	}
}

// TestKotlinAdapter_ClassRangeCoversDeclaration pins that a class range spans
// its whole declaration, so tests in a constructor block before the body still
// belong to the class and see its disabled state, while a bodyless class does
// not reach the declaration behind it.
func TestKotlinAdapter_ClassRangeCoversDeclaration(t *testing.T) {
	type want struct {
		name  string
		scope string
		never bool
	}
	cases := []struct {
		name string
		src  string
		want []want
	}{
		{
			name: "ignored FunSpec with a companion body",
			src:  `@Ignored class A : FunSpec({ test("empty") {} }) { companion object { val a = 1 } }`,
			want: []want{{name: "empty", scope: "A", never: true}},
		},
		{
			name: "ignored class with two lambda arguments",
			src:  `@Ignored class A : Base(a = { 1 }, body = { test("empty") {} })`,
			want: []want{{name: "empty", scope: "A", never: true}},
		},
		{
			name: "FunSpec constructor block and body",
			src:  `class A : FunSpec({ test("x") { run() } }) { @Test fun y() { run() } }`,
			want: []want{{name: "x", scope: "A"}, {name: "y", scope: "A"}},
		},
		{
			name: "bodyless disabled class before a test",
			src:  "class Outer { @Disabled data class O(val i: Int)\n@Test fun after() {} }",
			want: []want{{name: "after", scope: "Outer"}},
		},
		{
			name: "bodyless inner class before a test",
			src:  "@Disabled class Outer { class Inner(val i: Int) : Base({ 1 })\n@Test fun after() {} }",
			want: []want{{name: "after", scope: "Outer", never: true}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units, err := kotlin.NewAdapter().LocateTests([]byte(tc.src), "RangeTest.kt")
			if err != nil {
				t.Fatalf("LocateTests error: %v", err)
			}
			if len(units) != len(tc.want) {
				t.Fatalf("expected %d units, got %d: %+v", len(tc.want), len(units), names(units))
			}
			for i, w := range tc.want {
				if units[i].Name != w.name || units[i].Scope != w.scope || units[i].NeverRuns != w.never {
					t.Errorf("unit %d: expected name=%q scope=%q never=%v, got name=%q scope=%q never=%v",
						i, w.name, w.scope, w.never, units[i].Name, units[i].Scope, units[i].NeverRuns)
				}
			}
		})
	}
}
