// Fixture: BAD case for RuleLayersThroughApp — internal/mcp must consult
// through internal/app, not import internal/store directly.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "internal/store"

func list(s *store.Store) { _ = s }
