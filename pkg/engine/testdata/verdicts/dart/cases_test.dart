void main() {
  test('empty', () {});
  testWidgets('widget empty', (tester) async {});
  test('line comment', () {
    // later
  });
  test('nested comment', () {
    /* outer /* inner */ outer */
  });
  test('string only', () {
    'only a string';
  });
  test('checked', () {
    expect(actual, expected);
  });
  test('skip true', () {}, skip: true);
  test('skip string', () {}, skip: 'later');
  group('skip group', () {
    test('inside', () {});
  }, skip: true);
  group(CartBloc, () {
    test('expression title group', () {});
  }, skip: 'later');
  group('skip before callback', skip: true, () {
    test('inside', () {});
  });
  group('outer skipped', () {
    group('inner', () {
      test('nested', () {});
    });
  }, skip: true);
  test('skip expression', () => render(), skip: true);
  group('skipped with following test', () {
    test('inside', () {});
  }, skip: true);
  test('after skipped group', () {
    render();
  });
  test('skip false', () {
    render();
  }, skip: false);
  test('skip condition', () {
    render();
  }, skip: isWindows);
  test('expression body', () => render());
  testWidgets('pump', (tester) async {
    await tester.pumpWidget(const App());
  });
  test('callback by name', shared);
  test('d3', () {},
    // https://github.com/x/y/issues/1
    skip: true);
  group('g', () {
    test('d4', () {});
  },
    // broken since 3.0
    skip: 'later');
  test('callback after timeout', timeout: const Duration(seconds: 1), shared);
  test(skip: true, 'skip before callback', () {});
  test('empty ' '' , () {});
}
