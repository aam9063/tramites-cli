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

	"github.com/aam9063/tramites-cli/internal/cli"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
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
	root := cli.NewRootCommand()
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

// The root command itself lives in internal/cli (the cobra layer):
// cmd/tramites owns only the run loop, the --json mode scan and output.Exit.
