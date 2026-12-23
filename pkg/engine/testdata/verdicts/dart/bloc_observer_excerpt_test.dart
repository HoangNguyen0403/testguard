// Excerpt from packages/bloc/test/bloc_observer_test.dart, https://github.com/felangel/bloc, commit 57a02264a155b6146deffbce7c0f19a4d8b2bbb5. Copyright (c) Felix Angelov. MIT.
// The test shows only that the default does not throw.
group('onCreate', () {
  test('does nothing by default', () {
    const DefaultBlocObserver().onCreate(bloc);
  });
});
