package source

// The courteous download behind every importer (SRC-02b, T1). The
// Fetcher interface is the only seam the importers see: a URL comes in,
// the file's bytes come out, or a typed failure does — so every test
// feeds bytes in and no test needs a socket. The single HTTP
// implementation carries the courtesy of docs/ARRANQUE.md §2.5: one
// request at a time with a minimum gap between them, an honest
// User-Agent, no silent retries, and a hard timeout, because the spike
// saw a ficha request hang unanswered for 55 seconds (docs/fuentes.md#dir3,
// "Conducta de la descarga").

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/source/dir3"
)

// Download is the seam the importers consume: one URL in, the file bytes
// or a typed error out.
type Fetcher interface {
	Fetch(url string) ([]byte, error)
}

// defaultRequestTimeout is the hard timeout of one request: on a source
// that already hung a request past 55 seconds, an unbounded wait would
// hang the update forever. No silent retry follows a failure — a retry
// loop against a source under load is the opposite of §2.5.
const defaultRequestTimeout = 5 * time.Minute

// defaultRequestInterval is the minimum gap between two requests of the
// same client: one request at a time, À la §2.5's polite one-per-second
// for the SIA pages, and comfortably below the minute the DIR3 spike
// aimed at, which the caller can raise through Interval.
const defaultRequestInterval = time.Second

// UserAgent builds the honest identification of §2.5:
// tramites-cli/<versión> (+URL del repo).
func UserAgent(version string) string {
	return "tramites-cli/" + version + " (+" + dir3.RepoURL + ")"
}

// HTTPFetcher is the real Fetcher: shared requests with the courtesy
// rules applied to every one of them. It is safe for concurrent use —
// which the importers never exercise: they fetch one file after another.
type HTTPFetcher struct {
	// userAgent fills the header of every request, verbatim.
	userAgent string
	// interval is the enforced minimum gap between two requests.
	interval time.Duration
	// timeout bounds a single request, headers to last byte.
	timeout time.Duration
	// tripper, when set, replaces the transport: the tests plug in a
	// stub and no socket involved.
	tripper http.RoundTripper

	mu        sync.Mutex
	lastReady time.Time // instant after the last finished request
}

// NewHTTPFetcher builds the shared client for one program run.
func NewHTTPFetcher(version string) *HTTPFetcher {
	return &HTTPFetcher{
		userAgent: UserAgent(version),
		interval:  defaultRequestInterval,
		timeout:   defaultRequestTimeout,
	}
}

// Fetch downloads one file. Any failure is a typed errs.Error: the §2.5
// refusals (429 → rate_limited, 403 or a challenge-ish 401 → blocked),
// a silence past the timeout → upstream_unavailable, a connect or
// transport failure → network, any other status → upstream_unavailable.
func (h *HTTPFetcher) Fetch(url string) ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	client := &http.Client{Timeout: h.timeout, Transport: h.tripper}
	if !h.lastReady.IsZero() {
		// Hold the next request until the gap is really one interval —
		// measured from the END of the previous one, which is the
		// courteous reading of one request at a time.
		if remaining := h.interval - time.Since(h.lastReady); remaining > 0 {
			time.Sleep(remaining)
		}
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, errs.Network(fmt.Sprintf("cannot prepare the request to %s: %v", url, err),
			"check the URL of the source")
	}
	req.Header.Set("User-Agent", h.userAgent)

	resp, err := client.Do(req)
	h.lastReady = time.Now()
	if err != nil {
		return nil, classifyTransportFailure(url, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if err := classifyHTTPStatus(url, resp.StatusCode); err != nil {
		// An answer the courtesy rules reject is not read further: a 429,
		// 403 or challenge page is answered by stopping, not by draining.
		return nil, err
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, upstreamUnavailable(url, fmt.Errorf("the answer was cut short after %d bytes: %v", len(data), err))
	}
	return data, nil
}

// classifyHTTPStatus maps a status the client received onto the typed
// failures of §6.3: 429 → rate_limited, 401/403 → blocked (a bot
// challenge arrives as one of these two), anything else outside the
// 2xx family → upstream_unavailable. It is a pure function so the table
// is testable without a socket.
func classifyHTTPStatus(url string, status int) error {
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == http.StatusTooManyRequests:
		return errs.RateLimited(
			fmt.Sprintf("%s answered 429 (too many requests)", url),
			"stop updating this run; come back later, never in a retry loop")
	case status == http.StatusForbidden || status == http.StatusUnauthorized:
		return errs.Blocked(
			fmt.Sprintf("%s answered %d (refused outright)", url, status),
			"the source refuses the client; stop updating this run and do not retry")
	case status == http.StatusNotFound:
		// docs/fuentes.md records the rule: a broken link is a shape change of
		// the source, not a passing outage, and it must not be retried forever
		// as if the portal would come back.
		return errs.SourceChanged(
			fmt.Sprintf("%s answered 404 (the distribution is gone or moved)", url),
			fmt.Sprintf("file the source change: %s/issues/new?title=source_changed%%20(DIR3)", dir3.RepoURL))
	default:
		return upstreamUnavailable(url, fmt.Errorf("answered HTTP %d", status))
	}
}

// classifyTransportFailure sorts a client.Do failure: a source that took
// too long is upstream_unavailable, any other transport failure is
// network.
func classifyTransportFailure(url string, err error) error {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return upstreamUnavailable(url, fmt.Errorf("did not answer within the %s timeout", timeoutString(err)))
	}
	return errs.Network(fmt.Sprintf("cannot reach %s: %v", url, reason(err)),
		"check the connection and run the update again later")
}

func upstreamUnavailable(url string, cause error) error {
	return errs.UpstreamUnavailable(fmt.Sprintf("%s failed: %v", url, cause),
		"the public source is unavailable; try the update later")
}

func timeoutString(err error) string {
	var netErr net.Error
	if errors.As(err, &netErr) {
		// The message carries the configured duration the net/url error
		// embeds; keep it verbatim so the report says what waited.
		return err.Error()
	}
	return err.Error()
}

func reason(err error) string {
	return err.Error()
}
