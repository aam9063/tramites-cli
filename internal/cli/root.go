package cli

import (
	"github.com/spf13/cobra"
)

// NewRootCommand builds the command tree of the tramites binary and
// registers every business command on it (docs/ARRANQUE.md §5.1). The
// entry point keeps no command wiring of its own: cmd/tramites calls this
// and owns only the run loop, the --json mode scan and the exit path.
// Help remains the root's default behaviour, and --json is stable here so
// the contract flag reaches every command.
func NewRootCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "tramites",
		Short: "Spanish administrative procedures (SIA/DIR3) and deadline calculator, local-first",
		Long: `tramites-cli answers three questions about Spanish administrative
procedures, from local official data:

  what   Which procedure it is (official SIA catalog).
  where  Where it is filed (offices and units of DIR3).
  when   When its deadline expires (computing against official
         non-business-day calendars, explained step by step).

Read-only by design: nothing is filed, nothing is signed. It is an independent
project, not affiliated with any public administration, and it is not legal
advice.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	c.PersistentFlags().Bool("json", false, "print one JSON value (success or error envelope) instead of readable text")
	c.AddCommand(NewDeadlineCommand())
	c.AddCommand(NewCalendarCommand())
	c.AddCommand(NewDataCommand())
	c.AddCommand(NewUnitCommand())
	c.AddCommand(NewDocsCommand())
	c.AddCommand(NewMCPCommand())
	return c
}
