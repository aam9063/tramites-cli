package cli

import (
	"os"
	"path/filepath"

	"bytes"
	"errors"
	"github.com/aam9063/tramites-cli/internal/clispec"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/charmbracelet/x/ansi"
)

// runDocs runs the root command with output.Stdout swapped for a buffer, the
// harness the deadline and calendar tests use, so docs is exercised through the
// same tree a user gets.

func runDocs(t *testing.T, args ...string) (string, error) {
	t.Helper()
	restoreStdout := output.Stdout
	buf := &bytes.Buffer{}
	t.Setenv("NO_COLOR", "1")
	output.Stdout = buf
	t.Cleanup(func() { output.Stdout = restoreStdout })
	root := NewRootCommand()
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	err := root.Execute()
	return buf.String(), err
}

// TestDocSpecPrintsTheDocumentOfThisBinary pins the deliverable: the command
// serves the reference of the tree it hangs from, itself included, so the
// document can never describe a binary other than the one that printed it.
func TestDocSpecPrintsTheDocumentOfThisBinary(t *testing.T) {
	out, err := runDocs(t, "docs", "spec")
	if err != nil {
		t.Fatalf("docs spec: %v", err)
	}

	for _, want := range []string{
		"# Referencia de la CLI",
		"## `tramites`",
		"## `tramites calendar`",
		"## `tramites data status`",
		"## `tramites data update`",
		"## `tramites deadline`",
		"## `tramites docs`",
		"## `tramites docs spec`",
		"`--extra-inhabil strings`",
		"`--force`",
		"(obligatoria)",
		"--json",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("document is missing %q", want)
		}
	}
}

// TestDocSpecNeverExceedsTheDocumentWidth applies the width rule of §5.2 to the
// real tree: the long flag descriptions of deadline and calendar wrap instead
// of running off the page.
func TestDocSpecNeverExceedsTheDocumentWidth(t *testing.T) {
	out, err := runDocs(t, "docs", "spec")
	if err != nil {
		t.Fatalf("docs spec: %v", err)
	}
	for i, line := range strings.Split(out, "\n") {
		if w := ansi.StringWidth(line); w > 80 {
			t.Errorf("line %d is %d cells wide, over 80: %q", i+1, w, line)
		}
	}
}

// TestDocSpecLeavesCobrasOwnCommandsOut pins the exclusion on the real tree,
// where help and completion are registered by the framework: the document names
// them as excluded and never gives them a section of their own.
func TestDocSpecLeavesCobrasOwnCommandsOut(t *testing.T) {
	out, err := runDocs(t, "docs", "spec")
	if err != nil {
		t.Fatalf("docs spec: %v", err)
	}
	for _, gone := range []string{"## `tramites help`", "## `tramites completion`"} {
		if strings.Contains(out, gone) {
			t.Errorf("document has a section for the framework command %q", gone)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "- ") && strings.Contains(line, "--help") {
			t.Errorf("document lists the framework's help flag: %q", line)
		}
	}
}

// TestDocSpecRefusesJSONAndSaysWhy keeps the promise of the global flag honest:
// the command has no machine form, so --json answers with the usage error of
// §6.3 instead of printing a document that is not JSON.
func TestDocSpecRefusesJSONAndSaysWhy(t *testing.T) {
	out, err := runDocs(t, "docs", "spec", "--json")
	if err == nil {
		t.Fatalf("docs spec --json must fail, got stdout:\n%s", out)
	}
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("want a typed error, got %T: %v", err, err)
	}
	if typed.Type != errs.TypeUsage {
		t.Errorf("want type %q, got %q", errs.TypeUsage, typed.Type)
	}
	if typed.Hint == "" {
		t.Error("the refusal needs a hint: the user has to know to drop --json")
	}
	if out != "" {
		t.Errorf("refusing --json still wrote to stdout: %q", out)
	}
}

// writeDoc renders the document of this tree into a temporary file, which is
// the state a repository is supposed to be in.
func writeDoc(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cli-spec.md")
	if err := os.WriteFile(path, clispec.Render(NewRootCommand()), 0o600); err != nil {
		t.Fatalf("writing the document: %v", err)
	}
	return path
}

// TestDocSpecCheckPassesOnTheDocumentOfThisBinary pins the green path: the file
// the binary just generated is in agreement, and the command says so on stdout.
func TestDocSpecCheckPassesOnTheDocumentOfThisBinary(t *testing.T) {
	out, err := runDocs(t, "docs", "spec", "--check", "--file", writeDoc(t))
	if err != nil {
		t.Fatalf("docs spec --check on a freshly generated file: %v", err)
	}
	if !strings.Contains(out, "coincide") {
		t.Errorf("the agreement is silent, so nothing tells the user it was checked: %q", out)
	}
}

// TestDocSpecCheckFailsOnADriftedDocument pins the gate's whole point: one
// changed line turns into the spec_outdated failure, code 8, with the line and
// the way out, and nothing on stdout.
func TestDocSpecCheckFailsOnADriftedDocument(t *testing.T) {
	path := writeDoc(t)
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the document: %v", err)
	}
	drifted := strings.Replace(string(doc), "## `tramites deadline`", "## `tramites deadline` (renamed)", 1)
	if err := os.WriteFile(path, []byte(drifted), 0o600); err != nil {
		t.Fatalf("drifting the document: %v", err)
	}

	out, err := runDocs(t, "docs", "spec", "--check", "--file", path)
	if err == nil {
		t.Fatal("a drifted document must fail the check")
	}
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("want a typed error, got %T: %v", err, err)
	}
	if typed.Type != errs.TypeSpecOutdated || typed.ExitCode != errs.ExitSpecOutdated {
		t.Errorf("want %q/%d, got %q/%d", errs.TypeSpecOutdated, errs.ExitSpecOutdated, typed.Type, typed.ExitCode)
	}
	if !strings.Contains(typed.Message, "line ") {
		t.Errorf("the failure does not name the line: %q", typed.Message)
	}
	if !strings.Contains(typed.Hint, "docs spec") {
		t.Errorf("the hint does not say how to regenerate: %q", typed.Hint)
	}
	if out != "" {
		t.Errorf("a failed check still wrote to stdout: %q", out)
	}
}

// TestDocSpecCheckFailsOnAMissingDocument pins the other half of the same
// failure: nothing to compare is not agreement.
func TestDocSpecCheckFailsOnAMissingDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.md")

	_, err := runDocs(t, "docs", "spec", "--check", "--file", path)
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("want a typed error, got %T: %v", err, err)
	}
	if typed.Type != errs.TypeSpecOutdated {
		t.Errorf("want %q, got %q", errs.TypeSpecOutdated, typed.Type)
	}
}

// TestDocSpecRejectsFileWithoutCheck keeps flags honest: --file only means
// something to --check, so using it alone is refused instead of ignored.
func TestDocSpecRejectsFileWithoutCheck(t *testing.T) {
	_, err := runDocs(t, "docs", "spec", "--file", "docs/cli-spec.md")
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("want a typed error, got %T: %v", err, err)
	}
	if typed.Type != errs.TypeUsage {
		t.Errorf("want %q, got %q", errs.TypeUsage, typed.Type)
	}
}

// TestDocSpecMatchesRepositoryDoc is the gate step: the document committed at
// docs/cli-spec.md is the one this binary renders. A command that changes without
// the document changing fails here, which is the whole point of generating it.
func TestDocSpecMatchesRepositoryDoc(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "cli-spec.md")
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v (generate it with: tramites docs spec > docs/cli-spec.md)", path, err)
	}
	if d := clispec.Compare(onDisk, clispec.Render(NewRootCommand())); d != nil {
		t.Fatalf("docs/cli-spec.md is stale at line %d of %d: the file has %q, the binary prints %q\nregenerate it with: tramites docs spec > docs/cli-spec.md",
			d.Line, d.Lines, d.Want, d.Got)
	}
}
