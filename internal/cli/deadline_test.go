package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The command tests run the deadline command through the same root the
// binary serves, with output.Stdout swapped for a buffer: the §6.3 exit
// machinery is exercised end to end by cmd/tramites in a probe subprocess,
// so here the assertions stay on what the command produces and how it
// classifies its failures.

// runDeadline executes the root command with the given arguments and
// captures what the deadline path served on stdout.
func runDeadline(t *testing.T, args ...string) (string, error) {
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

// TestHelpListsDeadlineAndItsFlags pins the deliverable help of §5.1: the
// flag set, the boundary note the engine's names travel behind, and the
// scopes that exist today.
func TestHelpListsDeadlineAndItsFlags(t *testing.T) {
	cmd := NewRootCommand()
	buf := &strings.Builder{}
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"deadline", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("deadline --help: %v", err)
	}
	help := buf.String()
	for _, needle := range []string{
		"deadline", "--from", "--amount", "--unit", "--scope", "--extra-inhabil",
		"--assume-no-holidays",
		"business_days, calendar_days, months, years, hours",
		"business_day, natural_day, month, year, hour",
		"state, region:AN, region:AR, region:AS",
		"art. 30.3", "art. 30.6",
	} {
		if !strings.Contains(help, needle) {
			t.Errorf("deadline help must mention %q, got:\n%s", needle, help)
		}
	}
}

// TestDeadlineServesTheReadablePage pins that the readable path flows
// through the §5.2 pieces: heading, the Vence block, the skipped-days
// table and the provenance footer.
func TestDeadlineServesTheReadablePage(t *testing.T) {
	out, err := runDeadline(t, "deadline",
		"--from", "2026-12-18", "--amount", "10",
		"--unit", "business_days", "--scope", "state")
	if err != nil {
		t.Fatalf("deadline: %v", err)
	}
	for _, needle := range []string{
		"Plazo · 10 días hábiles desde el vie 18 dic 2026 · Estado",
		"Diciembre 2026", "Enero 2027", "vencimiento",
		"Vence:", "martes 5 de enero de 2027",
		"Inhábiles saltados dentro del plazo:",
		"BOE-A-2025-23702", "Orientativo. Manda lo que diga la notificación",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("readable page must contain %q, got:\n%s", needle, out)
		}
	}
	// The invented §5.2 clause is deliberately absent: no transcribed
	// rule fixes that hour, and printing it would invent a rule.
	if strings.Contains(out, "23:59") {
		t.Error("the page must not print the invented 23:59 cut-off hour")
	}
}

// TestDeadlineJSONServesOneEnvelopeValue pins the --json path: exactly
// one enveloped JSON value with the CORE-01 frame and, at the top level
// beside it, the §4.3 deadline payload (REF-01): the echo of the entry,
// the rule, the start, the deadline, the skipped days and the status.
func TestDeadlineJSONServesOneEnvelopeValue(t *testing.T) {
	out, err := runDeadline(t, "deadline", "--json",
		"--from", "2026-12-18", "--amount", "10",
		"--unit", "business_days", "--scope", "state")
	if err != nil {
		t.Fatalf("deadline --json: %v", err)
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
	sources, ok := env["sources"].([]any)
	if !ok || len(sources) != 2 {
		t.Fatalf("sources = %v, want the two AGE resolutions", env["sources"])
	}
	first, _ := sources[0].(map[string]any)
	if first["citation"] == "" {
		t.Errorf("source citation = %v, the BOE requires it", first)
	}
	warnings, _ := env["warnings"].([]any)
	if len(warnings) == 0 {
		t.Error("warnings must carry the orientative notice")
	}
	// The §4.3 payload, checked in the emitted value: top-level keys,
	// the engine's answer and the echo of the entry as it was entered.
	rule, _ := env["rule"].(string)
	if !strings.Contains(rule, "30.2") {
		t.Errorf("rule = %q, want the art. 30.2 explanation", rule)
	}
	if env["starts_on"] != "2026-12-19" {
		t.Errorf("starts_on = %v, want 2026-12-19 as the engine and readable page give it", env["starts_on"])
	}
	if env["deadline"] != "2027-01-05" {
		t.Errorf("deadline = %v, want 2027-01-05 (the §5.2 example)", env["deadline"])
	}
	if env["status"] != "computed" {
		t.Errorf("status = %v, want computed", env["status"])
	}
	input, ok := env["input"].(map[string]any)
	if !ok {
		t.Fatalf("input = %v, want the echoed entry", env["input"])
	}
	if input["from"] != "2026-12-18" {
		t.Errorf("input.from = %v, want the entered date", input["from"])
	}
	if input["amount"] != json.Number("10") {
		t.Errorf("input.amount = %v, want 10", input["amount"])
	}
	if input["unit"] != "business_days" {
		t.Errorf("input.unit = %v, want the CLI spelling, never the engine's", input["unit"])
	}
	if scopes, _ := input["scopes"].([]any); len(scopes) != 1 || scopes[0] != "state" {
		t.Errorf("input.scopes = %v, want [state]", input["scopes"])
	}
	if extra, _ := input["extra_non_working"].([]any); extra == nil {
		t.Errorf("input.extra_non_working must render as an array, never null: %v", input["extra_non_working"])
	}
	skipped, ok := env["skipped"].([]any)
	if !ok || len(skipped) == 0 {
		t.Fatalf("skipped = %v, want the skipped days of the count", env["skipped"])
	}
	day, _ := skipped[2].(map[string]any)
	if day["date"] != "2026-12-25" {
		t.Errorf("skipped[2].date = %v, want 2026-12-25", day["date"])
	}
	if day["source"] != "BOE-A-2025-23702" {
		t.Errorf("skipped[2].source = %v, want the resolution identifier (§4.3)", day["source"])
	}
	if reason, _ := day["reason"].(string); reason == "" {
		t.Errorf("skipped[2].reason = %q, want the transcription text", day["reason"])
	}
	// The frame stays the frame: no duplicated sources or warnings inside
	// the payload (REF-01 rules).
	if _, back := input["sources"]; back {
		t.Error("input must not carry the frame sources")
	}
}

// TestDeadlineClassifiesItsFailures pins the §6.3 classification through
// the command: the typed errors surface whole — usage on a wrong entry,
// calendar_missing (code 4) on a year no transcription covers, and never
// a guessed deadline.
func TestDeadlineClassifiesItsFailures(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		wantTS string
		code   int
	}{
		{name: "missing year", args: []string{
			"deadline", "--from", "2027-03-10", "--amount", "10",
			"--unit", "business_days", "--scope", "region:AN"},
			wantTS: errs.TypeCalendarMissing, code: errs.ExitNotFound},
		{name: "missing state year", args: []string{
			"deadline", "--from", "2028-03-10", "--amount", "10",
			"--unit", "business_days", "--scope", "state"},
			wantTS: errs.TypeCalendarMissing, code: errs.ExitNotFound},
		{name: "unknown scope", args: []string{
			"deadline", "--from", "2026-01-08", "--amount", "1",
			"--unit", "business_days", "--scope", "region:XX"},
			wantTS: errs.TypeUsage, code: errs.ExitUsage},
		{name: "hours refused", args: []string{
			"deadline", "--from", "2026-01-08", "--amount", "5",
			"--unit", "hours", "--scope", "state"},
			wantTS: errs.TypeUsage, code: errs.ExitUsage},
		{name: "bad date", args: []string{
			"deadline", "--from", "18/12/2026", "--amount", "1",
			"--unit", "business_days", "--scope", "state"},
			wantTS: errs.TypeUsage, code: errs.ExitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runDeadline(t, tt.args...)
			var e errs.Error
			if err == nil {
				t.Fatalf("nil error, want type %s", tt.wantTS)
			}
			var cmdErr error = err
			// cobra wraps nothing visible on the way out of RunE.
			_, ok := cmdErr.(errs.Error)
			if !ok {
				t.Fatalf("error is %T (%v), want errs.Error", err, err)
			}
			if !errIs(err, &e) {
				t.Fatalf("errors.As failed: %v", err)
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

func errIs(err error, target *errs.Error) bool {
	if e, ok := err.(errs.Error); ok {
		*target = e
		return true
	}
	return false
}

// TestDeadlineRequiresTheFlags pins that an entry without its flags is
// rejected before any computation happens.
func TestDeadlineRequiresTheFlags(t *testing.T) {
	_, err := runDeadline(t, "deadline")
	if err == nil {
		t.Fatal("nil error, want the required-flags usage failure")
	}
	if !strings.Contains(err.Error(), "required flag") {
		t.Errorf("error = %v, want the required-flags message", err)
	}
}

// TestDeadlineJSONMissingNamesYearAndScope is the mirror of the calendar
// command's test for REF-02: the deadline failure names the year and the
// territory that lack a calendar, and still names the day it could not answer,
// instead of the engine's day-only warning.
func TestDeadlineJSONMissingNamesYearAndScope(t *testing.T) {
	_, err := runDeadline(t, "deadline", "--json", "--from", "2027-03-10",
		"--amount", "3", "--unit", "business_days", "--scope", "region:AN")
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
	for _, want := range []string{"2027", "region:AN", "2027-03-11"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("message = %q, want %q named", e.Message, want)
		}
	}
}

// TestDeadlineTwoScopesNameBothMissing keeps the multi-scope case honest: with
// two territories and no calendar for the year, both are named, never only the
// first (REF-02).
func TestDeadlineTwoScopesNameBothMissing(t *testing.T) {
	_, err := runDeadline(t, "deadline", "--json", "--from", "2028-01-10",
		"--amount", "3", "--unit", "business_days", "--scope", "state,region:AN")
	if err == nil {
		t.Fatal("nil error, want the calendar_missing failure")
	}
	var e errs.Error
	if !errIs(err, &e) || e.Type != errs.TypeCalendarMissing {
		t.Fatalf("error = %v, want calendar_missing", err)
	}
	for _, want := range []string{"2028", "state", "region:AN"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("message = %q, want %q named", e.Message, want)
		}
	}
}

// TestDeadlineNamesOnlyTheScopeWithoutCoverage is the property the independent
// review asked to pin: with one territory covered and the other missing, only the
// one that lacks the year is named. Naming both would blame a calendar that
// exists (REF-02).
func TestDeadlineNamesOnlyTheScopeWithoutCoverage(t *testing.T) {
	_, err := runDeadline(t, "deadline", "--json", "--from", "2027-01-10",
		"--amount", "3", "--unit", "business_days", "--scope", "state,region:AN")
	if err == nil {
		t.Fatal("nil error, want the calendar_missing failure")
	}
	var e errs.Error
	if !errIs(err, &e) || e.Type != errs.TypeCalendarMissing {
		t.Fatalf("error = %v, want calendar_missing", err)
	}
	if !strings.Contains(e.Message, "region:AN") {
		t.Errorf("message = %q, want the scope that lacks the year", e.Message)
	}
	if strings.Contains(e.Message, "state") {
		t.Errorf("message = %q, names a scope that does cover 2027", e.Message)
	}
}

// REF-08: the readable page carries the provisional mark on the Vence
// line, where a reader cannot miss it, and the engine's warning verbatim
// beneath it. With the flag off, the same entry stays calendar_missing.
func TestDeadlineReadableMarksProvisional(t *testing.T) {
	out, err := runDeadline(t, "deadline", "--from", "2031-12-10", "--amount", "17",
		"--unit", "business_days", "--scope", "state", "--assume-no-holidays")
	if err != nil {
		t.Fatalf("deadline --assume-no-holidays: %v", err)
	}
	// The page wraps long lines, so the verbatim texts are matched over
	// whitespace-normalised reading order: the warning must appear whole,
	// the engine's wording, never a paraphrase (S5).
	flat := strings.Join(strings.Fields(out), " ")
	for _, needle := range []string{
		"viernes 2 de enero de 2032",
		// The engine's own status token, on the deadline line itself (T5).
		"(provisional)",
		// The engine's warning, verbatim: the app owns the text, never a
		// paraphrase of it (S5).
		"calendar_assumed: the result is provisional: only Saturdays and Sundays " +
			"were counted as non-working, and no declared holiday",
	} {
		if !strings.Contains(flat, needle) {
			t.Errorf("readable page must contain %q, got:\n%s", needle, out)
		}
	}
}

// REF-08: the flag off keeps every byte of today's answer: the same entry
// refuses with calendar_missing and computes nothing.
func TestDeadlineReadableWithoutTheFlagStaysCalendarMissing(t *testing.T) {
	_, err := runDeadline(t, "deadline", "--from", "2031-12-10", "--amount", "17",
		"--unit", "business_days", "--scope", "state")
	var e errs.Error
	if !errIs(err, &e) || e.Type != errs.TypeCalendarMissing || e.ExitCode != errs.ExitNotFound {
		t.Fatalf("error = %v, want calendar_missing/4", err)
	}
}

// REF-08: --json serves the provisional status and the calendar_assumed
// warning at the top level of the CORE-01 envelope.
func TestDeadlineJSONAssumeNoHolidays(t *testing.T) {
	out, err := runDeadline(t, "deadline", "--json", "--from", "2031-12-10", "--amount", "17",
		"--unit", "business_days", "--scope", "state", "--assume-no-holidays")
	if err != nil {
		t.Fatalf("deadline --json --assume-no-holidays: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(out))
	dec.UseNumber()
	var env map[string]any
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("stdout is not one JSON value: %v (stdout %q)", err, out)
	}
	if env["status"] != "provisional" {
		t.Errorf("status = %v, want provisional", env["status"])
	}
	if want := "2032-01-02"; env["deadline"] != want {
		t.Errorf("deadline = %v, want %s (plz38)", env["deadline"], want)
	}
	sources, _ := env["sources"].([]any)
	if len(sources) != 0 {
		t.Errorf("sources = %v, want none: no calendar was consulted (P-05)", env["sources"])
	}
	warnings, _ := env["warnings"].([]any)
	var gotAssumed bool
	for _, w := range warnings {
		obj, _ := w.(map[string]any)
		if obj["code"] == "calendar_assumed" {
			gotAssumed = true
			if obj["message"] == "" {
				t.Error("the calendar_assumed warning carries an empty message")
			}
		}
	}
	if !gotAssumed {
		t.Errorf("warnings = %v, want one with code calendar_assumed (S5)", warnings)
	}
	if _, ok := env["meta"].(map[string]any)["data_as_of"]; ok {
		t.Error("data_as_of is present: no snapshot backs a count no calendar backed (P-06)")
	}
}
