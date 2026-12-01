// Fixture: BAD case for RuleTuiNoCli — internal/tui must not import
// internal/cli (docs/ARRANQUE.md §8.2).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "internal/cli"

func route() { _ = cli.Root }
