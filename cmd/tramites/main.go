// Command tramites is the entry point of the tramites-cli binary.
//
// The root command and every business command live in internal/cli (the
// cobra layer of docs/ARRANQUE.md §8.2); this file owns only the run loop,
// the --json mode scan and the error path that resolves through the §6.3
// envelope and exit codes (CORE-01).
package main

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/term"

	"github.com/aam9063/tramites-cli/internal/cli"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/aam9063/tramites-cli/internal/tui"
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
//
// The TTY gate of §5.4 also lives here, not in internal/tui: the shell
// opens only with stdin and stdout on a terminal, and internal/tui
// receives its streams instead of detecting them. A pipe, CI or an agent
// keeps the help of today, as it printed it before the TUI existed.
func run(args []string) {
	if opensShell(args, inIsTTY(), outIsTTY()) {
		if err := tui.Run(os.Stdin, output.Stdout); err != nil {
			output.Exit(errs.Internal(err.Error(), "Retry in a real terminal, or use the subcommands."), jsonRequested(args))
		}
		return
	}
	root := cli.NewRootCommand()
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		output.Exit(classify(err), jsonRequested(args))
	}
}

// opensShell is the TTY decision, pure for the tests: the interactive shell
// takes over only with no arguments and both streams on a terminal.
func opensShell(args []string, inTTY, outTTY bool) bool {
	return len(args) == 0 && inTTY && outTTY
}

// inIsTTY answers whether stdin is a terminal.
func inIsTTY() bool {
	return term.IsTerminal(os.Stdin.Fd())
}

// outIsTTY answers whether stdout is a terminal, taken from the one
// reference the rule "stdout only from internal/output" allows.
func outIsTTY() bool {
	if f, ok := output.Stdout.(*os.File); ok {
		return term.IsTerminal(f.Fd())
	}
	return false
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

// The root command itself lives in internal/cli (the cobra layer):
// cmd/tramites owns only the run loop, the --json mode scan and output.Exit.
