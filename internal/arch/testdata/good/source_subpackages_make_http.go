// Fixture: GOOD case for RuleHTTPOnlyInSource — the rule allows any package
// under internal/source, including its subpackages, to speak HTTP.
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "net/http"

func fetch(c *http.Client) { _ = c }
