// Fixture: BAD case for RulePureNoHTTP — internal/calendar is pure: no
// net/http import (data arrives through internal/source).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "net/http"

func probe() *http.Client { return nil }
