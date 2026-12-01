// Fixture: BAD case for RulePureNoTimeNow with an aliased import — the
// analyser must not be fooled by `import wallclock "time"`.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import wallclock "time"

func now() wallclock.Time { return wallclock.Now() }
