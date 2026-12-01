package clispec

import (
	"io"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
)

// sampleTree is the fixture every rule is pinned against: a root with a
// persistent flag, a leaf with required and optional flags, and a parent
// with one child, which is the shape the real tree has today.
func sampleTree() *cobra.Command {
	root := &cobra.Command{
		Use:   "tramites",
		Short: "Local-first reference of Spanish administrative procedures",
		Long:  "Read-only by design: nothing is filed and nothing is signed.",
	}
	root.PersistentFlags().Bool("json", false, "print one JSON value instead of readable text")

	deadline := &cobra.Command{
		Use:   "deadline",
		Short: "Compute an administrative deadline",
		Long: "Compute an administrative deadline and explain every step of the count: " +
			"the rule applied, the day it starts on, every skipped day with its motive " +
			"and source, and the deadline. The result is orientative: what the " +
			"notification and the organ say prevails, and this is not legal advice.",
	}
	deadline.Flags().String("from", "", "civil date YYYY-MM-DD of the notification that starts the deadline")
	deadline.Flags().StringSlice("scope", nil, "territory or territories, comma separated")
	deadline.Flags().Bool("force", false, "ignore the once-a-day courtesy rule")
	_ = deadline.MarkFlagRequired("from")

	data := &cobra.Command{Use: "data", Short: "Download and report the local snapshot"}
	data.AddCommand(&cobra.Command{Use: "status", Short: "Report when the snapshot was taken"})

	root.AddCommand(deadline, data)
	return root
}

// section returns the part of doc that belongs to one command heading.
func section(t *testing.T, doc, heading string) string {
	t.Helper()
	at := strings.Index(doc, heading)
	if at < 0 {
		t.Fatalf("document has no %q section:\n%s", heading, doc)
	}
	rest := doc[at+len(heading):]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		return rest[:end]
	}
	return rest
}

func TestRenderDescribesEveryCommandWithItsSections(t *testing.T) {
	doc := string(Render(sampleTree()))

	for _, want := range []string{
		"# Referencia de la CLI",
		"## `tramites`",
		"## `tramites data`",
		"## `tramites data status`",
		"## `tramites deadline`",
		"**Uso**",
		"**Comandos**",
		"**Flags**",
		"**Flags globales**",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("document is missing %q", want)
		}
	}

	deadline := section(t, doc, "## `tramites deadline`")
	if !strings.Contains(deadline, "`--from string` (obligatoria)") {
		t.Errorf("required flag is not marked as such:\n%s", deadline)
	}
	if !strings.Contains(deadline, "`--force`") {
		t.Errorf("bool flag is missing:\n%s", deadline)
	}
	if !strings.Contains(deadline, "`--scope strings`") {
		t.Errorf("string slice flag does not read as strings:\n%s", deadline)
	}
}

// TestRenderNeverExceedsTheDocumentWidth is the width rule of §5.2 applied to
// the document itself: cells, never bytes, and one canonical form.
func TestRenderNeverExceedsTheDocumentWidth(t *testing.T) {
	doc := string(Render(sampleTree()))

	for i, line := range strings.Split(doc, "\n") {
		if w := ansi.StringWidth(line); w > docWidth {
			t.Errorf("line %d is %d cells wide, over %d: %q", i+1, w, docWidth, line)
		}
	}
}

// TestRenderLeavesTheFrameworkSurfaceOut pins the exclusion rule: the document
// describes the product, so the commands and the flag the command framework
// adds on its own stay out, and a product command stays in.
func TestRenderLeavesTheFrameworkSurfaceOut(t *testing.T) {
	root := sampleTree()
	root.AddCommand(&cobra.Command{Use: "completion", Short: "Generate the autocompletion script"})
	root.AddCommand(&cobra.Command{Use: "help", Short: "Help about any command"})
	root.AddCommand(&cobra.Command{Use: "version", Short: "Print the version"})

	doc := string(Render(root))

	for _, gone := range []string{"`tramites completion`", "`tramites help`"} {
		if strings.Contains(doc, gone) {
			t.Errorf("framework command %s reached the document", gone)
		}
	}
	if !strings.Contains(doc, "## `tramites version`") {
		t.Errorf("a product command is missing from the document:\n%s", doc)
	}

	root = sampleTree()
	root.Commands()[0].Flags().Bool("help", false, "help for this command")
	doc = string(Render(root))
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "- ") && strings.Contains(line, "--help") {
			t.Errorf("the framework's help flag reached the document: %q", line)
		}
	}
}

// TestRenderKeepsInheritedFlagsApartFromOwnFlags proves the two flag sections
// do not merge: --json is inherited, so it belongs to the global section alone.
func TestRenderKeepsInheritedFlagsApartFromOwnFlags(t *testing.T) {
	deadline := section(t, string(Render(sampleTree())), "## `tramites deadline`")

	ownAt := strings.Index(deadline, "**Flags**")
	globalAt := strings.Index(deadline, "**Flags globales**")
	jsonAt := strings.Index(deadline, "`--json`")
	if ownAt < 0 || globalAt < 0 || jsonAt < 0 {
		t.Fatalf("deadline section is missing one of its flag blocks:\n%s", deadline)
	}
	if !(ownAt < globalAt && globalAt < jsonAt) {
		t.Errorf("--json is not under the global flags block:\n%s", deadline)
	}
	if strings.Count(deadline, "`--json`") != 1 {
		t.Errorf("--json is listed more than once:\n%s", deadline)
	}
}

// TestRenderIsDeterministic is what --check leans on: same tree, same bytes,
// whatever order the commands were registered in.
func TestRenderIsDeterministic(t *testing.T) {
	first := string(Render(sampleTree()))
	if again := string(Render(sampleTree())); again != first {
		t.Fatal("two renders of the same tree differ")
	}

	oneWay := &cobra.Command{Use: "tramites", Short: "Root"}
	oneWay.AddCommand(&cobra.Command{Use: "b", Short: "Second"})
	oneWay.AddCommand(&cobra.Command{Use: "a", Short: "First"})

	otherWay := &cobra.Command{Use: "tramites", Short: "Root"}
	otherWay.AddCommand(&cobra.Command{Use: "a", Short: "First"})
	otherWay.AddCommand(&cobra.Command{Use: "b", Short: "Second"})

	if string(Render(oneWay)) != string(Render(otherWay)) {
		t.Error("registration order changes the document")
	}
}

// TestRenderQuotesTextChangedVerbatim keeps the document a faithful quote: no
// escaping of a pipe, and a Long equal to its Short is not repeated.
func TestRenderQuotesTextChangedVerbatim(t *testing.T) {
	root := &cobra.Command{Use: "tramites", Short: "state | region", Long: "state | region"}
	doc := string(Render(root))

	if !strings.Contains(doc, "state | region") {
		t.Errorf("text is not quoted verbatim:\n%s", doc)
	}
	if got := strings.Count(doc, "state | region"); got != 1 {
		t.Errorf("Long equal to Short is printed %d times, want 1:\n%s", got, doc)
	}
}

// TestCompareIsSilentOnTheSameBytes pins the happy path of --check: the same
// document is not a difference, and it does not matter how it was produced.
func TestCompareIsSilentOnTheSameBytes(t *testing.T) {
	doc := Render(sampleTree())
	if d := Compare(doc, Render(sampleTree())); d != nil {
		t.Fatalf("identical documents reported as different: %+v", d)
	}
}

// TestCompareReportsTheFirstDifference is what the failure message leans on:
// the line where the file and the binary stop agreeing, both sides of it, and
// the size of the binary's document.
func TestCompareReportsTheFirstDifference(t *testing.T) {
	got := []byte("line one\nline two\nline three\n")
	d := Compare([]byte("line one\nline 2\nline three\n"), got)
	if d == nil {
		t.Fatal("different documents reported as equal")
	}
	if d.Line != 2 {
		t.Errorf("Line = %d, want 2", d.Line)
	}
	if d.Want != "line 2" || d.Got != "line two" {
		t.Errorf("Want = %q, Got = %q, want the file's line and the binary's", d.Want, d.Got)
	}
	if d.Lines != 3 {
		t.Errorf("Lines = %d, want 3", d.Lines)
	}
}

// TestCompareNamesTheLineWhereTheFileEnds pins the truncated file: a document
// that stops early still reports a line, never a nil difference.
func TestCompareNamesTheLineWhereTheFileEnds(t *testing.T) {
	d := Compare([]byte("line one\n"), []byte("line one\nline two\n"))
	if d == nil {
		t.Fatal("a truncated document is not equal to the whole one")
	}
	if d.Line != 2 {
		t.Errorf("Line = %d, want 2 (the first line the file lacks)", d.Line)
	}
	if d.Want != "" || d.Got != "line two" {
		t.Errorf("Want = %q, Got = %q, want the file's absence and the binary's line", d.Want, d.Got)
	}
}

// TestCompareQuotesLineByteForByte keeps the diagnostic honest: the difference
// carries the lines as they are, without wrapping or trimming.
func TestCompareQuotesLineByteForByte(t *testing.T) {
	line := "  - `--scope strings` — territorio o territorios (art. 30.6)   "
	d := Compare([]byte("otra\n"), []byte(line+"\n"))
	if d == nil || d.Got != line {
		t.Fatalf("the binary's line is not quoted byte for byte: %+v", d)
	}
}

// TestRenderDoesNotDependOnExecution pins the defect this rule fixed: cobra's
// UseLine changes once the tree has run, because only then are the persistent
// flags merged, so a document built from it would depend on who asked first.
func TestRenderDoesNotDependOnExecution(t *testing.T) {
	root := sampleTree()
	before := string(Render(root))

	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"data", "status"})
	if err := root.Execute(); err != nil {
		t.Fatalf("executing the sample tree: %v", err)
	}

	if after := string(Render(root)); after != before {
		t.Errorf("the document changed after the tree ran:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestRenderNamesShorthandFlags covers the spelling no command of this binary
// uses yet: a flag with its own shorthand reads as the user types it, before the
// long name it belongs to.
func TestRenderNamesShorthandFlags(t *testing.T) {
	root := &cobra.Command{Use: "tramites"}
	root.Flags().StringP("scope", "s", "", "territory or territories")

	doc := string(Render(root))
	if !strings.Contains(doc, "`-s, --scope string`") {
		t.Errorf("a shorthand flag is not spelled as typed:\n%s", doc)
	}
}

// TestRenderKeepsPositionalArgumentsInTheUsage pins the case no command of this
// binary has yet: a command that declares positional arguments keeps them in the
// usage line, so a future command cannot silently lose them from the document.
func TestRenderKeepsPositionalArgumentsInTheUsage(t *testing.T) {
	root := &cobra.Command{Use: "tramites"}
	root.PersistentFlags().Bool("json", false, "print one JSON value")
	root.AddCommand(&cobra.Command{Use: "office <id>", Short: "Show one office"})

	doc := string(Render(root))
	if !strings.Contains(doc, "`tramites office <id> [flags]`") {
		t.Errorf("positional arguments of a command are missing from the usage line:\n%s", doc)
	}
}
