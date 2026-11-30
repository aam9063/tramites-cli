// Fixture: BAD case for RuleHTTPOnlyInSource — a plain package must not
// import net/http; only internal/source/... may (docs/ARRANQUE.md §8.2).
// testdata is ignored by the go tool: parsed as source, never compiled.
package fixture

import "net/http"

func fetch(url string) (*http.Response, error) {
	return http.Get(url)
}
