package cli

import (
	"bytes"
	"errors"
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
