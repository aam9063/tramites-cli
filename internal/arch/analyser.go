// Package arch enforces the hard architectural constraints of tramites-cli
// (ARCH-01) as tests: the layer rules of docs/ARRANQUE.md §8.2 and the
// stdout rule of AGENTS.md §5.1.
//
// The analyser is fully static: it reads Go sources with go/parser and
// inspects their AST with go/ast; it never executes the code it analyses.
// It walks the real module (skipping testdata, vendor and hidden
// directories) and can also be pointed at the synthetic bad/good fixtures
// under testdata/, so every rule is proven to fire: each bad case must
// yield exactly its violation.
//
// There is no false green: if the analyser finds no Go packages under the
// module root (or no Go files in a scanned directory), it returns an error
// instead of passing.
package arch

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Rule IDs — one per hard constraint of docs/ARRANQUE.md §8.2 and
// AGENTS.md §5.1. Tests assert these IDs exactly, so a rule that silently
// stops firing fails the suite instead of going green.
const (
	RuleHTTPOnlyInSource = "http-only-in-source"
	RuleLayersThroughApp = "layers-through-app"
	RuleTuiNoCli         = "tui-no-cli"
	RulePureNoHTTP       = "pure-no-http"
	RulePureNoOS         = "pure-no-os"
	RulePureNoTimeNow    = "pure-no-time-now"
	RuleStdoutOnlyOutput = "stdout-only-output"
)

// Citations carried by every message of the corresponding rule.
const (
	citeHTTP   = "docs/ARRANQUE.md §8.2 (ARCH-01): only internal/source/... may make HTTP calls"
	citeLayers = "docs/ARRANQUE.md §8.2 (ARCH-01): cli/mcp/tui must consult through internal/app"
	citeTuiCLI = "docs/ARRANQUE.md §8.2 (ARCH-01): internal/tui must not import internal/cli"
	citePure   = "docs/ARRANQUE.md §8.2 and AGENTS.md §5.1 (ARCH-01): plazos/calendar/model are pure — no net/http, no os, no time.Now"
	citeStdout = "AGENTS.md §5.1 (ARCH-01): stdout only from internal/output"
)

// fileUnit is one parsed source file plus the bookkeeping rules need to
// report file:line and resolve import aliases.
type fileUnit struct {
	Path    string // slash-separated path as it must appear in violations
	FSet    *token.FileSet
	File    *ast.File
	Imports map[string]string // bound identifier -> import path (aliases honoured)
}

// Violation is one broken constraint: the file and line of the offending
// import or call, and the citation of the constraint violated.
type Violation struct {
	Rule string // one of the Rule* IDs above
	File string // slash-separated relative path of the offending file
	Line int    // 1-based line of the offending import or call
	Msg  string // offending import or call, plus the constraint it violates
}

func (v Violation) Error() string {
	return fmt.Sprintf("%s:%d: %s", v.File, v.Line, v.Msg)
}

// ModuleReport is the result of a full-module check.
type ModuleReport struct {
	ModulePath  string
	Packages    map[string][]Violation // import path -> violations (nil when clean)
	NumPackages int
}

// Violations returns every violation of the report, sorted deterministically.
func (r ModuleReport) Violations() []Violation {
	var out violationList
	for _, vs := range r.Packages {
		out = append(out, vs...)
	}
	sort.Sort(out)
	return out
}

// CheckModuleRoot parses every production Go file of the module rooted at
// root (its module path is read from root/go.mod) and applies every rule.
//
// It returns an error — never a green report — if no Go packages are found,
// so the check cannot silently pass by looking at nothing.
func CheckModuleRoot(root string) (ModuleReport, error) {
	modulePath, err := modulePathIn(root)
	if err != nil {
		return ModuleReport{}, err
	}
	pkgs, err := collectPackageFiles(root)
	if err != nil {
		return ModuleReport{}, err
	}
	if len(pkgs) == 0 {
		return ModuleReport{}, fmt.Errorf(
			"arch: no Go packages found under %s; refusing a green result on nothing (ARCH-01)",
			root)
	}
	report := ModuleReport{
		ModulePath:  modulePath,
		Packages:    make(map[string][]Violation, len(pkgs)),
		NumPackages: len(pkgs),
	}
	for pkgPath, units := range pkgs {
		report.Packages[pkgPath] = CheckPackage(pkgPath, units)
	}
	return report, nil
}

// ScanDir parses a fixture as one package whose import path, relative to
// the module root, is pkgPath (e.g. "internal/cli"): dir may be a directory
// holding .go files, or a single .go file itself. It exists so the bad/good
// fixtures under testdata/ can be checked in isolation, one package per
// case. It errors when there is no Go file to read at all: a fixture check
// that read nothing must not pass either.
func ScanDir(pkgPath, dirOrFile string) ([]Violation, error) {
	entries, err := os.ReadDir(dirOrFile)
	if err != nil {
		// A single-file fixture: parse just that file, as its own package.
		if _, statErr := os.Stat(dirOrFile); statErr == nil && strings.HasSuffix(dirOrFile, ".go") {
			unit, parseErr := parseOne(dirOrFile)
			if parseErr != nil {
				return nil, parseErr
			}
			return CheckPackage(pkgPath, []*fileUnit{unit}), nil
		}
		return nil, fmt.Errorf("arch: read dir %s: %w", dirOrFile, err)
	}
	units, err := parseUnits(dirOrFile, entries)
	if err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return nil, fmt.Errorf(
			"arch: no Go files in %s; refusing a green result on nothing (ARCH-01)", dirOrFile)
	}
	return CheckPackage(pkgPath, units), nil
}

// CheckPackage applies every rule to one package whose import path,
// relative to the module root, is pkgPath (e.g. "internal/cli").
func CheckPackage(pkgPath string, units []*fileUnit) []Violation {
	pkg := normalizeImportPath(pkgPath)
	var out violationList
	for _, u := range units {
		out = append(out, checkHTTPInSource(pkg, u)...)
		out = append(out, checkLayersThroughApp(pkg, u)...)
		out = append(out, checkTuiNoCli(pkg, u)...)
		out = append(out, checkPure(pkg, u)...)
		out = append(out, checkStdout(pkg, u)...)
	}
	sort.Sort(out)
	return out
}

// --- rule implementations ---

// Rule 1 (docs/ARRANQUE.md §8.2): only internal/source/... may import
// net/http (a path prefix match covers net/http/httptest & co). Any other
// package importing it is flagged.
func checkHTTPInSource(pkg string, u *fileUnit) []Violation {
	spec, ok := importMatching(u, isHTTPImport)
	if !ok || pkg == "internal/source" || strings.HasPrefix(pkg, "internal/source/") {
		return nil
	}
	return []Violation{{
		Rule: RuleHTTPOnlyInSource,
		File: u.Path,
		Line: u.line(spec.Pos()),
		Msg:  fmt.Sprintf("import of %s — %s", spec.Path.Value, citeHTTP),
	}}
}

// Rule 2 (docs/ARRANQUE.md §8.2): internal/cli, internal/mcp, internal/tui
// and internal/watch must consult through internal/app; they may not reach a
// package that holds data or computation directly — internal/source (any
// subpackage, including source/sia and source/dir3), internal/store,
// internal/search, internal/plazos, internal/calendar — nor a database driver.
//
// Scope note: the rule enforces "no reaching past app", not the positive
// "must import app". A door layer with no imports at all satisfies it, which
// is correct for a skeleton and is what ARCH-01 asked for.
func checkLayersThroughApp(pkg string, u *fileUnit) []Violation {
	if !isDoorLayer(pkg) {
		return nil
	}
	var out []Violation
	for _, spec := range u.File.Imports {
		path := unquote(spec.Path.Value)
		if isInside(path, "source") || isInside(path, "store") ||
			isInternalPkg(path, "search") || isInternalPkg(path, "plazos") ||
			isInternalPkg(path, "calendar") ||
			path == "modernc.org/sqlite" || strings.HasSuffix(path, "/modernc.org/sqlite") {
			out = append(out, Violation{
				Rule: RuleLayersThroughApp,
				File: u.Path,
				Line: u.line(spec.Pos()),
				Msg:  fmt.Sprintf("import of %s — %s", spec.Path.Value, citeLayers),
			})
		}
	}
	return out
}

// Rule 3 (docs/ARRANQUE.md §8.2): internal/tui must not import internal/cli.
func checkTuiNoCli(pkg string, u *fileUnit) []Violation {
	if pkg != "internal/tui" {
		return nil
	}
	var out []Violation
	for _, spec := range u.File.Imports {
		path := unquote(spec.Path.Value)
		if isInternalPkg(path, "cli") {
			out = append(out, Violation{
				Rule: RuleTuiNoCli,
				File: u.Path,
				Line: u.line(spec.Pos()),
				Msg:  fmt.Sprintf("import of %s — %s", spec.Path.Value, citeTuiCLI),
			})
		}
	}
	return out
}

// Rule 4 (docs/ARRANQUE.md §8.2, AGENTS.md §5.1): internal/plazos,
// internal/calendar and internal/model are pure — no net/http import, no os
// import, and no call to time.Now: today's date enters as an argument.
// Import aliases are honoured, so `import t "time"` followed by `t.Now()`
// is flagged too.
func checkPure(pkg string, u *fileUnit) []Violation {
	if !isPurePkg(pkg) {
		return nil
	}
	var out []Violation
	for _, spec := range u.File.Imports {
		path := unquote(spec.Path.Value)
		dotImport := spec.Name != nil && spec.Name.Name == "."
		switch {
		case isHTTPImport(path):
			out = append(out, pureImportViolation(u, spec, RulePureNoHTTP))
		case path == "os" || strings.HasPrefix(path, "os/"):
			out = append(out, pureImportViolation(u, spec, RulePureNoOS))
		case dotImport && path == "time":
			out = append(out, Violation{
				Rule: RulePureNoTimeNow,
				File: u.Path,
				Line: u.line(spec.Pos()),
				Msg:  fmt.Sprintf("dot import of %s (unqualified Now() calls) — %s", spec.Path.Value, citePure),
			})
		}
	}
	for _, node := range selectorUses(u, "time", "Now") {
		out = append(out, Violation{
			Rule: RulePureNoTimeNow,
			File: u.Path,
			Line: u.line(node.Pos()),
			Msg:  fmt.Sprintf("time.Now call — %s", citePure),
		})
	}
	return out
}

// pureImportViolation reports an os or net/http import (qualified or dot)
// inside a pure package.
func pureImportViolation(u *fileUnit, spec *ast.ImportSpec, rule string) Violation {
	return Violation{
		Rule: rule,
		File: u.Path,
		Line: u.line(spec.Pos()),
		Msg:  fmt.Sprintf("import of %s — %s", spec.Path.Value, citePure),
	}
}

// Rule 5 (AGENTS.md §5.1): stdout only from internal/output. Every other
// package must not reference os.Stdout, call fmt.Print, fmt.Printf or
// fmt.Println, call the builtin print/println, or take a command's stdout
// writer via OutOrStdout.
//
// Declared limit: fmt.Fprint* and fmt.Sprint* are NOT flagged. Sprint returns
// a string and writes nothing; Fprint writes to the writer it is given, and
// whether that writer is stdout cannot be decided from the syntax tree. This
// is the data-flow limit, written down rather than pretended away.
func checkStdout(pkg string, u *fileUnit) []Violation {
	if pkg == "internal/output" {
		return nil
	}
	var out []Violation
	flag := func(pos token.Pos, what string) {
		out = append(out, Violation{
			Rule: RuleStdoutOnlyOutput,
			File: u.Path,
			Line: u.line(pos),
			Msg:  fmt.Sprintf("%s — %s", what, citeStdout),
		})
	}
	// A dot import lets the offending call through unqualified; the import
	// itself is the violation, and bare os.Stdout references must be caught.
	dotImports := make(map[string]bool)
	for _, spec := range u.File.Imports {
		if spec.Name != nil && spec.Name.Name == "." {
			path := unquote(spec.Path.Value)
			dotImports[path] = true
			if path == "fmt" {
				flag(spec.Pos(), "dot import of fmt (unqualified Print* calls)")
			}
		}
	}
	ast.Inspect(u.File, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := e.X.(*ast.Ident); ok {
				switch {
				case u.Imports[id.Name] == "os" && e.Sel.Name == "Stdout":
					flag(e.Pos(), "os.Stdout reference")
				case u.Imports[id.Name] == "fmt" && strings.HasPrefix(e.Sel.Name, "Print"):
					flag(e.Pos(), fmt.Sprintf("fmt.%s call", e.Sel.Name))
				}
			}
			if e.Sel.Name == "OutOrStdout" {
				if id, ok := e.X.(*ast.Ident); ok && u.Imports[id.Name] == "" {
					flag(e.Pos(), "OutOrStdout call (a command's stdout writer)")
				}
			}
		case *ast.Ident:
			// Dot-imported os: a bare Stdout identifier is os.Stdout.
			if dotImports["os"] && e.Name == "Stdout" {
				flag(e.Pos(), "os.Stdout reference (through a dot import)")
			}
		case *ast.CallExpr:
			if id, ok := e.Fun.(*ast.Ident); ok && (id.Name == "print" || id.Name == "println") {
				flag(e.Pos(), fmt.Sprintf("builtin %s call", id.Name))
			}
		}
		return true
	})
	return out
}

// --- helpers ---

type violationList []Violation

func (l violationList) Len() int      { return len(l) }
func (l violationList) Swap(i, j int) { l[i], l[j] = l[j], l[i] }
func (l violationList) Less(i, j int) bool {
	if l[i].File != l[j].File {
		return l[i].File < l[j].File
	}
	if l[i].Line != l[j].Line {
		return l[i].Line < l[j].Line
	}
	return l[i].Rule < l[j].Rule
}

// isDoorLayer reports whether pkg is one of the presentation layers that
// must consult through internal/app. internal/watch is included following
// the internal/app package doc, which names it under ARCH-01.
func isDoorLayer(pkg string) bool {
	switch pkg {
	case "internal/cli", "internal/mcp", "internal/tui", "internal/watch":
		return true
	}
	return false
}

// isPurePkg reports whether pkg is one of the pure packages that may not
// touch the wall clock, the OS or the network.
func isPurePkg(pkg string) bool {
	switch pkg {
	case "internal/plazos", "internal/calendar", "internal/model":
		return true
	}
	return false
}

func isHTTPImport(path string) bool {
	return path == "net/http" || strings.HasPrefix(path, "net/http/")
}

// isInternalPkg reports whether import path p refers to module-internal
// package name, accepting both bare "internal/name" (fixtures) and fully
// qualified paths ("github.com/owner/repo/internal/name").
func isInternalPkg(p, name string) bool {
	return p == "internal/"+name || strings.HasSuffix(p, "/internal/"+name)
}

// isInside is isInternalPkg plus subpackages: isInside("…/internal/source/sia",
// "source") is true. Rule 1 already treats internal/source as a prefix family;
// rule 2 needs the same reach or a door layer could import source/sia directly.
func isInside(p, name string) bool {
	if isInternalPkg(p, name) {
		return true
	}
	suffix := "/internal/" + name + "/"
	return strings.Contains(p, suffix) || strings.HasPrefix(p, "internal/"+name+"/")
}

// importMatching returns the first import spec whose import path matches.
func importMatching(u *fileUnit, match func(string) bool) (*ast.ImportSpec, bool) {
	for _, spec := range u.File.Imports {
		if match(unquote(spec.Path.Value)) {
			return spec, true
		}
	}
	return nil, false
}

// selectorUses yields the AST nodes of `pkg.Sel` uses where pkg resolves to
// the given import path and Sel is the given name, honouring file-local
// import aliases. Passing time.Now as a function value counts too: the
// wall clock is still reached.
func selectorUses(u *fileUnit, pkgPath, sel string) []ast.Node {
	var out []ast.Node
	ast.Inspect(u.File, func(n ast.Node) bool {
		if e, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := e.X.(*ast.Ident); ok && u.Imports[id.Name] == pkgPath && e.Sel.Name == sel {
				out = append(out, e)
			}
		}
		return true
	})
	return out
}

func unquote(s string) string { return strings.Trim(s, `"`) }

func lastSegment(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

func (u *fileUnit) line(pos token.Pos) int { return u.FSet.Position(pos).Line }

// normalizeImportPath turns a directory path into a slash import path,
// normalizing "." to "" so package paths compare consistently.
func normalizeImportPath(p string) string {
	p = filepath.ToSlash(filepath.Clean(p))
	if p == "." {
		return ""
	}
	return strings.TrimPrefix(p, "/")
}

// modulePathIn reads the module path declared in go.mod with a minimal
// scan of the `module <path>` line; the go tool is not invoked.
func modulePathIn(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("arch: cannot read go.mod under %s: %w", dir, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(rest), nil
		}
	}
	return "", fmt.Errorf("arch: no `module` line in %s/go.mod", dir)
}

// collectPackageFiles walks the module tree and parses every production Go
// file, grouping parsed units by package import path. Skips testdata,
// vendor, hidden and underscore-prefixed directories — which is also what
// keeps the fixtures under internal/arch/testdata out of the full-module
// check; they are exercised by their own per-case tests.
func collectPackageFiles(root string) (map[string][]*fileUnit, error) {
	pkgs := make(map[string][]*fileUnit)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == "testdata" || name == "vendor" ||
				strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				if path == root {
					return nil // never skip the root itself
				}
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		unit, err := parseOne(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkgPath := normalizeImportPath(rel)
		pkgs[pkgPath] = append(pkgs[pkgPath], unit)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return pkgs, nil
}

// parseUnits parses the .go file entries of dir in sorted order, returning
// one fileUnit per file. Entries are sorted by os.ReadDir, so the parse
// order is deterministic.
func parseUnits(dir string, entries []fs.DirEntry) ([]*fileUnit, error) {
	var units []*fileUnit
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		unit, err := parseOne(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		units = append(units, unit)
	}
	return units, nil
}

// parseOne parses one file and derives its import alias map.
func parseOne(path string) (*fileUnit, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("arch: parse %s: %w", path, err)
	}
	return &fileUnit{
		Path:    filepath.ToSlash(path),
		FSet:    fset,
		File:    f,
		Imports: importNames(f),
	}, nil
}

// importNames maps the identifier each import binds in this file to its
// import path: the explicit alias when present, else the last path
// segment; blank imports are omitted. The rules only need stdlib names
// (os, time, fmt), whose unaliased bound names are exactly those, but the
// map is built generically so aliased stdlib imports are caught too.
func importNames(f *ast.File) map[string]string {
	m := make(map[string]string, len(f.Imports))
	for _, spec := range f.Imports {
		path := unquote(spec.Path.Value)
		switch {
		case spec.Name == nil:
			m[lastSegment(path)] = path
		case spec.Name.Name == "_":
			continue
		default:
			m[spec.Name.Name] = path
		}
	}
	return m
}
