// Fixture: BAD case for RulePureNoTimeNow — internal/model is pure: no
// time.Now call; today's date enters as an argument.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "time"

func now() time.Time { return time.Now() }
