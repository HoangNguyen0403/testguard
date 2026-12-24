package typescript_test

import (
	"testing"

	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// TestTestObjectChecks counts the checks a test makes through the object its
// function receives, one row per rule about the object.
func TestTestObjectChecks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		// The names the file gives the object.
		{"arrow parameter", "it('t', (t) => { t.is(a, b) })", 1},
		{"arrow parameter without parentheses", "it('t', t => { t.is(a, b) })", 1},
		{"async function parameter", "it('t', async function (t) { t.is(a, b) })", 1},
		{"function expression parameter", "it('t', function (t) { t.is(a, b) })", 1},
		{"each table parameter is data", "it.each([[1]])('t', (t) => { t.is(a, b) })", 0},
		{"for table parameter is data", "it.for([[1]])('t', (t) => { t.is(a, b) })", 0},
		{"extra word with a call is a table", "it.prop([1])('t', (t) => { t.is(a, b) })", 0},
		{"skipIf is no table", "it.skipIf(true)('t', (t) => { t.is(a, b) })", 1},
		{"runIf is no table", "it.runIf(true)('t', (t) => { t.is(a, b) })", 1},
		{"if is no table", "it.if(true)('t', (t) => { t.is(a, b) })", 1},
		{"sub-test parameter", "it('t', (t) => { t.test('sub', (st) => { st.is(a, b) }) })", 1},
		{"tap test object", "const t = require('tap')\nt.test('x', async (t) => { t.equal(a, 1) })", 1},
		{"tap test object under another name", "const t = require('tap')\nt.test('x', async (st) => { st.equal(a, 1) })", 1},
		{"sub-test on another object", "it('t', (t) => { x.t.test('s', (st) => { st.is(a, b) }); st.is(c, d) })", 0},
		{"function passed by name", "function macro(t, n) { t.is(n, 1) }\nit('t', macro, 1)", 1},
		{"arrow passed by name", "const macro = (t, n) => { t.is(n, 1) }\nit('t', macro, 1)", 1},
		{"macro parameter", "const m = test.macro((t) => { t.is(a, b) })\nit('t', m, 1)", 1},
		{"macro exec parameter", "const m = test.macro({ exec(t) { t.is(a, b) } })\nit('t', m, 1)", 1},
		{"macro behind another name", "const m = harness.macro((t) => { t.is(a, b) })\nit('t', m, 1)", 1},
		{"tspl binding", "it('t', (t) => { const p = tspl(t, { plan: 2 }); p.is(a, b) })", 1},
		{"name declared again in the body", "it('t', (t) => { const t = setup(); t.is(a, b) })", 0},
		{"a name of underscores is no object", "import _ from 'lodash'\nit('t', (_) => { _.isEqual(a, b); _.has(o, 'a') })", 0},
		{"fixtures in a playwright file", "import { test as base } from '@playwright/test'\nconst test = base.extend({ ok: async ({}, use) => { await use(() => {}) } })\ntest('x', ({ ok }) => { ok() })", 0},
		{"fixtures in a vitest file", "import { test } from 'vitest'\ntest('x', ({ ok }) => { ok() })", 0},
		{"fixtures in a file's own test", "import { test as check } from 'node:test'\ncheck('x', ({ ok }) => { ok() })", 0},
		{"tspl name declared in the body", "it('t', (t) => { const p = tspl(t, { plan: 2 }); p.is(a, b) })", 1},

		// A check on the object.
		{"is", "it('t', (t) => { t.is(a, b) })", 1},
		{"assert", "it('t', (t) => { t.assert(a) })", 1},
		{"assert member", "it('t', (t) => { t.assert.deepEqual(a, b) })", 1},
		{"optional chaining", "it('t', (t) => { t?.is(a, b) })", 1},
		{"rejects", "it('t', async (t) => { await t.rejects(p) })", 1},
		{"assert register is no check", "it('t', (t) => { t.assert.register('x', f) })", 0},
		{"plan is no check", "it('t', (t) => { t.plan(1) })", 0},
		{"end is no check", "it('t', (t) => { t.end() })", 0},
		{"log is no check", "it('t', (t) => { t.log('x') })", 0},
		{"after is no check", "it('t', (t) => { t.after(fn) })", 0},
		{"mock.fn is no check", "it('t', (t) => { t.mock.fn(f) })", 0},
		{"is.skip is no check", "it('t', (t) => { t.is.skip('x') })", 0},
		{"unknown member", "it('t', (t) => { t.foo(a) })", 0},
		{"behind another object", "it('t', (t) => { x.t.is(a, b) })", 0},

		// pass announces itself only with a plan.
		{"pass without a plan", "it('t', (t) => { t.pass() })", 0},
		{"pass with a plan", "it('t', (t) => { t.plan(1); t.pass() })", 1},
		{"pass with tspl", "it('t', (t) => { const p = tspl(t, { plan: 2 }); p.pass() })", 1},

		// Names taken out of the object.
		{"taken with destructuring", "it('t', ({ is, end }) => { is(a, b); end() })", 1},
		{"renamed is not counted", "it('t', ({ is: check }) => { check(a, b); is(c, d) })", 0},
		{"plan taken out is no check", "it('t', ({ plan }) => { plan(1) })", 0},
		{"tspl destructuring", "it('t', () => { const { ok, strictEqual } = tspl(t, { plan: 2 }); ok(a); strictEqual(b, c) })", 2},
		{"table data taken apart is no check", "it.each([[1]])('t', ({ fail }) => { fail(error) })", 0},

		// A function passed by name.
		{"helper without a check", "function macro(t, n) { return n }\nit('t', macro, 1)", 0},
		{"imported function stays unknown", "import { macro } from './helpers'\nit('t', macro, 1)", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkCount(t, tc.src); got != tc.want {
				t.Fatalf("got %d checks, want %d\nsource:\n%s", got, tc.want, tc.src)
			}
		})
	}
}

// TestTakenChecksStayInTheirTest checks that a name a test takes out of the
// object counts there and nowhere else in the file.
func TestTakenChecksStayInTheirTest(t *testing.T) {
	src := "it('a', ({ is }) => { is(1, 2) })\nit('b', () => { is(1, 2) })"
	units, err := ts.NewAdapter().LocateTests([]byte(src), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	if len(units) != 2 {
		t.Fatalf("got %d tests, want 2", len(units))
	}
	if got := len(units[0].Assertions); got != 1 {
		t.Fatalf("got %d checks in the first test, want 1", got)
	}
	if got := len(units[1].Assertions); got != 0 {
		t.Fatalf("got %d checks in the second test, want 0", got)
	}
}

// TestTestObjectCheckRecord pins what a check on the object records: its raw
// text, the matcher, and the text between the parentheses.
func TestTestObjectCheckRecord(t *testing.T) {
	unit := locateOne(t, "it('t', (t) => { t.assert.deepEqual(a, b) })")
	tokens := ts.NewLexer(unit.RawBody).Tokenize()
	checks := ts.UnitAssertions(unit, tokens)
	if len(checks) != 1 {
		t.Fatalf("got %d checks, want 1", len(checks))
	}
	check := checks[0]
	if check.Kind != "test object" || check.Matcher != "deepEqual" ||
		check.Subject != "a, b" || check.Raw != "t.assert.deepEqual(a, b)" {
		t.Fatalf("got %+v, want kind test object, matcher deepEqual, subject %q, raw %q", check, "a, b", "t.assert.deepEqual(a, b)")
	}
}

// TestTestObjectsMeta checks the object names a unit carries, in order of first
// use, and that a test without one carries no key.
func TestTestObjectsMeta(t *testing.T) {
	src := "it('t', (t) => {\n  t.is(a, b)\n  t.plan(1)\n})\nit('u', (st) => { st.ok(a) })"
	units, err := ts.NewAdapter().LocateTests([]byte(src), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	if len(units) != 2 {
		t.Fatalf("got %d tests, want 2", len(units))
	}
	if got := units[0].Meta["test_objects"]; got != "t" {
		t.Fatalf("test_objects of the first test = %q, want %q", got, "t")
	}
	if got := units[1].Meta["test_objects"]; got != "st" {
		t.Fatalf("test_objects of the second test = %q, want %q", got, "st")
	}
	withoutObject := locateOne(t, "it('t', () => { expect(a).toBe(1) })")
	if _, ok := withoutObject.Meta["test_objects"]; ok {
		t.Fatalf("a test without an object must not carry the key")
	}
}
