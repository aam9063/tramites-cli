package source

// Tests of the courteous download (SRC-02b, T1) — without a live socket:
// the transport is a stub RoundTripper, so no test touches the network
// and none sits on loopback. The importers are tested one level up with
// a fake Fetcher; these tests pin the HTTP behavior that sits behind the
// Fetcher.

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
)

// tripperStub answers every request with one canned response and records
// the requests it saw, with the instant of each one, so the pacing test
// can watch the gaps.
type tripperStub struct {
	mu    sync.Mutex
	body  string
	code  int         // HTTP status answered; 0 becomes 200
	err   error       // transport failure instead of an answer
	after []time.Time // instant of every RoundTrip call
	seen  []*http.Request
}

func (t *tripperStub) RoundTrip(req *http.Request) (*http.Response, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.after = append(t.after, time.Now())
	t.seen = append(t.seen, req)
	if t.err != nil {
		return nil, t.err
	}
	code := t.code
	if code == 0 {
		code = http.StatusOK
	}
	return &http.Response{
		StatusCode: code,
		Body:       io.NopCloser(strings.NewReader(t.body)),
		Header:     make(http.Header),
	}, nil
}

func (t *tripperStub) calls() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.seen)
}

func newTestFetcher(trip *tripperStub) *HTTPFetcher {
	f := NewHTTPFetcher("0.0.0-test")
	f.tripper = trip
	return f
}

func TestUserAgentIsHonest(t *testing.T) {
	// §2.5: tramites-cli/<versión> (+URL del repo).
	want := "tramites-cli/0.0.0-test (+https://github.com/aam9063/tramites-cli)"
	if got := UserAgent("0.0.0-test"); got != want {
		t.Fatalf("UserAgent = %q, want %q", got, want)
	}
}

func TestHTTPFetcherSendsTheHonestUserAgentAndReturnsTheBody(t *testing.T) {
	trip := &tripperStub{body: "spreadsheet bytes"}
	f := newTestFetcher(trip)
	f.interval = 0

	data, err := f.Fetch("https://example.invalid/dir3/sheet.xlsx")
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if string(data) != "spreadsheet bytes" {
		t.Fatalf("Fetch body = %q, want the canned bytes", data)
	}
	if trip.calls() != 1 {
		t.Fatalf("RoundTrip calls = %d, want 1", trip.calls())
	}
	if got := trip.seen[0].Header.Get("User-Agent"); got != UserAgent("0.0.0-test") {
		t.Fatalf("User-Agent header = %q, want %q", got, UserAgent("0.0.0-test"))
	}
}

func TestHTTPFetcherMapsRefusalsToTypedFailures(t *testing.T) {
	for _, tc := range []struct {
		code int
		typ  string
	}{
		{http.StatusTooManyRequests, errs.TypeRateLimited},
		{http.StatusForbidden, errs.TypeBlocked},
		{http.StatusUnauthorized, errs.TypeBlocked},
		{http.StatusNotFound, errs.TypeSourceChanged}, // docs/fuentes.md: a broken link is a shape change, not an outage
		{http.StatusInternalServerError, errs.TypeUpstreamUnavailable},
	} {
		f := newTestFetcher(&tripperStub{code: tc.code})
		_, err := f.Fetch("https://example.invalid/x")
		var typed errs.Error
		if !errors.As(err, &typed) {
			t.Fatalf("status %d: error %v (%T) is not a typed errs.Error", tc.code, err, err)
		}
		if typed.Type != tc.typ {
			t.Fatalf("status %d: type = %q, want %q", tc.code, typed.Type, tc.typ)
		}
	}
}

// timeoutErr is a transport failure that says "the other side never
// answered in time" without a socket: the shape http.Client.Timeout
// surfaces.
type timeoutErr struct{}

func (timeoutErr) Error() string   { return "context deadline exceeded" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

func TestHTTPFetcherDistinguishesTimeoutFromNoConnection(t *testing.T) {
	f := newTestFetcher(&tripperStub{err: timeoutErr{}})
	_, err := f.Fetch("https://example.invalid/x")
	var typed errs.Error
	if !errors.As(err, &typed) || typed.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("timeout error = %v, want %q", err, errs.TypeUpstreamUnavailable)
	}

	f = newTestFetcher(&tripperStub{err: errors.New("cannot reach the source")})
	_, err = f.Fetch("https://example.invalid/x")
	if !errors.As(err, &typed) || typed.Type != errs.TypeNetwork {
		t.Fatalf("network error = %v, want %q", err, errs.TypeNetwork)
	}
}

func TestHTTPFetcherKeepsOneRequestBetweenTheGaps(t *testing.T) {
	// §2.5: one request at a time, never overlapping. The stub answers
	// instantly, so the only delay between two calls is the fetcher's own
	// politeness interval.
	trip := &tripperStub{body: "x"}
	f := newTestFetcher(trip)
	f.interval = 30 * time.Millisecond

	if _, err := f.Fetch("https://example.invalid/a"); err != nil {
		t.Fatalf("first Fetch: %v", err)
	}
	if _, err := f.Fetch("https://example.invalid/b"); err != nil {
		t.Fatalf("second Fetch: %v", err)
	}
	trip.mu.Lock()
	defer trip.mu.Unlock()
	if len(trip.after) != 2 {
		t.Fatalf("RoundTrip calls = %d, want 2", len(trip.after))
	}
	gap := trip.after[1].Sub(trip.after[0])
	if gap < f.interval {
		t.Fatalf("second request started %v after the first, want at least the %v interval", gap, f.interval)
	}
}

func TestClassifyHTTPStatusIsTotal(t *testing.T) {
	// The mapping of every realistic status is decided in one place so a
	// source answer cannot fall through the cracks into a success.
	ok := []int{200, 204, 299}
	for _, c := range ok {
		if err := classifyHTTPStatus("u", c); err != nil {
			t.Fatalf("status %d: unexpected error %v", c, err)
		}
	}
	for _, tc := range []struct {
		code int
		typ  string
	}{
		{http.StatusTooManyRequests, errs.TypeRateLimited},
		{http.StatusForbidden, errs.TypeBlocked},
		{http.StatusUnauthorized, errs.TypeBlocked},
		{http.StatusNotFound, errs.TypeSourceChanged}, // docs/fuentes.md: a broken link is a shape change, not an outage
		{http.StatusServiceUnavailable, errs.TypeUpstreamUnavailable},
	} {
		err := classifyHTTPStatus("u", tc.code)
		var typed errs.Error
		if !errors.As(err, &typed) || typed.Type != tc.typ {
			t.Fatalf("status %d: error = %v, want type %q", tc.code, err, tc.typ)
		}
	}
}
