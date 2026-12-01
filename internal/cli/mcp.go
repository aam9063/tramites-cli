package cli

import (
	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/mcp"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// NewMCPCommand builds the `mcp` command (docs/ARRANQUE.md §5.1 and §6.6): the
// MCP server over stdio, no port and no token, with the read-only registry.
//
// The streams are passed in here and nowhere else. The process's stdout belongs
// to internal/output (internal/arch rule stdout-only-output), so the server never
// reaches for it: it writes to the writer this command hands it.
func NewMCPCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "mcp",
		Short: "Serve the read-only tools over MCP (stdio)",
		Long: `Serve the local reference over the Model Context Protocol, on stdin and
stdout, with no port and no token: point a client at "tramites mcp" and it
discovers the tools by itself.

Every tool answers with the same JSON the equivalent --json command serves, and
nothing here writes: no tool files, signs or changes anything, and the snapshot
download is not exposed — it is a decision for the person, taken in the CLI.

The tools arrive with the use cases they mirror: this build serves the server
and its registry, and the business tools land as their commands do.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.`,
		Args: cobra.NoArgs,
		// The typed failures carry their own diagnostic and exit code (§6.3);
		// cobra's default echo and usage block would repeat what
		// output.Diagnostic already prints.
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if jsonMode, _ := cmd.Flags().GetBool("json"); jsonMode {
				return errs.Usage(
					"tramites mcp speaks JSON-RPC on its own stream, so --json has no meaning here.",
					"Drop --json: the protocol carries its own messages, and each tool already answers with the JSON envelope.")
			}
			reg, err := mcp.NewRegistry(mcp.RegisteredTools()...)
			if err != nil {
				return err
			}
			return mcp.Serve(cmd.Context(), cmd.InOrStdin(), output.Stdout, reg, app.ProgramVersion())
		},
	}
	return c
}
