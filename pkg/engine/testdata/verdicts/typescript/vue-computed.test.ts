// Excerpt from packages/reactivity/__tests__/computed.spec.ts, https://github.com/vuejs/core, commit 132459294e814399d3e9e9f8f0fb8cc5bd30a4e2. Copyright (c) 2018-present, Yuxi (Evan) You and Vue contributors. MIT.
// This test runs the code but checks nothing; keep only the needed lines.
it('should chained computeds dirtyLevel update with first computed effect', () => {
  const v = ref(0)
  const c1 = computed(() => v.value)
  const c2 = computed(() => c1.value)
  c2.value
});
