# Public GitHub corpus: diagnostic benchmark

## Scope and method

Each supported language was searched independently with GitHub's repository search (`language:<L> fork:false archived:false stars:>1000`, sorted by stars) on 2026-11-25. The three highest-starred repositories with a verifiable open-source license were attempted first; where a top result had no applicable supported tests (curated lists, empty scope) the next test-bearing repositories were added and the empty result is **kept and reported, never counted as a pass**. Across all languages this yielded **26 unique attempted repositories**, not the top three only and not one ranked set. JavaScript is treated separately from TypeScript. GitHub's "language" label is repository-level, so ranked results include non-test-bearing and tool repositories; selection is purposive and **not a ranking of test quality**. Star counts are discovery-time values.

Only TestGuard ran. No downloaded script, dependency installer, upstream test or mutation tool executed. Source was fetched as pinned commit archives and, for the five supplementary repositories (vuejs/core, gin-gonic/gin, felangel/bloc, lysine-dev/okhttp, Alamofire/Alamofire), as full shallow clones. Archive checkouts were projected to regular supported-language source files and module manifests; the retained shallow clones kept documentation, Xcode projects and package files (the Alamofire clone is one example). Non-source assets and symlinks were not retained (`omitted_source_links` is recorded per repository in the evidence manifest). Therefore results describe the scanned source projection, not whole-repository assurance, and a reduced archive projection is not interchangeable with an original clone. Each scan used `testguard --all --json <checkout>`. `analyzed_tests` counts static declaration sites, not executed or parameter-expanded test cases.

Binary identities: baseline = commit `4faae296ee7dda96d2d894e5e58b790f2b533a23` (SHA-256 `4c5e61a5…c965909`); final = the same commit plus the uncommitted changes in this change set (SHA-256 `f032cb95aa869eb9042d263de1fd72fa4b0b397dcfe535a951e60945dccde28b`). Byte hashes are local evidence identities and change with toolchain and build path.

## Corpus and result per repository

"Before" and "after" are the baseline and final binaries on identical pinned source. All exit codes matched their JSON envelopes. Exit 1 is an observed policy result (blockers retained); exit 2 is an incomplete scan and was never converted to success.

| Language | Repository (commit) | License | Before | After |
|---|---|---|---|---|
| Go | [avelino/awesome-go](https://github.com/avelino/awesome-go) (`2520247d`) | MIT | complete; 5 files; 1 finding | unchanged |
| Go | [ollama/ollama](https://github.com/ollama/ollama) (`b207a5a3`) | MIT | complete; 575 files; 627 findings | complete; 540 findings |
| Go | [golang/go](https://github.com/golang/go) (`f9d574dc`) | BSD-3-Clause | **incomplete**; 2,023 files analyzed, 7 parse failures; 2,138 findings | still **incomplete** (same 7); 2,098 findings |
| Go | [gin-gonic/gin](https://github.com/gin-gonic/gin) (`0f09c3a9`) | MIT | complete; 5 findings | 3 findings |
| Dart | [flutter/flutter](https://github.com/flutter/flutter) (`67fec024`) | BSD-3-Clause | complete; 2,891 files; 30,786 decl; 1,239 findings | unchanged |
| Dart | [localsend/localsend](https://github.com/localsend/localsend) (`44f48f18`) | Apache-2.0 | complete; 2 findings | unchanged |
| Dart | [AppFlowy-IO/AppFlowy](https://github.com/AppFlowy-IO/AppFlowy) (`8fcee27d`) | AGPL-3.0 | complete; 47 findings | unchanged |
| Dart (supplement) | [felangel/bloc](https://github.com/felangel/bloc) (`654f15a5`) | MIT | complete; 23 findings | unchanged |
| TypeScript | [morluto/rea](https://github.com/morluto/rea) (`3dae5671`) | MIT | **incomplete** (2 parse failures); 247 findings | complete; 28,162 decl; 221 findings |
| TypeScript | [freeCodeCamp/freeCodeCamp](https://github.com/freeCodeCamp/freeCodeCamp) (`52030263`) | BSD-3-Clause | complete; 101 findings | unchanged |
| TypeScript | [openclaw/openclaw](https://github.com/openclaw/openclaw) (`54dc5639`) | MIT | **timeout after 180 s, no report** | complete; 24,248 files / 149,370 decl; 1,412 findings; 150 s (one local run) |
| TypeScript (supplement) | [vuejs/core](https://github.com/vuejs/core) (`50aaa3c7`) | MIT | complete; 358 findings | 352 findings |
| JavaScript | [affaan-m/ECC](https://github.com/affaan-m/ECC) (`4adeee67`) | MIT | **incomplete** (9 parse failures); 1,043 findings | complete; 7,638 decl; 1,126 findings |
| JavaScript | [react/react](https://github.com/react/react) (`edae846a`) | MIT | complete but **only 16 files discovered**; 49 findings | complete; **376 files**; 957 findings |
| JavaScript | [DietrichGebert/ponytail](https://github.com/DietrichGebert/ponytail) (`ebd8654c`) | MIT | complete; 27 findings | unchanged |
| Kotlin | [2dust/v2rayNG](https://github.com/2dust/v2rayNG) (`71631de1`) | GPL-3.0 | complete; 1 finding | unchanged |
| Kotlin | [topjohnwu/Magisk](https://github.com/topjohnwu/Magisk) (`a212cd92`) | GPL-3.0 | complete; 2 findings | 0 findings |
| Kotlin | [JetBrains/kotlin](https://github.com/JetBrains/kotlin) (`e02fc449`) | Apache-2.0 (`license/LICENSE.txt`) | **incomplete** (1 parse failure); 2,140 findings | complete; 2,004 findings |
| Kotlin (supplement) | [lysine-dev/okhttp](https://github.com/lysine-dev/okhttp) (`223a0cc7`) | Apache-2.0 | complete; 248 findings | 243 findings |
| Swift | [jaywcjlove/awesome-mac](https://github.com/jaywcjlove/awesome-mac) (`e4cf8eb3`) | CC0-1.0 | incomplete: `empty_scope` | unchanged (not applicable, not clean) |
| Swift | [swiftlang/swift](https://github.com/swiftlang/swift) (`b70bb115`) | Apache-2.0 | complete; 121 files; 113 findings; 105 s | 113 findings; 0.27 s (single runs) |
| Swift | [vsouza/awesome-ios](https://github.com/vsouza/awesome-ios) (`630ca87d`) | MIT | incomplete: `empty_scope` | unchanged |
| Swift (supplement) | [apple/container](https://github.com/apple/container) (`16e8d488`) | Apache-2.0 | complete; 92 files; 113 findings | 59 findings |
| Swift (supplement) | iina/iina, exelban/stats | GPL-3.0, MIT | incomplete: `empty_scope` | unchanged |
| Swift (supplement) | [Alamofire/Alamofire](https://github.com/Alamofire/Alamofire) (`dea4bab9`) | MIT | complete; 48 findings | unchanged |

Totals across the **26 unique attempted repositories** are not summed: finding counts mix advisory, warning and blocker severities and scopes that changed (React discovery grew 16 → 376 files, so its finding count grew by design). The table's repository rows are attempts, not a top-three rank per language; several languages needed supplements because an early attempt had empty scope. `golang/go` remains incomplete, not clean, and OpenClaw has no paired baseline findings report.

## What the corpus exposed, and what changed

Every added finding was traced to its cause. Removed findings were checked against source only on a stratified spot-check (not exhaustively): all **six sampled removals** were justified, and **21/21 first-wave mechanism-positive locations are still emitted** in the final reports. That 21/21 check is retention of known examples, not 21 new source adjudications and not a recall measurement. Machine-readable first-wave labels are in [github-corpus-labels.json](github-corpus-labels.json); the 36-row source adjudication is in [github-corpus-adjudications.json](github-corpus-adjudications.json). All 83 added ECC findings, all 908 added React findings, and rea's single added finding (`AdbProvider.test.ts`) are in files that were previously unparsed or undiscovered; none appeared in previously analyzed files.

| Language | Defect found on public code | Evidence | Fix | Measured effect |
|---|---|---|---|---|
| JavaScript/TypeScript | `*-test.js/ts` under `__tests__` were never discovered | React: 360 of 376 conventional test files missed (95.7%; files, not cases) | path-aware discovery in full, explicit and `--diff` scopes; root `build-and-test.js` and `.vscode-test.mjs` stay excluded | React 16 → 376 files |
| JavaScript/TypeScript | regex literal inside a template interpolation treated as a string | rea 2/2 and ECC 9/9 parse failures contained `.replace(/'/g, …)`-style interpolations | linear, regex-aware interpolation lexing sharing the main lexer's regex-vs-division rule | all 11 files parse; scans complete |
| TypeScript | typed local assertion helper (`): Promise<void> =>`) not recognized | rea `Iso9660ArtifactReader.boundaries.test.ts` | optional return-type skipping | 26 `UNIV-ZERO` blockers removed in rea (report delta); the sampled typed-helper removal was source-confirmed, not all 26 |
| TypeScript | concise-arrow callbacks counted as direct mock calls | Vue computed/effect specs | span-aware attribution with type-annotation, IIFE and ASI controls | 6 Vue, 1 rea finding removed |
| Go | payload read via type assertion, boolean branch, range, return, operand not recognized; table `name` treated as cosmetic when passed to the SUT | Gin `fs_test.go`, Ollama, Go standard library | binding-identity use inversion (any non-existence-assertion use of the result counts), narrow blank-discard rule, name-as-input retention | 87 Ollama, 40 `golang/go`, 2 Gin findings removed; 0 added |
| Kotlin | multi-dollar string literals rejected; same-file expression-bodied helpers and generic `fail<T>()` (including `->`, `*`, `in`/`out`) not credited | JetBrains compiler parse failure; Magisk; OkHttp | threshold-aware literals; bounded type-argument scanner; expression-body helper analysis | compiler scan complete; 136 + 2 + 5 findings removed; 4,000-comparison workload stays at 16 ms |
| Swift | closure-form `#expect { … } throws:` not credited; skip rule rescanned the file suffix at every byte | apple/container; profile of the Swift compiler sample | closure-form macros; anchored linear skip scan | 54 container findings removed; 3-file profile 33.76 s → 0.043 s (96% of baseline CPU was this scan) |
| Dart | none changed | see limits | none | unchanged |

OpenClaw completed within 150 s with the final binary after exceeding 180 s with the baseline. The cause was not isolated; the repository contains Swift tests, which the baseline's quadratic skip scan would slow, but that attribution is an inference, not a measurement.

## Benchmark denominators

Report the three denominators separately; none is a single "accuracy" number.

- **Discovery / parse.** For each repository and language: independently enumerable eligible files, files discovered, successful parses, parse failures, unsupported constructs and empty scopes. React 16 → 376 discovered files and the resolution of the named parse failures support scanner improvements; they do not estimate finding precision or recall.
- **Precision.** Emitted findings labelled for **mechanism presence** and **actionability** separately, stratified by rule, severity, actual file language and repository. The 36-row ledger is a purposive sample, so its counts describe those rows only.
- **Recall.** Independently known defects, whether emitted or silent. Recall was **not measured**: there is no independent defect enumeration over the corpus.

## Adjudication ledger (36 rows)

[github-corpus-adjudications.json](github-corpus-adjudications.json) records six source-adjudicated rows per actual file language across 19 repositories, with pinned full commit SHA, primary and duplicate-partner locations, baseline/final presence, mechanism verdict, actionability verdict, detector decision and cited oracle evidence. It is agent adjudication of retained pinned source, not blind human ground truth; no upstream code was executed.

Of the 36 rows: 26 are present in both reports, four are final-only and six are baseline-only. The reported mechanism is present in 23 rows and absent in 13. The source review identified nine actionable findings, 20 false positives as defect claims, and seven debatable or unsupported cases. An informational disposition does not resolve an uncertain verdict. **Mechanism presence is not the same as an actionable defect**—fixtures, no-throw contracts, compile-time checks and intentional controls can carry the reported syntax while remaining legitimate. Do not compute population precision, recall or a confidence interval from these rows.

## Held-out and paired controls (proposed)

Before any blocking gate is considered:

1. Freeze rule versions and the gate criterion.
2. Draw a reproducible probability sample of **current blocker alerts on previously untouched repositories**, recording repository clustering and rule/language strata.
3. Have two independent reviewers label source without seeing prior verdicts; retain disagreements and human adjudication.
4. Separately seed paired defects and legitimate controls into eligible held-out test contexts, including silent files and helper, receiver and branch variants.
5. Report seeded detection over eligible seeds separately from natural-defect recall, with per-stratum denominators, unresolved labels and uncertainty.

A future opt-in gate should qualify **one rule, one language and one supported runner at a time**, not inherit credibility from an aggregate finding count. Until then, use PR annotations for developer review and a distinct scan-health status for incomplete analysis.

## Post-adjudication repair verification

Rescanned all 26 unique pinned snapshots against the preceding `f032cb95…` binary. Repair binary SHA-256: `97225c5ed67404c8f510fdf8f08c09693c367b2ab604714350e9cb72d432dd19`. The ledger preserves the historical reports it reviewed; this section records the later repair.

| Targeted false positive | Verified repair |
|---|---|
| Ollama `api/types_test.go:1047` — expected error called swallowed | Removed the warning for the adjacent fatal check against an independent table expectation. A self-derived expectation still emits the warning in a separate CLI control. |
| Ponytail `pi-extension/test/extension.test.js:88` — substring check called existence-only | Removed the advisory. Tests retain alerts for bare truthiness, short-circuit bypasses and runtime-empty substrings. Across affected repositories, Ponytail removed 10 advisories and ECC removed 422; these are report deltas, not individually adjudicated false positives. |
| Swift compiler `test/CAS/swift-scan-test.swift:58` — free fixture function treated as a test | Removed the blocker. The Swift compiler projection went from 199 to 169 declarations and 113 to 81 findings (33 removed, one added). The added `UNIV-ZERO` at `test/SILOptimizer/OSLogMandatoryOptTest.swift:568` is a FileCheck fixture method in a protocol extension, not a runtime test. Type-member XCTest recognition still relies on a name heuristic and does not establish runner membership. |

All three target findings disappeared; all nine source-adjudicated actionable findings and all 21 first-wave mechanism-positive locations remained. File discovery, parse counts and exit codes were unchanged. `go test ./...` passed (1,028 tests), as did `go vet ./...`, the formatting check and the CLI build. Independent source rereview accepted the three bounded repairs; this was not a whole-change review or a population precision/recall study.

## GUARD-UNIV-ZERO rescan (2026-12-23)

The rescan compared eight pinned public projects using the same sources and command before and after. Baseline binary: `2b5a45f`; current binary: `bbfba26`. All scans were complete.

| Project | Revision | Tests before → now | Blockers before → now | Notes now | No longer reported |
|---|---|---:|---:|---:|---:|
| Go standard library | go1.26.3 | 11,644 → 11,220 | 1,482 → 4 | 1,103 | 375 |
| gin | `fb80bbd` | 669 → 669 | 2 → 0 | 2 | 0 |
| Ollama | `587e5b4` | 4,906 → 4,906 | 820 → 0 | 820 | 0 |
| Bloc | `57a0226` | 1,005 → 1,004 | 17 → 0 | 16 | 1 |
| Vue | `1324592` | 4,009 → 4,009 | 39 → 0 | 39 | 0 |
| Alamofire | `e2b7fd3` | 879 → 879 | 31 → 0 | 31 | 0 |
| Apple container | `85c7008` | 1,237 → 1,237 | 38 → 0 | 38 | 0 |
| OkHttp | `37b339f` | 2,919 → 2,918 | 151 → 2 | 80 | 69 |
| **Total** | | **27,268 → 26,842** | **2,580 → 6** | **2,129** | **445** |

Of the 445 no-longer-reported findings, 375 were in `testdata/` directories of the Go standard library, whose 424 tests are no longer counted; 69 were in OkHttp classes marked `@Disabled`; one was a Swift method on a plain struct that no runner executes. One disabled OkHttp test is no longer counted either; a comment behind its `@Disabled` had hidden the annotation. Four of the six remaining blockers are intentionally empty; two have no such explanation. An ignore line with a reason silences intentional empties.

The best-of-five scan time in seconds changed as follows: Go standard library 1.74 → 1.73, gin 0.07 → 0.07, Ollama 1.32 → 1.34, Bloc 0.22 → 0.24, Vue 1.49 → 1.51, Alamofire 0.16 → 0.18, Apple container 0.14 → 0.15, and OkHttp 0.30 → 0.36.

These are scanner report counts, not test-quality scores. Nobody individually adjudicated the 2,129 notes; each means only that no check was recognized. All scans were complete and used the same source snapshots, but the comparison does not measure recall or establish production-test quality.

## Test discovery check (2026-12-23)

This check asks whether TestGuard finds the tests at all. For Dart and TypeScript, the languages' own parsers list the test calls (`package:analyzer`; `acorn` after removing the types). For Kotlin and Swift, a text search lists the functions marked as tests. "Before" is commit `c4652e4`, "now" is commit `643b90e`.

| Language | Projects | Tests in the reference | Found before | Found now |
|---|---|---:|---:|---:|
| Dart | Bloc, five packages of Flutter 3.50.1, 13 packages from pub.dev | 38,010 | 37,379 | 38,010 |
| TypeScript | Vue, TanStack Query, Redux Toolkit, typescript-eslint, Vitest, Zod | 13,981 | 13,730 | 13,981 |
| Kotlin | OkHttp, Ktor, kotlinx.coroutines, Arrow, LeakCanary, Moshi, Turbine, detekt | 13,697 | 13,502 | 13,696 |
| Swift | Alamofire, Apple container, SwiftNIO, SwiftLint, Vapor, Nimble, swift-argument-parser, swift-collections, TCA | 4,688 | 4,686 | 4,686 |

The gaps were uneven: 87 of 199 tests in Moshi, 186 of 1,190 in Bloc, and 125 of 1,001 in typescript-eslint were missing. The Kotlin test still missing is an abstract function. The two in Swift are one test of Vapor with two `@Test` lines, one per build flag (`#if`).

For Dart, name, group, last line and "empty body" were compared as well; all 38,010 agree. The reference leaves out skipped tests in TypeScript, Kotlin and Swift, tests inside another test's body, Kotest styles TestGuard does not support, and TypeScript files the reference cannot read, mostly TSX. The verdict counts of the rescan above do not change: 6 Blockers and 2,129 notes. Bloc now counts 1,190 tests and Vue 4,012.

## TypeScript discovery check on 42 projects (2026-12-23)

The same question as above, for TypeScript and JavaScript only and on more code: all test files of 42 public projects, 56,141 files. The TypeScript compiler's own parser listed every call that looks like a test, with a title and a function.

| | v0.2.0 | Now |
|---|---:|---:|
| Files that cannot be read | 14, in 11 projects | 0 |
| Tests found | 544,336 | 563,675 |
| of 10,169 with a word behind the name, such as `it.effect('...', fn)` | 0 | 10,133 |
| of 7,613 with an imported name of their own, such as `postgresTest('...', fn)` | 0 | 7,595 |
| of 93 with a name the file makes with `.extend(...)` | 0 | 93 |

- No test that v0.2.0 found is lost. Of 1,668 other calls with a title and a function, mostly mocks and event handlers, 8 are taken for tests, and all 8 are tests.
- The names of the groups agree with the parser for 28,163 of 28,214 tests that are new or got another group. The other 51 stand in `it.layer(...)` groups whose title comes from a variable.
- Still missing are mostly tests with a title from a variable behind an extra word (36) and own functions that wrap a test without fixtures (about 90).
- Findings: 2,170 are gone, among them 1,785 notes "No check found" on tests that do check something and 357 `GUARD-TS-CONDITIONAL-ASSERT` warnings on checks that always run. 704 are new, because more files and tests are read. Seven of them are Blockers, all for checks that can never fail; six of these stand in the test suite of `@effect/vitest`.
- The 11 projects with unreadable files ended with exit 2 and now get a complete result.

Projects and commits: actualbudget/actual (`3829a8e`), bitwarden/clients (`04bd9ba`), bluesky-social/atproto (`348394a`), calcom/cal.diy (`ae027bb`), directus/directus (`7ef2531`), dubzzz/fast-check (`79d9dd4`), Effect-TS/effect (`2d8c8f7`), element-hq/element-web (`f77f44d`), fabricjs/fabric.js (`ee8036b`), grafana/grafana (`c1dd626`), immich-app/immich (`c1404a4`), ionic-team/ionic-framework (`758061d`), keycloak/keycloak (`7557281`), likec4/likec4 (`3a07034`), mattermost/mattermost (`0d64fc2`), microsoft/playwright (`fc76d16`), mswjs/msw (`e78b1ea`), n8n-io/n8n (`8a811b63`), nextcloud/server (`d437244`), ng-bootstrap/ng-bootstrap (`2a45c97`), nocobase/nocobase (`41becc5`), nuxt/nuxt (`d810156`), payloadcms/payload (`c3bb921`), remix-run/react-router (`be57755`), saleor/saleor-dashboard (`8c99bf1`), shopware/shopware (`86dacf2`), storybookjs/storybook (`e88b292`), strapi/strapi (`2209248`), supabase/supabase (`6f77dc4`), sveltejs/cli (`88899ec`), sveltejs/kit (`fd275be`), TanStack/router (`284823d`), tldraw/tldraw (`4ef85f2`), toeverything/AFFiNE (`11cdc80`), triggerdotdev/trigger.dev (`33ff850`), trpc/trpc (`cc24408`), twentyhq/twenty (`78cb6045`), Uniswap/interface (`675b2c9`), vitejs/vite (`f4e87e1`), vuejs/router (`6c685ca`), withastro/astro (`0101b4b`), WordPress/gutenberg (`6655641`).

## Plain Node projects (2026-12-24)

The same comparison for projects that test with Node's own runner, AVA, tap, tape, brittle or Mocha. The rules were made with 66 projects: 48 that mostly use such a runner, and 18 others as a counter-check. 33 more well-known projects were picked afterwards and never used for the rules. All are read at the commits below; nothing of them was run.

| | 66 projects, v0.3.0 | Now | 33 others, v0.3.0 | Now |
|---|---:|---:|---:|---:|
| Projects in which no test is found (exit 2) | 23 | 1 | 20 | 7 |
| Test files read | 11,202 | 13,584 | 527 | 1,589 |
| Tests found | 83,191 | 108,563 | 2,982 | 14,255 |
| Notes "No check found" | 14,255 | 3,585 | 119 | 635 |
| Projects with a worse exit code | | 0 | | 0 |

- No test that v0.3.0 found is lost, neither here nor in the 42 TypeScript projects above. No file is unreadable.
- 11,418 notes in the 66 projects are gone, all wrong as far as checked: in 10,834 of these tests the TypeScript parser sees a check on the test's own object, and in a random sample of 50 of the other 584 every test checks something, mostly through a function of the same file. 748 notes are new, in tests that v0.3.0 did not find.
- 621 warnings are new in the 66 projects, 482 of them about fixed waiting times. All but 14 stand in files that v0.3.0 did not read.
- 52 Blockers are new in the 33 others, all on tests that are really empty: 49 in the tests that Node and Deno have for their own test runners, 3 in highlight.js.
- In the 42 TypeScript projects, 1,552 wrong notes and 761 `GUARD-TS-STATIC-PINNING` warnings are gone, and 29 notes are new.
- Still not found: tests in files whose names only a Jest or Vitest setting defines (Babel about 2,400, nock 670, d3-array 530), Jasmine's `*_spec.ts` (Angular CLI 730), `QUnit.test(...)` (jQuery, three.js), and `Deno.test(...)`.
- webpack has 16,800 sample files below `test/`, and each of them is opened now: 0.6 s instead of 0.2 s, and several seconds when the files are not in the disk cache yet. Two of them are taken for tests. Eight other large projects take 10 to 17 % fewer computing steps than with v0.3.0, because `GUARD-TS-STATIC-PINNING` skips most tests early.

The 48 projects with such a runner: Agoric/agoric-sdk (`ce0ce58`), avajs/ava (`7ca1ded`), elastic/elasticsearch-js (`b4c308c`), endojs/endo (`566760c`), expressjs/multer (`2c380d0`), fastify/avvio (`974de71`), fastify/fast-json-stringify (`373d5dc`), fastify/fastify (`683453c`), fastify/fastify-cors (`1e43979`), fastify/fastify-multipart (`9e312a5`), fastify/fastify-static (`1fb47f2`), fastify/fastify-swagger (`64328a1`), fastify/light-my-request (`f6f93c5`), gajus/slonik (`e4f0039`), hapijs/hapi (`8272e31`), holepunchto/hypercore (`3756655`), holepunchto/hyperdht (`9e0a529`), honojs/node-server (`4ed6779`), isaacs/node-glob (`5204758`), isaacs/node-tar (`b7e0c43`), jsdom/jsdom (`9ee247c`), ljharb/qs (`0ca5fa8`), mapbox/geojson-vt (`af3c614`), mcollina/autocannon (`aa55bd5`), mercurius-js/mercurius (`e9f4b15`), moscajs/aedes (`afd9e3d`), napi-rs/napi-rs (`9536901`), nodejs/corepack (`8dd7b42`), nodejs/node-gyp (`15b8862`), nodejs/readable-stream (`ffeeda6`), nodejs/undici (`b4bb798`), npm/cli (`7acc377`), npm/node-semver (`1074503`), pinojs/pino (`1cb7c3a`), pinojs/pino-pretty (`64cc846`), platformatic/platformatic (`8e31499`), sindresorhus/execa (`6f856d5`), sindresorhus/got (`4167819`), tape-testing/tape (`b8cdcdd`), tapjs/tapjs (`7e72e62`), Turfjs/turf (`2a848d9`), uber/h3-js (`f9b535d`), unjs/magicast (`a09fab5`), vercel/ncc (`712827c`), visgl/deck.gl (`779c741`), visgl/loaders.gl (`927e771`), visgl/luma.gl (`a6049bb`), webtorrent/webtorrent (`dd9f8ae`).

The 18 counter-checks: Automattic/mongoose (`9f2da42`), axios/axios (`c044b62`), babel/babel (`82e6e99`), chalk/chalk (`96a79b9`), eslint/eslint (`ba07225`), expressjs/express (`43fca52`), facebook/react (`dafdbf6`), jestjs/jest (`8d317ff`), koajs/koa (`87a1107`), microsoft/playwright (`654e165`), mochajs/mocha (`2276e75`), nestjs/nest (`4f555bf`), prettier/prettier (`0dc40a8`), remix-run/react-router (`be57755`), socketio/socket.io (`14be6b2`), vitejs/vite (`715c7ca`), vuejs/core (`88c2c4e`), webpack/webpack (`6c36f28`).

The 33 others: acornjs/acorn (`9e3a9eb`), angular/angular-cli (`9f25602`), browserify/browserify (`cd60f05`), caolan/async (`3921e54`), chaijs/chai (`6384c58`), d3/d3-array (`24c015e`), denoland/deno (`6f5e8eb`), evanw/esbuild (`f6058f8`), gulpjs/gulp (`61f22dc`), handlebars-lang/handlebars.js (`13a7a67`), highlightjs/highlight.js (`23ca096`), istanbuljs/nyc (`9086204`), jquery/jquery (`1bb74a9`), jshint/jshint (`0a5644f`), less/less.js (`7133316`), lodash/lodash (`2b5e6f7`), markedjs/marked (`4323067`), mde/ejs (`f40249b`), meteor/meteor (`e7fe0ba`), microsoft/TypeScript (`89f3317`), mishoo/UglifyJS (`111746b`), mrdoob/three.js (`6f694ad`), nock/nock (`618bb8d`), nodejs/node (`e50f85f`), parcel-bundler/parcel (`8965c1f`), petkaantonov/bluebird (`c220cfe`), postcss/postcss (`bdfe6eb`), rollup/rollup (`ac5581e`), sinonjs/sinon (`cfee783`), standard/standard (`753309b`), sveltejs/svelte (`2185d00`), terser/terser (`bd270d0`), yargs/yargs (`c2304a4`).

## Remaining limits and adoption risk

- **Parse failures that are not defects.** All 7 `golang/go` failures are syntax newer than the native parser used by the build host's Go version accepts (bare composite-literal operands, generic methods). The scan remains `incomplete` (exit 2) and must be treated so.
- **Imported helpers and custom wrappers.** Dart/Kotlin/TypeScript helper credit is same-file. AppFlowy imported extension helpers, Flutter's `@isTest` `testUsingContext` wrapper, FreeCodeCamp's imported `alertToBeVisible`, and Kotlin inherited base-class `test`/`doTest` methods are not resolved. Do not hide them with name whitelists; they are documented unsupported context, not clean results.
- **Fixture and intent mismatch.** Flutter's `dev/automated_tests` contains deliberately empty or throwing subprocess fixtures; the Swift compiler's `lit`/`FileCheck` fixtures and free `test*` functions are not XCTest or Swift Testing declarations; Kotlin compiler test bases are inherited. Findings there describe local syntax, not test-quality defects. A static scanner cannot tell the runner contract.
- **No-throw, compile-only and process-exit oracles** are legitimate and look hollow (`fail<…>`-free no-throw smoke tests, existential-conformance checks, subprocess exit status). Blanket-whitelisting calls would create false negatives.
- **Swift scope.** Swift applicability is narrow: **four of seven attempted Swift repositories returned `empty_scope`** (awesome-mac, awesome-ios, iina, stats); three had analyzed scope. Run-time test counts, `.testTarget` membership and inherited XCTest bases are not modelled.
- **Recall is not measured.** Labels exist only for the stratified samples reviewed (73 first-wave rows plus the 36-row source adjudication and the second-wave per-language samples retained in the evidence archive). They are agent-adjudicated, non-random and must not be extrapolated to population precision or recall.
- **Independent review gap.** The final integration round passed orchestrator-run local gates (full `go test ./...`, `go vet`, `gofmt`, label retention, rescans of all pinned snapshots). Changed findings were classified by **report delta**, not by exhaustive source adjudication of every removed finding; the 36-row ledger adjudicates a purposive sample only. The independent review route was exhausted by a provider quota limit before a whole-change review could complete, and no substitute reviewer was approved. This document does **not** claim an independent whole-change code review; that review remains outstanding.
- **Genuine issues also exist**: empty template tests, a commented-out assertion, self-comparison assertions, fixed real-time waits and `test.skip` were confirmed in Bloc, Vue, FreeCodeCamp and OkHttp. These are **confirmed mechanisms**, which is not the same as actionable upstream defects; source adjudication in the 36-row ledger scores mechanism presence and actionability separately.

**Adoption decision:** observation-only reporting remains appropriate. These results do not qualify TestGuard as a universal blocking quality gate, and a lower finding count must not be read as stronger tests.

## Reproduce the scans

Build TestGuard from the intended revision and use fresh, isolated, pinned checkouts or commit archives; do not install dependencies or execute repository scripts. Example for Gin:

```sh
go build -o /tmp/testguard-corpus ./cmd/testguard
work=$(mktemp -d)
git -c core.hooksPath=/dev/null clone --no-checkout https://github.com/gin-gonic/gin.git "$work/gin"
git -C "$work/gin" -c core.hooksPath=/dev/null checkout --detach 0f09c3a9b4626d9fe9979cf4d0521d6ae32ab646
/tmp/testguard-corpus --all --json "$work/gin" > "$work/gin.json"
status=$?
jq --argjson status "$status" '.analysis, .diagnostics, (.exit_code == $status)' "$work/gin.json"
```

Preserve non-zero exits. Compare findings after normalizing checkout-relative paths, and compare discovery counts, not only finding counts: a scan that discovers more files can legitimately report more findings.
