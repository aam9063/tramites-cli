package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The calendar command's tests run the root command with output.Stdout
// swapped for a buffer, the same harness the deadline command's tests
// use, so both commands are exercised through the same tree (T2).

func runCalendar(t *testing.T, args ...string) (string, error) {
	t.Helper()
	restoreStdout := output.Stdout
	buf := &bytes.Buffer{}
	t.Setenv("NO_COLOR", "1")
	output.Stdout = buf
	t.Cleanup(func() { output.Stdout = restoreStdout })
	root := NewRootCommand()
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	err := root.Execute()
	return buf.String(), err
}

// TestHelpListsCalendarAndItsFlags pins the deliverable help: the flags,
// the scopes that exist, the art. 30.6 note and the missing-calendar
// fact, in English like the deadline help.
func TestHelpListsCalendarAndItsFlags(t *testing.T) {
	cmd := NewRootCommand()
	buf := &strings.Builder{}
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"calendar", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("calendar --help: %v", err)
	}
	help := buf.String()
	for _, needle := range []string{
		"calendar", "--year", "--scope", "--json",
		"--assume-no-holidays",
		"state, region:AN, region:AR, region:AS", "art. 30.6",
		"calendar_missing", "non-working",
	} {
		if !strings.Contains(help, needle) {
			t.Errorf("calendar help must mention %q, got:\n%s", needle, help)
		}
	}
}

// TestCalendarServesTheReadablePage pins the readable path (T3): the
// heading with the year and the territories, the counts, the monthly
// grouping with each day's motive and source, and the provenance footer.
func TestCalendarServesTheReadablePage(t *testing.T) {
	out, err := runCalendar(t, "calendar", "--year", "2026", "--scope", "state")
	if err != nil {
		t.Fatalf("calendar: %v", err)
	}
	for _, needle := range []string{
		"Calendario · 2026 · Estado",
		"Enero 2026", "Diciembre 2026",
		"Fin de semana", "BOE-A-2025-23702",
		"Día 1: Inhábil en todo el",
		"Fuente de los datos: Agencia Estatal Boletín Oficial del Estado",
		"calendarios",
		"revisados el 30 nov 2026",
		"111",
		"Proyecto independiente, sin vinculación con ninguna Administración",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("readable page must contain %q, got:\n%s", needle, out)
		}
	}
}

// TestCalendarDualScopeNamesTheConflict pins the art. 30.6 rendering in
// the readable page.
func TestCalendarDualScopeNamesTheConflict(t *testing.T) {
	out, err := runCalendar(t, "calendar", "--year", "2026", "--scope", "state,region:AN")
	if err != nil {
		t.Fatalf("calendar: %v", err)
	}
	for _, needle := range []string{
		"Calendario · 2026 · Estado + Andalucía",
		"por conflicto de ámbitos (art. 30.6)",
		"BOJA-2025-187-26", "BOE-A-2025-23702",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("dual-scope page must contain %q, got:\n%s", needle, out)
		}
	}
}

// TestCalendarJSONServesOneEnvelopeValue pins the --json path (T4/S4):
// one envelope value, schema_version 2, the frame, and the CMD-01b
// payload at the top level — year, scopes, days and the weekly rule —
// with no deadline payload sitting beside it.
func TestCalendarJSONServesOneEnvelopeValue(t *testing.T) {
	out, err := runCalendar(t, "calendar", "--json", "--year", "2026", "--scope", "state")
	if err != nil {
		t.Fatalf("calendar --json: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(out))
	dec.UseNumber()
	var env map[string]any
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("stdout is not one JSON value: %v (stdout %q)", err, out)
	}
	if next := dec.More(); next {
		t.Error("stdout must hold exactly one JSON value")
	}
	if env["schema_version"] != json.Number("2") {
		t.Errorf("schema_version = %v, want 2", env["schema_version"])
	}
	meta, ok := env["meta"].(map[string]any)
	if !ok || meta["data_as_of"] != "2026-11-30" {
		t.Errorf("meta = %v, want data_as_of 2026-11-30", env["meta"])
	}
	// The payload at the top level: no envelope wrapper object anywhere
	// (S4: same contract as deadline, payload at the top level).
	if _, ok := env["year"]; !ok {
		t.Errorf("year = %v, want the echoed query year at the top level", env["year"])
	}
	if env["year"] != json.Number("2026") {
		t.Errorf("year = %v, want 2026", env["year"])
	}
	scopes, _ := env["scopes"].([]any)
	if len(scopes) != 1 || scopes[0] != "state" {
		t.Errorf("scopes = %v, want [state]", env["scopes"])
	}
	days, ok := env["days"].([]any)
	if !ok || len(days) != 111 {
		t.Fatalf("days = %v, want 111 entries for 2026/Estado", env["days"])
	}
	first, _ := days[0].(map[string]any)
	if first["date"] != "2026-01-01" {
		t.Errorf("days[0].date = %v, want 2026-01-01", first["date"])
	}
	if first["motive"] != "holiday" {
		t.Errorf("days[0].motive = %v, want holiday", first["motive"])
	}
	if first["reason"] != "Día 1: Inhábil en todo el territorio nacional." {
		t.Errorf("days[0].reason = %v", first["reason"])
	}
	if first["source"] != "BOE-A-2025-23702" {
		t.Errorf("days[0].source = %v, want the resolution identifier", first["source"])
	}
	weekly, ok := env["weekly_non_working"].([]any)
	if !ok || len(weekly) != 2 || weekly[0] != "saturday" {
		t.Errorf("weekly_non_working = %v, want [saturday, sunday]", env["weekly_non_working"])
	}
	// No deadline payload keys in a calendar answer (REF-01: one frame,
	// one payload family per command).
	for _, deadlineKey := range []string{"input", "rule", "starts_on", "deadline", "skipped", "status"} {
		if _, back := env[deadlineKey]; back {
			t.Errorf("calendar answer carries deadline payload key %q", deadlineKey)
		}
	}
}

// TestCalendarClassifiesItsFailures pins the §6.3 classification: usage
// on wrong entries, calendar_missing (code 4) on a year or scope no
// transcription covers — never an empty list that reads as "nothing is
// non-working".
func TestCalendarClassifiesItsFailures(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		wantTS string
		code   int
	}{
		{name: "region year with no transcription", args: []string{
			"calendar", "--year", "2027", "--scope", "region:AN"},
			wantTS: errs.TypeCalendarMissing, code: errs.ExitNotFound},
		{name: "distant year", args: []string{
			"calendar", "--year", "2025", "--scope", "state"},
			wantTS: errs.TypeCalendarMissing, code: errs.ExitNotFound},
		{name: "unknown scope", args: []string{
			"calendar", "--year", "2026", "--scope", "region:XX"},
			wantTS: errs.TypeUsage, code: errs.ExitUsage},
		{name: "three scopes", args: []string{
			"calendar", "--year", "2026", "--scope", "state,region:AN,region:AR"},
			wantTS: errs.TypeUsage, code: errs.ExitUsage},
		{name: "absurd year", args: []string{
			"calendar", "--year", "12345", "--scope", "state"},
			wantTS: errs.TypeUsage, code: errs.ExitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runCalendar(t, tt.args...)
			var e errs.Error
			if err == nil {
				t.Fatalf("nil error, want type %s", tt.wantTS)
			}
			if !errIs(err, &e) {
				t.Fatalf("error is %T (%v), want errs.Error", err, err)
			}
			if e.Type != tt.wantTS {
				t.Errorf("type = %s, want %s", e.Type, tt.wantTS)
			}
			if e.ExitCode != tt.code {
				t.Errorf("exit code = %d, want %d", e.ExitCode, tt.code)
			}
		})
	}
}

// TestCalendarJSONMissingReadsAsAnError pins that the --json failure of
// a not-transcribed year is the typed §6.3 calendar_missing value, naming
// the asked year and scope — never a success value with an empty days
// array. (The error envelope itself is written by cmd/tramites's exit
// path; at this layer the typed error and its message are what the
// command owns.)
func TestCalendarJSONMissingReadsAsAnError(t *testing.T) {
	_, err := runCalendar(t, "calendar", "--json", "--year", "2027", "--scope", "region:AN")
	if err == nil {
		t.Fatal("nil error, want the calendar_missing failure")
	}
	var e errs.Error
	if !errIs(err, &e) || e.Type != errs.TypeCalendarMissing {
		t.Fatalf("error = %v, want calendar_missing", err)
	}
	if e.ExitCode != errs.ExitNotFound {
		t.Errorf("exit code = %d, want 4", e.ExitCode)
	}
	if !strings.Contains(e.Message, "2027") || !strings.Contains(e.Message, "region:AN") {
		t.Errorf("message = %q, want the year and the scope named", e.Message)
	}
}

// TestCalendarRequiresTheFlags pins that an entry without its flags is
// rejected before anything is walked.
func TestCalendarRequiresTheFlags(t *testing.T) {
	_, err := runCalendar(t, "calendar")
	if err == nil {
		t.Fatal("nil error, want the required-flags usage failure")
	}
	if !strings.Contains(err.Error(), "required flag") {
		t.Errorf("error = %v, want the required-flags message", err)
	}
}

// REF-08 (T5b): the calendar view lists the transcribed non-working days,
// so --assume-no-holidays has nothing official to list and is refused as
// a usage error that says why, not as an unknown flag.
func TestCalendarRefusesAssumeNoHolidays(t *testing.T) {
	_, err := runCalendar(t, "calendar", "--year", "2026", "--scope", "state", "--assume-no-holidays")
	var e errs.Error
	if !errIs(err, &e) || e.Type != errs.TypeUsage || e.ExitCode != errs.ExitUsage {
		t.Fatalf("error = %v (%T), want usage/exit 2", err, err)
	}
	if !strings.Contains(e.Message, "nothing official to list") {
		t.Errorf("message = %q, must say why the view refuses the flag", e.Message)
	}
	if !strings.Contains(e.Hint, "deadline --assume-no-holidays") {
		t.Errorf("hint = %q, must point at the deadline command that does accept it", e.Hint)
	}
}
