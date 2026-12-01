// Fixture: GOOD case for RuleHTTPOnlyInSource — internal/source may import
// net/http (docs/ARRANQUE.md §8.2).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "net/http"

func client() *http.Client { return nil }
