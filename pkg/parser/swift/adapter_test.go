package swift_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/engine"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	"github.com/HoangNguyen0403/testguard/pkg/parser/swift"
)

func TestSwiftAdapter_LocateTests_StylesTests(t *testing.T) {
	fixturePath := filepath.Join("testdata", "StylesTests.swift")
	content, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	adapter := swift.NewAdapter()
	units, err := adapter.LocateTests(content, fixturePath)
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}

	// 9 units (testSkipped excluded)
	if len(units) != 9 {
		t.Fatalf("expected 9 units, got %d", len(units))
	}

	for _, u := range units {
		if u.Name == "testSkipped" {
			t.Errorf("testSkipped should have been excluded")
		}
		if u.Name == "testTrulyEmpty" || u.Name == "swiftTestingEmpty" {
			if len(u.Assertions) != 0 {
				t.Errorf("expected %s to have 0 assertions, got %v", u.Name, u.Assertions)
			}
		} else {
			if len(u.Assertions) == 0 {
				t.Errorf("expected %s to have assertions, got 0", u.Name)
			}
		}
	}
}

func TestSwiftAdapter_DisabledArgumentsAndExtensions(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   parser.TestUnit
		found  bool
	}{
		{name: "qualified disabled is not an argument", source: `@Test(arguments: Modes.disabled) func a(m: Mode) {}`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true}},
		{name: "disabled after another argument", source: `@Test("x", .tags(.a), arguments: Modes.disabled) func a(m: Mode) {}`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true}},
		{name: "disabled closure condition", source: `@Test(.disabled("later") { await isBroken() }) func a() {}`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true}},
		{name: "escaped disabled reason", source: `@Test(.disabled("a \"quoted\" reason")) func a() {}`, found: false},
		{name: "raw disabled reason", source: `@Test(.disabled(#"raw"#)) func a() {}`, found: false},
		{name: "escaped suite reason", source: `@Suite("name", .disabled("a \"b\"")) struct S { @Test func a() {} }`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true, NeverRuns: true}},
		{name: "nested declared non-test extension", source: `class LoginTests: XCTestCase { struct Helpers {} }
extension LoginTests.Helpers { func testA() {} }`, found: false},
		{name: "where clause is not a parent", source: `class Box<T> where T: Equatable { func testA() {} }`, found: false},
		{name: "static XCTest method is not a test", source: `class LoginTests: XCTestCase { static func testA() {} }`, found: false},
		{name: "static modifier after an attribute is not a test", source: "class LoginTests: XCTestCase { @MainActor\n static func testA() {} }", found: false},
		{name: "class XCTest method is not a test", source: `class LoginTests: XCTestCase { class func testA() {} }`, found: false},
		{name: "returning XCTest method is not a test", source: `class LoginTests: XCTestCase { func testUser() -> User { User(name: "a") } }`, found: false},
		{name: "async throws Void XCTest method is a test", source: `class LoginTests: XCTestCase { func testA() async throws -> Void {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "unit return XCTest method is a test", source: `class LoginTests: XCTestCase { func testA() -> () {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "private XCTest method is uncertain", source: `class LoginTests: XCTestCase { private func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "Objective-C private XCTest method is uncertain", source: `class LoginTests: XCTestCase { @objc private func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "private static Swift Testing method stays certain", source: `class LoginTests: XCTestCase { @Test private static func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "nested extension inherits its suite disable", source: `struct Outer { @Suite(.disabled()) struct Inner {} }
struct Other { struct Inner {} }
extension Outer.Inner { @Test func s1() {} }`, found: true, want: parser.TestUnit{Name: "s1", EmptyBody: true, NeverRuns: true}},
		{name: "nested extension resolves the other same-named type", source: `struct Outer { struct Inner {} }
struct Other { struct Inner {} }
extension Other.Inner { @Test func s2() {} }`, found: true, want: parser.TestUnit{Name: "s2", EmptyBody: true}},
		{name: "nested XCTest extension retains calls", source: `enum A { class Cases: XCTestCase {} }
enum B { struct Cases {} }
extension A.Cases { func testS3() { render() } }`, found: true, want: parser.TestUnit{Name: "testS3", Calls: []string{"render"}}},
		{name: "nested XCTest extension is certain empty", source: `enum A { class Cases: XCTestCase {} }
enum B { struct Cases {} }
extension A.Cases { func testS4() {} }`, found: true, want: parser.TestUnit{Name: "testS4", EmptyBody: true}},
		{name: "nested struct extension is not a test", source: `enum A { class Cases: XCTestCase {} }
enum B { struct Cases {} }
extension B.Cases { func testS5() {} }`, found: false},
		{name: "nested extension inherits outer suite disable", source: `@Suite(.disabled()) struct Top { struct Sub {} }
extension Top.Sub { @Test func s6() {} }`, found: true, want: parser.TestUnit{Name: "s6", EmptyBody: true, NeverRuns: true}},
		{name: "type nested in an extension inherits suite disable", source: `@Suite(.disabled()) struct Top {}
extension Top { struct Late { @Test func s7() {} } }`, found: true, want: parser.TestUnit{Name: "s7", EmptyBody: true, NeverRuns: true}},
		{name: "unknown nested extension remains uncertain", source: `enum A {}
extension A.Unknown { func testA() { render() } }`, found: true, want: parser.TestUnit{Name: "testA", Calls: []string{"render"}}},
		{name: "multiply declared extension target remains uncertain", source: `#if DEBUG
enum D { class Cases: XCTestCase {} }
#else
enum D { struct Cases {} }
#endif
extension D.Cases { func testA() { render() } }`, found: true, want: parser.TestUnit{Name: "testA", Calls: []string{"render"}}},
		{name: "comment-spaced extension path inherits disabled suite", source: `struct Outer { @Suite(.disabled()) struct Inner {} }
extension Outer /* comment */ . Inner { @Test func a() {} }`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true, NeverRuns: true}},
		{name: "line-broken extension path inherits disabled suite", source: `struct Outer { @Suite(.disabled()) struct Inner {} }
extension Outer
    .Inner { @Test func a() {} }`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true, NeverRuns: true}},
		{name: "qualified Swift Testing suite disables nested tests", source: `@Testing.Suite(.disabled()) struct Q { @Test func a() {} }`, found: true, want: parser.TestUnit{Name: "a", EmptyBody: true, NeverRuns: true}},
		{name: "declared protocol parent is not a test-case proof", source: `protocol IntegrationTests {}
class Fake: IntegrationTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "declared class parent without proof is not a test-case proof", source: `class PlainTests {}
class Child: PlainTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "declared XCTest parent proves child test case", source: `class RealTests: XCTestCase {}
class GrandChild: RealTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "undeclared parent suffix proves test case", source: `class Unknown: SharedTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "one proving parent is sufficient", source: `protocol IntegrationTests {}
class Mixed: XCTestCase, IntegrationTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "duplicate parent name proves nothing", source: `#if DEBUG
class SharedTests {}
#else
class SharedTests {}
#endif
class Child: SharedTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "parent proof stops at a cycle", source: `class First: Second {}
class Second: First {}
class Child: First { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "test-case-like parent cycle proves nothing", source: `class ATests: BTests {}
class BTests: ATests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "qualified declared protocol parent is not a test-case proof", source: `enum Support { protocol ServiceTests {} }
class Fake: Support
    . ServiceTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "qualified declared XCTest parent proves test case", source: `enum Support { class BaseTests: XCTestCase {} }
class Real: Support.BaseTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "qualified XCTestCase parent proves test case", source: `class Qualified: XCTest.XCTestCase { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "qualified undeclared test parent proves by name", source: `class Foreign: OtherModule.SharedTests { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA", EmptyBody: true}},
		{name: "generic parent arguments are not parent names", source: `class Generic: Base<Support.BaseTests> { func testA() {} }`, found: true, want: parser.TestUnit{Name: "testA"}},
		{name: "unknown nested extension stays uncertain", source: `class LoginTests: XCTestCase { }
extension LoginTests.Unknown { func testA() { render() } }`, found: true, want: parser.TestUnit{Name: "testA", Calls: []string{"render"}}},
		{name: "calls ignore comments", source: "@Test func a() {\n // check() later\n render() /* open() */\n}", found: true, want: parser.TestUnit{Name: "a", Calls: []string{"render"}}},
		{name: "attribute declaration line", source: "@Test\nfunc a() {}", found: true, want: parser.TestUnit{Name: "a", DeclLine: 1, EmptyBody: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			units, err := swift.NewAdapter().LocateTests([]byte(tt.source), "CaseTests.swift")
			if err != nil {
				t.Fatal(err)
			}
			if (len(units) == 1) != tt.found || len(units) > 1 {
				t.Fatalf("found %d units, want found=%v: %+v", len(units), tt.found, units)
			}
			if !tt.found {
				return
			}
			got := units[0]
			if got.Name != tt.want.Name || got.EmptyBody != tt.want.EmptyBody || got.NeverRuns != tt.want.NeverRuns || got.DeclLine != tt.want.DeclLine || !slices.Equal(got.Calls, tt.want.Calls) {
				t.Errorf("unit=%+v, want name=%q empty=%v neverRuns=%v declLine=%d calls=%v", got, tt.want.Name, tt.want.EmptyBody, tt.want.NeverRuns, tt.want.DeclLine, tt.want.Calls)
			}
		})
	}
}

func TestSwiftAdapter_TypeHeadersDoNotConsumeFollowingBraces(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "import struct", source: "import struct Foundation.Data\nclass ATests: XCTestCase { func testA() {} }"},
		{name: "import class", source: "import class UIKit.UIView\nclass ATests: XCTestCase { func testA() {} }"},
		{name: "import enum", source: "import enum Foo.Bar\nclass ATests: XCTestCase { func testA() {} }"},
		{name: "import protocol", source: "import protocol Foo.Bar\nclass ATests: XCTestCase { func testA() {} }"},
		{name: "actor method closure", source: `actor EventLoopBoundActor {
	nonisolated func assumeInLoop() -> Int {
		self.assumeIsolated { actor in
			actor.counter
		}
	}
}
final class SerialExecutorTests: XCTestCase { func testA() {} }`},
		{name: "closure parameter named actor", source: `func collect() {
	items.map { actor in { actor.run() } }
}
class ATests: XCTestCase { func testA() {} }`},
		{name: "parameter modifier named struct", source: `func make(struct name: String) {}
class ATests: XCTestCase { func testA() {} }`},
		{name: "generic and where header", source: `class A<T: Equatable>: XCTestCase where T: Hashable { func testA() {} }`},
		{name: "sendable protocol parent", source: `final class ATests: XCTestCase, @unchecked Sendable { func testA() {} }`},
		{name: "qualified extension", source: `extension Outer.Inner where T: P { @Test func a() {} }`},
		{name: "multiline commented header", source: `class ATests /* name */ <
		T: Equatable
	> /* parent */ : /* protocol */ XCTestCase
	where T: Hashable
	{ func testA() {} }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			units, err := swift.NewAdapter().LocateTests([]byte(tt.source), "CaseTests.swift")
			if err != nil {
				t.Fatal(err)
			}
			if len(units) != 1 || !units[0].EmptyBody {
				t.Fatalf("units=%+v, want one empty test", units)
			}
		})
	}
}

func TestSwiftAdapter_UnicodeAndBOM(t *testing.T) {
	for _, source := range []string{
		"@Test func testGrößeIstRichtig() { prüfe() }; func prüfe() { #expect(true) }",
		"@Test func тест() {}",
		"struct GrößeTests { @Test func a() {} }",
		"@Suite(.disabled()) struct Übung { @Test func a() {} }",
		"\ufeffimport Testing\n@Test func testBOM() {}",
		"\ufeffclass ATests: XCTestCase { func testBOM() {} }",
	} {
		units, err := swift.NewAdapter().LocateTests([]byte(source), "CaseTests.swift")
		if err != nil || len(units) != 1 {
			t.Fatalf("source %q: units=%+v err=%v", source, units, err)
		}
		if strings.Contains(source, "Übung") && !units[0].NeverRuns {
			t.Errorf("disabled Übung suite did not mark its test skipped")
		}
		if strings.Contains(source, "prüfe()") && len(units[0].Assertions) == 0 {
			t.Errorf("unicode helper was not recognized: %+v", units[0])
		}
		if strings.Contains(source, "struct GrößeTests") && units[0].Scope != "GrößeTests" {
			t.Errorf("unicode type scope=%q", units[0].Scope)
		}
	}
}

func TestSwiftAdapter_IgnoreLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "IgnoreTests.swift")
	for _, tc := range []struct {
		name      string
		source    string
		wantCount int
	}{
		{name: "without directive", source: "@Test\nfunc ignored() {}\n", wantCount: 1},
		{name: "directive above standalone attribute", source: "// testguard:ignore GUARD-UNIV-ZERO reason: intentionally ignored\n@Test\nfunc ignored() {}\n", wantCount: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.source), 0o600); err != nil {
				t.Fatal(err)
			}
			result, err := engine.New().Run(engine.Options{TargetPaths: []string{path}})
			if err != nil {
				t.Fatal(err)
			}
			findings := 0
			for _, finding := range result.Report.Findings {
				if finding.RuleID == "GUARD-UNIV-ZERO" {
					findings++
				}
			}
			if findings != tc.wantCount {
				t.Fatalf("found %d GUARD-UNIV-ZERO findings, want %d", findings, tc.wantCount)
			}
		})
	}
}

func TestSwiftAdapter_AdversarialTests(t *testing.T) {
	fixturePath := filepath.Join("testdata", "AdversarialTests.swift")
	content, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	adapter := swift.NewAdapter()
	units, err := adapter.LocateTests(content, fixturePath)
	if err != nil {
		t.Fatalf("LocateTests error: %v", err)
	}

	// Expect exactly 10 units:
	// testAsyncThrows, testMainActorAttribute, testUsesSameFileHelper,
	// testNimble, testShortTimeout, testPerformanceOfSort, testOnlyPrints,
	// adds, positive, emptySwiftTesting.
	// (disabledTest is @Test(.disabled(...)), so excluded.
	// testFakeInString is inside doc string literal, so excluded.)
	if len(units) != 10 {
		t.Fatalf("expected 10 units, got %d", len(units))
	}

	unitsByName := make(map[string]int)
	for _, u := range units {
		unitsByName[u.Name] = len(u.Assertions)
	}

	for name, assertCount := range unitsByName {
		if name == "testOnlyPrints" || name == "emptySwiftTesting" {
			if assertCount != 0 {
				t.Errorf("expected %s to have 0 assertions, got %d", name, assertCount)
			}
		} else {
			if assertCount == 0 {
				t.Errorf("expected %s to have assertions, got 0", name)
			}
		}
	}

	if _, ok := unitsByName["testPerformanceOfSort"]; !ok {
		t.Fatalf("expected testPerformanceOfSort to be discovered")
	}
	if unitsByName["testPerformanceOfSort"] == 0 {
		t.Errorf("expected testPerformanceOfSort to have assertion (measure call), got 0")
	}
}
