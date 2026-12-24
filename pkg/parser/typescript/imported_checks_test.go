package typescript_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// locateOne returns the single test unit of a source that holds exactly one
// test.
func locateOne(t *testing.T, src string) parser.TestUnit {
	t.Helper()
	units, err := ts.NewAdapter().LocateTests([]byte(src), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("got %d tests, want 1\nsource:\n%s", len(units), src)
	}
	return units[0]
}

func checkCount(t *testing.T, src string) int {
	t.Helper()
	return len(locateOne(t, src).Assertions)
}

func bodyOf(body string) string {
	return "it('t', () => {\n" + body + "\n})"
}

func TestImportedChecks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"assert module", "import { ok } from 'assert'\n" + bodyOf("ok(value)"), 1},
		{"node:assert", "import { strictEqual } from 'node:assert'\n" + bodyOf("strictEqual(a, b)"), 1},
		{"node:assert/strict", "import { strictEqual } from 'node:assert/strict'\n" + bodyOf("strictEqual(a, b)"), 1},
		{"std assert", "import { equal } from '@std/assert'\n" + bodyOf("equal(a, b)"), 1},
		{"relative assert with an extension", "import { same } from '../utils/assert.ts'\n" + bodyOf("same(a, b)"), 1},
		{"effect vitest utils", "import { deepStrictEqual } from '@effect/vitest/utils'\n" + bodyOf("deepStrictEqual(a, b)"), 1},
		{"renamed on import", "import { strictEqual as same } from 'node:assert'\n" + bodyOf("same(a, b)"), 1},
		{"over several lines", "import {\n  strictEqual,\n  deepStrictEqual,\n} from 'node:assert'\n" + bodyOf("deepStrictEqual(a, b)"), 1},

		{"a module that is no assert module", "import { strictEqual } from './helpers'\n" + bodyOf("strictEqual(a, b)"), 0},
		{"an error class", "import { AssertionError } from 'node:assert'\n" + bodyOf("AssertionError('failed')"), 0},
		{"a default import", "import check from 'node:assert'\n" + bodyOf("check(value)"), 0},
		{"a namespace import", "import * as checks from 'node:assert'\n" + bodyOf("checks(value)"), 0},
		{"a member call", "import { strictEqual } from 'node:assert'\n" + bodyOf("expect.strictEqual(a, b)"), 0},
		{"hidden by the test body", "import { strictEqual } from 'node:assert'\n" + bodyOf("const strictEqual = () => {}\nstrictEqual(a, b)"), 0},

		{"require in the test body", bodyOf("const { equal } = require('node:assert')\nequal(a, b)"), 1},
		{"require in another function", "function helper() { const { ok } = require('node:assert') }\n" + bodyOf("ok(a)"), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkCount(t, tc.src); got != tc.want {
				t.Fatalf("got %d checks, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestImportedChecksInHelpers checks that a helper of the file which only calls
// an imported check is credited, so the import is registered before the helpers
// of the file are collected.
func TestImportedChecksInHelpers(t *testing.T) {
	src := "import { strictEqual } from 'node:assert'\n" +
		"function checkSame(a, b) { strictEqual(a, b) }\n" +
		bodyOf("checkSame(a, b)")
	unit := locateOne(t, src)
	if len(unit.Assertions) != 1 || unit.Assertions[0] == "" {
		t.Fatalf("got assertions %v, want the call to checkSame", unit.Assertions)
	}
}

// TestHelperChainIsOneHop checks that a helper is credited by its own body only:
// a helper that calls another helper asserts nothing, whichever stands first.
func TestHelperChainIsOneHop(t *testing.T) {
	declarations := "function a() { expect(value).toBe(1) }\nfunction b() { a() }\n"
	reversed := "function b() { a() }\nfunction a() { expect(value).toBe(1) }\n"
	for name, src := range map[string]string{"a first": declarations, "b first": reversed} {
		t.Run(name, func(t *testing.T) {
			if got := checkCount(t, src+bodyOf("b()")); got != 0 {
				t.Fatalf("got %d checks for a test that calls b, want 0", got)
			}
			if got := checkCount(t, src+bodyOf("a()")); got != 1 {
				t.Fatalf("got %d checks for a test that calls a, want 1", got)
			}
		})
	}
}

// TestAsConstBeforeACheck checks that `as const` declares nothing, so the check
// behind it is still seen in code without semicolons.
func TestAsConstBeforeACheck(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"expect", bodyOf("const attribute = { type: 'json' } as const\n\nexpect(isDisplayable(attribute)).toBeFalsy()")},
		{"imported check", "import { strictEqual } from 'node:assert'\n" +
			bodyOf("const attribute = { type: 'json' } as const\n\nstrictEqual(attribute.type, 'json')")},
		{"conventional helper", bodyOf("const attribute = { type: 'json' } as const\n\nexpectValid(attribute)")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkCount(t, tc.src); got != 1 {
				t.Fatalf("got %d checks, want 1\nsource:\n%s", got, tc.src)
			}
		})
	}
}

func TestImportedChecksMeta(t *testing.T) {
	// Only the checks a test's own body names are carried, in order of first use.
	twoTests := "import { strictEqual as same, ok } from 'node:assert'\n" +
		"it('t', () => {\n  ok(a)\n  same(b)\n})\n" +
		"it('u', () => {\n  same(c)\n})"
	units, err := ts.NewAdapter().LocateTests([]byte(twoTests), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	if len(units) != 2 {
		t.Fatalf("got %d tests, want 2", len(units))
	}
	if got := units[0].Meta["imported_checks"]; got != "ok,same" {
		t.Fatalf("imported_checks of the first test = %q, want %q", got, "ok,same")
	}
	if got := units[1].Meta["imported_checks"]; got != "same" {
		t.Fatalf("imported_checks of the second test = %q, want %q", got, "same")
	}
	withoutChecks := "import { strictEqual } from './helpers'\n" + bodyOf("strictEqual(a, b)")
	if _, ok := locateOne(t, withoutChecks).Meta["imported_checks"]; ok {
		t.Fatalf("a file without imported checks must not carry the key")
	}
}

// TestRequiredChecks checks that a check bound with require counts like an
// imported one.
func TestRequiredChecks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"required name", "const { equal } = require('node:assert')\n" + bodyOf("equal(a, b)"), 1},
		{"required name behind strict", "const { equal } = require('node:assert').strict\n" + bodyOf("equal(a, b)"), 1},
		{"required name renamed", "const { equal: same } = require('node:assert')\n" + bodyOf("same(a, b)"), 1},
		{"required module object", "const assert = require('node:assert')\n" + bodyOf("assert.ok(a)"), 1},
		{"a required helper module", "const { equal } = require('./helpers')\n" + bodyOf("equal(a, b)"), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkCount(t, tc.src); got != tc.want {
				t.Fatalf("got %d checks, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestTypeArgumentsOnChecks checks that type arguments between a check name and
// its call do not hide the check.
func TestTypeArgumentsOnChecks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"assert member", "import { deepEqual } from 'node:assert'\n" + bodyOf("deepEqual<unknown>(a, b)"), 1},
		{"expect matcher", bodyOf("expect(x).toEqual<Foo>(y)"), 1},
		{"expect chain", bodyOf("expect(x).type.toBe<string>()"), 1},
		{"expectTypeOf", bodyOf("expectTypeOf<A>().toEqualTypeOf<B>()"), 1},
		{"expectType helper", bodyOf("expectType<Foo>(x)"), 1},
		{"supertest expect", bodyOf("request(app).get('/').expect<Foo>(200)"), 1},
		{"expect.element", bodyOf("expect.element(locator).toBeVisible()"), 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkCount(t, tc.src); got != tc.want {
				t.Fatalf("got %d checks, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}
