# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---
## [Unreleased]

### Changed
- **The test files of plain Node projects are found**: TestGuard now also reads `test.js`, `test-*.js`, `*-test.js`, `*_test.js` and the files below `test/` or `tests/`, with every script extension, if they hold tests. That is so when a file loads a test runner (`node:test`, AVA, tap, tape, brittle, uvu, Mocha, QUnit, lab or Japa), or when it declares a test and the `package.json` names a runner that runs whole folders (Mocha, AVA, tap, lab, uvu, borp or `node --test`). Projects with Jest or Vitest in the `package.json` go by the file name as before, and files below `fixture/`, `fixtures/` or `__fixtures__/` are left out. Many scans that ended with "no analyzable test declarations found" (exit 2) are now complete, and an existing scan can report more tests and new findings.
- **tap**: `t.test('...', fn)` on the object the `tap` module exports is a test.
- The message "no analyzable test declarations found" now says which files TestGuard reads.

### Fixed
- **Checks on the object a test receives are seen**: with Node's own runner, AVA, tap, tape and brittle, a test checks through its first parameter, as in `t.assert.equal(...)`, `t.is(...)` or `t.same(...)`. Such tests got the note "No check found", and the other rules overlooked their checks. Names taken out of the object (`({ is }) => ...`), `tspl(...)`, AVA macros and functions of the same file that a test gets by name count too. An existing scan can therefore lose many notes, and report new findings for these tests.
- **Checks with type arguments are seen**: `expect(user).toEqual<User>(...)`, `expectTypeOf<A>().toEqualTypeOf<B>()`, `assert.deepEqual<unknown>(...)`. So are `expect.element(...)` of Vitest's browser mode, and functions taken from an assert module with `require` (`const { equal } = require('node:assert')`).
- **`GUARD-TS-STATIC-PINNING` warns only where its message fits**: it warned on every check of `Object.keys(...)` and of any function called `print`. Now something must show that the test is about translations or GraphQL.
- **Fewer wrong findings from three rules**: `GUARD-TS-CONDITIONAL-ASSERT` and `GUARD-TS-CATCH-ONLY` accept `t.plan(...)` like `expect.assertions(...)`, and tests whose checks only say that something failed (`if (err) t.fail(err)`). For `GUARD-TS-CONDITIONAL-ASSERT`, a branch with `t.pass()`, `done(error)` or `reject(error)` is complete. `GUARD-TS-EXISTENCE-ONLY` no longer reports a check of a comparison, such as `assert.ok(a === b)`.

## [0.3.0] - 2026-12-24

### Changed
- **More TypeScript and JavaScript tests are found**: tests with a name of their own are now read — made with `test.extend` or `mergeTests`, imported under another name, or called with fixtures such as `postgresTest('...', async ({ prisma }) => ...)` — and so are tests with an extra word behind the name, such as `it.effect('...', ...)` or `test.prop([...])('...', ...)`. An existing scan can therefore report more tests and new findings. Where the file does not show that a runner executes such a test, an empty one gets a note, not a Blocker.
- **`GUARD-TS-FLOATING-ASSERT` reads checks over several lines**: a check without `await` such as `expect(async () => { ... }).rejects.toThrow()` can never fail, and it is now reported when it runs over several lines too. An existing scan can therefore report new warnings.

### Fixed
- **Checks imported by name are seen**: a function that the file imports by name from an assert module counts as a check (`import { strictEqual } from 'node:assert'`, also from `@std/assert`, `@effect/vitest/utils` and files called `assert`). Tests that only used such functions got the note "No check found", and the other rules overlooked these checks.
- **A check behind `as const` is seen**: in code without semicolons, the check on the line after `const value = {...} as const` was overlooked, so the test got a wrong note.
- **Tests in a group with options or a destructured parameter know their group**: in `describe('x', { concurrent: true }, () => ...)` and `describe.each([...])('x', ({ a }) => ...)` the tests were listed without the name of the group. Tests with the same title in different groups are no longer compared as duplicates. A group without a title, such as `test.describe(() => ...)`, no longer gets the name `(`.
- **Fewer wrong warnings from `GUARD-TS-CONDITIONAL-ASSERT`**: in code without semicolons, every statement after a ternary counted as a part of it. The ternary now ends with its expression.
- **Fewer wrong warnings from `GUARD-TS-FLOATING-ASSERT`**: variables and functions called `resolves` or `rejects` are no longer taken for a check.
- **More TypeScript and JavaScript files are read, above all TSX and JSX**: these forms were reported as `parse_failed`: a comment between attributes (`<Pool // the pool's fee`), an apostrophe in the text of an element inside an attribute or a template, a type in angle brackets inside an element (`{node as React.ReactElement<any>}`), a division behind `!` inside an element (`<p>{total! / 2}</p>`), and an element or a regular expression behind `+=`. One such file made the whole scan incomplete, with exit 2.
- **Fewer test files are skipped as generated**: only the comments at the very top of a TypeScript or JavaScript file count now, and only when they say `@generated`, `code generated`, `auto-generated` or `do not edit`. A phrase such as "generated by" in a test title or in the code under test no longer hides every test in the file.

## [0.2.0] - 2026-12-23

### Breaking Changes
- **`GUARD-UNIV-ZERO` verdicts**: An empty test gets a Blocker when the body has no statements and the file shows that a runner executes it. Tests with statements but no recognized check now receive an Advisory note, not a Blocker. `--fail-on-warning` does not count these notes. If you relied on exit 1 for unasserted tests, filter JSON findings by `.evidence.verdict == "no_check_found"` and enforce that result separately. An empty body also gets only a note where nothing shows that a runner executes the test: a Go suite method whose suite no test function of the file passes to `suite.Run`, and a Swift method whose class is not clearly a test case.

### Added
- Add the `evidence` object to `GUARD-UNIV-ZERO` findings with `empty_test` or `no_check_found` and `unfollowed_calls`.

### Changed
- **More tests are found**: Tests whose header is not in its simplest form were never analysed, so no rule saw them. They are now. An existing scan can therefore report more tests and new findings.
  - Dart: titles made of several strings or of an expression, named arguments before the callback, callbacks passed by name or wrapped in a call, and `blocTest` with nested type arguments.
  - TypeScript/JavaScript: type arguments as in `it.each<Case>(...)(...)`, Vitest's `it.for(...)`, Jest's `it.failing(...)`, and a test directly followed by a block without a semicolon.
  - Kotlin: tests below a class or a function without a body, such as `data class User(val name: String)`, Kotest tests with `.config(...)`, and names with letters outside ASCII.
  - Swift: names with letters outside ASCII.
- **Skipped tests**: `GUARD-UNIV-ZERO` no longer reports a test that the file marks as skipped, including when its group, class or suite is skipped. `GUARD-UNIV-SKIP` still does not report `describe.fixme`, `context.skip`, a `skip` option or `@Suite(.disabled())`. Nothing reports then that they are skipped; other rules still check their bodies.
- **Swift discovery**: Without `@Test`, a `test…` method counts only if XCTest could run it: an instance method without parameters and return value, in a class with a parent or in an extension. Where that is not certain, an empty method gets a note, not a Blocker. Swift tests are no longer dropped because `.disabled` stands somewhere else in their arguments or has a condition.
- **Ignore placement**: An ignore line above the annotations of a Kotlin or Swift test now works; before, it had to go between the annotations and the function.
- **Skipped directories**: `testdata/` is skipped by default; naming it scans it in full and diff modes.
- **Diff scope**: `--diff` now scans a directory skipped by default when you name it, as a full scan does. For example: `testguard --diff vendor/x`. When `--diff` looks for changed files, it skips symlinks, as a full scan already did. A symlink that you name directly is still followed.
- **Terminal notes**: Notes now have their own section, grouped by their calls. They no longer appear under Key findings or Top rule violations.
- **False-positive hardening**:
  - Kotlin expression bodies that span several lines, such as `= runTest(` with its arguments below, are read to their end. Their checks were not seen before.
  - `GUARD-UNIV-01` no longer reports TypeScript tests with different tables or conditions (`it.each`, `it.for`, `it.skipIf`) as duplicates, nor Dart tests that differ in `variant`, `skip`, `testOn` or `onPlatform`.
  - Tests in different groups are told apart in more cases: Dart groups whose title is an expression or several strings, Kotlin classes after a property with a block, and `describe.skipIf(...)`.
  - TypeScript names may contain letters outside ASCII, so a same-file helper such as `prüfe()` is recognized.
  - Kotlin annotations are read across comments: `@Disabled // reason` switches a test off, and a comment between `@Test` and the function no longer hides the test.
  - Kotlin and Swift: a text over several lines (`"""`) no longer hides the brackets behind it, so a disabled class, suite or test with such a text is recognized as disabled.
  - Dart: a comment before `skip:` no longer hides the argument.

### Fixed
- `blocTest` with a record type, such as `blocTest<CartBloc, (int, String)>(...)`, and some damaged Dart files no longer end the whole scan with a crash.
- `go install github.com/HoangNguyen0403/testguard/cmd/testguard@v0.2.0` reports its own version. With v0.1.8 it still reported `0.1.7`.

### Limitations
- Findings are static lexical/AST heuristics. A finding is not proof that a test is broken, and the absence of a finding is not proof that a test is effective. TestGuard does not execute tests, does not measure mutation scores, and makes no runtime mutation-effectiveness claim.
- Assertion-helper resolution is one-hop and same-file only; helpers imported from another module are credited through naming and argument conventions at best.
- The TypeScript, Kotlin, Swift and Dart adapters are lexical scanners, not full language parsers. They mask comments, raw/triple-quoted strings and nested interpolation before discovery. Unbalanced delimiters or an unterminated string/template/comment are reported as `parse_failed` by the TypeScript, Kotlin and Swift adapters; the Dart adapter reports only an unmatched test callback brace and lets an unterminated literal or block comment degrade to a smaller discovery set. Kotlin/Swift validate comments, literals and `()[]{}` only — angle-bracket generics are not balanced and a Swift bare regex literal is read as code. A construct outside the documented lexical model is not guaranteed to be understood.
- Precision-first recall gaps are documented in `ARCHITECTURE.md` §8: assertion helpers resolve one hop and are block-scoped unless credited by naming convention, a locally shadowed `expect` is not credited, assertions inside nested functions are credited lexically with no execution-reachability guarantee, Playwright `test.fail('title', fn)` declarations are not discovered and implicit waits such as `page.waitForURL` are not credited as assertions, `GUARD-UNIV-ZERO` never fires on `blocTest`, Dart seed/mock echo only models `.having`/`Right`/`Left` shapes, `GUARD-KT-01` requires a property read rather than a direct stub call, and `GUARD-GO-01` does not recognise `go.uber.org/mock/gomock`.
- `GUARD-KT-02` cannot see a dispatcher configured in a base class in another file. `GUARD-GO-UNCHECKED-WANT` fails closed when the row type is declared in another file of the package. Cross-file resolution is out of scope for static per-file analysis.
- Assertions inside nested functions are credited lexically with no execution-reachability guarantee. A genuinely unreferenced nested function containing assertions, including a typed-return or generic recursive-only helper, can hide a hollow test; TestGuard does not claim to catch that shape.
- Scan cost grows quadratically with the number of tests in a single file. Measured on the reviewer machine: 5,000 tests ≈ 0.8 s, 10,000 ≈ 2.7 s, 20,000 ≈ 13 s. Realistic suites are far below this; no linear-scaling claim is made.
- The corpus is a set of small synthetic fixtures that pin exact expected findings, severities, relative paths and lines. It measures regressions against those contracts; it does not establish real-world precision on production repositories.

## [0.1.8] - 2026-11-26

### Added
- Add copyable TestGuard gates for GitHub Actions, GitLab CI, Azure Pipelines, and shell runners. A reusable GitHub workflow centralizes the pinned install and report upload; the CLI exit code remains the scan verdict.

### Changed
- **False-positive hardening**:
  - Dart tests can also call assertion-style methods directly on a `*Robot` constructor receiver, such as `StatusRobot(tester).expectReady()`. Action calls and method tearoffs on that receiver do not count as assertions.

## [0.1.7] - 2026-11-26

### Added
- **Public GitHub Diagnostic Benchmark**: Added top-star open-source repositories for each supported language (Go, Dart, TypeScript, JavaScript, Kotlin, Swift) with pinned commits, before/after scans, adjudicated finding labels, and explicit precision, recall, scope and adoption limits in `docs/benchmarks/github-corpus.md`. Empty or incomplete scans are reported as not applicable, never as clean.

### Changed
- Bump the CLI's default build version to `0.1.7`; release builds continue to take their version from the release tag.
- **False-positive hardening**:
  - Go expected-error branches no longer trigger `GUARD-GO-SWALLOWED-ERR` when an adjacent fatal guard checks the same error against an independent test input. JavaScript/TypeScript nonempty `assert.ok(value.includes("…"))` checks are not existence-only. Swift unlabeled file-scope `test*` functions are not treated as XCTest methods.
  - Go `GUARD-GO-EXISTENCE-ONLY` credits any use of the result bound by `ast.Object` identity (field, index, range, return, operand, boolean branch, call argument) except existence assertions, nil comparisons and bare `_ = res` discards; a same-named variable in another scope is never credited. `GUARD-GO-03` keeps a row `name`/`title` field as a distinguishing input when the loop passes it to the system under test.
  - Kotlin `fail<T>()` counts as a failure assertion (including function-type, `*` and `in`/`out` arguments) with a bounded scan that rejects comparison chains; multi-dollar string literals (`$$"…"`) are lexed with their interpolation threshold; same-file expression-bodied asserting helpers are credited.
  - TypeScript self-mock analysis distinguishes deferred concise-arrow callbacks from direct mock execution (type annotations, immediate invocation, multiline and ASI boundaries); regex literals inside template interpolations lex correctly; typed local assertion helpers are recognized.
  - Test-file discovery accepts `*-test.<script>` files under a `__tests__` directory in full, explicit-path and `--diff` scopes; generic hyphen names elsewhere remain excluded.
  - Swift Testing closure-form `#expect { … } throws:` and `#require { … }` count as assertions, and the skip scan is linear (a three-file Swift compiler sample dropped from 33.8 s to 0.04 s).
  - Dart Robot-pattern tests now resolve `*Robot` receivers and local helper-class methods that assert, so `robot.verifyX()` / `robot.expectX()` count as assertions.
  - `GUARD-UNIV-IDENTITY-FIXTURE` no longer treats Flutter `Offset(...)` geometry or pagination `offset: 0` next to `pageSize`/`limit` as calculation identity fixtures.
  - `GUARD-UNIV-01` no longer double-reports a `blocTest` already flagged by `GUARD-DART-BLOC-DUPLICATE`.
  - `GUARD-UNIV-02` requires a 4-line body with at least 8 meaningful tokens, so concise validator/regex tests are not flagged.

## [0.1.6] - 2026-11-18

### Added
- **Dual Scan Modes (`--all` vs `--diff`)**: Added `--diff` (`-d`) flag to audit only git modified and untracked candidate test files against `--base <ref>` (with default clean-repo fallback), properly scoped to explicit target directories with excluded directory filtering. `--diff` and `--all` are mutually exclusive.
- **Dart Arrow-Body Test Discovery**: Added discovery for single-expression arrow callback tests (`test('name', () => ...)` and `testWidgets('name', (tester) => ...)`), complete with multiline argument parsing and generic bracket balancing (`verify<Future<...>>`).
- **4 New Anti-Slop Rules**:
  - `GUARD-UNIV-IDENTITY-FIXTURE` (Warning, Dart/TypeScript/Go): Flags math, pricing, discount, and fee calculation tests where active operands are bound to zero or identity values while asserting non-zero business outcomes.
  - `GUARD-TS-STATIC-PINNING` (Warning, TypeScript): Bans tests where every assertion checks only static GraphQL AST strings (`print(GQL)`) or static JSON translation schema keys without exercising runtime behavior.
  - `GUARD-TS-DUAL-EXT` (Warning, TypeScript): Bans twin `.test.js(x)` test files that coexist with `.test.ts(x)` for the same stem in the same directory.
  - `GUARD-GO-EXISTENCE-ONLY` (Warning, Go): Flags multi-return production calls `(T, error)` whose results are verified only for non-nil existence without asserting on returned payload fields.
- **Corpus Parity Fixtures**: Added complete true-positive and true-negative corpus fixtures for all 4 new rules across all supported languages, certified under `TestPrecisionCorpus`.
- **Real Language Adapters for Every Supported Language**: TypeScript/JavaScript (`.ts .tsx .js .jsx .mjs .cjs .mts .cts`), Kotlin (`.kt`), and Swift (`.swift`) are now parsed by dedicated adapters instead of the previous file-wide regex heuristic. An adapter failure is reported as `parse_failed`, exactly like Go and Dart. `analysis.analyzed_tests` counts the units those adapters return.
- **TypeScript / JavaScript Rule Pack** (Warning unless stated): `GUARD-TS-FLOATING-ASSERT` (un-awaited `.resolves`/`.rejects`), `GUARD-TS-CATCH-ONLY` (assertions reachable only from `catch`), `GUARD-TS-CONDITIONAL-ASSERT` (a branch can assert nothing), `GUARD-TS-EXISTENCE-ONLY` (Advisory: presence-only oracles), `GUARD-TS-SELF-MOCK` (test invokes the mock it asserts on), `GUARD-TS-MOCKED-SUT` (file auto-mocks its own subject).
- **Go Rules**: `GUARD-GO-SWALLOWED-ERR` (`if err != nil { return }`) and `GUARD-GO-UNCHECKED-WANT` (table row expectation fields never read in the loop body).
- **Dart Rule**: `GUARD-DART-VACUOUS-STATE` (bare `isA<BaseState>()` with no `.having` and no `verify`).
- **Hygiene Rules**: `GUARD-UNIV-FOCUS` (committed `it.only`/`fit`/`solo: true`, reported for TypeScript and Dart).
- **Kotlin / Swift Rules**: `GUARD-KT-01` (MockK stub echoed unchanged), `GUARD-KT-02` (state asserted without advancing virtual time under `StandardTestDispatcher`), `GUARD-SWIFT-01` (Advisory: expectation timeout above 2.0s).
- **Discovery**: Cypress `*.cy.ts`/`*.cy.js`, Playwright `*.e2e.ts`/`*.e2e.tsx`/`*.e2e.js`/`*.e2e-spec.ts`, and `.test.`/`.spec.` files with `.mjs .cjs .mts .cts` extensions are now scanned.
- **Corpus Parity Gate**: the corpus test now fails when a rule is emitted that the catalog does not document, when an emitted severity differs from the documented severity, when a catalog rule has no true positive, when a catalog rule claims a language with no true-positive fixture, when an expected finding does not match on rule ID, severity, case-relative path and line, or when an ordinary case is not a complete analysis of at least one test. A skipped-only scope is asserted separately as `incomplete/empty_scope` with exit 2 so it cannot be mistaken for a clean pass.

### Changed
- **Severity Changes (behaviour change)**:
  - `GUARD-UNIV-01` Duplicate Test Body: `Advisory` → `Warning`; scope-partitioned (tests in different groups are never clones) and the 2–3 literal-variant "Similar test structure" advisory is no longer emitted.
  - `GUARD-GO-01` Domain Test Mock Usage: `Blocker` → `Advisory`; the message is a convention note, not a purity violation.
  - `GUARD-NEST-02` Unmocked Database Module: `Blocker` → `Warning`; now file-level and reports the line of the database module import.
  - `GUARD-KT-02` Unadvanced Coroutine Virtual Time: `Blocker` → `Warning`; now requires `runTest`, `StandardTestDispatcher` without `UnconfinedTestDispatcher`, dispatcher-injected subject, a call on it, and a `.value` state assertion with no virtual-time advancement. The old `search(`/`fetch(`/`debounce` keyword trigger is gone.
  - `GUARD-SWIFT-01` Long Expectation Timeout: `Warning` → `Advisory`; the message now states that a long timeout only delays feedback when the test fails.
- **Rule Accuracy**:
  - `GUARD-TS-01` now means snapshot-only assertions (every assertion is `toMatchSnapshot`/`toMatchInlineSnapshot`/`toMatchFileSnapshot`), not a >50-line snapshot heuristic.
  - `GUARD-UNIV-TAUTOLOGY` additionally catches identical identifiers or dotted member paths without calls, constant arithmetic, negated distinct literals, and the Kotlin/Swift equivalents.
  - `GUARD-UNIV-SKIP` reports declaration-time skips only (`it.skip`, `test.fixme`, `skip: true`, `@Skip`, `@Ignore`/`@Disabled`, `throw XCTSkip`, `@Test(.disabled)`) and ignores conditional runtime skips.
  - `GUARD-DART-SEED-ECHO` extracts top-level seed arguments with paren-depth tracking and reports nothing when any `.having` asserts a mutated field.
  - `GUARD-DART-MOCK-ECHO` evaluates all `thenAnswer`/`thenReturn` stubs and all `expect` assertions, for both `Right` and `Left`.
  - `GUARD-NEST-01` also catches the assigned-result form (`const r = await controller.m(); expect(r).toBe(mockValue)`).
  - Dart adapter: `group(...)` scope is populated, and `verifyZeroInteractions`, `verifyNoMoreInteractions`, `fail`, and `expectAsync*` count as assertions.
  - Go adapter: Gomega, Quicktest, external and package assertion helpers are recognized, so those tests no longer receive a false zero-assertion blocker.
  - `GUARD-TS-CONDITIONAL-ASSERT` and `GUARD-TS-SELF-MOCK` no longer fire on exhaustive `if/else`/`switch`-with-`default`/ternary shapes, comment text, string literals, or a mock that only the system under test invokes.
  - TypeScript/JavaScript discovery accepts an identifier, member-expression, call-expression, concatenated or template title (plus mocha `specify`) when a function-literal callback is supplied; the title is recorded as source text with `Meta["title_dynamic"]="true"` and `analysis.analyzed_tests` counts declaration sites, never evaluated runtime case counts. Local/shadowed `test`/`fit` functions, hooks, `test.use`/`setTimeout` and function/method declarations remain non-declarations.
  - A named nested `function` inside a test is no longer filtered for reachability: its assertions are credited lexically, so callbacks, references, aliases, promise executors, JSX attribute handlers and JSX tag components never receive a false zero-assertion blocker. This replaces the abandoned "unreferenced function is inert" inference and removes the false-Blocker class outright. No execution-reachability guarantee is implied.
  - Generic JSX elements with a balanced type-argument list before their attributes (`<Table<{ n: number }> … />`) are parsed instead of failing the file with `parse_failed`; a genuinely malformed generic element still fails closed.
  - An imported or `require`-bound `fit` utility taking a callback is a call, not a focused-test declaration; a genuine global `fit('title', fn)` still analyses as one test and reports `GUARD-UNIV-FOCUS`. A dynamic `fit(name, fn)` is discovered but does not receive the focus warning (documented minor recall gap).
  - `GUARD-UNIV-NAME` judges literal titles only: a unit whose adapter marked `title_dynamic` is not assessed on its unevaluated expression text, so `it(foo, …)` is not a placeholder finding while `it('foo', …)` remains one.
  - Kotlin raw strings whose content ends in a quote (`"""ends with quote""""`, `"""\d+\s"(\w+)"""".toRegex()`) scan as valid literals instead of failing with `parse_failed`; a genuinely unterminated raw string still fails closed.
- **Documentation**: `README.md`, `QUICKSTART.md`, `ARCHITECTURE.md`, and `testguard rules` now describe the rules the engine can actually emit, their real severities, the per-language adapter packages, and the required positive/negative corpus fixtures for a new rule.

### Removed
- **Removed Findings (behaviour change)**:
  - `GUARD-REACT-01` Shallow Mock Text Echo: removed from the catalog; it had no detector and was never emitted.
  - "Similar test structure" 2–3 variant Advisory from the clone detector (superseded by exact-body `GUARD-UNIV-01` and ≥4-variant `GUARD-UNIV-02`).
- **Dead Code**: the generic regex parser in `pkg/engine/engine.go` (`parseGenericTestUnits`, the TS/Kotlin/Swift test regexes, the generic assertion regex, and the TS asserting-helper collector) is deleted now that real adapters own parsing.

---

## [0.1.5] - 2026-10-28

### Removed
- **Dead Subcommand**:
  - Removed dead `testguard init` command and associated `testguard.yaml` starter generation (misleading configuration documentation removed).
- **Low-Precision Rules Deleted**:
  - `GUARD-DART-UNCOVERED-MUTATION`: Deleted keyword + literal `isFetching` heuristic rule.
  - `GUARD-DART-DISGUISED-MIRROR`: Deleted rule penalizing `.having()` on mutated fields.
  - `GUARD-GO-02`: Deleted port-only mocking rule that flagged legitimate repository/adapter tests using `sqlmock`.

### Changed
- **Scope Exclusions & Deduplication**:
  - Traversal automatically skips linked git worktrees (subdirectories containing `.git` file pointing to worktrees) with reason `linked_worktree`.
  - Added `vendor/` and `third_party/` directories to default skipped directory set (`default_directory`).
- **Zero-Assertion Accuracy Overhaul**:
  - **Go**: `findExecutableAssertions` now identifies assertions in `t.Run` closures, resolves testify suite runner and pure delegating `t.Run` runner (`suite_runner`) units, in-file embedded suite receiver methods (`suite.Suite`), inspects one-hop same-file helpers taking `*testing.T`/`testing.TB`, and tracks gomock controller expectations with package-qualified mock constructors, mock provenance, and function-level controller/chained-EXPECT pairing (tradeoff: cross-file mock helpers are credited when paired with NewController, while bare unchained EXPECT without controller receives no credit). Checked sqlmock results are recognized through their actual assertion/failure branch (`t.Fatal`/`t.Error`/`require`), not by verification call alone.
  - **Accepted Limitations**: Split-file testify suites are not analyzed (only in-file structs embedding `suite.Suite` qualify); cross-file helpers are not resolved except the documented external mock-factory and `t.Run` delegation policies.
  - **TypeScript / JavaScript**: Paren-aware raw body extraction for expression-bodied tests (`it('x', () => expect(a).toBe(1))`) and one-hop same-file helper resolution (`expectCartEmpty()`).
  - **Dart**: One-hop same-file helper resolution appending `helper:<name>` assertions; string/comment-aware paren matching for `blocTest` argument bodies preventing mid-setUp truncation.
- **Rule Refinements & Severity Adjustments**:
  - `GUARD-REACT-02`: Severity changed to Warning. Excludes delay `0` flushes, mock latency callbacks (`mockImplementation`), class bodies, and files using `useFakeTimers()`. Only evaluates non-E2E unit tests.
  - `GUARD-DART-BLOC-DUPLICATE`: Compares the entire `blocTest` scenario (build/setUp/seed/act/expect/skip/verify) as an exact, string-preserving token stream with comments dropped, instead of only the act and expect blocks.
  - `GUARD-UNIV-01` / `GUARD-UNIV-02`: Exact-token duplicates always report as `GUARD-UNIV-01` "Duplicate test body", whatever the group size. Literal-only variants report as `GUARD-UNIV-01` "Similar test structure" when there are 2–3 distinct variants, and as `GUARD-UNIV-02` "Structural repetition" when there are ≥4.
  - `GUARD-GO-03`: A table is now only a composite literal bound to an identifier that is ranged over with a testing `t.Run` (including nested testing closures and suite `Run`). Rows are compared ignoring `name`/`desc`/`description`/`title` fields, and tables whose loop branches on the name field are skipped. Mock fixtures, expected-output slices and dedup inputs are no longer treated as tables.

### Added
- **Hygiene & E2E Rules**:
  - `GUARD-UNIV-TAUTOLOGY` (Blocker): Flags trivial tautological assertions such as `expect(true).toBe(true)` or `assert.True(t, true)`.
  - `GUARD-UNIV-SKIP` (Warning): Detects permanently skipped tests (`it.skip`, `skip: true`, unconditional `t.Skip`).
  - `GUARD-E2E-01` (Warning): Catches arbitrary hard wait timers in E2E tests (`page.waitForTimeout(3000)`, `Future.delayed(2s)`).

---
## [0.1.4] - 2026-10-28

### Breaking Changes
- **Versioned Machine-Readable JSON Envelope (`schema_version: 1`)**:
  - Replaced the bare violation array (`[]`) emitted by `--json` and `-f json` with a versioned `ScanReport` envelope.
  - Output includes `schema_version: 1`, `tool` metadata, `scope` details, `analysis` completeness status, `findings`, `diagnostics`, `policy`, and `exit_code`.
  - Automated consumers and dashboards must verify `schema_version == 1` and cross-check process and envelope exit codes. Retained findings survive incomplete scans for diagnostic utility; however, an absence of findings can only claim clean assurance when `analysis.status == "complete"` and exit code is `0`.
- **Deterministic Exit Precedence Overhaul**:
  - Exit `0`: Nonempty analysis complete; zero blocker violations found (`complete / analyzed`).
  - Exit `1`: Nonempty analysis complete; at least one blocker violation detected (`complete / analyzed`).
  - Exit `2`: Incomplete analysis or usage error (`incomplete` or `error`). Triggered by invalid arguments, `--diff` rejection, file read/traversal/parse failures, explicit unsupported file targets, or empty test scope without `--allow-empty`.
  - Exit `3`: Explicitly not applicable (`not_applicable / empty_allowed`). Triggered when the target scope contains zero test declarations AND `--allow-empty` is supplied, with zero findings. Exit 3 is distinct from pass.
- **`--diff` / `-d` Flag Unsupported**:
  - Invoking `testguard --diff` or `testguard -d` is not implemented in 0.1.4 and is explicitly rejected with exit code 2 (`invalid_usage`). Effective scan mode is full target scan (`effective_mode: "full"`).
- **Flag Combination Rejections**:
  - Combining `--json` with `-f azure` is rejected with exit code 2 (`invalid_usage`).
  - Explicit `--output` (including empty values like `--output=""`) with `--json` or `-f azure` is rejected with exit code 2 (`invalid_usage`).

### Added
- **`--allow-empty` CLI Flag**:
  - Allows scanning targets with zero analyzable test declarations without failing the audit, returning exit code 3 (`not_applicable`).
- **Structured Diagnostics**:
  - Added `ScanReport.diagnostics` with stable machine-readable error codes: `invalid_usage`, `target_unreadable`, `traversal_failed`, `read_failed`, `parse_failed`, `unsupported_input`, `empty_scope`, `output_failed`.
- **Configuration Status Transparency**:
  - Added `scope.config_applied: false` to explicitly communicate that checked-in configuration files (such as `testguard.yaml`) are not applied by the engine.

### Adoption & Rollback Policy
- **Observation-First Rollout**:
  - Recommended CI integration pattern starts observation-only (non-blocking) to establish baseline findings and calibrate rules.
  - Promoting TestGuard to a blocking gate requires human owner approval and calibration evidence.
  - Rollback ownership: If false alarms or disruptions occur, disable the blocking gate while preserving report artifact generation and existing unrelated gates. Never convert missing evidence or errors into passing status.

### Heuristic Boundaries
- **Static Pattern Matching**:
  - TestGuard operates via static AST token and syntax heuristics; it does not execute test suites, run dynamic mutation testing engines, or evaluate runtime behavioral correctness.
- **Checkpoint Evidence Status**:
  - This entry documents the unreleased v0.1.4 specification boundary at a local documentation checkpoint. Remote CI, release publication, and pilot evaluations have not yet run or passed.

---
## [0.1.3] - 2026-10-15

### Added
- **Interactive In-Progress Scanning Notice & Spinner**:
  - Live animated terminal spinner (Unicode Braille `⠋⠙⠹...` with ASCII fallback `[-/|\]` under `NO_COLOR`) providing real-time feedback during file discovery and test AST analysis.
  - TTY-aware output rendered to `os.Stderr` using `\r\033[2K` line overwriting, ensuring `os.Stdout` remains completely unpolluted for stdout pipes and redirection.
  - Dual-phase execution tracking:
    - Discovery phase: `⠋ Discovering test files...`
    - Audit phase: `⠋ Scanning test files [current/total] • path/to/file`
  - Seamless transition: clears active progress line before scorecard rendering.
  - Automatically disabled in `--json` / `-f json` mode and non-interactive/CI environments.
- **Engine Progress Hooks**:
  - Added decoupled `ProgressFunc` callback to `engine.Options` dispatching `"discovering"`, `"discovered"`, and `"scanning"` lifecycle events.


### Fixed
- **CI Gate & Exit Code Enforcement**:
  - Enforced exit code 1 on Blocker findings across all output formats (`--json`, `-f azure`, and console).
  - Fixed `WriteJSONReport` emitting `[]` instead of `null` when no violations exist.
  - Validated target paths with `os.Stat` (errors immediately on nonexistent paths) and rejected unsupported `--format` values.
- **Polyglot Test Unit Parsing & Clone Accuracy**:
  - Extracted individual test function bodies via AST brace matching (`parser.FindMatchingBrace`) instead of passing the entire file content as `RawBody`.
  - Eliminated false-positive duplicate clone warnings (`GUARD-UNIV-01`/`02`) and multi-counting on Go, TypeScript, Kotlin, and Swift files.
  - Prevented test fixtures inside string literals from being misidentified as tests.
- **Dart AST Parsing & Location Accuracy**:
  - Added support for `testWidgets(...)` in Flutter tests.
  - Allowed apostrophes inside double-quoted test names (e.g. `test("doesn't crash", ...)`).
  - Switched `StartLine` calculation from naive substring search to exact match byte-offset binary search.
- **Target Path Deduplication**:
  - Deduplicated target test files by clean path to prevent overlapping arguments (e.g. `testguard pkg pkg/rules`) from scanning files multiple times.
- **Progress Throttling & Viewport Sizing**:
  - Decoupled `ProgressReporter.Update()` from synchronous terminal write syscalls on the engine hot path.
  - Capped line display width under 72 characters to prevent wrapping and row clutter on standard 80-column viewports.
  - Implemented rune-safe path truncation for multi-byte Unicode paths.
---

## [0.1.2] - 2026-10-15

### Added
- **Monorepo Module Breakdown**:
  - Scorecard table categorizing findings by monorepo module/service (e.g. `datasource/<org>/<service>`, `apps/<app>`, `packages/<pkg>`).
- **Top Rule Violations Ranking**:
  - Terminal summary table highlighting the most frequent rule violations across the workspace.
- **Summary Mode & Output Controls**:
  - Added `--summary` (`-s`) flag for high-level monorepo/module summaries without file dumps.
  - Added `--top` flag (default: 10) to cap individual terminal findings and prevent scroll spam.

### Fixed
- **Engine Directory Discovery**:
  - Fixed relative `.` root path skip in `FindTestFiles`.
- **Dart AST Closure Parsing**:
  - Fixed premature closure truncation on deeply nested test closures.
- **Go Port Mocking Exemption**:
  - Exempted database repository layers (`*_repository_test.go`, `/repository/`, `/repo/`, `/postgres/`, `/mysql/`, `/dao/`) from `GUARD-GO-02` port-only mocking rule.

---


## [0.1.1] - 2026-10-14

### Added
- **Expanded Polyglot Ecosystems**:
  - **Go Backend**: `GUARD-GO-02` (Port-only mocking) and `GUARD-GO-03` (Table-test duplicate input rows).
  - **NestJS Backend**: `GUARD-NEST-01` (Pass-through controller echoes) and `GUARD-NEST-02` (Unmocked database module leaks in unit tests).
  - **React / Next.js / Web**: `GUARD-REACT-01` (Shallow mock text echoes), `GUARD-REACT-02` (Arbitrary setTimeout/sleep fragility), and `GUARD-TS-01` (Massive snapshot-only test smells).
  - **Android (Kotlin)**: `GUARD-KT-01` (MockK pass-through echoes) and `GUARD-KT-02` (Unadvanced coroutine virtual time in runTest).
  - **iOS (Swift)**: `GUARD-SWIFT-01` (Excessive expectation timeouts >2.0s in local unit tests).
- **Universal Guardrails**:
  - `GUARD-UNIV-02`: Structural repetition smell (flags N>=4 repetitive test clones).
  - `GUARD-UNIV-NAME`: Vague/placeholder test name detection ('test 1', 'dummy', 'temp', 'foo').
- **Dart / Flutter Mobile**:
  - `GUARD-DART-DISGUISED-MIRROR`: Catches chains of 4+ .having() calls on state matchers.
  - `GUARD-DART-BLOC-DUPLICATE`: Detects duplicate event-state pairs in blocTest.
  - `GUARD-DART-MOCK-ECHO`: Traps 1:1 pass-through mock echoing in repositories and services.
- **In-Code Rule Suppression**:
  - Support for `// testguard:ignore [RULE-ID] reason: <explanation>` and `# testguard:ignore` to eliminate false-alert friction for legitimate edge cases.
- **CLI Commands & CLIG Ergonomics**:
  - `testguard update`: Self-updater via GitHub Releases.
  - `testguard init`: Generates starter `testguard.yaml` configuration.
  - `testguard completion`: Shell autocompletion scripts for bash, zsh, fish, and powershell.
  - Full `NO_COLOR` standard compliance (https://no-color.org).

---

## [0.1.0] - 2026-10-14

### Added
- **Core Engine**: Statically compiled, zero-dependency Go CLI for polyglot test quality audits.
- **Dart & BLoC Support**:
  - `GUARD-DART-SEED-ECHO`: Detects expected states that merely echo seed fixtures without mutation.
  - `GUARD-DART-UNCOVERED-MUTATION`: Flags async BLoC tests omitting critical loading (`isFetching: true`) state assertions.
- **Universal Detectors**:
  - `GUARD-UNIV-ZERO`: Traps zero-assertion tests across any language (`expect`, `assert`, `verify`).
  - `GUARD-UNIV-01`: AST token stream clone detection catching duplicate test executions.
- **Embedded Self-Documentation**: Offline documentation engine via `testguard explain <rule>` and `testguard rules`.
- **Developer Ergonomics**:
  - Totals-first summary header with capped output to prevent terminal spam.
  - Standard `path:line:col` clickable links for VS Code, Cursor, Android Studio, and iTerm.
  - Native Azure DevOps `##vso[task.logissue]` PR annotations.
- **Cross-Platform Installers**:
  - One-line bash installer for macOS and Linux (`install.sh`).
  - One-line PowerShell installer for Windows (`install.ps1`).
- **Comprehensive Documentation**: Claude Code-inspired `QUICKSTART.md`.
