import Testing

@Test func swiftEmpty() {}
@Test func commentOnly() {
    // line comment
}
@Test func nestedCommentOnly() {
    /* outer /* nested */ comment */
}
@Test func stringOnly() {
    "only a string"
}
@Test func checkedExpect() {
    #expect(compute(1) == 1)
}
final class CheckedTests: XCTestCase {
    func testCheckedXCTAssert() {
        XCTAssertEqual(compute(1), 1)
    }
}

struct PlainStruct { func testStruct() {} }
enum PlainEnum { func testEnum() {} }
actor PlainActor { func testActor() {} }
class PlainClass { func testClass() {} }
class GenericBox<T: Equatable> { func testGeneric() {} }

struct ValueType {}
extension ValueType { func testValueExtension() {} }
extension ExternalType { func testExternalExtension() {} }

final class MockPrinter: PrinterProtocol {
    func testPage() {}
}
extension UnknownExternalType { func testExtensionPage() { render() } }

class LoginTests: BaseTests {
    struct Helpers {}
    func testA() {}
    func testRendering() { render() }
}
extension LoginTests {
    func testExtensionA() {}
    func testExtensionRendering() { render() }
}

final class KnownTests: XCTestCase {
    func testXCTest() {}
}
extension KnownTests { func testExtensionXCTest() {} }

@Test(arguments: [Mode.enabled, .disabled])
func argumentDisabled() { render() }
@Test("shows the .disabled style")
func stringDisabled() { render() }
@Test(.disabled(if: isCI))
func conditionalDisabled() { render() }
@Test(.disabled()) func directDisabled() {}
@Test(.disabled("later")) func directDisabledWithReason() {}

@Suite(.disabled()) struct DisabledSuite {
    @Test func suiteEmpty() {}
    @Test func suiteNote() { render() }
    struct Nested { @Test func nestedEmpty() {} }
}

@Suite("name", .disabled("later")) struct DisabledReasonSuite {
    @Test func suiteReasonEmpty() {}
}

@Suite(.disabled(if: isCI)) struct ConditionalSuite {
    @Test func suiteConditionalNote() { render() }
}
extension DisabledSuite { @Test func extensionSuiteEmpty() {} }

@MainActor
/* suite attribute comment */
@Suite(.disabled())
public struct CommentedDisabledSuite {
    @Test func commentedSuiteEmpty() {}
}

@Test func taskAndClosure() { Task { await load() } }
@Test func chainedCallback() { session.request(url).response { r in done(r) } }

@Test(arguments: Modes.disabled) func propertyDisabled(a: Mode) {}
@Test("x", .tags(.a), arguments: Modes.disabled) func multipleArgumentsDisabled(a: Mode) {}
@Test(.disabled("later") { await isBroken() }) func conditionalDisabledClosure() {}
@Test(.disabled("a \"quoted\" reason")) func escapedDisabledReason() {}
@Test(.disabled(#"raw"#)) func rawDisabledReason() {}
@Suite("name", .disabled("a \"b\"")) struct EscapedReasonSuite {
    @Test func escapedSuiteEmpty() {}
}
extension LoginTests.Helpers { func testNestedHelper() {} }
extension LoginTests.Unknown { func testUnknownNested() { render() } }

class MethodEligibilityTests: XCTestCase {
    static func testStatic() {}
    func testReturning() -> User { User(name: "a") }
    private func testPrivate() {}
}

struct OuterA { @Suite(.disabled()) struct Inner {} }
struct OtherA { struct Inner {} }
extension OuterA.Inner { @Test func s1() {} }

enum A { class Cases: XCTestCase {} }
enum B { struct Cases {} }
extension A.Cases { func testS3() { render() } }

@Suite(.disabled()) struct Top { struct Sub {} }
extension Top.Sub { @Test func s6() {} }

protocol IntegrationTests {}
class Fake: IntegrationTests { func testA() {} }

@Test func testGrößeIstRichtig() { render() }
