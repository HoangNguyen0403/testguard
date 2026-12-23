// Excerpt from okhttp/src/jvmTest/kotlin/okhttp3/CallTest.kt, https://github.com/square/okhttp, commit 37b339f254b5309628deb5f66f1da5b6461bcfbe. Copyright (C) 2013 Square, Inc. Apache-2.0.
// `get` is another test of the class and holds the checks, but it is not recognised as a helper.
class CallTest {
  @Test
  fun get_HTTPS() {
    enableTls()
    get()
  }
}
