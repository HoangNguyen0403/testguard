# Feature Plan: Trustworthy verdicts, slice 1

slug: trustworthy-verdicts; lane: direction; snc_tier: high; delivery_mode: standard; operator_profile: technical; approval: approved(repository owner, 2026-12-22)

Source: `docs/brd/brd-trustworthy-verdicts.md`, approved 2026-12-22 at SHA-256 `030fcc52…ba19bc229`.

## Decision Brief

- **What gets built:** `GUARD-UNIV-ZERO` stops a build only for an empty test. Any other runnable test without a recognised check gets a note that names the calls TestGuard did not fully follow.
- **Expected effect on the eight projects in the brief:** 2,580 Blockers from this rule become 6 Blockers and 2,129 notes. The other 445 disappear: 375 sit in `testdata/`, 69 in OkHttp classes marked `@Disabled`, and one is a Swift method that no runner executes.
- **Settled since the brief was approved:**
  1. The rule stays silent on a skipped test, also when its group, class or suite is what is skipped. The brief asks for runnable tests only, and today this case blocks in TypeScript, Dart, Kotlin and Swift.
  2. `testdata/` is skipped for every language, where the brief says Go. None of the five non-Go projects has such a directory.
  3. A note also names calls made inside callbacks. In one test in Apple's `container` project, that is where the real check sits (`Issue.record`).
- **Correction to the brief:** it says seven flagged tests have an empty body; it is nine. The two I missed are in the Go standard library's `testdata/`. The decision does not depend on it.
- **Impact if wrong:** hollow tests pass CI. Restoring the old severity is a one-line change in a new release. The `testdata/` and skipped-test changes are separate and can stay.
- **Evidence and limitations:** on a throwaway copy, the severity change breaks eight existing tests; the `testdata/` skip and the Swift rule break none. The figures above come from prototypes run on saved scan results, not from the finished feature. No user has seen the new output.
- **Reviewed after approval:** the independent contract review (step C) ran on 2026-12-22, once the Go part was built. Its verdict was "ready after the listed fixes". What changed is listed under "Changes After The Contract Review".
- **Approved 2026-12-22 by the repository owner**, at SHA-256 `1e3707ba…1310df` of this file: build this plan on branch `demonic-falcon`, one local commit per task. No push, merge, tag or release.
- **Settled with the approval:** the repository owner validates the pinned verdict list, and workers build the tasks while the orchestrator checks each result.

### Changes After The Contract Review

The goal, the two verdicts, the JSON shape and the exit codes did not change. These details did:

1. **Go notes no longer hide the check.** With `h := newHarness(t)` and `h.verifyAll()`, the note named only `newHarness`. It now names both.
2. **An uncertain Swift method never blocks.** An empty `testPage()` in a class that only implements some protocol gets a note, because no one can tell from the file whether a runner executes it.
3. **Running Swift tests come back into the scan.** Today a test vanishes when the text `.disabled` stands anywhere in its arguments, also in `.disabled(if: …)`.
4. **More skipped forms are recognised:** `xcontext`, `describe.todo` and `todo: true` in TypeScript; more ways to write a skipped group in Dart; `xdescribe`, `xcontext` and titles starting with `!` in Kotest; extensions of a disabled suite in Swift. In Kotlin, a plain nested class inside a disabled class still runs, so its tests count.
5. **The ignore line works above annotations.** In Kotlin and Swift it has to stand between the annotation and the function today, where nobody puts it.
6. **The pinned list needs proof.** Every kind of test has one fixed verdict, and the adapter has to confirm what each case claims. Before, a language could pass without a single blocking case.

Two more details came up while the finished language parts were checked:

7. **Two more Kotest ways to switch tests off are recognised:** `@Ignored` on a spec and `.config(enabled = false)` on a group.
8. **Swift helpers are no longer taken for tests.** A static method or one that returns a value never runs as a test, so `testUser() -> User` gets no note.

Neither changes a number in the eight projects.

The final review of the finished code (step R) found cases where a Blocker was still wrong. They are fixed:

9. **Comments no longer hide a skip mark.** In Kotlin, `@Disabled // flaky on CI` above `@Test` was overlooked, and `@Test // GH-123` made the test disappear. In Dart, a comment line above `skip:` was enough.
10. **An empty method of a Go suite blocks only with proof.** A test function of the same file has to pass the suite to `suite.Run`, directly or in a function literal that it passes on or calls; otherwise the test gets a note.
11. **Swift extensions of nested types find the right type,** and a disabled outer suite counts for them too.
12. **A TypeScript `skip` that is overridden does not count,** whether by a later value, a spread or a computed key.
13. **`--diff` no longer reads symlinks,** as a full scan never did. Before, it could read a test file twice.
14. **Unusual white space in TypeScript** no longer hides code: a byte order mark, a no-break space, and the line separators U+2028 and U+2029.
15. **Rare spellings of a skip mark are read as well:** `@[Test Disabled]` in Kotlin, `@unit.Skip('…')` in Dart, `['skip']: true` in TypeScript and `@Testing.Suite(.disabled())` in Swift.
16. **A Swift parent that the file declares itself counts only if it leads to `XCTestCase`.** The name alone (`…Tests`) is enough only for parents from other files.

After the owner's validation, a check on 34 further public projects (about 70,000 tests) found one more error of this branch:

17. **Swift tests below `import struct …` disappeared.** The search for types took that line, or a closure parameter named `actor`, for a type declaration, and the next class lost its tests: 221 in swift-nio. Fixed. Apart from that, those projects lose no test they should have, and all 11 Blockers outside the test suites of Kotest and Vitest are really empty tests.
18. **A text over several lines hid the brackets behind it (Kotlin and Swift).** The review of the next change found it. In `@Disabled class A { val a = run { """ … """ } … }` or below `@Test(.disabled("""…"""))` the end of the class or of the mark was not seen, so an empty test that is switched off got a Blocker. Fixed. The case does not occur in the 53 projects checked. One rare form is left for the next change: an `@Ignored` Kotest class with a constructor block and a body of its own.

The result for the eight projects stayed at 6 Blockers and 2,129 notes. OkHttp now counts 2,918 tests instead of 2,919, because `invalidHost` carries `@Disabled // This may fail in DNS lookup …`.

## Outcome And Guardrails

- **Outcome:** a red build from this rule always points at an empty test that the file does not mark as skipped.
- **Visible proof at home:** our own scan is `incomplete` today, with exit 2 and 79 Blockers, 78 of them in `testdata/` fixtures. It should become `complete` with exit 0.
- **Must not regress:** `incomplete` is never reported as clean; other rules keep their severities; `schema_version` stays 1; existing JSON fields keep their meaning; existing `testguard:ignore` lines keep working.

## Scope And Non-Goals

- **In scope:** the two verdicts in all five languages, evidence in the JSON, advice per language, grouped notes in the terminal, silence on skipped tests, the `testdata/` skip, a pinned verdict list, docs and changelog.
- **Non-goals:** following helpers further than today, recognising custom test handles or `Issue.record`, an opt-in to block on notes, baselines, new rules, making our own CI scan blocking.
- **Unchanged reach:** `blocTest`, benchmarks, fuzz targets, examples and suite runners stay outside this rule. Dart tests whose callback is passed by name are still not discovered. Conditional skips, build constraints and platform conditions are not evaluated, so such tests count as runnable.
- **Lost on purpose:** a TypeScript `expect(r)` without a matcher checks nothing and blocks today. It becomes a note. None of the flagged tests in the eight projects has one.
- **Noticed, not included:**
  - **Some Dart tests are never scanned.** When a long title is wrapped into several string literals, no rule sees the test. In Bloc that affects 138 of 990 `test` and `testWidgets` calls and 42 of 195 `blocTest` calls. A fix adds tests to every existing Dart scan. Decided on 2026-12-23: it comes next, as its own change. TypeScript misses 3 of 3,912 tests in Vue, and Swift none in Alamofire and container.
  - **Kotlin and Swift tests with letters such as `ü` in the function name are never scanned.** Kotlin names in backticks are fine. Fixed together with the Dart titles.
  - `GUARD-UNIV-SKIP` misses `describe.fixme`, `context.skip`, a `skip` option in TypeScript and `@Suite(.disabled())`. This rule now stays silent on such tests too, so nothing says that they are skipped. The changelog says so.
  - `GUARD-UNIV-SKIP` warns about a Swift test that only has the text `.disabled` in its arguments.
  - Two empty tests in one file are also reported as duplicates of each other (`GUARD-UNIV-01`).
  - `--diff` accepts a symlink that is named directly and scans the file behind it; a full scan refuses it with exit 2.
  - `DiscoverModules` in `pkg/engine/discovery.go` has no caller.
  - ARCHITECTURE (section 7) and QUICKSTART (its two tables near the end) still say that `--diff` is rejected with exit 2. It has worked since v0.1.6.
  - `gofmt` wants changes in `pkg/parser/dart/adapter.go` and `adapter_test.go`, as it did before this branch.

## Requirements And Acceptance Criteria

Accountable for all: repository owner. Status of all: built, checked and accepted. The repository owner validated the pinned list on 2026-12-23.

| Req | Requirement | Priority |
|---|---|---|
| REQ-1 | Only an empty test that would run stops a build | P0 |
| REQ-2 | Every other test without a recognised check gets a note that says what was not followed | P0 |
| REQ-3 | Advice fits the language and the uncertainty | P1 |
| REQ-4 | Many notes stay readable | P1 |
| REQ-5 | Fixtures under `testdata/` are not treated as tests | P0 |
| REQ-6 | Expected verdicts are pinned and cannot drift silently | P0 |
| REQ-7 | Help and docs describe what the rule really knows | P1 |

The last column gives the matching criterion in the approved brief.

| AC | Req | Given | When | Then | Lane | Brief |
|---|---|---|---|---|---|---|
| AC-1 | 1 | a test that the file shows to run (see changes 2, 10 and 16) and does not mark as skipped, whose block body holds only whitespace or comments | it is scanned | one Blocker with verdict `empty_test`; exit 1 | pinned list | 1 |
| AC-2 | 1 | a test skipped in a form listed under "Skipped tests", or a Swift method that is not a test | it is scanned | this rule reports nothing for it | pinned list | 1 |
| AC-3 | 1, 2 | the eight projects at the revisions listed in the brief | they are rescanned | every Blocker from this rule has verdict `empty_test`. Expected: 6 Blockers and 2,129 notes; every difference is explained | rescan | 1 |
| AC-4 | 1 | Vue's `BaseTransition.spec.ts` at `1324592` | it is scanned as published, then with one empty test added | first `complete` with no Blocker from this rule, then exit 1 | rescan | 8 |
| AC-5 | 2 | a runnable test with no recognised check, whose body is not visibly empty | it is scanned | exactly one Advisory with verdict `no_check_found` | pinned list | 3 |
| AC-6 | 2 | the same test | the JSON is read | `unfollowed_calls` follows the listing rule below, and is `[]` when there is nothing to list | pinned list | 3 |
| AC-7 | 2 | three scopes: clean, with a Warning, with a Blocker; each with and without notes added | each is scanned with and without `--fail-on-warning` | adding notes never changes the exit code | CLI test | 4 |
| AC-8 | 2 | `testguard:ignore GUARD-UNIV-ZERO` on the line above a test | it is scanned | neither verdict is reported | CLI test | 4 |
| AC-9 | 3 | a finding of each kind in each language | it is shown | message and advice follow the wording table, with the check written in that language's style | unit test | 6 |
| AC-10 | 4 | several notes | the terminal report is printed twice | notes are grouped by their exact set of calls, each test counted once, in the same order both times | unit test | 5 |
| AC-11 | 4 | the same scan | the JSON and Markdown reports are written | both still list one entry per test | unit test | 3 |
| AC-12 | 5 | tests under a `testdata/` directory | a full scan and a `--diff` scan run | neither analyses them; `scope.excluded` lists the directory as `default_directory` | engine test | 7 |
| AC-13 | 5 | `testdata/` itself, or a path inside it, named on the command line | a full scan and a `--diff` scan run | both analyse it | engine test | 7 |
| AC-14 | 5 | a scope that is left with no tests | it is scanned | exit 2, or 3 with `--allow-empty`, as today | engine test | 7 |
| AC-15 | 6 | the pinned list | a verdict changes, a finding disappears, a language is missing, or a language lacks one of the required kinds | the suite fails | pinned list | 2 |
| AC-16 | 7 | `testguard explain GUARD-UNIV-ZERO`, README, QUICKSTART, ARCHITECTURE and the changelog | they are read | they describe both verdicts and no longer say that such a test "provides zero regression protection" | review | none |

## Design Decisions

**Finding evidence.** `models.Violation` gains one optional object. Other rules do not emit it.

```json
{
  "rule_id": "GUARD-UNIV-ZERO",
  "severity": "Advisory",
  "message": "No check found in test 'w/ components'. Not fully followed: runTestWithComponents.",
  "suggestion": "If the test already checks what it should, nothing to do. Otherwise add a check, for example expect(result).toBe(...).",
  "evidence": {"verdict": "no_check_found", "unfollowed_calls": ["runTestWithComponents"]}
}
```

"Not fully followed" is deliberate: TestGuard already reads helpers in the same file, one level deep.

**Wording.**

| Case | Message | Advice |
|---|---|---|
| Empty test | Test 'X' is empty: its body has no statements. | Write the test or delete it. If it is empty on purpose, put `testguard:ignore GUARD-UNIV-ZERO reason: …` on the line above. |
| No check found | No check found in test 'X'. Not fully followed: a, b, c and 2 more. | If the test already checks what it should, nothing to do. Otherwise add a check, for example … |
| No check found, nothing to list | No check found in test 'X'. | the same |

The message names at most three calls; the JSON has the full list. The list says where to look first. It is not everything the test calls. The example check is `if got != want { t.Errorf(…) }` in Go, `expect(result).toBe(…)` in TypeScript, `expect(result, …)` in Dart, `assertEquals(expected, result)` in Kotlin, and `XCTAssertEqual(result, …)` or `#expect(result == …)` in Swift.

**Adapter facts.** `parser.TestUnit` gains four fields. An adapter that cannot tell leaves the zero value, which can only lead to a note.

| Field | Set when |
|---|---|
| `EmptyBody` | the test has a block body with nothing but whitespace and comments, and it is certain that a runner executes it. Expression bodies and callbacks passed by name never qualify |
| `NeverRuns` | the test is counted today, but the file marks it, or something around it, as skipped |
| `Calls` | no check was recognised; filled by the listing rule |
| `DeclLine` | annotations stand above the line the test is reported on. An ignore line anywhere from the line above them counts |

**Skipped tests.**

| Language | Silent today | Added |
|---|---|---|
| TypeScript | `it.skip`, `it.todo`, `it.fixme`, `xit` | inside `describe.skip`, `describe.fixme`, `describe.todo`, `xdescribe` or `xcontext`; `skip` or `todo` in the options, set to `true` or a reason, on the test or its group |
| Dart | none | `skip: true` or a reason, on the test or its group; `@Skip` on the library |
| Kotlin | `@Ignore` or `@Disabled` on the function | the same on the class, also through `@Nested inner`; Kotest `xdescribe`, `xcontext`, titles starting with `!`, `@Ignored` on a spec and `.config(enabled = false)` on a group |
| Swift | `@Test(.disabled())`; `throw XCTSkip` as first statement | `@Suite(.disabled())` on the type, also for tests in an extension of it |
| Go | none | none: `t.Skip` is a statement, so the test gets a note |

**Listing rule for calls.** The exact rule, with its tables of examples, is part of the tests.

1. List each call in the test body once, in source order, with its qualifier (`mlxtest.Run`). Look inside callbacks. Skip calls that are only an argument of another call.
2. A chain counts once, under its first call: `Request.Builder().header(…)` is `Request.Builder`.
3. A test whose callback is passed by name lists that name. In Go this also holds for `t.Run(name, fn)` and for a call that builds the function.
4. Leave out a call to a function whose body stands in the test itself: it has been read.
5. TypeScript: leave out a bare `expect(…)`.
6. Go: leave out built-in functions except `panic`, conversions, and methods of the test handle, but still look at their arguments. If any listed call has to do with the handle, keep only those: it receives the handle, or it runs on something that was made with the handle.

In a trial on real code, 98% of the notes in Ollama and 83% in the Go standard library name three calls or fewer.

**Severity.** One rule ID keeps one catalog entry. `Severity` stays Blocker, and a new `AlsoReports` list holds Advisory. The parity test accepts either and still fails on anything else.

**Swift.** A `test…` method counts only with `@Test`, or inside a class that has a parent, or inside an extension. An unknown parent still counts as a test, as today, but an empty body blocks only where the type is certain to be a test case: its parent is `XCTestCase` or a name ending in `TestCase` or `Tests`. XCTest runs only instance methods that return nothing, so a static method and a helper such as `testUser() -> User` are not tests; a private method counts but never blocks. On a throwaway copy this left Alamofire (879 tests) and container (1,237) unchanged and removed only Bloc's phantom test.

**Terminal.** Notes get their own section after "Key findings": one line per group with its count, its calls and its first location, largest first, ties by name, with the same `--top` cap. They are left out of "Key findings" and "Top rule violations", and a section with nothing in it is not printed. `--summary` prints one line with the number of tests and groups.

**Other reports.** Markdown lists each note as an Advisory. Azure has no level below warning, so each note shows there as a warning, as Advisories do today; the exit code still decides the result.

**Discovery.** The excluded directory names live in one helper used by both scan modes. Exclusion applies below the path the user named, which `--diff` does not do today. With several paths, a file is left out only if every named path that contains it leaves it out. Side effect beyond the brief: `--diff vendor/x` will scan what was asked for, as a full scan already does.

**Pinned list.** `pkg/engine/testdata/verdicts/<language>/` holds fixtures and an `expected.json` with path, line, verdict and calls, run as one subtest per language.

- **Every language must include:** an empty test, a test with a check, a note, a skipped test, a body holding only a comment, a body holding only a string, an expression body where the language has one, and a case the adapter cannot decide where that can happen.
- **Every case is proven:** each kind of case has one fixed verdict, and the language adapter must report what the case claims at its line.
- **TypeScript also includes:** an options object before the callback, destructured parameters and a return type with braces. All three put a brace in front of the body.
- **Real cases:** Vue (`runTestWithElements`, `computed.spec.ts:473`), Ollama (`withMLXThread`), Bloc (`RunnerTests.swift:7`), OkHttp (`enableTls` with `get`) and Go (`TestIssue34151`). Excerpts are a few lines each and carry source, commit and licence.

## Implementation Plan

Each task is test-first and leaves the suite green. Steps that can run at the same time do not share files.

| Step | Delivers | ACs | Files | After | Size, confidence |
|---|---|---|---|---|---|
| T1 | Go end to end: both verdicts in the JSON, terminal and exit code, the catalog entry, and the pinned-list test | 1, 5 to 9, 11 | `pkg/models/violation.go`, `pkg/parser/adapter.go`, `pkg/detectors/zeroassert/`, `pkg/docs/embedded.go`, `pkg/parser/golang/`, `cmd/testguard/main.go` (`explain` and `rules` print the severity) and its test, `corpus_test.go`, `engine_test.go`, `diff_test.go` and new `verdicts_test.go` in `pkg/engine/`, `testdata/verdicts/go` | none | M, high |
| C | Contract check by the independent reviewer: this plan and T1's fields, wording and listing rule, against the brief | none | none | T1 | S, high |
| T11 | Corrections from C in the shared parts and in Go | 1, 6, 8, 15, 16 | the T1 files, `pkg/models/suppression.go`, `pkg/engine/engine.go`, `pkg/engine/discovery.go` | C | M, high |
| T2 | TypeScript and JavaScript verdicts, plus one call lister that the four non-Go adapters share | 1, 2, 5, 6, 9 | `pkg/parser/typescript/`, new `pkg/parser/calls.go`, `testdata/verdicts/typescript`, one row in `corpus_test.go` | C; its pinned list after T11 | M, medium |
| T3 | Dart verdicts | 1, 2, 5, 6, 9 | `pkg/parser/dart/`, `testdata/verdicts/dart` | T2 | M, medium |
| T4 | Kotlin verdicts | 1, 2, 5, 6, 9 | `pkg/parser/kotlin/`, `testdata/verdicts/kotlin` | T2 | S, medium |
| T5 | Swift verdicts and which methods count as tests | 1, 2, 5, 6, 9 | `pkg/parser/swift/`, `testdata/verdicts/swift` | T2 | M, medium |
| T6 | Grouped notes in the terminal | 10, 11 | `pkg/reporter/terminal.go` and its tests | C | S, high |
| T7 | `testdata/` skipped in both modes | 12 to 14 | `pkg/engine/discovery.go`, `pkg/engine/diff.go`, the `--diff` branch of `pkg/engine/engine.go`, new `pkg/engine/testdata_scope_test.go` | none | S, high |
| T8 | Close-out: the pinned list requires all five languages; rescan, docs and changelog | 3, 4, 15, 16 | `pkg/engine/verdicts_test.go`, `README.md`, `QUICKSTART.md`, `ARCHITECTURE.md`, `CHANGELOG.md`, `docs/benchmarks/github-corpus.md` | T2 to T7 | S, high |
| R | Independent review of the whole change; fixes go back to the owning task | all | none | T8 | S, high |

**Existing tests T1 changes.** Eight tests lose a Blocker in T1. Apart from one row noted below, the tests they scan are not empty.

- `TestEngineIncompletePlusBlockerPrecedence`, `TestDiff_ScansModifiedTest`, `TestCLIConsoleMarkdownWriteFailureExits2` and `TestCLIConsoleExportFailureSuppressesArtifactClaim` need *a* Blocker for what they test. Empty the Go body there; do not weaken the assertion.
- `TestEngineGoAssertionReceiverScopeIsolation` and `TestEngineDartMalformedCallbackError` expect the note instead.
- `TestDetectZeroAssertion` covers both verdicts.
- `TestPrecisionCorpus` expects notes in 23 rows. One of them, `ts_empty_body`, really is empty and blocks again after T2.

**Who builds.** Workers build the tasks, the orchestrator checks each result, and the reviews run separately from the builders. Each worker runs its own package and its language's pinned list. The full suite runs when a step lands.

## Verification Plan

| Lane | How | Proves |
|---|---|---|
| Pinned list, unit, engine and CLI tests | `go test ./...`, `go vet ./...`, `gofmt -l` | AC-1, 2, 5 to 15 |
| Our own repository | `testguard --all`: `complete`, exit 0, `pkg/engine/testdata` in `scope.excluded` | AC-7, 12 |
| Rescan | build from this branch, scan the eight pinned revisions, compare every finding of this rule with the saved results | AC-3, 4 |
| Cost | scan time on Ollama before and after, recorded without a target | the open cost question |
| Review | the independent reviewer, then you on the pinned list | AC-15, 16 |

The rescan is run by hand and recorded in `docs/benchmarks/github-corpus.md`. It needs the network if the local clones are gone. No downloaded code is executed.

## Risks

| Risk | Response |
|---|---|
| An adapter calls a non-empty body empty | the field is set only for a delimited block, by skipping whitespace and comments. Never use text with strings blanked out: a Kotlin or Swift body can be a single string. The pinned list covers this and the TypeScript brace cases |
| Swift eligibility hides real tests | an unknown parent and every extension still count; compare `analyzed_tests` in the rescan |
| Someone keeps real tests in `testdata/` | the directory is listed in `scope.excluded`, and naming it scans it |
| Notes group badly in some projects: 496 groups for 1,103 standard-library tests, 70 for 80 in OkHttp | largest groups first, capped by `--top`; the rest is in the report file. Ollama (24 groups for 820) and Vue (10 for 39) group well |
| Someone relies on exit 1 for unasserted tests | first item in the changelog, under a behaviour-change heading |
| Between T1 and T5 the other languages get notes even for empty tests | nothing leaves this branch before R is done |

## Status And Receipt

- `feature_status`: built and checked on 2026-12-23, in local commits on `demonic-falcon`. The independent review (step R) ended with "Ready" at `7389cae`; change 17 came after it. The repository owner validated the pinned list on 2026-12-23. Push, merge and release are not approved.
- `product-management/product-requirements` is not installed in this repository; this plan follows the workflow template instead.

## Next Workflow

`implement-feature`, then `verify-work`. No separate design step: the contracts are above.

## Outcome Report

```json
{"schema_version": 1, "run_id": "plan-trustworthy-verdicts-2026-12-22", "slug": "trustworthy-verdicts", "workflow": "plan-feature", "feature_status": "requirements_ready", "started_at": "2026-12-22T11:15:00Z", "completed_at": "2026-12-22T11:43:44Z", "requirement_trace": {"brd_objectives": [], "requirements": ["REQ-1", "REQ-2", "REQ-3", "REQ-4", "REQ-5", "REQ-6", "REQ-7"], "acceptance_criteria": ["AC-1", "AC-2", "AC-3", "AC-4", "AC-5", "AC-6", "AC-7", "AC-8", "AC-9", "AC-10", "AC-11", "AC-12", "AC-13", "AC-14", "AC-15", "AC-16"], "srs": []}, "completed_evidence": ["impact spikes on a throwaway copy", "listing rule and empty bodies checked on saved results of eight projects", "skip forms probed in four languages"], "missing_evidence": ["independent review of this plan", "rescan with the new build", "scan time after the change"], "decision_needed": ["plan approval", "validation owner", "build approach"], "recommended_next_workflow": "implementation-readiness", "cost": {"source": "unavailable"}, "agent": {"identity": "omp orchestrator", "model": "anthropic/claude-opus-5-6"}}
```
