package verdictcases

import org.junit.jupiter.api.Disabled
import org.junit.jupiter.api.Nested
import org.junit.jupiter.api.Test
import org.junit.jupiter.api.condition.DisabledOnOs
import org.junit.jupiter.api.condition.OS

class CaseTest {
    @Test fun emptyTest() {}

    @Test fun commentOnly() {
        // no statements
        /* outer /* nested */ comment */
    }

    @Test fun stringOnly() {
        "only a string"
    }

    @Test fun checked() {
        assertEquals(1, value)
    }

    @Test fun plainNote() {
        render()
    }

    @Test fun expressionUnit() = Unit

    @Test fun expressionCall() = runTest { load() }
}

@Disabled("later")
class DisabledArgumentTest {
    @Test fun skippedEmpty() {}

    @Nested
    inner class NestedInsideDisabled {
        @Test fun skippedNested() {}
    }

    class PlainNested {
        @Test fun plainNestedRuns() {}
    }

    private val value by lazy { load() }
    @Test fun skippedAfterLazy() {}
}

@Ignore
class IgnoredTest {
    @Test fun skippedByIgnore() {}
}

// A comment between a qualified class annotation and other annotations.
@org.junit.jupiter.api.Disabled /* between annotations */
@Suppress("unused")
class QualifiedDisabledTest {
    @Test fun skippedByQualifiedAnnotation() {}
}

@DisabledOnOs(OS.WINDOWS)
class ConditionalTest {
    @Test fun conditionalNote() {
        render()
    }
}

@Disabled("later")
class FirstDisabledTest {
    @Test fun skippedInFirst() {}
}

class FollowingTest {
    @Test fun followingNote() {
        render()
    }
}

@Disabled("later")
class NestedAnnotationTest {
    @Disabled @Nested inner class Inner {
        @Test fun skippedByNestedAnnotation() {}
    }
}

class KotestSpec : FunSpec({
    test("empty Kotest") {}
    test("!disabled Kotest") {}
    xdescribe("disabled group") {
        it("disabled in xdescribe") {}
    }
})

class DirectDisabledTest {
    @Test @Disabled fun notDiscovered() {}
}

@Ignored
class KotestIgnoredSpec : FunSpec({
    test("ignored Kotest spec") {}
})

class KotestConfiguredSpec : FunSpec({
    context("off").config(enabled = false) {
        test("disabled config") {}
    }
})

class AnnotationCommentsTest {
    @Disabled // flaky on CI
    @Test fun k2() {}

    @Test // GH-123
    fun k4() { render() }
}

class BodylessKotlinTest(val i: Int)
@Test fun emptyAfterBodylessClass() {}
@Test fun größeIstRichtig() { prüfe() }
fun prüfe() { render() }

class ConfigSpec : FunSpec({
    test("disabled config").config(enabled = false) {}
})
