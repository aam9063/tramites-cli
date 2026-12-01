package arch

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// scanFixture runs the analyser over one testdata fixture and fails the
// test if the analyser read nothing (a fixture check must never go green
// on an empty read).
func scanFixture(t *testing.T, pkgPath, relFixture string) []Violation {
	t.Helper()
	violations, err := ScanDir(pkgPath, filepath.FromSlash(relFixture))
	if err != nil {
		t.Fatalf("ScanDir(%q, %q): %v", pkgPath, relFixture, err)
	}
	return violations
}

// TestBadCaseProvesEachRuleFires is the proof that every rule actually
// fires: each bad fixture must produce exactly the violations listed, with
// the expected rule ID, so a rule that silently stops working fails here.
func TestBadCaseProvesEachRuleFires(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string   // under testdata/bad/
		pkgPath  string   // simulated package of the fixture
		wantRule []string // exact rule IDs fired, no more no less
	}{
		{
			name:     "net/http outside internal/source is flagged",
			fixture:  "http_outside_source.go",
			pkgPath:  "internal/search",
			wantRule: []string{RuleHTTPOnlyInSource},
		},
		{
			name:     "internal/mcp reaching internal/store directly is flagged",
			fixture:  "layer_reaches_store.go",
			pkgPath:  "internal/mcp",
			wantRule: []string{RuleLayersThroughApp},
		},
		{
			// Regression pin: the first version of the rule matched only
			// "internal/source" exactly and let the subpackages through.
			name:     "internal/mcp reaching a source subpackage is flagged",
			fixture:  "layer_reaches_source_subpackage.go",
			pkgPath:  "internal/mcp",
			wantRule: []string{RuleLayersThroughApp},
		},
		{
			name:     "internal/tui importing internal/cli is flagged",
			fixture:  "tui_imports_cli.go",
			pkgPath:  "internal/tui",
			wantRule: []string{RuleTuiNoCli},
		},
		{
			name:     "internal/plazos importing os is flagged",
			fixture:  "pure_imports_os.go",
			pkgPath:  "internal/plazos",
			wantRule: []string{RulePureNoOS},
		},
		{
			// The import breaks two constraints at once: the §8.2 HTTP rule
			// and the purity rule for calendar. Both must fire.
			name:     "internal/calendar importing net/http is flagged twice",
			fixture:  "pure_imports_http.go",
			pkgPath:  "internal/calendar",
			wantRule: []string{RuleHTTPOnlyInSource, RulePureNoHTTP},
		},
		{
			name:     "internal/model calling time.Now is flagged",
			fixture:  "pure_calls_time_now.go",
			pkgPath:  "internal/model",
			wantRule: []string{RulePureNoTimeNow},
		},
		{
			name:     "aliased time import is not a loophole for time.Now",
			fixture:  "pure_calls_time_now_aliased.go",
			pkgPath:  "internal/model",
			wantRule: []string{RulePureNoTimeNow},
		},
		{
			name:     "dot-imported time with bare Now() is not a loophole",
			fixture:  "pure_dot_imports_time.go",
			pkgPath:  "internal/model",
			wantRule: []string{RulePureNoTimeNow},
		},
		{
			name:    "stdio writes outside internal/output are flagged (fmt, builtin, os.Stdout, OutOrStdout)",
			fixture: "stdout_outside_output.go",
			pkgPath: "internal/cli",
			wantRule: []string{RuleStdoutOnlyOutput,
				RuleStdoutOnlyOutput, RuleStdoutOnlyOutput, RuleStdoutOnlyOutput, RuleStdoutOnlyOutput},
		},
		{
			name:     "dot-imported fmt with bare Println() and bare Stdout are not loopholes",
			fixture:  "stdout_dot_imports_fmt.go",
			pkgPath:  "internal/cli",
			wantRule: []string{RuleStdoutOnlyOutput, RuleStdoutOnlyOutput},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations := scanFixture(t, tt.pkgPath, "testdata/bad/"+tt.fixture)
			if len(violations) != len(tt.wantRule) {
				t.Fatalf("got %d violations (%v), want exactly %d", len(violations), violations, len(tt.wantRule))
			}
			gotRules := make([]string, 0, len(violations))
			for _, v := range violations {
				gotRules = append(gotRules, v.Rule)
			}
			// Exact rule set: a wrong, missing or extra rule must fail here.
			sort.Strings(gotRules)
			if !slices.Equal(gotRules, tt.wantRule) {
				t.Errorf("fired rules %v, want exactly %v", gotRules, tt.wantRule)
			}
			for _, v := range violations {
				if !strings.HasSuffix(v.File, "testdata/bad/"+tt.fixture) {
					t.Errorf("violation message names wrong file: %q", v.File)
				}
				if v.Line < 1 {
					t.Errorf("violation without line number: %v", v)
				}
				if !strings.Contains(v.Msg, "ARCH-01") {
					t.Errorf("violation message must cite the constraint it enforces: %q", v.Msg)
				}
			}
		})
	}
}

// TestFixtureMessagesCarryFileLineAndCitation pins the message format the
// project mandates: file, line, offending import/call, cited constraint.
func TestFixtureMessagesCarryFileLineAndCitation(t *testing.T) {
	violations := scanFixture(t, "internal/search", "testdata/bad/http_outside_source.go")
	if len(violations) != 1 {
		t.Fatalf("got %d violations, want 1: %v", len(violations), violations)
	}
	v := violations[0]
	if !strings.Contains(v.Msg, `import of "net/http"`) {
		t.Errorf("message must name the offending import: %q", v.Msg)
	}
	if !strings.Contains(v.Msg, "only internal/source") {
		t.Errorf("message must cite the §8.2 layer constraint: %q", v.Msg)
	}
	if v.Error() == "" || !strings.HasPrefix(v.Error(), "testdata/bad/") {
		t.Errorf("Error() must start with the file path: %q", v.Error())
	}
}

// TestGoodCasesStayClean proves the analyser is not a hair-trigger: each
// good fixture must produce zero violations.
func TestGoodCasesStayClean(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		pkgPath string
	}{
		{
			name:    "internal/source may import net/http",
			fixture: "source_makes_http.go",
			pkgPath: "internal/source",
		},
		{
			name:    "internal/tui may consult through internal/app",
			fixture: "tui_through_app.go",
			pkgPath: "internal/tui",
		},
		{
			name:    "internal/plazos may receive today's date as an argument",
			fixture: "pure_takes_time_argument.go",
			pkgPath: "internal/plazos",
		},
		{
			name:    "internal/output owns stdout",
			fixture: "output_writes_stdout.go",
			pkgPath: "internal/output",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations := scanFixture(t, tt.pkgPath, "testdata/good/"+tt.fixture)
			if len(violations) != 0 {
				t.Errorf("good fixture flagged (%v); the analyser must not fire here", violations)
			}
		})
	}
}

// TestScanDirWithoutGoFilesRefusesGreen pins the no-false-green contract at
// fixture level: scanning a directory without Go files is an error, never
// a pass.
func TestScanDirWithoutGoFilesRefusesGreen(t *testing.T) {
	_, err := ScanDir("internal/cli", "testdata")
	if err == nil {
		t.Fatal("ScanDir over a directory with no .go files must fail, not pass")
	}
	if !strings.Contains(err.Error(), "no Go files") {
		t.Errorf("error should explain the empty read: %v", err)
	}
}

// repoRoot walks up from the package directory until a repository root
// (go.mod beside scripts/) is found; tests are run from internal/arch.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "scripts", "check.sh")); err == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("repository root not found upward from %s", wd)
		}
		dir = parent
	}
}

// TestSkeletonModuleIsClean blocks the wall: the real module must pass
// every rule while remaining a skeleton. Also asserts every load-bearing
// package was actually seen, so a walk that finds nothing cannot make this
// test green.
func TestSkeletonModuleIsClean(t *testing.T) {
	root := repoRoot(t)
	report, err := CheckModuleRoot(root)
	if err != nil {
		t.Fatalf("CheckModuleRoot: %v", err)
	}
	if report.NumPackages == 0 {
		t.Fatal("analyser found no packages; refusing green over nothing")
	}
	violations := report.Violations()
	for _, v := range violations {
		t.Errorf("skeleton module must be clean, got: %v", v)
	}
	for _, pkg := range []string{
		"internal/app", "internal/calendar", "internal/cli", "internal/mcp",
		"internal/model", "internal/output", "internal/plazos", "internal/search",
		"internal/source", "internal/tui", "internal/watch", "cmd/tramites",
	} {
		if _, ok := report.Packages[pkg]; !ok {
			t.Errorf("package %s was not analysed; the walk missed the module's packages", pkg)
		}
	}
}

// TestCheckModuleRootSkipsTestdata ensures the fixtures (including bad
// ones) never leak into the full-module walk; testdata is ignored by the
// go tool and by the analyser alike.
func TestCheckModuleRootSkipsTestdata(t *testing.T) {
	pkgs, err := collectPackageFiles(".")
	if err != nil {
		t.Fatalf("collectPackageFiles: %v", err)
	}
	for pkgPath := range pkgs {
		if strings.Contains(pkgPath, "testdata") {
			t.Errorf("testdata package %s leaked into the module walk", pkgPath)
		}
	}
}

// TestCheckModuleRootWithoutModulesRefusesGreen: an empty root cannot pass
// the check — the analyser errors instead (no false green).
func TestCheckModuleRootWithoutModulesRefusesGreen(t *testing.T) {
	empty := t.TempDir()
	_, err := CheckModuleRoot(empty)
	if err == nil {
		t.Fatal("CheckModuleRoot over an empty root must fail, not pass")
	}
	// Either the module line is missing (no go.mod) or the walk found no
	// packages: both are refusals to go green over nothing.
	if !strings.Contains(err.Error(), "arch:") {
		t.Errorf("unexpected error for an empty root: %v", err)
	}
}

// TestCheckModuleRootWithNoPackagesRefusesGreen: a root that has a go.mod but
// no Go packages must fail too — the other branch of the no-false-green rule.
func TestCheckModuleRootWithNoPackagesRefusesGreen(t *testing.T) {
	root := t.TempDir()
	gomod := `module example.com/nothing

go 1.26
`
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(gomod), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	if _, err := CheckModuleRoot(root); err == nil {
		t.Fatal("a module with no packages must fail, not go green over nothing")
	}
}
