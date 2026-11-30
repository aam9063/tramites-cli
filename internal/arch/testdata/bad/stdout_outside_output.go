// Fixture: BAD case for RuleStdoutOnlyOutput — internal/cli must not write
// stdout itself: fmt.Print*, builtin println and os.Stdout all belong to
// internal/output (AGENTS.md §5.1).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import (
	"fmt"
	"os"
)

func banner(cmd *cobra.Command) {
	fmt.Println("tramites-cli")
	println("through the builtin")
	cmd.SetOut(os.Stdout)
	cmd.OutOrStdout().Write(nil)
	fmt.Fprintf(os.Stdout, "%s\n", "tramites-cli")
}
