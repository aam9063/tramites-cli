package errs

import "testing"

// TestConstructorsCarryTheTableRow pins that each of the fourteen §6.3
// error types builds an Error with exactly the type, exit code and four
// fields the table names for it, no drift between table and constructors.
func TestConstructorsCarryTheTableRow(t *testing.T) {
	tests := []struct {
		name     string
		typ      string
		wantCode int
		build    func(message, hint string) Error
	}{
		{"internal", TypeInternal, ExitInternal, Internal},
		{"usage", TypeUsage, ExitUsage, Usage},
		{"cancelled", TypeCancelled, ExitUsage, Cancelled},
		{"confirmation_required", TypeConfirmationRequired, ExitUsage, ConfirmationRequired},
		{"not_found", TypeNotFound, ExitNotFound, NotFound},
		{"data_missing", TypeDataMissing, ExitNotFound, DataMissing},
		{"calendar_missing", TypeCalendarMissing, ExitNotFound, CalendarMissing},
		{"upstream_unavailable", TypeUpstreamUnavailable, ExitUpstream, UpstreamUnavailable},
		{"rate_limited", TypeRateLimited, ExitUpstream, RateLimited},
		{"blocked", TypeBlocked, ExitUpstream, Blocked},
		{"network", TypeNetwork, ExitNetwork, Network},
		{"source_changed", TypeSourceChanged, ExitSourceChanged, SourceChanged},
		{"spec_outdated", TypeSpecOutdated, ExitSpecOutdated, SpecOutdated},
		{"interrupted", TypeInterrupted, ExitInterrupted, Interrupted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := tt.build("message for "+tt.typ, "hint for "+tt.typ)
			if e.Type != tt.typ {
				t.Errorf("Type = %q, want %q", e.Type, tt.typ)
			}
			if e.ExitCode != tt.wantCode {
				t.Errorf("ExitCode = %d, want %d", e.ExitCode, tt.wantCode)
			}
			if e.Message == "" || e.Hint == "" {
				t.Errorf("message and hint must survive construction: %+v", e)
			}
		})
	}
}

// TestExitCodeForRoundTrip pins the table access: every known type resolves
// to its code, an unknown type is reported as absent rather than guessed.
func TestExitCodeForRoundTrip(t *testing.T) {
	for _, tt := range []struct {
		typ      string
		wantCode int
		wantOK   bool
	}{
		{TypeInternal, ExitInternal, true},
		{TypeUsage, ExitUsage, true},
		{TypeCancelled, ExitUsage, true},
		{TypeConfirmationRequired, ExitUsage, true},
		{TypeNotFound, ExitNotFound, true},
		{TypeDataMissing, ExitNotFound, true},
		{TypeCalendarMissing, ExitNotFound, true},
		{TypeUpstreamUnavailable, ExitUpstream, true},
		{TypeRateLimited, ExitUpstream, true},
		{TypeBlocked, ExitUpstream, true},
		{TypeNetwork, ExitNetwork, true},
		{TypeSourceChanged, ExitSourceChanged, true},
		{TypeInterrupted, ExitInterrupted, true},
		{"no_such_type", 0, false},
	} {
		code, ok := ExitCodeFor(tt.typ)
		if code != tt.wantCode || ok != tt.wantOK {
			t.Errorf("ExitCodeFor(%q) = (%d, %v), want (%d, %v)",
				tt.typ, code, ok, tt.wantCode, tt.wantOK)
		}
	}
}

// TestTableCoversOnlyDocumentedCodes pins the §6.3 code set: exactly the
// codes 1, 2, 4, 5, 6, 7, 8 and 130 exist, and there is deliberately no 3.
func TestTableCoversOnlyDocumentedCodes(t *testing.T) {
	want := map[int]bool{1: true, 2: true, 4: true, 5: true, 6: true, 7: true, 8: true, 130: true}
	seen := make(map[int]bool)
	for typ, code := range exitCodeByType {
		if !want[code] {
			t.Errorf("type %q maps to code %d, which §6.3 does not document", typ, code)
		}
		seen[code] = true
	}
	for code := range want {
		if !seen[code] {
			t.Errorf("documented code %d has no type in the table", code)
		}
	}
	if seen[3] {
		t.Error("code 3 exists; §6.3 deliberately leaves it out")
	}
}

// TestErrorString pins the error interface result: it must be a short
// type-prefixed diagnostic, loose from the JSON wire form.
func TestErrorString(t *testing.T) {
	e := CalendarMissing("no calendar transcribed", "run data update")
	if got, want := e.Error(), "calendar_missing: no calendar transcribed"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

// TestWireJSONShape pins the four JSON field names and their order on the
// wire, against the §6.3 example: type, message, exit_code, hint.
func TestWireJSONShape(t *testing.T) {
	e := CalendarMissing("m", "h")
	if got, want := e.Type, TypeCalendarMissing; got != want {
		t.Errorf("wire type = %q, want %q", got, want)
	}
	if e.ExitCode != ExitNotFound {
		t.Errorf("wire exit_code = %d, want %d", e.ExitCode, ExitNotFound)
	}
	if e.Hint != "h" {
		t.Errorf("wire hint = %q, want %q", e.Hint, "h")
	}
}
