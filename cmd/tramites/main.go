// Command tramites is the entry point of the tramites-cli binary.
//
// OPS-01 skeleton: the only behaviour of the root command is printing its
// help. The rest of the CLI contract (commands, flags, output, exit codes)
// is owned by CORE-01 and arrives command by command; do not extend this
// file until then.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

// newRootCommand builds the single root command. Help is the whole behaviour
// of the skeleton: it points a real user at the three questions the tool will
// answer (what, where, when) without promising any of them yet.
func newRootCommand() *cobra.Command {
	return &cobra.Command{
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
}
