// Fixture: BAD case for RuleLayersThroughApp — a door layer reaching into an
// internal/source SUBPACKAGE (source/sia), not just internal/source itself.
// This is the case the first version of the rule missed; it stays here so the
// prefix reach cannot silently regress.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "internal/source/sia"

func pull(c *sia.Client) { _ = c }
