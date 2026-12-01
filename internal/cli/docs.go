package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/aam9063/tramites-cli/internal/clispec"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// NewDocsCommand builds the `docs` command (docs/ARRANQUE.md §5.1, the
// `docs spec` row): the reference documentation this binary carries, generated
// from its own command tree instead of written by hand (AGENT-01a). The child
// `spec` serves it; nothing is computed here that clispec does not own.
func NewDocsCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "docs",
		Short: "Reference documentation generated from this binary",
		Long: `Reference documentation generated from the command tree of this binary,
not written by hand: the document describes the commands, the flags each
one accepts, which of them are required and the help text each one serves.

Because it is generated, a command that changes without the document
changing is a red gate — docs/cli-spec.md is compared against the binary.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.`,
	}
	c.AddCommand(NewDocsSpecCommand())
	return c
}

// NewDocsSpecCommand builds `docs spec`, which prints the document on stdout or,
// with --check, compares the checked-in file with it and fails with
// spec_outdated (code 8) when they disagree. The reference is text, so the
// global --json is refused with the usage error of §6.3 instead of quietly
// printing something that is not JSON (AGENT-01a).
func NewDocsSpecCommand() *cobra.Command {
	var (
		check bool
		file  string
	)
	c := &cobra.Command{
		Use:   "spec",
		Short: "Print the CLI reference document (docs/cli-spec.md) generated from this binary",
		Long: `Print the CLI reference document generated from the command tree of the
binary that runs this command, so the document can never describe a
different binary: every command, subcommand, flag, required flag, default
value and help text of the product comes out of the tree itself.

The document is canonical: the same tree prints the same bytes. Redirect it
to regenerate docs/cli-spec.md, and run tramites docs spec --check to compare
the checked-in file with the binary without rewriting it: the check reports the
first line that stops matching and fails with spec_outdated, exit code 8, so a
command that changes without the document changing turns the gate red.

It leaves out the commands and the flags the command framework adds on its
own (help, completion, -h/--help) and says so in its header: they are not
surface of this product. It carries no version and no date, so it only
changes when the commands change.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.`,
		Args: cobra.NoArgs,
		// The typed failures carry their own diagnostic and exit code (§6.3);
		// cobra's default echo and usage block would repeat what
		// output.Diagnostic already prints — the same choice the deadline,
		// calendar and data commands made.
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, _ := cmd.Flags().GetBool("json")
			if jsonMode {
				return errs.Usage(
					"docs spec writes a text document, so it has no JSON form.",
					"Drop --json: the reference is a document, and docs spec --check compares it with the file on disk.")
			}
			// cmd.Root() is the tree this command hangs from: the document
			// describes the binary that serves it.
			rendered := clispec.Render(cmd.Root())
			if !check {
				if cmd.Flags().Changed("file") {
					return errs.Usage(
						"--file only means something together with --check.",
						"Drop --file to print the document, or add --check to compare it with a file.")
				}
				return output.Page(output.Stdout, string(rendered))
			}
			return checkDocument(file, rendered)
		},
	}
	c.Flags().BoolVar(&check, "check", false, "compare the document with the file instead of printing it, and fail with spec_outdated (exit code 8) when they differ")
	c.Flags().StringVar(&file, "file", "docs/cli-spec.md", "path of the document --check compares; alone, without --check, it is a usage error")
	return c
}

// checkDocument compares the checked-in reference with the document this binary
// renders. It never writes: the check reports and the human regenerates, so a
// green gate cannot quietly rewrite the file it is supposed to be watching.
func checkDocument(path string, rendered []byte) error {
	onDisk, err := os.ReadFile(path)
	if err != nil {
		return errs.SpecOutdated(
			fmt.Sprintf("%s cannot be read, so it cannot be compared with this binary.", path),
			"Generate it with tramites docs spec > "+path+".")
	}
	if d := clispec.Compare(onDisk, rendered); d != nil {
		return errs.SpecOutdated(
			fmt.Sprintf("%s differs from this binary at line %d of %d: the file has %q, the binary prints %q.",
				path, d.Line, d.Lines, abbreviate(d.Want), abbreviate(d.Got)),
			"Regenerate it with tramites docs spec > "+path+".")
	}
	return output.Page(output.Stdout, fmt.Sprintf("%s coincide con este binario (%d líneas).\n", path, strings.Count(string(rendered), "\n")))
}

// abbreviate keeps a diagnostic on one line: the first cells of a document line
// are enough to see what drifted, and the file itself has the rest.
func abbreviate(line string) string {
	const limit = 60
	runes := []rune(line)
	if len(runes) <= limit {
		return line
	}
	return string(runes[:limit]) + "…"
}
