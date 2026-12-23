# Brief: Trustworthy verdicts

lane: direction; snc_tier: high (S=2 N=2 C=2 total=6); operator_profile: technical; approval: approved(repository owner, 2026-12-22)

## Decision Card

**Decision:** should a "zero assertions" finding stop a build only when the test body is empty?

- **Outcome:** a red build points at something anyone can see. Where TestGuard finds no check, it leaves a note naming the calls it did not follow.
- **Why:** this rule produces 2,580 of the 2,585 Blockers across eight public projects; only 7 have an empty body. In Go, a heuristic count finds a failure call in about two thirds. I re-ran 120 blocked Go tests with their functions hollowed out; 113 noticed.
- **Recommendation:** block on empty bodies only. The rest become notes that never change the exit code, with no opt-in to block on them in slice 1.
- **Strongest objection:** hollow tests, including AI-written ones, will pass CI, and notes may be ignored, as Clang warnings were at Google. **Reopen if**, once slice 3 shows notes on the change itself, new ones are neither fixed nor explained.
- **Scope:** the gate, wording and advice of `GUARD-UNIV-ZERO`, and skipping Go `testdata/`. **Not in scope:** following helpers, baselines, running tests, new rules.
- **Impact if wrong:** hollow tests slip through. Rollback is two small reversals: the severity and the `testdata/` skip.
- **Open decision:** should even an empty body stop a build? I recommend yes: it is visible, rare and answered in one line. But only one of the seven was clearly unfinished work.
- **Approval sought:** this direction and the slice 1 scope, for planning only.

Reply ok or corrections.

## You Said / I Assumed

**You said:** investigate TestGuard's architecture, rules and design; use knowledge and experiments; find how to make the CLI trustworthy, like a friend, for an engineer who cares about maintenance.

**I assumed:**

- "Friend" means accurate, open about doubt, consistent and tactful. It does not mean a chattier tone.
- The reader maintains a long-lived suite, including tests written by AI agents.
- The CLI stays static and works with no setup by default.
- This request is for a direction. No product code was changed.

**Success example (proposed):** Vue's 39 Blockers become notes grouped by the helper that was not followed. The four that share no helper stand out, and one of them, `computed.spec.ts:473`, has its only assertion commented out.

**Anti-goal (proposed):** a friendly voice on top of wrong claims.

## What The Investigation Found

### The cause: "I recognised no check" is reported as "there is no check"

The rule turns an empty list of recognised assertions into a Blocker: `len(unit.Assertions) == 0` (`pkg/detectors/zeroassert/detector.go:24`). Each adapter recognises a fixed set of shapes, one file at a time. Any helper outside that set leaves the list empty.

`ARCHITECTURE.md` §8 promises that the engine "reports nothing" when it cannot classify a construct safely. This rule does the opposite, at the highest severity.

It also explains which rules can be trusted today:

| Kind of claim | Example | What I saw |
|---|---|---|
| "I saw this" | `GUARD-UNIV-TAUTOLOGY` | mechanism correct in 5 of 5 (Vue, Bloc) |
| "It isn't there", and everything relevant was read | `GUARD-GO-UNCHECKED-WANT` | correct in 5 of 5, one of them in our own tests |
| "It isn't there", but some code was not read | `GUARD-UNIV-ZERO` | a failure call was reachable in 1,514 of 2,304 Go Blockers |

The only rule that routinely fails builds is the one that guesses. Our own ledger agrees: of its 12 `GUARD-UNIV-ZERO` rows, none is a true positive, 11 are false positives and one is debatable.

### What the blocked tests really are

Go standard library, Ollama and Gin, 2,304 findings, sorted by a throwaway script that follows `t` through the package. The labels are heuristic.

| Label | Count |
|---|---|
| A failure call is reachable in the same package | 1,514 |
| Lives under `testdata/`, which the Go tool never runs | 375 |
| No failure call found by following `t` | 411 |
| Empty body | 4 |

- **Ollama:** 741 of 820 blocked tests contain a literal failure call such as `t.Fatal`. The project wraps `testing.T` in its own type, and `isTestingType` (`pkg/parser/golang/adapter.go:188`) knows only the standard one. At the commit pinned in our public benchmark it was already 470 of 523. The benchmark recorded the count and missed the cause.
- **Vue:** 35 of 39 reach an `expect` in the same file.
- **OkHttp:** at least 39 of 151 call a function in the same file that asserts.
- **apple/container:** 11 of 38 call `Issue.record`, which the Swift adapter does not know. In 25 more, a thrown error is the check, as in `try validate(…)`.
- **Alamofire:** 25 of 31 pass by compiling. **Bloc:** 15 of 17 check that code runs without throwing.

Seven flagged declarations have empty bodies. Four say why in a comment, for example "The test is that the package compiles at all". One is a TODO. One, in OkHttp, exercises a registered JUnit extension. One, in Bloc, is a template method without `@Test`, so the runner never executes it.

### How TestGuard measures up as a friend

| A friend… | Today | Evidence | Addressed by |
|---|---|---|---|
| stops you only for something they can show | no | the counts above | slice 1 |
| says what they saw and what they couldn't | no | a finding has seven fields, none for evidence | slice 1 |
| speaks your language | no | a Go test is told to "Add expect(), expectLater(), or verify()" | slice 1 |
| looks before speaking | no | a helper in the same file is often not followed | slice 2 |
| talks about your change, not your past | no | one comment added to a Vue spec: `--diff` exits 1 with 27 Blockers, all on tests that assert | slice 3 |
| remembers what you told them | no | suppressed findings vanish uncounted; a misspelt rule ID in a directive is not reported | slice 3 |
| admits their track record | partly | the public benchmark is candid, but the CLI shows no per-rule record | slice 4 |
| gives the same answer twice | partly | 400 formatting rewrites of our fixtures changed nothing, but all 7 `GUARD-TS-CONDITIONAL-ASSERT` findings in Vue vanish when only semicolons are added | defects D5, D6 |
| doesn't contradict themselves | no | `--fail-on-warning` can print PASSED and exit 1 | defects D1, D8, D11 |
| leaves your place as they found it | no | every console scan writes `.testguard/report.md` into the working directory | defect D9 |

Worth keeping: `incomplete` is never reported as clean, exit 3 is distinct from a pass, and the corpus test pins exact findings.

## Contract For Slice 1

**Outcome:** `GUARD-UNIV-ZERO` stops a build only for an empty test body, and otherwise says only what TestGuard knows.

| Verdict | When | Effect |
|---|---|---|
| Empty test | the runner would execute it, and the adapter can see that its body is empty | blocks, as today |
| No check found | no check was recognised, and the body is not visibly empty | a note; the exit code is unchanged |

A note lists the calls that were not followed. It does not say the test is worthless or how it can fail.

**What this rule's part of the Vue report could look like (sketch):**

```text
No check found in 39 of 4,009 tests. This does not stop the build.
Tests, by the calls I did not follow:
  9  runTestWithElements
  9  runTestWithComponents
  9  runTestWithKeepAlive
  5  checkNoWarn
  2  checkWarn
  1  assertSkipLazyHydration   runtime-core/__tests__/hydration.spec.ts:2497
  1  ref, computed             reactivity/__tests__/computed.spec.ts:473
  1  compile                   compiler-sfc/__tests__/compileScript/importUsageCheck.spec.ts:155
  1  defineComponent           runtime-core/__tests__/apiOptions.spec.ts:785
  1  patchProp                 runtime-dom/__tests__/patchProps.spec.ts:257
```

**Constraints (all assumed)**

- Static analysis only; no setup needed.
- `schema_version` stays 1 and new fields are additive. The JSON keeps one finding per test; grouping is display only.
- Existing `testguard:ignore GUARD-UNIV-ZERO` lines keep working for both verdicts.
- The changelog announces the severity change as a behaviour change.

**Non-goals (assumed):** following helpers, an opt-in to block on notes, baselines, running user tests, new rules.

**Acceptance criteria (all assumed)**

1. On the pinned projects, this rule blocks only on a test that the runner would execute and whose body is visibly empty. Bloc's `RunnerTests.swift:7` is not reported.
2. A pinned list of real tests states the expected verdict for each: empty, checked or no check found. Every language has at least one test that must block and one that must not, plus an expression body and a body the adapter cannot determine. The list includes the Vue, Ollama and Bloc cases above and `TestIssue34151` in `go/types`, whose helper panics on purpose. The suite fails if a verdict changes or a finding disappears.
3. The JSON has exactly one finding per unsuppressed test with no recognised check. On the pinned list, the calls it names match the source.
4. The same scan with and without notes gives the same exit code, both with and without `--fail-on-warning`. Existing `testguard:ignore` lines still apply.
5. The terminal groups notes by their exact set of unfollowed calls and counts each test once.
6. Advice uses the assertion style of the file's own language and is conditional: it never tells a test that already has a check to add one.
7. Full and `--diff` scans both skip Go `testdata/` directories and list them in `scope.excluded`. Naming one explicitly still scans it. A scope left with no tests still exits 2, or 3 with `--allow-empty`.
8. Vue's `BaseTransition.spec.ts` scans as `complete` with no Blocker from this rule. The same file with one empty test added still blocks.

**Left to the builder:** field names, terminal layout, and how the rule catalog records two severities for one rule.

## Direction Options And Recommendation

### A. Block only on what is visible (recommended)

- **What:** the two verdicts above.
- **Load-bearing assumption:** people act on a note that does not stop the build.
- **Evidence limits:** no user has seen the new output.
- **Decisive trade-off:** hollow tests no longer stop CI, in exchange for stops people can believe.
- **Proof:** the acceptance criteria pass on the pinned projects.
- **First failure condition:** after slice 3, new notes go unanswered. A note is answered when the test gains a check, is deleted, or gets a `testguard:ignore` with a reason. The owner sets the projects and the period when slice 3 is planned. This reopens the decision; it does not restore blocking by itself.
- **Worst plausible case:** a team relies on the green build and hollow AI-written tests accumulate.
- **Cost to abandon:** low; restore the severity and the `testdata/` scan.

### B. Keep the gate and follow helpers better

- **What:** teach adapters to follow helpers, then keep blocking on whatever is left.
- **Load-bearing assumption:** what remains after following helpers deserves to fail a build.
- **Evidence limits:** tried on Go only.
- **Decisive trade-off:** keeps the hard stop, at the price of a promise static analysis could not keep here.
- **Proof:** no blocked test notices a hollowed function.
- **First failure condition:** already seen. Of 54 sampled Go tests with no failure call found, 48 noticed a hollowed function, 20 of them through an assertion.
- **Worst plausible case:** each new helper style fails valid builds until someone reports it, as Ollama's did.
- **Cost to abandon:** low, but trust is spent meanwhile. The helper work itself is still useful as slice 2.

### C. Prove it by running

- **What:** hollow out functions, run the user's tests, and report the tests that notice nothing.
- **Load-bearing assumption:** we can build and run the user's project safely.
- **Evidence limits:** tried on Go only.
- **Decisive trade-off:** the strongest evidence, at the price of "static, no setup".
- **Proof:** each finding comes with a function that was emptied while the test stayed green.
- **First failure condition:** it flags tests that expect silence. It would flag 22 of our own 344 measured tests, and at least 17 of those exist to check that a rule reports nothing.
- **Worst plausible case:** it harms the machine. One standard-library test re-runs its own binary; with its exit condition hollowed out it never stopped, and the process chain filled this workstation's disk with swap.
- **Cost to abandon:** high once users depend on it.

**Recommendation:** A now, the useful half of B next, and C only in our own lab.

**Riskiest assumption (usability):** people act on notes. **Cheapest test:** before building, read the Vue sketch above and see whether you would open the four listed tests.

## Slices

1. **Stop guessing at the gate.** This brief.
2. **Look before speaking.** Follow helpers in the same file, and in the same package for Go. Recognise custom test handles. This removes wrong notes; it does not restore blocking.
3. **Remember, and talk about the change.** A stable ID per finding, a baseline, `--diff` that reports only what the change introduced, and suppressions that are counted, need a reason and are flagged when stale or misspelt.
4. **Earn severity.** Measure each rule per language in an isolated lab. Show the record in `testguard explain` and publish which verdicts changed with each release. A rule may block only with a record. Teams could then opt in to blocking on notes.
5. **Show receipts on request.** An opt-in, sandboxed command that runs one flagged test against hollowed functions, Go first.
6. **Make our own code easier to maintain.** One rule interface instead of six call shapes and a hand-written switch, and one lexer toolkit. `isIdentPart` exists 8 times, and six of the seven helpers copied between the TypeScript and E2E rules have drifted apart.

## Defects Found On The Way

These need fixing, not a decision. I suggest one `dev-fix` batch, separate from this approval.

| ID | Defect | Checked | Cause |
|---|---|---|---|
| D1 | With warnings, no Blockers and `--fail-on-warning`, the headline says "PASSED" and the exit code is 1. `policy.status` is then `warning_found`, which is undocumented | run | `pkg/reporter/terminal.go:168-175` looks at Blockers only |
| D2 | `--diff` silently drops a changed test whose path has non-ASCII characters. If another test is analysed, the scan still reports `complete` | run | git quotes such paths by default; the failed `os.Stat` is ignored, `pkg/engine/diff.go:61-66` |
| D3 | `--diff` on a shallow clone says "no analyzable test declarations found" | run | git errors discarded, `pkg/engine/diff.go:51-57` |
| D4 | A change with no test files cannot exit 0 under `--diff`: it exits 2, or 3 with `--allow-empty` | run | exit precedence |
| D5 | A ternary without a semicolon makes later assertions look conditional | run | `pkg/rules/typescript/rules.go:922` ends a ternary only at `;` or a bracket |
| D6 | "Top rule violations" lists tied rules in random order (4 variants in 30 identical runs) | run | map iteration and a count-only sort, `pkg/reporter/terminal.go:252-262` |
| D7 | Paths printed by `--diff` do not open when the working directory was reached through a symlink | run | `pkg/engine/discovery.go:193` |
| D8 | `go install …@v0.1.8` reports 0.1.7, also in the JSON; v0.1.6 reports 0.1.5 | run | hard-coded default in `cmd/testguard/main.go` |
| D9 | A console scan writes `.testguard/report.md` unasked and exits 2 on a read-only checkout | run | `cmd/testguard/main.go:259` |
| D10 | `testguard update` does not verify `checksums.txt`. On Windows it looks for `.tar.gz` while releases ship `.zip` | read, not run | `pkg/updater/update.go:105`, `.goreleaser.yaml:29` |
| D11 | Docs disagree with the binary: `QUICKSTART.md` and `ARCHITECTURE.md` §7 say `--diff` is rejected; `README.md` names a default base that is not implemented; the changelog has no 0.1.6, 0.1.7 or 0.1.8 | read | – |
| D12 | Swift Testing's `Issue.record` is not recognised as a failure | run | `pkg/parser/swift/adapter.go` |
| D13 | A complete scan with no findings prints "All tests adhere to boundary and quality standards!" | run | `pkg/reporter/terminal.go:205-207` |

Our own CI hides a real finding for the same reasons. The self-scan reports 79 Blockers, 78 of them in fixtures, and is non-blocking. Among the rest, `wantLine` in `identity_fixture_test.go:18` is declared and never checked.

## Stakeholders, Cost And Benefit, Delivery

- **Decision owner:** the repository owner. **Validation owner for the pinned verdict list:** unassigned; needed before planning ends.
- **Affected:** CI users who rely on exit 1, consumers of the JSON report, agents that act on findings.
- **Benefit:** a red build means something, and one grouped note replaces dozens of accusations.
- **Cost:** mostly fixtures, docs and wording. Listing unfollowed calls touches all five adapters.
- **Delivery:** a behaviour change, so it belongs in a release that says so. No date proposed.

## Risks

| Risk | Response | Owner |
|---|---|---|
| Hollow tests pass CI unnoticed | grouped notes now; slice 3 shows them on the change | repository owner |
| Deliberately empty tests are blocked (4 of the 7 found) | a one-line `testguard:ignore` with a reason, which works today | slice 1 builder documents it |
| Teams relying on exit 1 are surprised | changelog entry | repository owner |
| A later lab run harms a machine | isolate it; limit processes, disk and time before any re-run | slice 4 builder |
| These projects are not a random sample | treat counts as evidence of the mechanism, not as a population rate | slice 4 builder |

## Evidence

| Claim | Status | Source |
|---|---|---|
| 2,585 Blockers, 2,580 from `GUARD-UNIV-ZERO`, in 27,268 tests | confirmed(command output) | binary built from `2b5a45f`, run on Go 1.26.3 `src`, gin `fb80bbd`, ollama `587e5b4`, bloc `57a0226`, vue `1324592`, Alamofire `e2b7fd3`, container `85c7008`, okhttp `37b339f` |
| 7 flagged declarations with empty bodies, one of them not a runnable test | confirmed(command output) | parsed for Go; read for the others |
| Labels for 2,304 Go findings | confirmed(command output), heuristic | throwaway script; the independent check found mislabelled tests among the 411 |
| Ollama at `b207a5a3`: 523 Blockers, 470 with a literal failure call | confirmed(command output) | same binary, text search inside each flagged function |
| 120 blocked tests: 68 failed by assertion, 45 crashed with no assertion failure recorded, 7 noticed nothing | confirmed(command output) | functions emptied one at a time, up to 15 per test, with control runs; Go standard library tests that pass alone in under 1.5 s |
| 54 of those 120 are among the 411: 20 assertion, 28 crash, 6 nothing | confirmed(command output) | same run |
| Ledger: 0 of 12 zero-assertion rows are true positives | confirmed(docs/benchmarks/github-corpus-adjudications.json) | purposive sample |
| Build-breaking checks at Google must "produce no effective false positives"; Clang warnings were ignored there | confirmed(https://cacm.acm.org/research/lessons-from-building-static-analysis-tools-at-google/) | read |
| Facebook saw a 70% fix rate at diff time and 0% for batch lists | confirmed(https://6826.csail.mit.edu/2020/papers/facebook-infer-cacm.pdf) | search excerpt only |
| The false-positive rate at which users abandon a tool | unknown | not found within budget |
| Users see these false Blockers as the main trust problem | assumed | no user feedback was available |

**Limits.** An emptied function is a crude fault. A crash can be a deliberate check, so "crashed" does not mean "unchecked". Recall was not measured. Counts for projects other than Go are my own reading. The Google evidence is about compiler warnings, not notes on tests. The first execution run was discarded because runaway processes had disturbed it; the numbers above come from the clean re-run.

## Glossary

- **Check:** anything in a test, or in code it calls, that makes the test fail when the result is wrong.
- **Note:** a finding that never changes the exit code.
- **Unfollowed call:** a call in the test whose body TestGuard did not read.
- **Hollowed-out function:** a function changed to return zero values at once, to see whether a test notices.
- **Blocker:** a finding that makes the CLI exit 1.

## Planner Check

- Placeholders: none. More than one plan: split into slices, first one only.
- **Independent check (separate model, read-only):** advised against approving the first draft. That draft had a third verdict, "only a crash can fail it". The reviewer found tests with that label that do check something, such as `TestIssue34151` (`go/types/issues_test.go:445`), and showed that the criteria would not catch it. I confirmed the example and removed the verdict and its opt-in flag. The criteria now pin expected verdicts, and defects D1, D2, D6 and D13 state their conditions.
- **Second round, on the rewritten draft:** it confirmed the eight-project totals, the seven empty bodies and the 48 of 54. It found that the opt-in question contradicted the scope, that the sketch and the grouping rule disagreed, and that several criteria could pass while the outcome failed. Those are corrected above; the corrections themselves were not reviewed again.
- **Not independently checked:** the Ollama and Vue counts, and defects other than D1, D2, D6 and D13.

## Approval

approval: approved(repository owner, 2026-12-22), by "Ok" in the session that presented the card; scope: this brief only; reopen: the affected section

- **Approved revision:** SHA-256 `030fcc529bca3c455e7da379e6e95048636bb162505b0eeffbf4012ba19bc229`. Only this section, the header, the next workflow and the outcome report changed afterwards.
- **Decided with it:** an empty body still stops a build.
- **Authority:** planning slice 1 only. Not implementation, release or activation. The defect batch and slices 2 to 6 are not approved.
- **Correction found while planning, 2026-12-22:** nine flagged tests have an empty body, not seven. The two missed ones are in the Go standard library's `testdata/`. The approved text above is left as it was; the decision does not depend on the number.

## Next Workflow

`plan-feature`: `docs/prd/prd-trustworthy-verdicts.md`. The defect batch can go to `dev-fix` on its own.

## Outcome Report

```json
{"schema_version": 1, "run_id": "brainstorm-trustworthy-verdicts-2026-12-22", "slug": "trustworthy-verdicts", "workflow": "brainstorm-feature", "feature_status": "requirements_ready", "started_at": "2026-12-22T10:19:46Z", "completed_at": "2026-12-22T11:20:00Z", "requirement_trace": {"brd_objectives": [], "requirements": [], "acceptance_criteria": ["1", "2", "3", "4", "5", "6", "7", "8"], "srs": []}, "completed_evidence": ["scan of eight public projects", "execution check of 120 blocked tests", "two rounds of independent check"], "missing_evidence": ["user reaction to the new output", "scan time after the change"], "decision_needed": ["validation owner for the pinned verdict list"], "recommended_next_workflow": "plan-feature", "cost": {"source": "unavailable"}, "agent": {"identity": "omp orchestrator", "model": "anthropic/claude-opus-5-6"}}
```
