// Command tramites is the entry point of the tramites-cli binary.
//
// OPS-01 gave the skeleton its help-only root; CORE-01 wires the output
// contract: the --json flag and an error path that resolves through the
// §6.3 envelope and exit codes. Business commands still arrive command by
// command; do not add one here.
package main

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// usageHint is the hint for cobra-reported failures (unknown flags) that
// carry no typed error; error messages are English per AGENTS.md §6.4.
const usageHint = `Run "tramites --help" to see the flags.`

func main() {
	run(os.Args[1:])
}

// run executes the root command and sends any failure to output.Exit, the
// only os.Exit point of the program. Kept standalone so the exit-code
// probe in the tests can replay it in a subprocess.
func run(args []string) {
	root := newRootCommand()
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		output.Exit(classify(err), jsonRequested(args))
	}
}

// classify keeps typed failures whole and turns every other error cobra
// produced — flag parsing above all — into a usage error.
func classify(err error) errs.Error {
	var e errs.Error
	if errors.As(err, &e) {
		return e
	}
	return errs.Usage(err.Error(), usageHint)
}

// jsonRequested scans the raw command line for --json: cobra aborts flag
// parsing at the first unknown flag, so the mode that decides where the
// error envelope goes must be known before parsing. "--" ends the flag
// block, exactly as pflag treats it.
func jsonRequested(args []string) bool {
	for _, arg := range args {
		switch {
		case arg == "--json":
			return true
		case strings.HasPrefix(arg, "--json="):
			// pflag accepts the bool spellings (--json=1, --json=T, --json=true).
			// Anything it would reject is not a JSON request.
			if v, err := strconv.ParseBool(strings.TrimPrefix(arg, "--json=")); err == nil {
				return v
			}
		case arg == "--":
			return false
		}
	}
	return false
}

// newRootCommand builds the single root command. Help remains the whole
// behaviour of the skeleton: it points a real user at the three questions
// the tool will answer (what, where, when) without promising any of them
// yet. --json exists from now on so the contract flag is stable while the
// business commands land.
func newRootCommand() *cobra.Command {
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
	return c
}
