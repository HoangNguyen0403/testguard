package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/HoangNguyen0403/testguard/pkg/detectors/clone"
	"github.com/HoangNguyen0403/testguard/pkg/detectors/naming"
	"github.com/HoangNguyen0403/testguard/pkg/detectors/zeroassert"
	"github.com/HoangNguyen0403/testguard/pkg/models"
	"github.com/HoangNguyen0403/testguard/pkg/parser"
	"github.com/HoangNguyen0403/testguard/pkg/parser/dart"
	goparseradapter "github.com/HoangNguyen0403/testguard/pkg/parser/golang"
	"github.com/HoangNguyen0403/testguard/pkg/parser/kotlin"
	"github.com/HoangNguyen0403/testguard/pkg/parser/swift"
	"github.com/HoangNguyen0403/testguard/pkg/parser/typescript"
	dartrules "github.com/HoangNguyen0403/testguard/pkg/rules/dart"
	"github.com/HoangNguyen0403/testguard/pkg/rules/e2e"
	gorules "github.com/HoangNguyen0403/testguard/pkg/rules/golang"
	"github.com/HoangNguyen0403/testguard/pkg/rules/hygiene"
	mobilerules "github.com/HoangNguyen0403/testguard/pkg/rules/mobile"
	tsrules "github.com/HoangNguyen0403/testguard/pkg/rules/typescript"
)

// emptyScopeMessage tells the reader what the scan reads. It names the test
// names and places, so a Node project that only has test.js or files below
// test/ is not left guessing why nothing was analyzed.
const emptyScopeMessage = "no analyzable test declarations found. TestGuard goes by the file name: *_test.go, *_test.dart, *Test(s).kt, *Test(s).swift, and *.test, *.spec, *.cy or *.e2e with a script extension. In a project with a package.json it also reads test.js, test-*.js, *-test.js, *_test.js and the files below test/, if they load a test runner or declare a test."

// ProgressFunc receives phase lifecycle events, item counters, and target file paths.
type ProgressFunc func(phase string, current, total int, currentFile string)

// Options configures the engine audit run.
type Options struct {
	TargetPaths   []string
	DiffOnly      bool
	ScanAll       bool
	AllowEmpty    bool
	BaseBranch    string
	FailOnWarning bool
	ProgressFn    ProgressFunc
	Version       string
	Commit        string
	Date          string

	// Fault injection hooks for testing OS permission / traversal / read errors
	FailTraversal func(path string) error
	FailRead      func(path string) error
}

// Result contains aggregated scan statistics, violations, and the formal ScanReport envelope.
type Result struct {
	ScannedFiles int
	ParseErrors  int
	Skipped      int
	Violations   []models.Violation
	Report       *models.ScanReport
}

// Engine coordinates language adapters, universal detectors, and semantic rules.
type Engine struct {
	adapters []parser.LanguageAdapter

	zeroAssert   *zeroassert.Detector
	cloneDetect  *clone.Detector
	namingDetect *naming.Detector

	// Universal hygiene rules
	tautologyRule       *hygiene.TautologyRule
	skipRule            *hygiene.SkipRule
	focusRule           *hygiene.FocusRule
	identityFixtureRule *hygiene.IdentityFixtureRule

	// E2E rules
	hardWaitRule *e2e.HardWaitRule

	// Dart / Flutter rules
	seedEchoRule      *dartrules.SeedEchoRule
	mockEchoRule      *dartrules.MockEchoRule
	blocDuplicateRule *dartrules.BlocDuplicateRule
	vacuousStateRule  *dartrules.VacuousStateRule

	// Go rules
	domainPurityRule    *gorules.DomainPurityRule
	tableDuplicateRule  *gorules.TableDuplicateRule
	swallowedErrorRule  *gorules.SwallowedErrorRule
	uncheckedWantRule   *gorules.UncheckedWantRule
	goExistenceOnlyRule *gorules.ExistenceOnlyRule

	// TypeScript / Fullstack rules
	nestControllerEchoRule *tsrules.NestControllerEchoRule
	nestUnmockedDbRule     *tsrules.NestUnmockedDbModuleRule
	snapshotOnlyRule       *tsrules.SnapshotOnlyRule
	floatingAssertRule     *tsrules.FloatingAssertRule
	catchOnlyRule          *tsrules.CatchOnlyRule
	conditionalAssertRule  *tsrules.ConditionalAssertRule
	existenceOnlyRule      *tsrules.ExistenceOnlyRule
	selfMockRule           *tsrules.SelfMockRule
	mockedSutRule          *tsrules.MockedSutRule
	staticPinningRule      *tsrules.StaticPinningRule
	reactSleepRule         *tsrules.ReactSleepRule
	dualExtRule            *tsrules.DualExtRule

	// Native Mobile rules
	kotlinCoroutineRule *mobilerules.KotlinCoroutineAdvanceRule
	kotlinMockEchoRule  *mobilerules.KotlinMockEchoRule
	swiftTimeoutRule    *mobilerules.SwiftTimeoutRule
}

// New creates an initialized testguard engine with all polyglot rules.
func New() *Engine {
	return &Engine{
		adapters: []parser.LanguageAdapter{
			goparseradapter.NewAdapter(),
			dart.NewAdapter(),
			typescript.NewAdapter(),
			kotlin.NewAdapter(),
			swift.NewAdapter(),
		},

		zeroAssert:   zeroassert.New(),
		cloneDetect:  clone.New(),
		namingDetect: naming.New(),

		tautologyRule:       hygiene.NewTautologyRule(),
		skipRule:            hygiene.NewSkipRule(),
		focusRule:           hygiene.NewFocusRule(),
		identityFixtureRule: hygiene.NewIdentityFixtureRule(),

		hardWaitRule: e2e.NewHardWaitRule(),

		seedEchoRule:      dartrules.NewSeedEchoRule(),
		mockEchoRule:      dartrules.NewMockEchoRule(),
		blocDuplicateRule: dartrules.NewBlocDuplicateRule(),
		vacuousStateRule:  dartrules.NewVacuousStateRule(),

		domainPurityRule:    gorules.NewDomainPurityRule(),
		tableDuplicateRule:  gorules.NewTableDuplicateRule(),
		swallowedErrorRule:  gorules.NewSwallowedErrorRule(),
		uncheckedWantRule:   gorules.NewUncheckedWantRule(),
		goExistenceOnlyRule: gorules.NewExistenceOnlyRule(),

		nestControllerEchoRule: tsrules.NewNestControllerEchoRule(),
		nestUnmockedDbRule:     tsrules.NewNestUnmockedDbModuleRule(),
		snapshotOnlyRule:       tsrules.NewSnapshotOnlyRule(),
		floatingAssertRule:     tsrules.NewFloatingAssertRule(),
		catchOnlyRule:          tsrules.NewCatchOnlyRule(),
		conditionalAssertRule:  tsrules.NewConditionalAssertRule(),
		existenceOnlyRule:      tsrules.NewExistenceOnlyRule(),
		selfMockRule:           tsrules.NewSelfMockRule(),
		mockedSutRule:          tsrules.NewMockedSutRule(),
		reactSleepRule:         tsrules.NewReactSleepRule(),
		staticPinningRule:      tsrules.NewStaticPinningRule(),
		dualExtRule:            tsrules.NewDualExtRule(),

		kotlinCoroutineRule: mobilerules.NewKotlinCoroutineAdvanceRule(),
		kotlinMockEchoRule:  mobilerules.NewKotlinMockEchoRule(),
		swiftTimeoutRule:    mobilerules.NewSwiftTimeoutRule(),
	}
}

// filterSuppressed drops findings covered by a suppression directive. A finding
// on the start line of a declaration whose DeclLine differs is also covered by
// a directive anywhere between the line above DeclLine and StartLine, which is
// where people write it above the annotations.
func filterSuppressed(violations []models.Violation, records []models.SuppressionRecord, units []parser.TestUnit) []models.Violation {
	var declStarts map[int]int
	for _, unit := range units {
		if unit.DeclLine == 0 || unit.DeclLine == unit.StartLine {
			continue
		}
		if declStarts == nil {
			declStarts = make(map[int]int, len(units))
		}
		declStarts[unit.StartLine] = unit.DeclLine
	}
	kept := make([]models.Violation, 0, len(violations))
	for _, violation := range violations {
		from := violation.LineNumber - 1
		if decl, ok := declStarts[violation.LineNumber]; ok {
			from = decl - 1
		}
		if !models.IsSuppressedInRange(records, violation.RuleID, from, violation.LineNumber) {
			kept = append(kept, violation)
		}
	}
	return kept
}

// suppressBlocCloneDuplicates drops GUARD-UNIV-01 findings that duplicate a
// GUARD-DART-BLOC-DUPLICATE finding on the same blocTest; one semantic
// duplicate should produce one finding.
func suppressBlocCloneDuplicates(violations []models.Violation) []models.Violation {
	blocDuplicateLines := make(map[int]bool)
	for _, v := range violations {
		if v.RuleID == "GUARD-DART-BLOC-DUPLICATE" {
			blocDuplicateLines[v.LineNumber] = true
		}
	}
	if len(blocDuplicateLines) == 0 {
		return violations
	}
	filtered := make([]models.Violation, 0, len(violations))
	for _, v := range violations {
		if v.RuleID == "GUARD-UNIV-01" && blocDuplicateLines[v.LineNumber] {
			continue
		}
		filtered = append(filtered, v)
	}
	return filtered
}

// adapterFor returns the language adapter registered for a file path, matching
// case-insensitively on the extension it declares.
func (e *Engine) adapterFor(filePath string) (parser.LanguageAdapter, bool) {
	ext := strings.ToLower(filepath.Ext(filePath))
	for _, adapter := range e.adapters {
		for _, declared := range adapter.FileExtensions() {
			if ext == declared {
				return adapter, true
			}
		}
	}
	return nil, false
}

// Run executes the audit across target paths according to options.
func (e *Engine) Run(opts Options) (*Result, error) {
	report := models.NewScanReport()
	report.Tool = models.NewToolMeta(opts.Version, opts.Commit, opts.Date)

	paths := opts.TargetPaths
	if len(paths) == 0 {
		paths = []string{"."}
	}
	report.Scope.RequestedPaths = append([]string(nil), paths...)

	if opts.ScanAll && opts.DiffOnly {
		report.Analysis.Status = "error"
		report.Analysis.Reason = "invalid_usage"
		report.ExitCode = 2
		report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("invalid_usage", "", "--all and --diff cannot be used together"))
		return &Result{
			Report:     report,
			Violations: report.Findings,
		}, nil
	}

	var allTestFiles []string
	var discoveredFiles int
	hasInputFailure := false

	if opts.DiffOnly {
		report.Scope.EffectiveMode = "diff"
		repoDir := "."
		if len(paths) > 0 && paths[0] != "" {
			repoDir = paths[0]
		}
		if fi, err := os.Stat(repoDir); err == nil && !fi.IsDir() {
			repoDir = filepath.Dir(repoDir)
		}
		repoRoot, err := ResolveGitRepoRoot(repoDir)
		if err != nil {
			report.Analysis.Status = "incomplete"
			report.Analysis.Reason = "input_failure"
			report.ExitCode = 2
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("git_unavailable", "", err.Error()))
			return &Result{Report: report, Violations: report.Findings}, nil
		}

		diffFiles, err := CollectDiffFiles(repoRoot, opts.BaseBranch)
		if err != nil {
			report.Analysis.Status = "incomplete"
			report.Analysis.Reason = "input_failure"
			report.ExitCode = 2
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("git_diff_failed", "", err.Error()))
			return &Result{Report: report, Violations: report.Findings}, nil
		}

		targetAbsPaths := make([]string, 0, len(paths))
		for _, p := range paths {
			absP, err := filepath.Abs(p)
			if err == nil {
				if evalP, err := filepath.EvalSymlinks(absP); err == nil {
					absP = evalP
				}
				targetAbsPaths = append(targetAbsPaths, absP)
			}
		}

		testFiles := newTestFileFinder()
		seenExcluded := make(map[string]bool)
		for _, file := range diffFiles {
			evalFile, err := filepath.EvalSymlinks(file)
			checkFile := file
			if err == nil {
				checkFile = evalFile
			}

			containingTargets := make([]string, 0, len(targetAbsPaths))
			for _, target := range targetAbsPaths {
				rel, err := filepath.Rel(target, checkFile)
				if err == nil && !strings.HasPrefix(rel, "..") {
					containingTargets = append(containingTargets, target)
				}
			}
			if len(containingTargets) == 0 {
				continue
			}

			// A named path that keeps the file overrides the exclusions of the
			// other named paths, so naming testdata never hides its tests.
			excludedDirs := make([]models.ExcludedPath, 0, len(containingTargets))
			excludedEverywhere := true
			for _, target := range containingTargets {
				excluded, exclPath, reason := isExcludedDiffPath(target, checkFile)
				if !excluded {
					excludedEverywhere = false
					break
				}
				excludedDirs = append(excludedDirs, models.ExcludedPath{Path: exclPath, Reason: reason})
			}
			if excludedEverywhere {
				for _, excluded := range excludedDirs {
					if seenExcluded[excluded.Path] {
						continue
					}
					seenExcluded[excluded.Path] = true
					report.Scope.Excluded = append(report.Scope.Excluded, excluded)
				}
				continue
			}
			ext := filepath.Ext(file)
			if !isSupportedLanguageExtension(ext) {
				continue
			}
			if !testFiles.isTestFile(file) {
				continue
			}

			discoveredFiles++

			header := make([]byte, 256)
			if f, oerr := os.Open(file); oerr == nil {
				_, _ = f.Read(header)
				f.Close()
			}
			if isGeneratedByAdapter(e.adapters, file, header) {
				norm := normalizePath(file)
				report.Scope.Excluded = append(report.Scope.Excluded, models.ExcludedPath{Path: norm, Reason: "generated"})
				continue
			}

			allTestFiles = append(allTestFiles, file)
		}
	} else {
		if opts.ProgressFn != nil {
			opts.ProgressFn("discovering", 0, 0, "")
		}

		discovery := DiscoverScope(paths, e.adapters, opts.FailTraversal)
		report.Scope.Excluded = discovery.Excluded
		report.Scope.Unsupported = discovery.Unsupported
		report.Diagnostics = append(report.Diagnostics, discovery.Diagnostics...)
		discoveredFiles = discovery.DiscoveredFiles
		hasInputFailure = discovery.InputFailure
		allTestFiles = discovery.CandidateFiles
	}

	if opts.ProgressFn != nil {
		opts.ProgressFn("discovered", len(allTestFiles), len(allTestFiles), "")
	}
	analyzedFiles := make([]string, 0)
	failedFilesMap := make(map[string]bool)
	var totalAnalyzedTests int
	e.dualExtRule.SetScannedFiles(allTestFiles)

	for i, file := range allTestFiles {
		if opts.ProgressFn != nil {
			opts.ProgressFn("scanning", i+1, len(allTestFiles), file)
		}

		if opts.FailRead != nil {
			if ferr := opts.FailRead(file); ferr != nil {
				failedFilesMap[canonicalAbsPath(file)] = true
				hasInputFailure = true
				report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("read_failed", normalizePath(file), ferr.Error()))
				continue
			}
		}

		content, err := os.ReadFile(file)
		if err != nil {
			failedFilesMap[canonicalAbsPath(file)] = true
			hasInputFailure = true
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("read_failed", normalizePath(file), err.Error()))
			continue
		}

		adapter, found := e.adapterFor(file)
		if !found {
			failedFilesMap[canonicalAbsPath(file)] = true
			hasInputFailure = true
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("parse_failed", normalizePath(file), fmt.Sprintf("no language adapter handles extension %q", filepath.Ext(file))))
			continue
		}

		units, err := adapter.LocateTests(content, file)
		if err != nil {
			failedFilesMap[canonicalAbsPath(file)] = true
			hasInputFailure = true
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("parse_failed", normalizePath(file), err.Error()))
			continue
		}

		analyzedFiles = append(analyzedFiles, normalizePath(file))

		for _, u := range units {
			if u.Kind != "file" {
				totalAnalyzedTests++
			}
		}

		src := string(content)
		suppressions := models.ParseSuppressions(src)
		var fileViolations []models.Violation

		evalUnits := units
		if len(evalUnits) == 0 {
			evalUnits = []parser.TestUnit{{
				Name:      file,
				FilePath:  file,
				StartLine: 1,
				Kind:      "file",
				RawBody:   src,
			}}
		}

		// Hygiene rules apply to every supported language.
		for _, u := range units {
			if u.Kind == "unit" || u.Kind == "bloc" {
				fileViolations = append(fileViolations, e.tautologyRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.identityFixtureRule.Evaluate(u)...)
			}
		}
		fileViolations = append(fileViolations, e.skipRule.CheckFile(file, src)...)
		fileViolations = append(fileViolations, e.focusRule.CheckFile(file, src)...)

		// Universal detectors.
		fileViolations = append(fileViolations, e.zeroAssert.Check(units)...)
		fileViolations = append(fileViolations, e.cloneDetect.Check(evalUnits)...)
		fileViolations = append(fileViolations, e.namingDetect.Check(evalUnits)...)

		isE2E := parser.IsE2EFile(file, content)

		switch adapter.ID() {
		case "dart":
			fileViolations = append(fileViolations, e.blocDuplicateRule.Check(units)...)
			for _, u := range units {
				fileViolations = append(fileViolations, e.seedEchoRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.mockEchoRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.vacuousStateRule.Evaluate(u)...)
			}
			if isE2E {
				fileViolations = append(fileViolations, e.hardWaitRule.EvaluateFile(units, file, src)...)
			}
		case "golang":
			for _, u := range units {
				fileViolations = append(fileViolations, e.domainPurityRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.tableDuplicateRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.swallowedErrorRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.uncheckedWantRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.goExistenceOnlyRule.Evaluate(u)...)
			}
		case "typescript":
			fileViolations = append(fileViolations, e.nestUnmockedDbRule.EvaluateFile(file, src, units)...)
			fileViolations = append(fileViolations, e.mockedSutRule.EvaluateFile(file, src, units)...)
			fileViolations = append(fileViolations, e.dualExtRule.EvaluateFile(file, src, units)...)
			for _, u := range units {
				fileViolations = append(fileViolations, e.nestControllerEchoRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.floatingAssertRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.catchOnlyRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.conditionalAssertRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.existenceOnlyRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.selfMockRule.Evaluate(u)...)
				if !isE2E {
					fileViolations = append(fileViolations, e.snapshotOnlyRule.Evaluate(u)...)
					fileViolations = append(fileViolations, e.staticPinningRule.Evaluate(u)...)
				}
			}
			if isE2E {
				fileViolations = append(fileViolations, e.hardWaitRule.EvaluateFile(units, file, src)...)
			} else {
				fileViolations = append(fileViolations, e.reactSleepRule.EvaluateFile(units, src)...)
			}
		case "kotlin":
			for _, u := range units {
				fileViolations = append(fileViolations, e.kotlinCoroutineRule.Evaluate(u)...)
				fileViolations = append(fileViolations, e.kotlinMockEchoRule.Evaluate(u)...)
			}
		case "swift":
			for _, u := range units {
				fileViolations = append(fileViolations, e.swiftTimeoutRule.Evaluate(u)...)
			}
		}

		if adapter.ID() == "dart" {
			fileViolations = suppressBlocCloneDuplicates(fileViolations)
		}

		for _, v := range filterSuppressed(fileViolations, suppressions, units) {
			v.FilePath = normalizePath(v.FilePath)
			report.Findings = append(report.Findings, v)
		}
	}

	sort.Strings(analyzedFiles)
	report.Scope.Files = analyzedFiles
	report.Analysis.DiscoveredFiles = discoveredFiles
	report.Analysis.AnalyzedFiles = len(analyzedFiles)
	report.Analysis.AnalyzedTests = totalAnalyzedTests
	report.Analysis.FailedFiles = len(failedFilesMap)

	blockerCount := 0
	warningCount := 0
	for _, f := range report.Findings {
		switch f.Severity {
		case models.SeverityBlocker:
			blockerCount++
		case models.SeverityWarning:
			warningCount++
		}
	}
	report.Policy.BlockerCount = blockerCount
	if blockerCount > 0 {
		report.Policy.Status = "blocker_found"
	} else if opts.FailOnWarning && warningCount > 0 {
		report.Policy.Status = "warning_found"
	} else {
		report.Policy.Status = "no_blocker"
	}

	// Decision & Exit Precedence (SRS §3.2)
	if hasInputFailure || report.Analysis.FailedFiles > 0 {
		report.Analysis.Status = "incomplete"
		report.Analysis.Reason = "input_failure"
		report.ExitCode = 2
	} else if len(report.Scope.Unsupported) > 0 {
		report.Analysis.Status = "incomplete"
		report.Analysis.Reason = "unsupported_scope"
		report.ExitCode = 2
	} else if totalAnalyzedTests == 0 {
		if len(report.Findings) > 0 {
			report.Analysis.Status = "incomplete"
			report.Analysis.Reason = "empty_scope"
			report.ExitCode = 2
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("empty_scope", "", emptyScopeMessage))
		} else if opts.AllowEmpty {
			report.Analysis.Status = "not_applicable"
			report.Analysis.Reason = "empty_allowed"
			report.ExitCode = 3
		} else {
			report.Analysis.Status = "incomplete"
			report.Analysis.Reason = "empty_scope"
			report.ExitCode = 2
			report.Diagnostics = append(report.Diagnostics, models.NewDiagnostic("empty_scope", "", emptyScopeMessage))
		}
	} else {
		report.Analysis.Status = "complete"
		report.Analysis.Reason = "analyzed"
		if blockerCount > 0 {
			report.ExitCode = 1
		} else if opts.FailOnWarning && warningCount > 0 {
			report.ExitCode = 1
		} else {
			report.ExitCode = 0
		}
	}

	result := &Result{
		ScannedFiles: report.Analysis.AnalyzedFiles,
		ParseErrors:  report.Analysis.FailedFiles,
		Skipped:      len(report.Scope.Excluded),
		Violations:   report.Findings,
		Report:       report,
	}
	return result, nil
}
