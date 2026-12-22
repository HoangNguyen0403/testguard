package parser_test

import (
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/parser"
)

func TestListCalls(t *testing.T) {
	ts := parser.CallSyntaxTypeScript
	dart := parser.CallSyntaxDart
	kotlin := parser.CallSyntaxKotlin
	swift := parser.CallSyntaxSwift

	tests := []struct {
		name   string
		syntax parser.CallSyntax
		code   string
		want   []string
	}{
		{
			name: "typescript repeated calls", syntax: ts,
			code: `render(); render(); log.info("s")`,
			want: []string{"render", "log.info"},
		},
		{
			name: "typescript argument of a listed call", syntax: ts,
			code: `process(load("s"))`,
			want: []string{"process"},
		},
		{
			name: "typescript chain counts once", syntax: ts,
			code: `wrapper.find("s").trigger("s")`,
			want: []string{"wrapper.find"},
		},
		{
			name: "typescript arrow callback", syntax: ts,
			code: `await withTemp(async (dir) => { await write(dir) })`,
			want: []string{"withTemp", "write"},
		},
		{
			name: "typescript function callbacks", syntax: ts,
			code: `run(function () { a() }, () => b())`,
			want: []string{"run", "a", "b"},
		},
		{
			name: "typescript local function", syntax: ts,
			code: `const f = async (x) => { a(x) }; f(b())`,
			want: []string{"a", "b"},
		},
		{
			name: "typescript function declaration", syntax: ts,
			code: `function helper() { a() } helper()`,
			want: []string{"a"},
		},
		{
			name: "typescript chain separators", syntax: ts,
			code: `a?.b(); c!.d(); this.e(); f?.()`,
			want: []string{"a.b", "c.d", "e", "f"},
		},
		{
			name: "typescript type arguments and index", syntax: ts,
			code: `decode<Map<string, number>>(x); rows[0].find()`,
			want: []string{"decode", "rows.find"},
		},
		{
			name: "typescript single call in brackets", syntax: ts,
			code: `(await open()).read()`,
			want: []string{"open"},
		},
		{
			name: "typescript several calls in brackets", syntax: ts,
			code: `(a() ?? b()).c()`,
			want: []string{"a", "b", "c"},
		},
		{
			name: "typescript array receiver and conversion", syntax: ts,
			code: `[a(), b()].map(use); String(load())`,
			want: []string{"a", "b", "map", "String"},
		},
		{
			name: "typescript array callback", syntax: ts,
			code: `[1, 2].map((x) => use(x))`,
			want: []string{"map", "use"},
		},
		{
			name: "typescript new", syntax: ts,
			code: `throw new Error("s")`,
			want: []string{"Error"},
		},
		{
			name: "typescript bare expect", syntax: ts,
			code: `expect(compute(1))`,
			want: []string{"compute"},
		},
		{
			name: "typescript comparison in condition", syntax: ts,
			code: `if (a < b && c > (d)) { e() } else { f() }`,
			want: []string{"e", "f"},
		},
		{
			name: "typescript for of", syntax: ts,
			code: `for (const x of list()) { use(x) }`,
			want: []string{"list", "use"},
		},
		{
			name: "typescript switch", syntax: ts,
			code: `switch (kind()) { case 1: a(); break }`,
			want: []string{"kind", "a"},
		},
		{
			name: "typescript object literal argument", syntax: ts,
			code: `createApp({ setup() { a() } }).mount(root)`,
			want: []string{"createApp"},
		},
		{
			name: "typescript object literal methods", syntax: ts,
			code: `const o = { setup() { a() }, load(): Promise<void> { b() } }`,
			want: []string{"a", "b"},
		},
		{
			name: "typescript conditional expression", syntax: ts,
			code: `const v = ok ? first() : second()`,
			want: []string{"first", "second"},
		},
		{
			name: "dart cascades", syntax: dart,
			code: `final x = Foo(); x..a()..b(); x.c();`,
			want: []string{"Foo", "x.a", "x.c"},
		},
		{
			name: "dart pump widget", syntax: dart,
			code: `await tester.pumpWidget(const App());`,
			want: []string{"tester.pumpWidget"},
		},
		{
			name: "dart callbacks", syntax: dart,
			code: `run(() { a(); }, onDone: () => b());`,
			want: []string{"run", "a", "b"},
		},
		{
			name: "dart declarations", syntax: dart,
			code: `void helper() { a(); } int size() => b(); helper();`,
			want: []string{"a", "b"},
		},
		{
			name: "dart function values", syntax: dart,
			code: `Future<void> load() async { a(); } final f = () async { b(); };`,
			want: []string{"a", "b"},
		},
		{
			name: "dart type arguments and condition", syntax: dart,
			code: `decode<List<int>>(x); if (ready()) c();`,
			want: []string{"decode", "ready", "c"},
		},
		{
			name: "dart assert and switch", syntax: dart,
			code: `assert(ok()); switch (k()) { case 1: a(); }`,
			want: []string{"assert", "k", "a"},
		},
		{
			name: "dart patterns", syntax: dart,
			code: `if (x case Foo(bar: 1)) a(); switch (k()) { case Bar(n: 2): b(); }`,
			want: []string{"a", "k", "b"},
		},
		{
			name: "kotlin request builder", syntax: kotlin,
			code: `Request.Builder().header("s", "s").build()`,
			want: []string{"Request.Builder"},
		},
		{
			name: "kotlin trailing callback", syntax: kotlin,
			code: `client.newCall(request).execute().use { read(it) }`,
			want: []string{"client.newCall", "read"},
		},
		{
			name: "kotlin trailing callback after call", syntax: kotlin,
			code: `enableTls(); get("s") { a() }`,
			want: []string{"enableTls", "get", "a"},
		},
		{
			name: "kotlin delegated property and named lambda", syntax: kotlin,
			code: `val x by lazy { a() }; run(block = { b() })`,
			want: []string{"lazy", "a", "run", "b"},
		},
		{
			name: "kotlin safe call and assertion", syntax: kotlin,
			code: `x?.let { a(it) }; y!!.b()`,
			want: []string{"x.let", "a", "y.b"},
		},
		{
			name: "kotlin if else", syntax: kotlin,
			code: `if (a && b) { c() } else { d() }`,
			want: []string{"c", "d"},
		},
		{
			name: "kotlin when", syntax: kotlin,
			code: `when (x) { is Foo -> a(); else -> b() }`,
			want: []string{"a", "b"},
		},
		{
			name: "kotlin backtick name", syntax: kotlin,
			code: "`when`(repo.find()).thenReturn(x)",
			want: []string{"when"},
		},
		{
			name: "kotlin object interceptor", syntax: kotlin,
			code: `val i = object : Interceptor { override fun intercept(c: Chain): Response { return c.proceed(r()) } }`,
			want: []string{"c.proceed"},
		},
		{
			name: "kotlin object supertype", syntax: kotlin,
			code: `val s = object : Store() { fun get() = a() }`,
			want: []string{"a"},
		},
		{
			name: "kotlin member references", syntax: kotlin,
			code: `Foo::class.java.getResource("s"); list.map(::parse)`,
			want: []string{"getResource", "list.map"},
		},
		{
			name: "kotlin local function and typed call", syntax: kotlin,
			code: `fun local() { a() }; local(); mapOf<String, Int>(p)`,
			want: []string{"a", "mapOf"},
		},
		{
			name: "kotlin lambda variable", syntax: kotlin,
			code: `val f = { a() }; f()`,
			want: []string{"a"},
		},
		{
			name: "kotlin property accessor", syntax: kotlin,
			code: `val s = object : Sized { override val n: Int get() = a() }`,
			want: []string{"a"},
		},
		{
			name: "kotlin try catch finally", syntax: kotlin,
			code: `try { a() } catch (e: IOException) { b() } finally { c() }`,
			want: []string{"a", "b", "c"},
		},
		{
			name: "swift task closure", syntax: swift,
			code: `let x = try await load(); Task { await run() }`,
			want: []string{"load", "Task", "run"},
		},
		{
			name: "swift trailing closure", syntax: swift,
			code: `session.request(url).response { r in done(r) }`,
			want: []string{"session.request", "done"},
		},
		{
			name: "swift if else", syntax: swift,
			code: `if a && b { c() } else { d() }`,
			want: []string{"c", "d"},
		},
		{
			name: "swift guard", syntax: swift,
			code: `guard let x = find() else { return }`,
			want: []string{"find"},
		},
		{
			name: "swift loops", syntax: swift,
			code: `for i in items { use(i) }; while next() { a() }`,
			want: []string{"use", "next", "a"},
		},
		{
			name: "swift switch", syntax: swift,
			code: `switch kind() { case .a: b { c() } default: d() }`,
			want: []string{"kind", "b", "c", "d"},
		},
		{
			name: "swift labelled closure argument", syntax: swift,
			code: `if items.contains(where: { $0 == pick() }) { a() }`,
			want: []string{"items.contains", "pick", "a"},
		},
		{
			name: "swift receiver without a name", syntax: swift,
			code: `let v: Foo = .make(); let d = [String: Int]()`,
			want: []string{"make"},
		},
		{
			name: "swift multiple trailing closures", syntax: swift,
			code: `run(done: { a() }) { b() } failed: { c() }`,
			want: []string{"run", "a", "b", "c"},
		},
		{
			name: "swift dropped receivers and type arguments", syntax: swift,
			code: `self.prepare(); store!.open(); x?.y(); Box<Int>(1)`,
			want: []string{"prepare", "store.open", "x.y", "Box"},
		},
		{
			name: "swift function declaration", syntax: swift,
			code: `func local() throws -> Foo { a() }; local()`,
			want: []string{"a"},
		},
		{
			name: "swift closure variable", syntax: swift,
			code: `let f = { a() }; f()`,
			want: []string{"a"},
		},
		{
			name: "swift switch cases", syntax: swift,
			code: `switch load() { case .success(let v): use(v) case .failure(let e): log(e) }`,
			want: []string{"load", "use", "log"},
		},
		{
			name: "swift if case", syntax: swift,
			code: `if case .success(let v) = load() { use(v) }`,
			want: []string{"load", "use"},
		},
		{
			name: "swift catch pattern", syntax: swift,
			code: `do { try a() } catch Failure.io(let code) { b(code) }`,
			want: []string{"a", "b"},
		},
		{
			name: "swift repeat while", syntax: swift,
			code: `repeat { a() } while next(); wait { b() }`,
			want: []string{"a", "next", "wait", "b"},
		},
		{
			name: "swift property with body", syntax: swift,
			code: `struct Fake: Service { var count: Int { a() } }`,
			want: []string{"a"},
		},
		{
			name: "swift method in struct", syntax: swift,
			code: `struct Fake: Service { func go() { a() } }`,
			want: []string{"a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ListCalls(tt.code, tt.syntax)
			if len(got) != len(tt.want) {
				t.Fatalf("ListCalls(%q) = %v, want %v", tt.code, got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("ListCalls(%q) = %v, want %v", tt.code, got, tt.want)
				}
			}
		})
	}
}

// TestListCallsRealForms covers the forms taken from real test suites.
func TestListCallsRealForms(t *testing.T) {
	ts := parser.CallSyntaxTypeScript
	dart := parser.CallSyntaxDart
	kotlin := parser.CallSyntaxKotlin
	swift := parser.CallSyntaxSwift

	tests := []struct {
		syntax parser.CallSyntax
		code   string
		want   []string
	}{
		// typescript
		{ts, "let dummy: any\neffect(() => { a() })", []string{"effect", "a"}},
		{ts, "let err: CompilerError | undefined\ncompile(src)", []string{"compile"}},
		{ts, "let resolve: (c: Component) => void\nrender(1)\nresolve(2)", []string{"render", "resolve"}},
		{ts, "let stop: (() => void) | undefined\nstop = start()\nstop()", []string{"start", "stop"}},
		{ts, "let send!: (v: string) => void\nconst c = define(x)\nsend('')", []string{"define", "send"}},
		{ts, "let child: { deref(): unknown } | undefined\nchild = make()", []string{"make"}},
		{ts, "root.querySelector('')!\n  .className.split('')", []string{"root.querySelector"}},
		{ts, "const s = readonly(state()); of(1, 2).pipe(x); from(list).subscribe(() => { a() })",
			[]string{"readonly", "of", "from", "a"}},
		{ts, "for (const x of (await list()).items) { use(x) }", []string{"list", "use"}},
		{ts, "this.client.send(); this.$slots.default(); super.setUp()", []string{"client.send", "$slots.default", "super.setUp"}},
		{ts, "slots.default!(); ops.insert!(a, b)[0]", []string{"slots.default", "ops.insert"}},
		{ts, "const v = ok ? first() : second()\nif (v) { a() }", []string{"first", "second", "a"}},
		{ts, "const c = src === ''\n  ? defineAsync(() => load().then(() => ({ render: child })))\n  : { setup() { a() } }",
			[]string{"defineAsync", "load", "a"}},
		{ts, "interface Foo { bar(x: number): string }\na()", []string{"a"}},
		{ts, "type Foo = { bar(): void } | Baz\na()", []string{"a"}},
		{ts, "const x = y as { bar(): void }\na()", []string{"a"}},
		{ts, "const v = files[normalize(file)] ?? rows[0]", []string{"normalize"}},
		{ts, "async(() => { a() })", []string{"async", "a"}},
		{ts, "const f = async (x) => a(x)\nf(1)", []string{"a"}},
		{ts, "const f = async <T>(x: T): Promise<{ a: string }> => { a(x) }\nf(1)", []string{"a"}},
		{ts, "if (a) b(); else if (c()) { d() }\nwhile (e()) f()", []string{"b", "c", "d", "e", "f"}},
		{ts, "const x = { async load() { a() }, get v() { return b() }, ['']() { c() }, ''() { d() } }",
			[]string{"a", "b", "c", "d"}},
		{ts, "class A extends B { x = a(); constructor() { super(b()); } m(): void { c() } }", []string{"a", "b", "c"}},
		{ts, "const { a = load(), b } = make()", []string{"load", "make"}},
		{ts, "x = a() as Foo; delete cache[key()]; void run(); typeof load()", []string{"a", "key", "run", "load"}},
		{ts, "expect(compute(1)); await expect(load()).resolves", []string{"compute", "load"}},
		// kotlin
		{kotlin, "lateinit var first: Exception\ncheckFails<Exception> {\n  a()\n}.also { e -> first = e }",
			[]string{"checkFails", "a"}},
		{kotlin, "var read: Int\nwhile (reader.read(x)) { a() }", []string{"reader.read", "a"}},
		{kotlin, "val x = y\n(z as Foo).bar()", []string{"z.bar"}},
		{kotlin, "fun Foo.bar() { a() }; bar()", []string{"a"}},
		{kotlin, "data class P(val x: Int)\ncheck(P(1))", []string{"check"}},
		{kotlin, "client.specs()\n  .cipherSuites!!\n  .map { a(it) }", []string{"client.specs", "a"}},
		{kotlin, "client\n   .newBuilder()\n   .apply { a() }", []string{"client.newBuilder", "a"}},
		{kotlin, `data.write(1); out.flush(); value.read(); open(""); expect(1) { a() }`,
			[]string{"data.write", "out.flush", "value.read", "open", "expect", "a"}},
		{kotlin, "context.apply { init(null, x) }", []string{"context.apply", "init"}},
		{kotlin, "this.client.newBuilder(); super.close()", []string{"client.newBuilder", "super.close"}},
		{kotlin, "handler!!(x); rows!![0].load()", []string{"handler", "rows.load"}},
		{kotlin, "val e = reader!!.table[size() - 1]!!", []string{"size"}},
		{kotlin, "object : Forwarding(Platform.get().factory) { override fun close() { a() } }", []string{"Platform.get", "a"}},
		{kotlin, "client.newCall(r).enqueue(object : Callback { override fun onFailure() { a() } })", []string{"client.newCall"}},
		{kotlin, "val url = \"\".toHttpUrl(); val n = when (x) { 1 -> a() else -> b() }", []string{"toHttpUrl", "a", "b"}},
		{kotlin, "`is`(x); whenever(api.get()).thenReturn(1)", []string{"is", "whenever"}},
		{kotlin, "val o = object : X() { init { a() } }", []string{"a"}},
		{kotlin, "when (val r = load()) { is Foo -> a(r); in listOf(1) -> b() }", []string{"load", "a", "listOf", "b"}},
		{kotlin, "val (a, b) = pair()\na.run()", []string{"pair", "a.run"}},
		{kotlin, "run outer@{ a(); return@outer }", []string{"run", "a"}},
		{kotlin, "check<Foo>(x).isOk(); val p = a() to b(); x eq c()", []string{"check", "a", "b", "c"}},
		// swift
		{swift, "var input: InputStream?\nvar output: OutputStream?\nStream.getBoundStreams(size: 1)", []string{"Stream.getBoundStreams"}},
		{swift, "let x: Foo\nif ready() { x = a() } else { x = b() }", []string{"ready", "a", "b"}},
		{swift, "repeat {\n  a()\n} while next()\nwait { b() }", []string{"a", "next", "wait", "b"}},
		{swift, "open(path); final(1); required.check()", []string{"open", "final", "required.check"}},
		{swift, "struct Fake { private(set) var n = 0; unowned(unsafe) let o: Foo; func go() { a() } }", []string{"a"}},
		{swift, "return !self.dir.parentOf(x)", []string{"dir.parentOf"}},
		{swift, "let v: Foo = .init(nil)", []string{"init"}},
		{swift, "called?(); handler!(x); rows?[0].load()", []string{"called", "handler", "rows.load"}},
		{swift, "blobs[digest(of: x)] = nil", []string{"digest"}},
		{swift, "final class Retry: Interceptor {\n  func adapt() { a() }\n}\nb()", []string{"a", "b"}},
		{swift, "if items.contains(where: { x in find { y(x) } }) { a() }", []string{"items.contains", "find", "y", "a"}},
		{swift, "#if canImport(Combine)\na()\n#elseif os(Linux)\nb()\n#endif", []string{"a", "b"}},
		{swift, "if #available(iOS 16, *) { a() }; use(#selector(Foo.bar(_:)))", []string{"a", "use"}},
		{swift, "guard let x = find(), x.ok() else { return }\nx.go { b() }", []string{"find", "x.ok", "x.go", "b"}},
		{swift, "for i in items() where i.ok() { use(i) }", []string{"items", "i.ok", "use"}},
		{swift, "let f: (Int) -> Void = { a($0) }\nf(1)\nxs.forEach { $0.go() }", []string{"a", "xs.forEach", "$0.go"}},
		{swift, "if let t = try? await read(x) { b() }\ndefer { c() }", []string{"read", "b", "c"}},
		{swift, "x.map(\\.name).filter { ok($0) }", []string{"x.map", "ok"}},
		{swift, "let s = S { a() }\nlet t = S()\nt.run { b() }", []string{"S", "a", "t.run", "b"}},
		{swift, "do { try a() } catch let e as Foo { b(e) } catch { c() }", []string{"a", "b", "c"}},
		{swift, "let x = cond ? a() : b(); let d: [String: () -> Void] = [\"\": { c() }]", []string{"a", "b", "c"}},
		{swift, "await withTaskGroup(of: Void.self) { group in group.addTask { await a() } }",
			[]string{"withTaskGroup", "group.addTask", "a"}},
		{swift, "struct F { var n: Int { get { a() } set { b() } } }", []string{"a", "b"}},
		{swift, "x.y = .z(a())", []string{"z"}},
		// dart
		{dart, "late Foo foo;\nfinal Bar bar;\nrun(() { a(); });", []string{"run", "a"}},
		{dart, "on(Foo()); part.load(); show('')", []string{"on", "part.load", "show"}},
		{dart, "final void Function(int) cb = make(); final f = g as Future<void> Function();", []string{"make"}},
		{dart, "tile.onTap!(); tile.onToggle!(!done);", []string{"tile.onTap", "tile.onToggle"}},
		{dart, "const DefaultBlocObserver().onCreate(bloc);", []string{"DefaultBlocObserver"}},
		{dart, "final e = <Transition<A, int>>[const Transition<A, int>(a: 0), Transition<A, int>(a: 1)];", []string{"Transition"}},
		{dart, "final e = const User.initial().copyWith(name: '');", []string{"User.initial"}},
		{dart, "check(() async => api.get(1)); check(() => const SizedBox());", []string{"check", "api.get", "SizedBox"}},
		{dart, "cubit\n  ..increment()\n  ..limit = 1\n  ..undo();", []string{"cubit.increment"}},
		{dart, "for (final x in items()) { use(x); } if (a case Foo(b: 1)) c();", []string{"items", "use", "c"}},
		{dart, "when(() => api.get()).thenAnswer((_) async => b());", []string{"when", "api.get", "b"}},
		{dart, "try { a(); } on FormatException catch (e) { b(e); }", []string{"a", "b"}},
		{dart, "final f = (int x) { a(); }; f(1);", []string{"a"}},
		{dart, "void Function()? cb; cb?.call();", []string{"cb.call"}},
		{dart, "final v = switch (x) { Foo(n: 1) => a(), _ => b() };", []string{"a", "b"}},
		// Additional cross-language cast, infix, range and nested callback forms.
		{ts, ";(window as any).resolve(1); (await x).run()", []string{"window.resolve", "x.run"}},
		{ts, "run(() => { if (ok(x)) { a() } })", []string{"run", "ok", "a"}},
		{ts, "const call: Opts['x'] = function call(fn) { if (isArray(fn)) { a() } }", []string{"isArray", "a"}},
		{dart, "check(() => Change<int, int?>(a: 0), same);", []string{"check", "Change"}},
		{dart, "(w as Foo).run();", []string{"w.run"}},
		{kotlin, "this@Outer.size(); super@Outer.close()", []string{"size", "super.close"}},
		{kotlin, "id = id or (1L shl 31).toInt()", []string{"toInt"}},
		{kotlin, "(server.dispatcher as Queue).clear()", []string{"server.dispatcher.clear"}},
		{kotlin, "for (i in 0..count()) { a() }", []string{"count", "a"}},
		{ts, "const a = \"x\"\ncheck(a, \"y\")", []string{"check"}},
		{dart, "final a = 'x'; check(a, 'y');", []string{"check"}},
		{kotlin, "val a = \"x\"\ncheck(a, \"y\")", []string{"check"}},
		{swift, "let a = \"x\"\ncheck(a, \"y\")", []string{"check"}},
		{ts, "größe(x)", []string{"größe"}},
		{dart, "größe(x)", []string{"größe"}},
		{kotlin, "größe(x)", []string{"größe"}},
		{swift, "größe(x)", []string{"größe"}},
		{ts, "a.prüfe(b); 日本(1)", []string{"a.prüfe", "日本"}},
		{ts, "render\u00a0(1)", []string{"render"}},
		{dart, "a.prüfe(b); 日本(1)", []string{"a.prüfe", "日本"}},
		{kotlin, "a.prüfe(b); 日本(1)", []string{"a.prüfe", "日本"}},
		{swift, "a.prüfe(b); 日本(1)", []string{"a.prüfe", "日本"}},
		{ts, "const f = (x = g()) => { h(x) }", []string{"g", "h"}},
		{kotlin, "fun helper(n: Int = g()) { h(n) }", []string{"g", "h"}},
		{swift, "func f(n: Int = g()) { h(n) }", []string{"g", "h"}},
		{dart, "void f({int n = 1, k = g()}) { h(n); }", []string{"g", "h"}},
		{dart, "list..first..add(1);", []string{"list.add"}},
		{swift, "nonisolated(unsafe) let x = a()", []string{"a"}},
		{swift, "(error as? Foo)?.message.contains(x)", []string{"error.message.contains"}},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			got := parser.ListCalls(tt.code, tt.syntax)
			if len(got) != len(tt.want) {
				t.Fatalf("ListCalls(%q) = %v, want %v", tt.code, got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("ListCalls(%q) = %v, want %v", tt.code, got, tt.want)
				}
			}
		})
	}
}

func TestListCallsDeeplyNestedFallbacks(t *testing.T) {
	code := "load() ?? fallback()"
	for i := 0; i < 4000; i++ {
		code = "(" + code + " ?? fallback())"
	}
	got := parser.ListCalls(code, parser.CallSyntaxTypeScript)
	want := []string{"load", "fallback"}
	if len(got) != len(want) {
		t.Fatalf("ListCalls(deep expression) = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ListCalls(deep expression) = %v, want %v", got, want)
		}
	}
}

func TestListCallsEmptyInput(t *testing.T) {
	if got := parser.ListCalls("", parser.CallSyntaxTypeScript); len(got) != 0 {
		t.Fatalf("expected no calls for empty input, got %v", got)
	}
}

func TestListCallsUnbalancedInputDoesNotPanic(t *testing.T) {
	syntaxes := []parser.CallSyntax{
		parser.CallSyntaxTypeScript,
		parser.CallSyntaxDart,
		parser.CallSyntaxKotlin,
		parser.CallSyntaxSwift,
	}
	for _, syntax := range syntaxes {
		for _, code := range []string{"run({", "a(b", "}"} {
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("ListCalls(%q) panicked: %v", code, recovered)
					}
				}()
				_ = parser.ListCalls(code, syntax)
			}()
		}
	}
}
