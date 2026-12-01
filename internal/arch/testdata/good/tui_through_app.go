// Fixture: GOOD cases for RuleLayersThroughApp and RuleTuiNoCli —
// internal/tui consulting through internal/app, never internal/cli.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "internal/app"

func load() { _ = app.Root }
