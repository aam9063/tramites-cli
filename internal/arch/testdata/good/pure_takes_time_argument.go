// Fixture: GOOD cases for RulePureNoHTTP, RulePureNoOS and
// RulePureNoTimeNow — internal/plazos receiving today's date as an
// argument, with no os or net/http in sight.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "time"

func compute(today time.Time) time.Time { return today.AddDate(0, 1, 0) }
