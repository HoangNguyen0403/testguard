// Excerpt from packages/runtime-core/__tests__/components/BaseTransition.spec.ts, https://github.com/vuejs/core, commit 132459294e814399d3e9e9f8f0fb8cc5bd30a4e2. Copyright (c) 2018-present, Yuxi (Evan) You and Vue contributors. MIT.
// This test checks through a helper that is passed another function; keep only the needed lines.
function runTestWithElements(tester: TestFn) { return tester({ trueBranch: () => h('div') }); }
it('w/ elements', async () => { await runTestWithElements(testToggleBranches); });
