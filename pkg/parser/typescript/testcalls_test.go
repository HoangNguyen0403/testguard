package typescript_test

import (
	"strings"
	"testing"

	ts "github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// wantUnit is the part of TestUnit the discovery tables check.
type wantUnit struct {
	name  string
	scope string
	empty bool
	never bool
}

func located(t *testing.T, src string) []wantUnit {
	t.Helper()
	units, err := ts.NewAdapter().LocateTests([]byte(src), "case.test.ts")
	if err != nil {
		t.Fatalf("LocateTests: %v", err)
	}
	got := make([]wantUnit, 0, len(units))
	for _, u := range units {
		got = append(got, wantUnit{name: u.Name, scope: u.Scope, empty: u.EmptyBody, never: u.NeverRuns})
	}
	return got
}

func checkUnits(t *testing.T, src string, want []wantUnit) {
	t.Helper()
	got := located(t, src)
	if len(got) != len(want) {
		t.Fatalf("got %d tests %+v, want %d %+v\nsource:\n%s", len(got), got, len(want), want, src)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("test %d = %+v, want %+v\nsource:\n%s", i, got[i], want[i], src)
		}
	}
}

func TestFindTestCalls(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []wantUnit
	}{
		// an extra word behind a known name, when its title call holds a text title and a function literal
		{"extra word", `it.effect('a', () => {})`,
			[]wantUnit{{name: "a"}}},
		{"options in front of the callback", `test.options('a', { db: 1 }, async () => {}, 5000)`,
			[]wantUnit{{name: "a"}}},
		{"function literal at any place", `it.prop('a', [b], ([x]) => true, { runs: 5 })`,
			[]wantUnit{{name: "a"}}},
		{"a call behind the word is an operand", `it.deprecated('v6')('a', () => {})`,
			[]wantUnit{{name: "a"}}},
		{"an operand call behind the word", `test.prop([b, c])('a', () => {})`,
			[]wantUnit{{name: "a"}}},
		{"a call behind the word that is a title call", `it.deprecated('v6', () => {})`,
			[]wantUnit{{name: "v6"}}},
		{"type arguments behind the word", `it.scoped<Db>('a', () => { run(); })`,
			[]wantUnit{{name: "a"}}},
		{"two extra words", `it.effect.prop('a', [b], () => true)`,
			[]wantUnit{{name: "a"}}},
		{"modifier after the word", `it.effect.each([1, 2])('a %s', (n) => { run(n); })`,
			[]wantUnit{{name: "a %s"}}},
		{"skipIf after the word", `it.effect.skipIf(cond)('a', () => { run(); })`,
			[]wantUnit{{name: "a"}}},
		{"skip after the word", `it.effect.skip('a', () => {})`, nil},
		{"expression title with an extra word", `it.effect(name, () => {})`, nil},
		{"no function literal with an extra word", `it.effect('a', options)`, nil},
		{"a function inside a call behind an extra word", `it.effect('a', Effect.fnUntraced(function* () { run(); }))`,
			[]wantUnit{{name: "a"}}},
		{"a function inside a curried call behind an extra word", `it.activeFeatureFlags(['x'])('b', withProduct(() => { run(); }))`,
			[]wantUnit{{name: "b"}}},
		{"a call without a function behind an extra word", `it.effect('a', withProduct(options))`, nil},
		{"extra word holding a test is no test", `it.wrapped('x', (it) => { it.effect('a', () => { run(); }); })`,
			[]wantUnit{{name: "a"}}},
		{"extra word inside another test", `it('outer', () => { it.effect('inner', () => {}); })`,
			[]wantUnit{{name: "outer"}}},

		// members that never declare a test
		{"on is no test", `test.on('event', () => { run(); })`, nil},
		{"before is no test", `test.before('hook', () => { run(); })`, nil},
		{"after.always is no test", `test.after.always('cleanup', () => { run(); })`, nil},
		{"aroundEach is no test", `test.aroundEach('f', () => { run(); })`, nil},
		{"aroundAll is no test", `test.aroundAll('f', () => { run(); })`, nil},
		{"override is no test", `test.override('f', ({ a }) => a)`, nil},
		{"once is no test", `test.once('f', () => { run(); })`, nil},
		{"off is no test", `test.off('f', () => { run(); })`, nil},
		{"mock is no test", `test.mock('./m', () => ({}))`, nil},
		{"doMock is no test", `test.doMock('./m', () => ({}))`, nil},
		{"addEventListener is no test", `buttons.forEach((it) => it.addEventListener('click', () => {}))`, nil},
		{"addListener is no test", `bus.forEach((it) => it.addListener('ping', () => {}))`, nil},

		// declarations whose value extends a test or merges tests
		{"extend declares an own name", "const dbTest = test.extend({});\ndbTest('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"var also declares an own name", "var dbTest = test.extend({});\ndbTest('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"type annotation and two extends", "export const dbTest: TestAPI<Fixtures> = test.extend({ a: 1 }).extend<{ b: number }>({ b: 2 });\ndbTest('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"mergeTests declares an own name", "const both = mergeTests(base, dbTest);\nboth('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"a declaration without a chain is no own name", "const notTest = make({});\nnotTest('a', () => {});", nil},
		{"extend must be called", "const x = test.extend;\nx('a', () => {});", nil},
		{"a router made with extend is no test", "const app = baseApp.extend({ prefix: '/api' });\napp('/health', () => {});", nil},
		{"a logger made with extend is no test", "const logger = baseLogger.extend({ level: 'info' });\nlogger('msg', () => {});", nil},
		{"an extend chain from an imported alias", "import { test as base } from '@playwright/test';\nconst dbTest = base.extend({ db: 1 });\ndbTest('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"an extend of an unknown base is uncertain", "const dbTest = base.extend({ db: 1 });\ndbTest('a', () => {});",
			[]wantUnit{{name: "a"}}},
		{"an extend of a base that speaks of a test stays uncertain", "const client = testClient.extend({});\nclient('a', () => {});",
			[]wantUnit{{name: "a"}}},

		// test or it imported under another name
		{"test imported under another name", "import { test as setup } from '@playwright/test';\nsetup('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"it imported under another name", "import { it as effectIt } from '@effect/vitest';\neffectIt.effect('a', () => {});",
			[]wantUnit{{name: "a"}}},
		{"a plain import of test is the known name", "import { test } from '@playwright/test';\ntest('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},

		// an imported name that ends in Test, It, E2e, e2e or E2E, with a proof for it
		{"imported name ending in Test", "import { postgresTest } from './db';\npostgresTest('a', () => {});",
			[]wantUnit{{name: "a"}}},
		{"default import ending in Test", "import shopTest from './shop';\nshopTest('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"imported name ending in It", "import { mockIt } from './x';\nmockIt('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"imported name ending in e2e", "import { e2e } from './app';\ne2e('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"imported name ending in E2E", "import { E2E } from './app';\nE2E('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"a proof behind a named callback is no proof", "import { pgTest } from './x';\nfunction shared() {}\npgTest('a', shared);", nil},
		{"no proof, no own name", "import { helperTest } from './x';\nfunction f() { run(); }", nil},
		{"a namespace import is no own name", "import * as toolsTest from './t';\ntoolsTest('a', () => { run(); });", nil},
		{"a proof inside a test does not count", "import { helperTest } from './x';\nit('outer', () => { helperTest('a', () => { run(); }); });",
			[]wantUnit{{name: "outer"}}},
		{"a proof must start a statement", "import { helperTest } from './x';\nconst x = helperTest('a', () => { run(); });", nil},
		{"a type above does not hide the next statement", "const snapshotOf = (id: string) =>\n  JSON.parse(raw) as Record<string, unknown>\n\ncontainerTest('applies tags', async ({ prisma }) => { run(); });",
			[]wantUnit{{name: "applies tags"}}},
		{"a proof needs a text title", "import { pgTest } from './x';\npgTest(name, () => {});", nil},
		{"a proof holding a test is no proof", "import { wrapperTest } from './x';\nwrapperTest('g', ({ db }) => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a"}}},
		{"a group proving no name does not name a later call", "import { wrapperTest } from './x';\nfunction shared() { run(); }\nwrapperTest('g', ({ db }) => { it('a', () => { run(); }); });\nwrapperTest('b', shared);",
			[]wantUnit{{name: "a"}}},
		{"a proof inside an imported own test", "import { postgresTest } from './db';\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof inside a test made with extend", "const dbTest = test.extend({});\ndbTest('creates', async ({ db }) => {\n  seedTestUsers('/users', ({ id }) => id);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof in beforeEach", "beforeEach(() => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\nit('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"a proof in test.beforeEach", "test.beforeEach(() => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\nit('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"a proof in a plain it", "import { postgresTest } from './x';\nit('outer', () => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "outer"}, {name: "creates"}}},
		{"a proof in it.skip", "import { postgresTest } from './x';\nit.skip('outer', () => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof in a skipped own test", "import { postgresTest } from './x';\npostgresTest.skip('skipped', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof in an own test with a variable title", "import { postgresTest } from './x';\nconst title = 'from a variable';\npostgresTest(title, async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "title"}, {name: "creates"}}},
		{"a proof in an own test inside forEach", "import { postgresTest } from './x';\ncases.forEach((c) => postgresTest(c.name, async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n}));\npostgresTest('real', async ({ db }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "c.name"}, {name: "real"}}},
		{"a proof in beforeEach with type arguments", "import { postgresTest } from './x';\nbeforeEach<Context>(async ({ db }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof in aroundEach", "import { postgresTest } from './x';\naroundEach(async (run) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n  await run();\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof in aroundAll", "import { postgresTest } from './x';\naroundAll(async (run) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n  await run();\n});\npostgresTest('creates', async ({ prisma }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof in a fixture of test.extend", "const dbTest = test.extend({\n  db: async ({}, use) => {\n    mockTestEndpoint('/users', ({ params }) => params);\n    await use(1);\n  },\n});\ndbTest('creates', async ({ db }) => {\n  mockTestEndpoint('/users', ({ params }) => params);\n});",
			[]wantUnit{{name: "creates"}}},
		{"a proof inside a suite", "import { containerTest } from './c';\nsuite('g', () => {\n  containerTest('a', async ({ db }) => { run(); });\n});",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"a proof inside a layer", "import { containerTest } from './c';\nit.layer(Db)('g', (it) => {\n  containerTest('a', async ({ db }) => { run(); });\n});",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"a proof inside a group of an own name", "import { containerTest } from './c';\nconst dbTest = test.extend({});\ndbTest.describe('g', () => {\n  containerTest('a', async ({ db }) => { run(); });\n});",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"a describe-prefixed name is no test", "import { containerTest } from './c';\ndescribeTest('g', ({ db }) => {\n  containerTest('a', async ({ db }) => { run(); });\n});",
			[]wantUnit{{name: "a"}}},

		// any other name proven by a fixture callback
		{"object pattern first parameter", "import { containerTest } from './c';\ncontainerTest('a', async ({ db }) => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"object pattern with another parameter", "import { pageTest } from './p';\npageTest('a', async ({ page }, info) => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"function declaration callback", "import { dbTest } from './d';\ndbTest('a', async function ({ db }) { run(); });",
			[]wantUnit{{name: "a"}}},
		{"a local wrapper proven by fixtures", "function withTestDb(name, fn) { fn(); }\nwithTestDb('a', ({ db }) => {});",
			[]wantUnit{{name: "a"}}},
		{"a fixture alone does not make a test name", "function withDb(name, fn) { fn(); }\nwithDb('a', ({ db }) => {});", nil},
		{"a mock helper is no test", "mockEndpoint('/api/user', ({ query }) => ({ id: query.id }));", nil},
		{"a filter is no test", "addFilter('blocks.registerBlockType', 'my/ns', ({ name }) => name);", nil},
		{"a test word in the middle counts", "containerTestWithRedis('a', ({ db }) => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"a test word at the start counts", "testRunner('a', ({ db }) => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"a test word at the end counts", "dbTest('a', ({ db }) => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"an own call without a body needs a test name",
			"const api = test.extend({ url: 'x' });\napi('users', { method: 'post' });", nil},
		{"an own call with a named body and a test name", "const dbTest = test.extend({ db: 1 });\nfunction shared() { run(); }\ndbTest('b', shared);",
			[]wantUnit{{name: "b"}}},
		{"assert registers no test", "test.assert.register('isOdd', (n) => { n });", nil},
		{"identifier parameter is no proof", "import { register } from './x';\nregister('a', (x) => x);", nil},
		{"a test name needs fixtures too", "testHelper('a', (value) => value);", nil},
		{"a call in an initializer is no proof", "const value = compute('x', ({ a }) => a);", nil},
		{"a call after await is no proof", "async function f() { await seed('users', ({ db }) => db.fill()); }", nil},
		{"a call inside an arrow callback is no proof", "[1, 2].forEach((n) => seed('n', ({ db }) => db));", nil},
		{"names starting with describe are never own names", "import { describeDb } from './x';\ndescribeDb('a', ({ db }) => {});", nil},
		{"xit is never an own name", `xit('a', ({ page }) => {})`, nil},
		{"xtest is never an own name", `xtest('a', ({ page }) => {})`, nil},
		{"bench is never an own name", `bench('a', ({ n }) => {})`, nil},
		{"step is never an own name", `step('a', ({ n }) => {})`, nil},
		{"beforeEach is never an own name", `beforeEach('a', ({ db }) => {})`, nil},
		{"afterAll is never an own name", `afterAll('a', ({ db }) => {})`, nil},

		// every accepted call form of an own name
		{"own name call forms", strings.Join([]string{
			"import { pgTest } from './db';",
			"pgTest('a', () => { run(); });",
			"pgTest.only('b', () => { run(); });",
			"pgTest.each([1])('c %s', (n) => { run(n); });",
			"pgTest.for([1])('d %s', (n) => { run(n); });",
			"pgTest.skipIf(cond)('e', () => { run(); });",
			"const title = 'x';",
			"pgTest(title, () => { run(); });",
			"pgTest('f', shared);",
			"pgTest.effect('g', () => { run(); });",
			"pgTest.skip('h', () => { run(); });",
		}, "\n"),
			[]wantUnit{
				{name: "a"}, {name: "b"}, {name: "c %s"}, {name: "d %s"},
				{name: "e"}, {name: "title"}, {name: "f"}, {name: "g"},
			}},
		{"own call inside another test", "import { pgTest } from './db';\nit('outer', () => { pgTest('a', () => { run(); }); });",
			[]wantUnit{{name: "outer"}}},
		{"own call holding a test", "import { pgTest } from './db';\npgTest('x', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a"}}},
		{"declaredLocally is not asked for an own name", "import { pgTest } from './db';\nfunction pgTest() {}\npgTest('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"own call in a loop", "import { pgTest } from './db';\nfor (const n of [1, 2]) pgTest(`loop ${n}`, () => { run(); });",
			[]wantUnit{{name: "`loop ${n}`"}}},
		{"own call in a function", "import { pgTest } from './db';\nfunction defineTests() { pgTest('a', () => { run(); }); }",
			[]wantUnit{{name: "a"}}},
		{"as const above ends the statement", "const cases = [1] as const\ndbTest('x', async ({ db }) => { run(); });",
			[]wantUnit{{name: "x"}}},
		{"a declaration without a value ends the search", "let server\nconst dbTest = test.extend({});\nserver('a', () => { run(); });\ndbTest('b', () => {});",
			[]wantUnit{{name: "b", empty: true}}},

		// EmptyBody only where a runner is shown to execute the test
		{"known name, empty", `it('a', () => {})`,
			[]wantUnit{{name: "a", empty: true}}},
		{"extra word, empty is a note", `it.effect('a', () => {})`,
			[]wantUnit{{name: "a"}}},
		{"own name of an import, empty is a note", "import { pgTest } from './x';\npgTest('a', () => {});",
			[]wantUnit{{name: "a"}}},
		{"own name made by extend, empty", "const t = test.extend({});\nt('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"own name of an aliased test, empty", "import { test as setup } from 'x';\nsetup('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"empty test in a skipped group", "test.describe.skip('off', () => { it('a', () => {}) });",
			[]wantUnit{{name: "a", scope: "off", empty: true, never: true}}},

		// groups
		{"test.describe opens a group", "test.describe('g', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"an own name opens a group", "const dbTest = test.extend({});\ndbTest.describe('g', () => { dbTest('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"suite opens a group", "it.suite('g', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"group opens a group", "it.group('g', (it) => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"context opens a group", "test.context('g', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"a group takes the same modifiers", "test.describe.each([[1]])('g %s', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g %s"}}},
		{"a group behind an extra word", "test.options.describe('g', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"a skipped group behind an extra word", "test.options.describe.skip('off', () => { it('a', () => {}); });",
			[]wantUnit{{name: "a", scope: "off", empty: true, never: true}}},
		{"a group behind an unknown chain adds no group", "options.describe('g', () => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a"}}},
		{"a group without a title adds no name", "test.describe(() => { it('a', () => { run(); }); });",
			[]wantUnit{{name: "a"}}},
		{"a skipped group without a title still skips", "test.describe.skip(() => { it('a', () => {}); });",
			[]wantUnit{{name: "a", empty: true, never: true}}},
		{"it.layer opens a group", "it.layer(Db)('g', (it) => { it.effect('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"an own name layer opens a group", "const dbTest = test.extend({});\ndbTest.layer(Db)('g', (it) => { dbTest('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"nested layers", "it.layer(Db)('outer', (it) => { it.layer(Cache)('inner', (it) => { it.effect('a', () => { run(); }); }); });",
			[]wantUnit{{name: "a", scope: "outer > inner"}}},
		{"it.layer without a title adds nothing", "it.layer(Db)((it) => { it.effect('a', () => { run(); }); });",
			[]wantUnit{{name: "a"}}},
		{"a bare layer opens a group", "layer(Db)('g', (it) => { it.effect('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},
		{"a bare layer without a title adds nothing", "layer(Db)((it) => { it.effect('a', () => { run(); }); });",
			[]wantUnit{{name: "a"}}},
		{"a skipped group of an own name", "const dbTest = test.extend({});\ndbTest.describe.skip('off', () => { dbTest('a', () => {}); });",
			[]wantUnit{{name: "a", scope: "off", empty: true, never: true}}},
		{"a group skipped by option", "test.group('g', { skip: true }, () => { it('a', () => {}); });",
			[]wantUnit{{name: "a", scope: "g", empty: true, never: true}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkUnits(t, tc.src, tc.want)
		})
	}
}

// TestFindTapObjectTests checks the tests declared on the object the tap
// module exports, one row per rule about that object.
func TestFindTapObjectTests(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []wantUnit
	}{
		// the object of tap
		{"default import", "import t from 'tap';\nt.test('a', () => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"namespace import", "import * as t from 'tap';\nt.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"exported t", "import { t } from 'tap';\nt.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"exported t under another name", "import { t as tt } from 'tap';\ntt.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"require default", "const t = require('tap');\nt.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"require exported t", "const { t } = require('tap');\nt.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"libtap", "import t from 'libtap';\nt.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"another module", "import t from 'tap-other';\nt.test('a', () => {});", nil},
		{"another export", "import { skip as t } from 'tap';\nt.test('a', () => {});", nil},

		// the call
		{"function literal", "const t = require('tap');\nt.test('a', async function () { run(); });",
			[]wantUnit{{name: "a"}}},
		{"function given by name", "const t = require('tap');\nfunction shared() { run(); }\nt.test('a', shared);",
			[]wantUnit{{name: "a"}}},
		{"optional chaining", "const t = require('tap');\nt?.test('a', () => { run(); });",
			[]wantUnit{{name: "a"}}},
		{"title from a variable without a function literal", "const t = require('tap');\nt.test(title, 1);", nil},
		{"title from a variable with a function literal", "const t = require('tap');\nt.test(title, async (t) => { t.equal(a, 1); });",
			[]wantUnit{{name: "title"}}},
		{"callback from a call", "const t = require('tap');\nt.test('a', check(1));",
			[]wantUnit{{name: "a"}}},
		{"no callback", "const t = require('tap');\nt.test('a');", nil},
		{"behind a dot", "const t = require('tap');\nfoo.t.test('a', () => {});", nil},
		{"another member", "const t = require('tap');\nt.notTest('a', () => {});", nil},

		// inside another test
		{"inside another tap test", "const t = require('tap');\nt.test('outer', (t) => { t.test('inner', () => { run(); }); });",
			[]wantUnit{{name: "outer"}}},
		{"inside a known test", "const t = require('tap');\nit('outer', () => { t.test('inner', () => {}); });",
			[]wantUnit{{name: "outer"}}},
		{"inside an own test", "import t from 'tap';\nimport { pgTest } from './db';\npgTest('outer', () => { t.test('inner', () => {}); });",
			[]wantUnit{{name: "outer"}}},
		{"inside a group's test", "const t = require('tap');\ndescribe('g', () => { it('outer', () => { t.test('inner', () => {}); }); });",
			[]wantUnit{{name: "outer", scope: "g"}}},
		{"holding a known test keeps both", "const t = require('tap');\nt.test('outer', () => { it('inner', () => { run(); }); });",
			[]wantUnit{{name: "outer"}, {name: "inner"}}},
		{"directly in a group", "const t = require('tap');\ndescribe('g', () => { t.test('a', () => { run(); }); });",
			[]wantUnit{{name: "a", scope: "g"}}},

		// empty tests
		{"empty body", "const t = require('tap');\nt.test('a', (t) => {});",
			[]wantUnit{{name: "a", empty: true}}},
		{"empty in a skipped group", "const t = require('tap');\ndescribe.skip('off', () => { t.test('a', () => {}); });",
			[]wantUnit{{name: "a", scope: "off", empty: true, never: true}}},

		// a parameter alone
		{"a function parameter", "function run(t) { t.test('a', shared); }\nfunction shared() { run(); }", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkUnits(t, tc.src, tc.want)
		})
	}
}

// TestFindTestCallsTable checks the clone-detector key: an own name or an
// extra word puts the source text from the name up to the title call in
// Meta["table"]; every other call keeps the operand text it had before.
func TestFindTestCallsTable(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"own name", "import { postgresTest } from './db';\npostgresTest('a', () => { run(); });",
			[]string{"postgresTest"}},
		{"two own names in one file", "const a = test.extend({});\nconst b = test.extend({});\na('x', () => { run(); });\nb('x', () => { run(); });",
			[]string{"a", "b"}},
		{"own name with a modifier", "import { pgTest } from './db';\npgTest.each([1])('a', () => { run(); });",
			[]string{"pgTest.each([1])"}},
		{"extra word with a modifier", `it.effect.each([1, 2])('a %s', (n) => { run(n); });`,
			[]string{"it.effect.each([1, 2])"}},
		{"plain known call keeps the operand text", `it.each([1, 2])('a %s', (n) => { run(n); });`,
			[]string{"([1, 2])"}},
		{"plain known call has no table", `it('a', () => { run(); });`,
			[]string{""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units, err := ts.NewAdapter().LocateTests([]byte(tc.src), "case.test.ts")
			if err != nil {
				t.Fatalf("LocateTests: %v", err)
			}
			if len(units) != len(tc.want) {
				t.Fatalf("got %d tests, want %d", len(units), len(tc.want))
			}
			for i := range tc.want {
				if got := units[i].Meta["table"]; got != tc.want[i] {
					t.Fatalf("test %d table = %q, want %q", i, got, tc.want[i])
				}
			}
		})
	}
}
