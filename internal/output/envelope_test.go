package output

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
)

// goldenDir is the golden file store for the JSON wire contract at the
// repository root.
const goldenDir = "../../testdata/render"

// mustGolden returns the exact bytes of a golden file, failing the test
// when it cannot be read: validation against the real output starts there.
func mustGolden(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(goldenDir, name))
	if err != nil {
		t.Fatalf("read golden %s: %v", name, err)
	}
	return string(raw)
}

// mustRenderEnvelope renders one success envelope to bytes, failing on the
// write error (a render that fails is nothing to compare).
func mustRenderEnvelope(t *testing.T, env model.Envelope) string {
	t.Helper()
	var b bytes.Buffer
	if err := Envelope(&b, env); err != nil {
		t.Fatalf("Envelope: %v", err)
	}
	return b.String()
}

// mustRenderError renders one error envelope to bytes.
func mustRenderError(t *testing.T, e errs.Error) string {
	t.Helper()
	var b bytes.Buffer
	if err := ErrorEnvelope(&b, e); err != nil {
		t.Fatalf("ErrorEnvelope: %v", err)
	}
	return b.String()
}

// TestEnvelopeGolden pins the exact wire form of the empty success envelope
// against the golden file (§6.1: one value, frames and provenance only until
// a business command adds data). The golden is compact while the §6.3 example
// is spaced, so this pins value and key order, not the byte layout of the doc.
func TestEnvelopeGolden(t *testing.T) {
	got := mustRenderEnvelope(t, model.Envelope{})
	if want := mustGolden(t, "envelope-empty.json"); got != want {
		t.Errorf("empty envelope wire form differs from golden:\n got:  %s\nwant:  %s", got, want)
	}
}

// TestErrorGoldenCalendarMissing pins the §6.3 example byte for byte: the
// message and hint are the binary's own literals, captured on 2026-12-02 with
// `tramites deadline --from 2028-01-10 --amount 5 --unit business_days
// --scope region:AN --json`, next to the golden the manual quotes.
func TestErrorGoldenCalendarMissing(t *testing.T) {
	e := errs.CalendarMissing(
		"no non-working-day calendar is transcribed for 2028 in region:AN, so the engine cannot say whether 2028-01-11 is working",
		"The result is never guessed: no deadline is computed without the official calendar. Query a scope and a period the transcribed calendars cover, or wait for the calendar to be published and transcribed.")
	got := mustRenderError(t, e)
	if want := mustGolden(t, "error-calendar-missing.json"); got != want {
		t.Errorf("calendar_missing envelope differs from golden:\n got:  %s\nwant:  %s", got, want)
	}
}

// TestEnvelopeIsExactlyOneJSONValue pins the "one value" clause of §6.1:
// after the envelope there is nothing but EOF, so anything appended
// downstream must break this test instead of corrupting it.
func TestEnvelopeIsExactlyOneJSONValue(t *testing.T) {
	assertOneJSONValue(t, mustRenderEnvelope(t, model.Envelope{}))
	assertOneJSONValue(t, mustRenderError(t, errs.Usage("bad flag", "see --help")))
}
func assertOneJSONValue(t *testing.T, stream string) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stream))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("first value: %v (stream: %q)", err, stream)
	}
	if err := dec.Decode(&v); err == nil {
		t.Fatalf("stream carried a second JSON value: %q", stream)
	} else if err.Error() != "EOF" {
		t.Fatalf("stream is not one clean value (%v): %q", err, stream)
	}
}

// TestEnvelopeStampsSchemaVersionNotAffiliatedAndArrays pins the
// invariants output owns: no caller can print a wrong schema_version, a
// missing disclosure, or JSON null where §6.1 promises sources[] and
// warnings[]. A populated envelope keeps its values untouched.
func TestEnvelopeStampsSchemaVersionNotAffiliatedAndArrays(t *testing.T) {
	empty := mustRenderEnvelope(t, model.Envelope{
		SchemaVersion: 99,
		Meta:          model.Meta{NotAffiliated: false},
		Sources:       nil,
		Warnings:      nil,
	})
	if !strings.Contains(empty, `"schema_version":2`) {
		t.Errorf("schema_version not stamped: %s", empty)
	}
	if !strings.Contains(empty, `"not_affiliated":true`) {
		t.Errorf("not_affiliated not stamped: %s", empty)
	}
	if strings.Contains(empty, "null") {
		t.Errorf("nil arrays rendered as null: %s", empty)
	}

	populated := mustRenderEnvelope(t, model.Envelope{
		Meta: model.Meta{DataAsOf: "2027-01-15"},
		Sources: []model.Source{{
			Name:        "SIA",
			URL:         "https://www.administracionelectronica.gob.es/paetime",
			Citation:    "SIA, PAe, descarga 2027-01-15",
			RetrievedAt: "2027-01-15T06:00:00+01:00",
			UpdatedAt:   "2027-01-14T00:00:00+01:00",
		}},
		Warnings: []model.Warning{{Code: "stale_snapshot", Message: "snapshot older than 30 days", Hint: "tramites data update"}},
	})
	for _, want := range []string{
		`"data_as_of":"2027-01-15"`,
		`"name":"SIA"`,
		`"retrieved_at":"2027-01-15T06:00:00+01:00"`,
		`"code":"stale_snapshot"`,
	} {
		if !strings.Contains(populated, want) {
			t.Errorf("populated envelope lost %s: %s", want, populated)
		}
	}
}

// TestFailWritesErrorEnvelopeToStdoutOnly pins the JSON failure mode:
// exactly one error envelope on stdout, nothing on stderr.
func TestFailWritesErrorEnvelopeToStdoutOnly(t *testing.T) {
	var stdout, stderr bytes.Buffer
	e := errs.CalendarMissing("no calendar", "wait for transcription")
	if code := fail(&stdout, &stderr, e, true); code != errs.ExitNotFound {
		t.Errorf("fail code = %d, want %d", code, errs.ExitNotFound)
	}
	assertOneJSONValue(t, stdout.String())
	if stderr.Len() != 0 {
		t.Errorf("stderr must stay empty in JSON mode, got: %q", stderr.String())
	}
}

// TestFailWritesDiagnosticToStderrNeverToStdout pins the text failure
// mode: a readable diagnostic on stderr, stdout untouched.
func TestFailWritesDiagnosticToStderrNeverToStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	e := errs.CalendarMissing("no calendar", "wait for transcription")
	if code := fail(&stdout, &stderr, e, false); code != errs.ExitNotFound {
		t.Errorf("fail code = %d, want %d", code, errs.ExitNotFound)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout must stay empty in text mode, got: %q", stdout.String())
	}
	for _, want := range []string{"error: calendar_missing: no calendar\n", "hint: wait for transcription\n"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr diagnostic missing %q, got: %q", want, stderr.String())
		}
	}
}

// TestExitCodeResolvesEachDocumentedCode pins the §6.3 resolution at its
// single decision point: nil is success, one typed error per documented
// code resolves to its code, and an untyped error is internal.
func TestExitCodeResolvesEachDocumentedCode(t *testing.T) {
	if got := ExitCode(nil); got != errs.ExitSuccess {
		t.Errorf("ExitCode(nil) = %d, want 0", got)
	}
	tests := []struct {
		e    errs.Error
		want int
	}{
		{errs.Internal("m", "h"), errs.ExitInternal},
		{errs.Usage("m", "h"), errs.ExitUsage},
		{errs.CalendarMissing("m", "h"), errs.ExitNotFound},
		{errs.RateLimited("m", "h"), errs.ExitUpstream},
		{errs.Network("m", "h"), errs.ExitNetwork},
		{errs.SourceChanged("m", "h"), errs.ExitSourceChanged},
		{errs.Interrupted("m", "h"), errs.ExitInterrupted},
	}
	for _, tt := range tests {
		if got := ExitCode(tt.e); got != tt.want {
			t.Errorf("ExitCode(%s) = %d, want %d", tt.e.Type, got, tt.want)
		}
	}
	if got := ExitCode(errUnknown{}); got != errs.ExitInternal {
		t.Errorf("ExitCode(untyped) = %d, want %d", got, errs.ExitInternal)
	}
}

type errUnknown struct{}

func (errUnknown) Error() string { return "untyped failure" }

// TestErrorEnvelopeKeyOrder pins the wire key order of the §6.3 example:
// type, message, exit_code, hint. Order is part of the contract for every
// program that pipes the envelope through line tools.
func TestErrorEnvelopeKeyOrder(t *testing.T) {
	assertErrorKeyOrder(t, mustRenderError(t, errs.Usage("bad flag", "see --help")))
}

// assertErrorKeyOrder walks the JSON tokens of one error envelope and
// checks the four error keys appear in the §6.3 order.
func assertErrorKeyOrder(t *testing.T, stream string) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stream))
	for i := 0; i < 3; i++ { // the two opening braces and the "error" key
		if _, err := dec.Token(); err != nil {
			t.Fatalf("prefix token %d: %v (stream %q)", i, err, stream)
		}
	}
	want := []string{"type", "message", "exit_code", "hint"}
	for i := 0; i < len(want); i++ {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("key %d: %v (stream %q)", i, err, stream)
		}
		got, isString := tok.(string)
		if !isString || got != want[i] {
			t.Fatalf("key #%d = %v, want %q (stream %q)", i+1, tok, want[i], stream)
		}
		if _, err := dec.Token(); err != nil { // the key's value
			t.Fatalf("value after %q: %v (stream %q)", want[i], err, stream)
		}
	}
}
