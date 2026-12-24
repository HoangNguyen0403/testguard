package engine_test

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/engine"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	"github.com/HoangNguyen0403/testguard/pkg/parser/dart"
	"github.com/HoangNguyen0403/testguard/pkg/parser/golang"
	"github.com/HoangNguyen0403/testguard/pkg/parser/kotlin"
	"github.com/HoangNguyen0403/testguard/pkg/parser/swift"
	"github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// The message promises what the scan reads, so a Node project that only has
// test.js or files below test/ is not left guessing why nothing was analyzed.
const wantEmptyScopeMessage = "no analyzable test declarations found. TestGuard goes by the file name: *_test.go, *_test.dart, *Test(s).kt, *Test(s).swift, and *.test, *.spec, *.cy or *.e2e with a script extension. In Node projects it also reads test.js, test-*.js, *-test.js, *_test.js and the files below test/, if they load a test runner or declare a test."

type projectFile struct {
	path    string
	content string
}

// writeProject lays out a package as a full scan would meet it on disk.
func writeProject(t *testing.T, root string, files []projectFile) {
	t.Helper()
	for _, file := range files {
		full := filepath.Join(root, filepath.FromSlash(file.path))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir for %s: %v", file.path, err)
		}
		if err := os.WriteFile(full, []byte(file.content), 0644); err != nil {
			t.Fatalf("write %s: %v", file.path, err)
		}
	}
}

func discoveryAdapters() []parser.LanguageAdapter {
	return []parser.LanguageAdapter{
		golang.NewAdapter(),
		dart.NewAdapter(),
		typescript.NewAdapter(),
		kotlin.NewAdapter(),
		swift.NewAdapter(),
	}
}

// discoverUnder runs the full-scan discovery on target and returns the test
// files it chose, relative to root with slash separators.
func discoverUnder(t *testing.T, root, target string) []string {
	t.Helper()
	res := engine.DiscoverScope([]string{target}, discoveryAdapters(), nil)
	// t.TempDir spells /var where the system reports /private/var after a
	// chdir, so both sides are resolved before they are compared.
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatalf("resolve %s: %v", root, err)
	}
	found := make([]string, 0, len(res.CandidateFiles))
	for _, file := range res.CandidateFiles {
		abs, err := filepath.Abs(file)
		if err != nil {
			t.Fatalf("absolute path of %s: %v", file, err)
		}
		resolved, err := filepath.EvalSymlinks(abs)
		if err != nil {
			t.Fatalf("resolve %s: %v", file, err)
		}
		rel, err := filepath.Rel(resolvedRoot, resolved)
		if err != nil {
			t.Fatalf("relative path of %s: %v", file, err)
		}
		found = append(found, filepath.ToSlash(rel))
	}
	sort.Strings(found)
	return found
}

type scanCase struct {
	name  string
	files []projectFile
	want  []string
}

func TestNodeTestFilesChosenByFullScan(t *testing.T) {
	const (
		nodeTest   = "import test from 'node:test';\ntest('adds', () => {});\n"
		plain      = "const answer = 42;\n"
		mocha      = `{"devDependencies":{"mocha":"^10.0.0"}}`
		jest       = `{"devDependencies":{"jest":"^29.0.0"}}`
		noRunner   = `{"name":"sample"}`
		declaresIt = "it('adds', () => {});\n"
	)

	tests := []scanCase{
		{
			name: "declaration, dot and other extension names are not tests",
			files: []projectFile{
				{"package.json", mocha},
				{"test/types.d.ts", nodeTest},
				{"test/app.d.mts", nodeTest},
				{"test/app.d.cts", nodeTest},
				{"test/.setup.js", nodeTest},
				{"test/app.rb", nodeTest},
				{"lib/app.js", nodeTest},
			},
			want: nil,
		},
		{
			name: "test names need no project",
			files: []projectFile{
				{"test.js", nodeTest},
				{"tests.js", nodeTest},
				{"test-login.ts", nodeTest},
				{"login-test.js", nodeTest},
				{"login_test.js", nodeTest},
			},
			want: []string{"login-test.js", "login_test.js", "test-login.ts", "test.js", "tests.js"},
		},
		{
			name: "names that only look like test names are not discovered",
			files: []projectFile{
				{"latest.js", nodeTest},
				{"contest.js", nodeTest},
				{"testing.js", nodeTest},
				{"my-tests.js", nodeTest},
				{"build-and-test.js", plain},
			},
			want: nil,
		},
		{
			name: "files below test belong to the project above that directory",
			files: []projectFile{
				{"package.json", noRunner},
				{"test/app.js", nodeTest},
				{"tests/unit/app.mjs", nodeTest},
				{"src/app.js", nodeTest},
			},
			want: []string{"test/app.js", "tests/unit/app.mjs"},
		},
		{
			name: "without a package.json a test directory is not the project's",
			files: []projectFile{
				{"test/app.js", nodeTest},
				{"tests/unit/app.mjs", nodeTest},
			},
			want: nil,
		},
		{
			name: "fixtures of the project are not tests",
			files: []projectFile{
				{"package.json", mocha},
				{"test/app.js", nodeTest},
				{"test/fixtures/a.js", nodeTest},
				{"test/fixture/test.js", nodeTest},
				{"test/__fixtures__/a.js", nodeTest},
				{"fixtures/test.js", nodeTest},
				{"test/fixtures/a.test.js", plain},
			},
			want: []string{"test/app.js", "test/fixtures/a.test.js"},
		},
		{
			name: "each runner module makes the file a test",
			files: []projectFile{
				{"package.json", noRunner},
				{"test/node.js", "import { test } from 'node:test';\n"},
				{"test/ava.js", "const test = require('ava');\n"},
				{"test/tap.js", "import tap from 'tap';\n"},
				{"test/tape.js", "const test = require('tape');\n"},
				{"test/brittle.js", "import test from 'brittle';\n"},
				{"test/uvu.js", "import { test } from 'uvu';\n"},
				{"test/mocha.js", "import { describe } from 'mocha';\n"},
				{"test/qunit.js", "import { QUnit } from 'qunit';\n"},
				{"test/libtap.js", "import test from 'libtap';\n"},
				{"test/lab.js", "import * as Lab from '@hapi/lab';\n"},
				{"test/japa.js", "import { test } from '@japa/runner';\n"},
			},
			want: []string{
				"test/ava.js", "test/brittle.js", "test/japa.js", "test/lab.js",
				"test/libtap.js", "test/mocha.js", "test/node.js", "test/qunit.js",
				"test/tap.js", "test/tape.js", "test/uvu.js",
			},
		},
		{
			name: "modules that only contain a runner name do not load one",
			files: []projectFile{
				{"package.json", noRunner},
				{"test/from-test.js", "import t from 'test';\n"},
				{"test/uvu-assert.js", "import { equal } from 'uvu/assert';\n"},
				{"test/tape-promise.js", "import test from 'tape-promise/tape';\n"},
			},
			want: nil,
		},
		{
			name: "a comment or a string is no evidence",
			files: []projectFile{
				{"package.json", noRunner},
				{"test/comment.js", "// import test from 'node:test'\nconst helper = 1;\n"},
				{"test/doc.js", "/*\nconst test = require('node:test')\n*/\nconst helper = 1;\n"},
				{"test/string.js", "const code = \"import test from 'node:test'\";\n"},
			},
			want: nil,
		},
		{
			name: "loads a runner",
			files: []projectFile{
				{"package.json", noRunner},
				{"test/node.js", "import test from 'node:test';\n"},
				{"test/same-line.js", "var fs = require('fs'), test = require('tape')\n"},
			},
			want: []string{"test/node.js", "test/same-line.js"},
		},
		{
			name: "the names of test directories compare without regard to case",
			files: []projectFile{
				{"package.json", noRunner},
				{"Test/a.js", nodeTest},
			},
			want: []string{"Test/a.js"},
		},
		{
			name: "a declared test needs a package.json runner for whole folders",
			files: []projectFile{
				{"package.json", mocha},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "node --test before a command separator counts",
			files: []projectFile{
				{"package.json", `{"scripts":{"test":"node --test;echo done"}}`},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "node --test in scripts runs whole folders",
			files: []projectFile{
				{"package.json", `{"scripts":{"test":"node --test"}}`},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "node with --test later in the command still counts",
			files: []projectFile{
				{"package.json", `{"scripts":{"test":"c8 node --import tsx --test test/*.ts","test:ci":"npm test"}}`},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "a runner inside a path in scripts still counts",
			files: []projectFile{
				{"package.json", `{"scripts":{"test":"./node_modules/.bin/mocha"}}`},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "--test-reporter is not the --test option",
			files: []projectFile{
				{"package.json", `{"scripts":{"test":"node --test-reporter=spec a.js"}}`},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "a byte order mark before package.json is skipped",
			files: []projectFile{
				{"package.json", "\ufeff{\"devDependencies\":{\"mocha\":\"^10.0.0\"}}"},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "jest and vitest answer no by themselves",
			files: []projectFile{
				{"package.json", jest},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "vitest answers no",
			files: []projectFile{
				{"package.json", `{"devDependencies":{"vitest":"^1.0.0"}}`},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "jest wins over mocha whatever else is named",
			files: []projectFile{
				{"package.json", `{"devDependencies":{"mocha":"^10.0.0","jest":"^29.0.0"}}`},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "vitest wins over mocha",
			files: []projectFile{
				{"package.json", `{"devDependencies":{"mocha":"^10.0.0","vitest":"^1.0.0"}}`},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "mocha in dependencies runs whole folders",
			files: []projectFile{
				{"package.json", `{"dependencies":{"mocha":"^10.0.0"}}`},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		},
		{
			name: "no runner at all leaves a declaration undiscovered",
			files: []projectFile{
				{"package.json", noRunner},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "node without --test and --test without node do not count",
			files: []projectFile{
				{"package.json", `{"scripts":{"test":"node test.js && echo --test"}}`},
				{"test/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "the nearest package.json that names a runner decides",
			files: []projectFile{
				{"package.json", mocha},
				{"test/sub/package.json", jest},
				{"test/sub/app.js", declaresIt},
			},
			want: nil,
		},
		{
			name: "the nearest runner can also add the project's folders",
			files: []projectFile{
				{"package.json", jest},
				{"test/sub/package.json", mocha},
				{"test/sub/app.js", declaresIt},
			},
			want: []string{"test/sub/app.js"},
		},
		{
			name: "a package.json without a runner is passed over",
			files: []projectFile{
				{"package.json", mocha},
				{"test/sub/package.json", noRunner},
				{"test/sub/app.js", declaresIt},
			},
			want: []string{"test/sub/app.js"},
		},
		{
			name: "only line-start it and test calls with a quoted title declare a test",
			files: []projectFile{
				{"package.json", mocha},
				{"test/submit.js", "submit('x', () => {});\n"},
				{"test/later.js", "foo(); it('x', () => {});\n"},
				{"test/awaited.js", "await it('x', () => {});\n"},
				{"test/only.js", "it.only('x', () => {});\n"},
				{"test/multiline.js", "test(\n  'x',\n  () => {}\n);\n"},
			},
			want: []string{"test/multiline.js", "test/only.js"},
		},
	}
	// Each runner that takes whole folders must be enough by itself.
	for _, runner := range []string{"ava", "tap", "@hapi/lab", "uvu", "borp"} {
		tests = append(tests, scanCase{
			name: "the " + runner + " devDependency runs whole folders",
			files: []projectFile{
				{"package.json", `{"devDependencies":{"` + runner + `":"^1.0.0"}}`},
				{"test/app.js", declaresIt},
			},
			want: []string{"test/app.js"},
		})
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProject(t, root, tc.files)
			got := discoverUnder(t, root, root)
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("scanned files = %v, want %v", got, tc.want)
			}
		})
	}
}

// A repository without a package.json is still a project: .git marks the files
// below it as its own, as a directory or as a file (worktree, submodule).
func TestNodeTestFileGitDirectoryIsAProject(t *testing.T) {
	const nodeTest = "import test from 'node:test';\n"
	for _, kind := range []string{"directory", "file"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			gitPath := filepath.Join(root, ".git")
			var err error
			if kind == "directory" {
				err = os.MkdirAll(gitPath, 0755)
			} else {
				err = os.WriteFile(gitPath, []byte("gitdir: /elsewhere\n"), 0644)
			}
			if err != nil {
				t.Fatalf("create .git: %v", err)
			}
			writeProject(t, root, []projectFile{
				{"test/parallel/app.js", nodeTest},
				{"test/fixtures/runner/test.js", nodeTest},
			})

			want := []string{"test/parallel/app.js"}
			if got := discoverUnder(t, root, root); strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("scanned files = %v, want %v", got, want)
			}
		})
	}
}

// A .git starts afresh: a directory named test above it does not make its
// sources test files, and the repository's own test directory still counts.
func TestNodeTestFileGitStartsAfresh(t *testing.T) {
	const nodeTest = "import test from 'node:test';\n"
	root := filepath.Join(t.TempDir(), "test", "shop")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatalf("create .git: %v", err)
	}
	writeProject(t, root, []projectFile{
		{"src/a.js", nodeTest},
		{"test/a.js", nodeTest},
	})

	want := []string{"test/a.js"}
	if got := discoverUnder(t, root, root); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("scanned files = %v, want %v", got, want)
	}
}

// A package.json above a .git is outside the repository: its runner cannot
// claim a declared test below the .git.
func TestNodeTestFileGitStopsParentRunner(t *testing.T) {
	outer := t.TempDir()
	if err := os.WriteFile(filepath.Join(outer, "package.json"), []byte(`{"devDependencies":{"mocha":"^10.0.0"}}`), 0644); err != nil {
		t.Fatalf("write parent package.json: %v", err)
	}
	root := filepath.Join(outer, "repo")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatalf("create .git: %v", err)
	}
	writeProject(t, root, []projectFile{
		{"test/a.js", "it('x', () => {});\n"},
	})

	if got := discoverUnder(t, root, root); len(got) != 0 {
		t.Errorf("expected no test files below the .git, got %v", got)
	}
}

// A project that lives in a directory called test is not below its own test
// directory: the package.json must stand above the directory that qualifies.
func TestNodeTestFileProjectNamedTest(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "test", "shop")
	sibling := filepath.Join(root, "shop")
	project := []projectFile{
		{"package.json", `{"devDependencies":{"mocha":"^10.0.0"}}`},
		{"src/a.js", "it('adds', () => {});\n"},
		{"test/a.js", "import test from 'node:test';\n"},
	}
	writeProject(t, inside, project)
	writeProject(t, sibling, project)

	if got, want := discoverUnder(t, inside, inside), []string{"test/a.js"}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("inside a directory named test: scanned files = %v, want %v", got, want)
	}
	if got, want := discoverUnder(t, sibling, sibling), []string{"test/a.js"}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("next to it: scanned files = %v, want %v", got, want)
	}
}

// The answer must not depend on how the path was given: a directory named test
// above the project, a relative path, and a scan started inside test all decide
// alike.
func TestNodeTestFileStableAcrossPathSpellings(t *testing.T) {
	outer := t.TempDir()
	root := filepath.Join(outer, "test", "app")
	writeProject(t, root, []projectFile{
		{"package.json", `{"devDependencies":{"mocha":"^10.0.0"}}`},
		{"test/app.js", "import test from 'node:test';\n"},
		{"test/helper.js", "const helper = 1;\n"},
	})

	want := []string{"test/app.js"}
	if got := discoverUnder(t, root, root); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("absolute path: scanned files = %v, want %v", got, want)
	}

	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Fatalf("chdir back to %s: %v", original, err)
		}
	})

	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir to project: %v", err)
	}
	if got := discoverUnder(t, root, "."); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("relative path: scanned files = %v, want %v", got, want)
	}

	if err := os.Chdir(filepath.Join(root, "test")); err != nil {
		t.Fatalf("chdir to test: %v", err)
	}
	if got := discoverUnder(t, root, "."); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("dot inside test/: scanned files = %v, want %v", got, want)
	}
}

func TestNodeTestFileNamedHelperIsNonTest(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, []projectFile{
		{"package.json", `{"devDependencies":{"mocha":"^10.0.0"}}`},
		{"test/helper.js", "const helper = 1;\n"},
	})

	helper := filepath.Join(root, "test", "helper.js")
	res := engine.DiscoverScope([]string{helper}, discoveryAdapters(), nil)
	if len(res.CandidateFiles) != 0 {
		t.Errorf("expected no candidates for a helper named on the command line, got %v", res.CandidateFiles)
	}
	if len(res.Excluded) != 1 || res.Excluded[0].Reason != "non_test" {
		t.Errorf("expected the helper to be excluded as non_test, got %+v", res.Excluded)
	}
}

func TestNodeTestFileDiffScan(t *testing.T) {
	repo := initGitRepo(t)
	writeProject(t, repo, []projectFile{
		{"package.json", `{"devDependencies":{"mocha":"^10.0.0"}}`},
		{"test/app.js", "import test from 'node:test';\ntest('adds', () => {});\n"},
		{"test/helper.js", "const helper = 1;\n"},
	})

	res, err := engine.New().Run(engine.Options{
		TargetPaths: []string{repo},
		DiffOnly:    true,
	})
	if err != nil {
		t.Fatalf("unexpected engine error: %v", err)
	}
	files := res.Report.Scope.Files
	if len(files) != 1 || !strings.HasSuffix(filepath.ToSlash(files[0]), "test/app.js") {
		t.Errorf("expected only test/app.js in a diff scan, got %v", files)
	}
}

func TestNodeTestFileUnreadableCandidateIsReadFailure(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file permissions do not deny reads here")
	}
	root := t.TempDir()
	writeProject(t, root, []projectFile{
		{"package.json", `{"devDependencies":{"mocha":"^10.0.0"}}`},
		{"test/app.js", "import test from 'node:test';\n"},
		{"test/test.js", "import test from 'node:test';\n"},
	})
	candidate := filepath.Join(root, "test", "test.js")
	if err := os.Chmod(candidate, 0); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(candidate, 0644) })

	res, err := engine.New().Run(engine.Options{TargetPaths: []string{candidate}})
	if err != nil {
		t.Fatalf("unexpected engine error: %v", err)
	}
	if res.Report.Analysis.Status != "incomplete" || res.Report.Analysis.Reason != "input_failure" {
		t.Errorf("expected incomplete/input_failure, got %s/%s", res.Report.Analysis.Status, res.Report.Analysis.Reason)
	}
	hasReadFailure := false
	for _, d := range res.Report.Diagnostics {
		if d.Code == "read_failed" {
			hasReadFailure = true
		}
	}
	if !hasReadFailure {
		t.Errorf("expected a read_failed diagnostic, got %+v", res.Report.Diagnostics)
	}
}

// A file whose place alone says test is left out when it cannot be read, so an
// unreadable helper does not make a scan incomplete.
func TestNodeTestFileUnreadablePlaceOnlyIsNotACandidate(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file permissions do not deny reads here")
	}
	root := t.TempDir()
	writeProject(t, root, []projectFile{
		{"package.json", `{"devDependencies":{"mocha":"^10.0.0"}}`},
		{"test/app.js", "import test from 'node:test';\n"},
	})
	helper := filepath.Join(root, "test", "app.js")
	if err := os.Chmod(helper, 0); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(helper, 0644) })

	res, err := engine.New().Run(engine.Options{TargetPaths: []string{helper}})
	if err != nil {
		t.Fatalf("unexpected engine error: %v", err)
	}
	if res.Report.Analysis.Reason != "empty_scope" {
		t.Errorf("expected empty_scope, got %s/%s", res.Report.Analysis.Status, res.Report.Analysis.Reason)
	}
	for _, d := range res.Report.Diagnostics {
		if d.Code == "read_failed" {
			t.Errorf("an unreadable file below test/ is no read failure: %+v", res.Report.Diagnostics)
		}
	}
}

func TestNodeTestFileEmptyScopeMessage(t *testing.T) {
	res, err := engine.New().Run(engine.Options{TargetPaths: []string{t.TempDir()}})
	if err != nil {
		t.Fatalf("unexpected engine error: %v", err)
	}
	for _, d := range res.Report.Diagnostics {
		if d.Code == "empty_scope" {
			if d.Message != wantEmptyScopeMessage {
				t.Errorf("empty_scope message = %q, want %q", d.Message, wantEmptyScopeMessage)
			}
			return
		}
	}
	t.Fatalf("expected an empty_scope diagnostic, got %+v", res.Report.Diagnostics)
}
