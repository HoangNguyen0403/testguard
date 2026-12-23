package engine_test

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/HoangNguyen0403/testguard/pkg/engine"
)

const (
	goScopeTestBody = `package sample

import "testing"

func TestParse(t *testing.T) {
	if got := 1 + 1; got != 2 {
		t.Fatalf("unexpected sum %d", got)
	}
}
`
	tsScopeTestBody = "it('adds', () => { expect(1 + 1).toBe(2); });\n"
)

var scopeScanModes = []struct {
	name string
	diff bool
}{
	{name: "full_scan"},
	{name: "diff_scan", diff: true},
}

func writeScopeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("unable to create fixture directory %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("unable to write fixture %s: %v", path, err)
	}
}

// evalScopeDir resolves symlinked temp roots so expected paths match both scan modes.
func evalScopeDir(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("unable to resolve %s: %v", path, err)
	}
	return resolved
}

func runScope(t *testing.T, diff, allowEmpty bool, targets ...string) *engine.Result {
	t.Helper()
	res, err := engine.New().Run(engine.Options{
		TargetPaths: targets,
		DiffOnly:    diff,
		AllowEmpty:  allowEmpty,
	})
	if err != nil {
		t.Fatalf("unexpected engine error: %v", err)
	}
	return res
}

// scopeRelativePath mirrors the cwd-relative slash form used in scope.excluded.
// Paths on another Windows drive stay absolute, as in the engine's normalization.
func scopeRelativePath(t *testing.T, path string) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("unable to resolve cwd: %v", err)
	}
	rel, err := filepath.Rel(cwd, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func analyzedBaseNames(res *engine.Result) []string {
	names := make([]string, 0, len(res.Report.Scope.Files))
	for _, file := range res.Report.Scope.Files {
		names = append(names, filepath.Base(file))
	}
	sort.Strings(names)
	return names
}

func assertAnalyzedBaseNames(t *testing.T, res *engine.Result, want ...string) {
	t.Helper()
	got := analyzedBaseNames(res)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Errorf("analyzed files mismatch: want %v, got %v", want, got)
	}
}

// nonGitExclusions renders scope exclusions without the .git directory, which a
// full scan reports but a diff never lists because it only sees files.
func nonGitExclusions(res *engine.Result) []string {
	rendered := make([]string, 0, len(res.Report.Scope.Excluded))
	for _, ex := range res.Report.Scope.Excluded {
		if filepath.Base(ex.Path) == ".git" {
			continue
		}
		rendered = append(rendered, ex.Path+"|"+ex.Reason)
	}
	sort.Strings(rendered)
	return rendered
}

func assertExclusions(t *testing.T, res *engine.Result, want ...string) {
	t.Helper()
	got := nonGitExclusions(res)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Errorf("exclusions mismatch: want %v, got %v", want, got)
	}
}

func TestDiffIgnoresSymlinkedChangedFiles(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	runGit(t, repo, "commit", "--allow-empty", "-m", "initial")
	liveFile := filepath.Join(repo, "live_test.go")
	writeScopeFixture(t, liveFile, goScopeTestBody)
	testdataDir := filepath.Join(repo, "testdata")
	if err := os.MkdirAll(testdataDir, 0755); err != nil {
		t.Fatalf("create testdata directory: %v", err)
	}

	adjacentAlias := filepath.Join(repo, "alias_test.go")
	if err := os.Symlink("live_test.go", adjacentAlias); err != nil {
		t.Skipf("symlinks unavailable in temporary directory: %v", err)
	}
	testdataAlias := filepath.Join(testdataDir, "alias_test.go")
	if err := os.Symlink("../live_test.go", testdataAlias); err != nil {
		t.Fatalf("create testdata symlink after creating a root symlink: %v", err)
	}
	runGit(t, repo, "add", "--", testdataAlias, adjacentAlias)

	diffFiles, err := engine.CollectDiffFiles(repo, "")
	if err != nil {
		t.Fatalf("CollectDiffFiles: %v", err)
	}
	if len(diffFiles) != 1 || diffFiles[0] != liveFile {
		t.Fatalf("changed files = %v, want only %s", diffFiles, liveFile)
	}

	res := runScope(t, true, false, repo)
	assertAnalyzedBaseNames(t, res, "live_test.go")
	assertExclusions(t, res)
}

func TestTestdataDirectoriesSkippedInBothModes(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "a_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "testdata", "b_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "nested", "testdata", "deep", "c.test.ts"), tsScopeTestBody)

	wantExcluded := []string{
		scopeRelativePath(t, filepath.Join(repo, "testdata")) + "|default_directory",
		scopeRelativePath(t, filepath.Join(repo, "nested", "testdata")) + "|default_directory",
	}

	for _, mode := range scopeScanModes {
		t.Run(mode.name, func(t *testing.T) {
			res := runScope(t, mode.diff, false, repo)

			assertAnalyzedBaseNames(t, res, "a_test.go")
			assertExclusions(t, res, wantExcluded...)
		})
	}
}

func TestRequestedTestdataDirectoryIsNotListedAsExcluded(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "testdata", "b_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "testdata", "sub", "c_test.go"), goScopeTestBody)

	for _, mode := range scopeScanModes {
		t.Run(mode.name, func(t *testing.T) {
			res := runScope(t, mode.diff, false, repo, filepath.Join(repo, "testdata"))

			assertAnalyzedBaseNames(t, res, "b_test.go", "c_test.go")
			assertExclusions(t, res)
		})
	}
}

func TestTestdataStaysExcludedWhenOnlyAPathInsideIsRequested(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "testdata", "b_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "testdata", "sub", "c_test.go"), goScopeTestBody)

	wantExcluded := []string{scopeRelativePath(t, filepath.Join(repo, "testdata")) + "|default_directory"}

	for _, mode := range scopeScanModes {
		t.Run(mode.name, func(t *testing.T) {
			res := runScope(t, mode.diff, false, repo, filepath.Join(repo, "testdata", "sub"))

			assertAnalyzedBaseNames(t, res, "c_test.go")
			assertExclusions(t, res, wantExcluded...)
		})
	}
}

func TestTestdataPrefixedDirectoryIsScannedInBothModes(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "testdata_helpers", "d_test.go"), goScopeTestBody)

	for _, mode := range scopeScanModes {
		t.Run(mode.name, func(t *testing.T) {
			res := runScope(t, mode.diff, false, repo)

			assertAnalyzedBaseNames(t, res, "d_test.go")
			assertExclusions(t, res)
		})
	}
}

func TestNamedTestdataPathsAreScannedInBothModes(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "testdata", "b_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "testdata", "nested", "inner_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "testdata", "nested", "testdata", "c_test.go"), goScopeTestBody)

	innerTestdata := scopeRelativePath(t, filepath.Join(repo, "testdata", "nested", "testdata"))

	cases := []struct {
		name         string
		targets      []string
		wantAnalyzed []string
		wantExcluded []string
	}{
		{
			name:         "testdata_directory",
			targets:      []string{filepath.Join(repo, "testdata")},
			wantAnalyzed: []string{"b_test.go", "inner_test.go"},
			wantExcluded: []string{innerTestdata + "|default_directory"},
		},
		{
			name:         "directory_inside_testdata",
			targets:      []string{filepath.Join(repo, "testdata", "nested")},
			wantAnalyzed: []string{"inner_test.go"},
			wantExcluded: []string{innerTestdata + "|default_directory"},
		},
		{
			name:         "file_inside_testdata",
			targets:      []string{filepath.Join(repo, "testdata", "b_test.go")},
			wantAnalyzed: []string{"b_test.go"},
		},
	}

	for _, mode := range scopeScanModes {
		for _, tc := range cases {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				res := runScope(t, mode.diff, false, tc.targets...)

				assertAnalyzedBaseNames(t, res, tc.wantAnalyzed...)
				assertExclusions(t, res, tc.wantExcluded...)
			})
		}
	}
}

func TestScopeWithOnlyFixturesIsNotClean(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "testdata", "b_test.go"), goScopeTestBody)

	cases := []struct {
		name       string
		allowEmpty bool
		wantExit   int
		wantStatus string
		wantReason string
	}{
		{name: "without_allow_empty", wantExit: 2, wantStatus: "incomplete", wantReason: "empty_scope"},
		{name: "with_allow_empty", allowEmpty: true, wantExit: 3, wantStatus: "not_applicable", wantReason: "empty_allowed"},
	}

	for _, mode := range scopeScanModes {
		for _, tc := range cases {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				res := runScope(t, mode.diff, tc.allowEmpty, repo)

				assertAnalyzedBaseNames(t, res)
				if res.Report.ExitCode != tc.wantExit {
					t.Errorf("expected exit code %d, got %d", tc.wantExit, res.Report.ExitCode)
				}
				if res.Report.Analysis.Status != tc.wantStatus || res.Report.Analysis.Reason != tc.wantReason {
					t.Errorf("expected %s/%s, got %s/%s", tc.wantStatus, tc.wantReason, res.Report.Analysis.Status, res.Report.Analysis.Reason)
				}
			})
		}
	}
}

func TestDiffNamedDefaultDirectoryIsScanned(t *testing.T) {
	repo := evalScopeDir(t, initGitRepo(t))
	writeScopeFixture(t, filepath.Join(repo, "root_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "vendor", "x", "e_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "node_modules", "pkg", "n_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, ".hidden", "h_test.go"), goScopeTestBody)
	writeScopeFixture(t, filepath.Join(repo, "testdata", "t_test.go"), goScopeTestBody)

	t.Run("named_vendor_subdirectory", func(t *testing.T) {
		res := runScope(t, true, false, filepath.Join(repo, "vendor", "x"))

		assertAnalyzedBaseNames(t, res, "e_test.go")
		assertExclusions(t, res)
	})

	t.Run("repository_root_still_skips_default_directories", func(t *testing.T) {
		res := runScope(t, true, false, repo)

		assertAnalyzedBaseNames(t, res, "root_test.go")
		var wantExcluded []string
		for _, dir := range []string{"vendor", "node_modules", ".hidden", "testdata"} {
			wantExcluded = append(wantExcluded, scopeRelativePath(t, filepath.Join(repo, dir))+"|default_directory")
		}
		assertExclusions(t, res, wantExcluded...)
	})
}

func TestDiffMultipleTargetsUseUnionOfScopes(t *testing.T) {
	t.Run("explicit_testdata_target_keeps_fixture", func(t *testing.T) {
		repo := evalScopeDir(t, initGitRepo(t))
		writeScopeFixture(t, filepath.Join(repo, "testdata", "b_test.go"), goScopeTestBody)

		res := runScope(t, true, false, repo, filepath.Join(repo, "testdata"))

		assertAnalyzedBaseNames(t, res, "b_test.go")
		assertExclusions(t, res)
	})

	t.Run("nested_target_still_skips_its_testdata", func(t *testing.T) {
		repo := evalScopeDir(t, initGitRepo(t))
		writeScopeFixture(t, filepath.Join(repo, "nested", "real_test.go"), goScopeTestBody)
		writeScopeFixture(t, filepath.Join(repo, "nested", "testdata", "c_test.go"), goScopeTestBody)

		res := runScope(t, true, false, repo, filepath.Join(repo, "nested"))

		assertAnalyzedBaseNames(t, res, "real_test.go")
		assertExclusions(t, res, scopeRelativePath(t, filepath.Join(repo, "nested", "testdata"))+"|default_directory")
	})
}
