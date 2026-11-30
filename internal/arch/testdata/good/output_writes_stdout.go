// Fixture: GOOD case for RuleStdoutOnlyOutput — internal/output owns
// stdout: fmt.Print*, builtin println and os.Stdout are all fine here
// (AGENTS.md §5.1).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import (
	"fmt"
	"os"
)

func banner() {
	fmt.Println("tramites-cli")
	println("through the builtin")
	_ = os.Stdout
}
