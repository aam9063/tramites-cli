// Fixture: BAD case for RuleStdoutOnlyOutput via a dot import — a
// dot-imported fmt lets bare Println() calls write stdout; the analyser
// must flag the import itself. Also proves the bare os.Stdout reference
// (Stdout identifier) is caught when os is dot-imported.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import (
	. "fmt"
	. "os"
)

func banner() {
	Println("tramites-cli")
	_ = Stdout
}
