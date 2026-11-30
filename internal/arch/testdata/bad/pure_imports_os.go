// Fixture: BAD case for RulePureNoOS — internal/plazos is pure: no os
// import (today's data enters as arguments).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "os"

func env() string { return os.Getenv("TRAMITES_DATA") }
