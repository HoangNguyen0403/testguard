package engine

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
)

// testRunnerModules are the modules that load a runner inside a test file.
var testRunnerModules = map[string]bool{
	"node:test": true, "ava": true, "tap": true, "libtap": true, "tape": true,
	"brittle": true, "uvu": true, "mocha": true, "qunit": true,
	"@hapi/lab": true, "@japa/runner": true,
}

var (
	// quotedRunnerModules holds each module in single and double quotes: the
	// cheap look before the tokens are read.
	quotedRunnerModules = func() [][]byte {
		var quoted [][]byte
		for module := range testRunnerModules {
			quoted = append(quoted, []byte("'"+module+"'"), []byte(`"`+module+`"`))
		}
		return quoted
	}()

	// declaresTest finds a test declaration: it starts a line behind spaces
	// and tabs, the title follows in a quote, and the title may start on the
	// next line.
	declaresTest = regexp.MustCompile("(?m)^[ \\t]*(?:it|test)(?:\\.[A-Za-z_$][A-Za-z0-9_$]*)?[ \\t]*\\([ \\t\\r\\n]*['\"`]")

	// scriptRunner finds a runner in a script, also inside a path, a file
	// name or an option (./node_modules/.bin/mocha, test/mocha.js,
	// --driver-package meteortesting:mocha), or node with --test in the same
	// command; --test-reporter=spec is another option.
	scriptRunner = regexp.MustCompile(`\b(?:mocha|ava|tap|borp)\b|\bnode\b[^&|;]*\s--test(?:\s|[&|;]|$)`)
)

// testFileFinder decides for one scan which files hold tests. Node's own
// runner, AVA, tap and Mocha run files whose names say nothing, so their place
// and their content decide.
type testFileFinder struct {
	cwd  string
	dirs map[string]directoryFacts
}

// directoryFacts is what a directory adds to its parent: whether a project
// stands at or above it, whether it lies below a test or fixture directory,
// and how its project tests itself.
type directoryFacts struct {
	inProject       bool
	underTestDir    bool
	underFixtureDir bool
	runner          projectRunner
}

// projectRunner is how a project tests itself: by whole folders, by file name,
// or without saying.
type projectRunner int

const (
	runnerUnknown projectRunner = iota
	runnerWholeFolders
	runnerByFileName
)

// newTestFileFinder reads the working directory once, so a relative path costs
// no system call.
func newTestFileFinder() *testFileFinder {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	return &testFileFinder{cwd: cwd, dirs: make(map[string]directoryFacts)}
}

// isTestFile reports whether path names a test file. The name comes first
// because it needs no file system; the facts of the directory are learned only
// for a file that could be a test; the content is read last.
func (f *testFileFinder) isTestFile(path string) bool {
	if isTestFilePath(path) {
		return true
	}
	name := filepath.Base(path)
	if !isNodeScriptFileName(name) {
		return false
	}
	byName := isNodeTestBaseName(name)
	if !byName && !hasTestDirText(path, f.cwd) {
		return false
	}
	facts := f.factsFor(filepath.Dir(f.absolute(path)))
	if !byName && !facts.underTestDir {
		return false
	}
	if facts.underFixtureDir {
		return false
	}
	content, err := os.ReadFile(f.absolute(path))
	if err != nil {
		// Only a name that says test keeps an unreadable file a test one; a
		// file whose place alone says so is left out, as it was before.
		return byName
	}
	if facts.runner == runnerWholeFolders && declaresTest.Match(content) {
		return true
	}
	return namesRunner(content) && typescript.LoadsModule(content, path, testRunnerModules)
}

// absolute makes a path absolute against the working directory read at
// creation.
func (f *testFileFinder) absolute(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(f.cwd, path)
}

// hasTestDirText reports whether the text of a path, or of the working
// directory for a relative path, names a directory test or tests. It only
// avoids learning directory facts for ordinary files; the facts decide.
func hasTestDirText(path, cwd string) bool {
	if pathNamesTestDir(path) {
		return true
	}
	return !filepath.IsAbs(path) && pathNamesTestDir(cwd)
}

func pathNamesTestDir(path string) bool {
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if strings.EqualFold(part, "test") || strings.EqualFold(part, "tests") {
			return true
		}
	}
	return false
}

// namesRunner reports whether the content holds a module name in quotes. It is
// the cheap look that keeps the tokens unread for most files.
func namesRunner(content []byte) bool {
	for _, quoted := range quotedRunnerModules {
		if bytes.Contains(content, quoted) {
			return true
		}
	}
	return false
}

// isNodeScriptFileName reports whether name is a script a Node runner could
// load: a script extension, no declaration file, no dot-prefixed setup file.
func isNodeScriptFileName(name string) bool {
	if strings.HasPrefix(name, ".") {
		return false
	}
	lower := strings.ToLower(name)
	for _, declaration := range []string{".d.ts", ".d.mts", ".d.cts"} {
		if strings.HasSuffix(lower, declaration) {
			return false
		}
	}
	ext := strings.ToLower(filepath.Ext(name))
	for _, candidate := range testFileExtensions {
		if ext == candidate {
			return true
		}
	}
	return false
}

// isNodeTestBaseName reports whether the name without its extension says test:
// test, tests, test-login, login-test, login_test, in any case.
func isNodeTestBaseName(name string) bool {
	lower := strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
	return lower == "test" || lower == "tests" ||
		strings.HasPrefix(lower, "test-") ||
		strings.HasSuffix(lower, "-test") ||
		strings.HasSuffix(lower, "_test")
}

// factsFor returns what dir adds to its parent, learning the parent first so a
// package.json and a .git are read once per scan. A .git starts afresh: nothing
// above it counts for the files below it.
func (f *testFileFinder) factsFor(dir string) directoryFacts {
	if facts, ok := f.dirs[dir]; ok {
		return facts
	}
	hasManifest := fileExists(filepath.Join(dir, "package.json"))
	hasGit := fileExists(filepath.Join(dir, ".git"))
	parent := directoryFacts{}
	if parentDir := filepath.Dir(dir); parentDir != dir && !hasGit {
		parent = f.factsFor(parentDir)
	}

	facts := parent
	facts.inProject = hasManifest || hasGit || parent.inProject
	if hasManifest {
		// A package.json without a runner is passed over.
		if own := readProjectRunner(filepath.Join(dir, "package.json")); own != runnerUnknown {
			facts.runner = own
		}
	}
	// A test or fixture directory counts when a package.json or a .git stands
	// above it, so a checkout in ~/test/shop is not inside its own test
	// directory.
	if parent.inProject {
		// Directory names are compared without regard to case: a file system
		// that does not distinguish them decides Test/a.js like test/a.js.
		switch strings.ToLower(filepath.Base(dir)) {
		case "test", "tests":
			facts.underTestDir = true
		case "fixture", "fixtures", "__fixtures__":
			facts.underFixtureDir = true
		}
	}
	f.dirs[dir] = facts
	return facts
}

// fileExists reports whether path exists; os.Lstat finds a .git directory and
// the .git file of a worktree or submodule.
func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// readProjectRunner answers how one package.json tests itself. jest and vitest
// choose files by name, so a project that names them does not run the files
// below test/ whatever else it names.
func readProjectRunner(manifestPath string) projectRunner {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return runnerUnknown
	}
	var manifest struct {
		Dependencies    map[string]json.RawMessage `json:"dependencies"`
		DevDependencies map[string]json.RawMessage `json:"devDependencies"`
		Scripts         map[string]string          `json:"scripts"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &manifest); err != nil {
		return runnerUnknown
	}
	namesRunner := false
	for _, dependencies := range []map[string]json.RawMessage{manifest.Dependencies, manifest.DevDependencies} {
		for name := range dependencies {
			switch name {
			case "jest", "vitest":
				return runnerByFileName
			case "mocha", "ava", "tap", "@hapi/lab", "uvu", "borp":
				namesRunner = true
			}
		}
	}
	for _, script := range manifest.Scripts {
		if scriptRunner.MatchString(script) {
			namesRunner = true
			break
		}
	}
	if namesRunner {
		return runnerWholeFolders
	}
	return runnerUnknown
}
