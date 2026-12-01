package cli

import (
	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// The `data` command group (docs/ARRANQUE.md §5.1, CMD-02a): `data
// update` downloads the official bulk data into the local snapshot;
// `data status` reports when it was taken, what it holds and how old it
// is. An English help like the sibling commands', typed failures
// classified by internal/errs (§6.3), and every behavior in
// internal/app: the commands wire flags and outputs, they compute
// nothing (T2; ARCH-01).
func NewDataCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "data",
		Short: "Download and report the local snapshot of the official bulk data (DIR3)",
		Long: `Download the official bulk data into a local snapshot and report its state:
when the snapshot was taken, what it holds and how old it is.

The download touches the source read-only and at most once a day (--force
overrules it), with the courtesy the source asks for: one file at a time,
an honest User-Agent, and no silent retries. Nothing is filed, nothing is
signed, and it is not legal advice.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	c.AddCommand(NewDataUpdateCommand())
	c.AddCommand(NewDataStatusCommand())
	return c
}

// NewDataUpdateCommand builds `data update`: the once-a-day gate of
// docs/ARRANQUE.md §2.5 overruled by --force, the atomic importer of
// internal/source behind the injected fetcher, and one typed failure
// for every way the source can refuse.
func NewDataUpdateCommand() *cobra.Command {
	var force bool
	c := &cobra.Command{
		Use:   "update",
		Short: "Download the recorded bulk distributions into the local snapshot (DIR3)",
		Long: `Download every recorded bulk distribution of DIR3 (organic units, UGEPs and
the service catalog today) into the local SQLite snapshot. The download is
courteous: one file at a time, an honest User-Agent, no silent retries.
Everything lands in one transaction, so a download that fails leaves the
previous snapshot untouched.

The snapshot is refreshed at most once a day; --force forces the download.
Run tramites data status to see when this snapshot was taken, what it
holds and how old it is.

Read-only by design: nothing is filed, nothing is signed, and it is not
legal advice.`,
		Args: cobra.NoArgs,
		// The typed failures carry their own diagnostic and exit code
		// (§6.3); cobra's default "Error:" echo and usage block would
		// repeat what output.Diagnostic already prints — the same choice
		// the deadline and calendar commands made.
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, _ := cmd.Flags().GetBool("json")
			res, err := app.DataUpdate(app.DataUpdateInput{
				Force: force,
			})
			if err != nil {
				return err // typed: output.Exit stamps the §6.3 envelope and code
			}
			if jsonMode {
				return output.Envelope(output.Stdout, res.Envelope())
			}
			return output.Page(output.Stdout, renderData(res, Mode()))
		},
	}
	c.Flags().BoolVar(&force, "force", false, "download even when the snapshot was already updated today (the courtesy rule of the source is at most one download a day between updates)")
	return c
}

// NewDataStatusCommand builds `data status`: what the local snapshot
// holds, when it was taken and how old it is, with the P-06 staleness
// warning in the output and the §6.3 data_missing exit when there is
// none.
func NewDataStatusCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "status",
		Short: "Report when the snapshot was taken, what it holds and how old it is",
		Long: `Report the state of the local snapshot: the day it was taken, the records it
holds (units, UGEPs and services of DIR3 today) and how old it is. A
snapshot more than 31 days old is warned about in the output — the
warning suggests a refresh, it never blocks a query.

Without a snapshot the command fails with data_missing (exit code 4) and
names tramites data update as the fix.`,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, _ := cmd.Flags().GetBool("json")
			res, err := app.DataStatus(app.DataStatusInput{})
			if err != nil {
				return err // typed: output.Exit stamps the §6.3 envelope and code
			}
			if jsonMode {
				return output.Envelope(output.Stdout, res.Envelope())
			}
			return output.Page(output.Stdout, renderData(res, Mode()))
		},
	}
	return c
}
