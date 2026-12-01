package clispec

import (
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
