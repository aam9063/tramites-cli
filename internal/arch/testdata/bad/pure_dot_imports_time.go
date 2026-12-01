// Fixture: BAD case for RulePureNoTimeNow via a dot import — a dot-imported
// time makes bare Now() calls; the analyser must flag the import itself.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import . "time"

func now() Time { return Now() }
