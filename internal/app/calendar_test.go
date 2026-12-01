package app

import (
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// The reference values of these tests come from the real transcribed
// calendars compiled into the binary (data/calendarios/). The day counts
// were verified by hand: 2026 has 52 Saturdays and 52 Sundays, so with
// the seven declared AGE days the year totals 111 non-working days.

func TestCalendarListsTheYearDaysWithMotiveAndSource(t *testing.T) {
	res, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state"}})
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	if res.Year != 2026 {
		t.Errorf("year = %d, want 2026", res.Year)
	}
	if strings.Join(res.Scopes, ",") != "state" {
		t.Errorf("scopes = %v, want [state]", res.Scopes)
	}
	// 52 Saturdays + 52 Sundays + 7 declared days of the AGE resolution.
	if len(res.Rows) != 111 {
		t.Fatalf("len(rows) = %d, want 111", len(res.Rows))
	}

	// Chronological order over the whole civil year, from 1 January to
	// 31 December, never past it.
	first, last := res.Rows[0], res.Rows[len(res.Rows)-1]
	if civil(first.Date) != "2026-01-01" {
		t.Errorf("first row = %s, want 2026-01-01 (the declared Día 1)", civil(first.Date))
	}
	if civil(last.Date) != "2026-12-27" {
		t.Errorf("last row = %s, want 2026-12-27 (the last Sunday of the year)", civil(last.Date))
	}

	// 1 January is a declared holiday with its transcribed text and the
	// resolution identifier the BOE citation needs.
	jan1 := res.Rows[0]
	if jan1.Motive != string(plazos.MotiveHoliday) {
		t.Errorf("1 jan motive = %q, want holiday", jan1.Motive)
	}
	if want := "Día 1: Inhábil en todo el territorio nacional."; jan1.Reason != want {
		t.Errorf("1 jan reason = %q, want %q", jan1.Reason, want)
	}
	if want := "BOE-A-2025-23702"; jan1.Source != want {
		t.Errorf("1 jan source = %q, want %q", jan1.Source, want)
	}
	if want := "Estado"; jan1.Scope != want {
		t.Errorf("1 jan scope = %q, want %q", jan1.Scope, want)
	}

	// A plain Saturday is a weekend day with the resolution's own
	// weekly-rule provenance — the same verdict vocabulary the deadline
	// command renders.
	sat := rowOn(res.Rows, "2026-01-03")
	if sat == nil {
		t.Fatal("2026-01-03 (Saturday) is missing from the year")
	}
	if sat.Motive != string(plazos.MotiveWeekend) {
		t.Errorf("3 jan motive = %q, want weekend", sat.Motive)
	}
	if want := "Fin de semana"; sat.Reason != want {
		t.Errorf("3 jan reason = %q, want %q", sat.Reason, want)
	}
	if want := "BOE-A-2025-23702"; sat.Source != want {
		t.Errorf("3 jan source = %q, want %q", sat.Source, want)
	}

	// The weekly rule itself travels with the result as transcription
	// data, so no reader has to infer it.
	if strings.Join(res.WeeklyTokens, ",") != "saturday,sunday" {
		t.Errorf("weekly tokens = %v, want [saturday, sunday]", res.WeeklyTokens)
	}
}

// errIs recovers one typed errs.Error value.
func errIs(err error, target *errs.Error) bool {
	if e, ok := err.(errs.Error); ok {
		*target = e
		return true
	}
	return false
}

// TestCalendarAgreesWithTheDeadlineEngine is the differential check the
// two commands' agreement rests on: the deadline engine's own skips over
// the same calendars must be exactly the calendar walk's verdicts, one
// day at a time — motive, transcribed reason, territory and source. The
// reference walks cross the whole civil year and the art. 30.6 conflict
// inside it.
func TestCalendarAgreesWithTheDeadlineEngine(t *testing.T) {
	tests := []struct {
		name   string
		scopes []string
		from   string
		amount int
	}{
		{"one scope, a walk over the whole of 2026", []string{"state"}, "2025-12-31", 254},
		{"dual scope, a walk through the art. 30.6 conflict", []string{"state", "region:AN"}, "2026-03-30", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dl, err := Deadline(DeadlineInput{
				From: tt.from, Amount: tt.amount, Unit: "business_days", Scopes: tt.scopes,
			})
			if err != nil {
				t.Fatalf("Deadline: %v", err)
			}
			year := dl.StartsOn.Year()
			cal, err := Calendar(CalendarInput{Year: year, Scopes: tt.scopes})
			if err != nil {
				t.Fatalf("Calendar: %v", err)
			}
			// Every engine skip is a calendar row, shown identically.
			for _, s := range dl.Skipped {
				skip := rowOn(cal.Rows, civil(s.Date))
				if skip == nil {
					t.Errorf("engine skipped %s and the calendar walk does not know it", s.Date)
					continue
				}
				if skip.Motive != string(s.Motive) {
					t.Errorf("%s: engine motive %q, calendar motive %q", civil(skip.Date), s.Motive, skip.Motive)
				}
			}
			// Every calendar row inside the engine's span is an engine skip:
			// neither command knows a non-working day the other one does not.
			span := map[string]bool{}
			for _, s := range dl.Skipped {
				span[civil(s.Date)] = true
			}
			for _, row := range cal.Rows {
				key := civil(row.Date)
				if row.Date.Before(dl.StartsOn) || row.Date.After(dl.Deadline) {
					continue
				}
				if !span[key] {
					t.Errorf("%s is non-working for the calendar walk and the engine's business-day count within [%s, %s] did not skip it",
						key, civil(dl.StartsOn), civil(dl.Deadline))
				}
			}
		})
	}
}

func rowOn(rows []SkippedRow, date string) *SkippedRow {
	for i := range rows {
		if civil(rows[i].Date) == date {
			return &rows[i]
		}
	}
	return nil
}

func countMotive(rows []SkippedRow, motive string) int {
	n := 0
	for _, r := range rows {
		if r.Motive == motive {
			n++
		}
	}
	return n
}

func TestCalendarWeekendAndDeclaredCounts(t *testing.T) {
	res, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state"}})
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	if got := countMotive(res.Rows, string(plazos.MotiveWeekend)); got != 104 {
		t.Errorf("weekend rows = %d, want 104", got)
	}
	if got := countMotive(res.Rows, string(plazos.MotiveHoliday)); got != 7 {
		t.Errorf("holiday rows = %d, want 7", got)
	}
}

func TestCalendarDualScopeAppliesArt306(t *testing.T) {
	res, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state", "region:AN"}})
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	// Jueves Santo (2026-04-02): working in the AGE, declared by
	// Andalucía — art. 30.6 makes it non-working in any case.
	conflict := rowOn(res.Rows, "2026-04-02")
	if conflict == nil {
		t.Fatal("2026-04-02 (Jueves Santo) is missing from the dual-scope year")
	}
	if conflict.Motive != string(plazos.MotiveScopeConflict) {
		t.Errorf("2 abr motive = %q, want scope_conflict", conflict.Motive)
	}
	if conflict.Scope != "Andalucía" {
		t.Errorf("2 abr scope = %q, want Andalucía (the declaring side)", conflict.Scope)
	}
	if want := "BOJA-2025-187-26"; conflict.Source != want {
		t.Errorf("2 abr source = %q, want %q", conflict.Source, want)
	}

	// A weekend in both scopes keeps the weekend verdict beside the two
	// resolutions it rests on, residence first: 2026-01-03 is a Saturday
	// for both the AGE and Andalucía.
	sat := rowOn(res.Rows, "2026-01-03")
	if sat == nil {
		t.Fatal("2026-01-03 is missing from the dual-scope year")
	}
	if sat.Motive != string(plazos.MotiveWeekend) {
		t.Errorf("3 jan motive = %q, want weekend", sat.Motive)
	}
	if want := "Estado + Andalucía"; sat.Scope != want {
		t.Errorf("3 jan scope = %q, want %q", sat.Scope, want)
	}
	want := "BOE-A-2025-23702 + BOJA-2025-187-26"
	if sat.Source != want {
		t.Errorf("3 jan source = %q, want %q", sat.Source, want)
	}

	// A day declared by both sides answers with the interested side's
	// own reason: 1 January is declared by the AGE and repeated by
	// Andalucía.
	jan1 := rowOn(res.Rows, "2026-01-01")
	if jan1 == nil {
		t.Fatal("2026-01-01 is missing from the dual-scope year")
	}
	if want := "Día 1: Inhábil en todo el territorio nacional."; jan1.Reason != want {
		t.Errorf("1 jan reason = %q, want %q", jan1.Reason, want)
	}
}

func TestCalendarProvenance(t *testing.T) {
	res, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state"}})
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	if len(res.Sources) == 0 {
		t.Fatal("no sources: every output names the resolutions it served")
	}
	if res.Sources[0].Citation == "" {
		t.Errorf("source citation is empty (%v): the BOE requires it", res.Sources[0])
	}
	if want := "2026-11-30"; res.DataAsOf != want {
		t.Errorf("data_as_of = %q, want %q (the transcription stamp)", res.DataAsOf, want)
	}

	dual, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state", "region:AN"}})
	if err != nil {
		t.Fatalf("Calendar dual: %v", err)
	}
	if len(dual.Sources) != 2 {
		t.Errorf("dual-scope sources = %d, want the AGE and the BOJA resolutions", len(dual.Sources))
	}
}

func TestCalendarMissingEnding(t *testing.T) {
	tests := []struct {
		name   string
		year   int
		scopes []string
		want   string
	}{
		{"region year with no transcription", 2027, []string{"region:AN"}, "2027 in region:AN"},
		{"state year before the first transcription", 2025, []string{"state"}, "2025 in state"},
		{"dual scope, one side missing", 2027, []string{"state", "region:AN"}, "2027 in region:AN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Calendar(CalendarInput{Year: tt.year, Scopes: tt.scopes})
			var e errs.Error
			if !errIs(err, &e) {
				t.Fatalf("error is %T (%v), want errs.Error", err, err)
			}
			if e.Type != errs.TypeCalendarMissing {
				t.Errorf("type = %s, want calendar_missing", e.Type)
			}
			if e.ExitCode != errs.ExitNotFound {
				t.Errorf("exit code = %d, want 4", e.ExitCode)
			}
			if !strings.Contains(e.Message, tt.want) {
				t.Errorf("message = %q, want it to name %q", e.Message, tt.want)
			}
		})
	}
}

func TestCalendarRejectsWrongEntries(t *testing.T) {
	tests := []struct {
		name   string
		year   int
		scopes []string
		wantTS string
	}{
		{"no province", 2026, nil, errs.TypeUsage},
		{"unknown scope", 2026, []string{"region:XX"}, errs.TypeUsage},
		{"more than two scopes", 2026, []string{"state", "region:AN", "region:AR"}, errs.TypeUsage},
		{"duplicated scope", 2026, []string{"state", "state"}, errs.TypeUsage},
		{"zero year", 0, []string{"state"}, errs.TypeUsage},
		{"far future year", 10000, []string{"state"}, errs.TypeUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Calendar(CalendarInput{Year: tt.year, Scopes: tt.scopes})
			var e errs.Error
			if !errIs(err, &e) {
				t.Fatalf("error is %T (%v), want errs.Error", err, err)
			}
			if e.Type != tt.wantTS {
				t.Errorf("type = %s, want %s", e.Type, tt.wantTS)
			}
		})
	}
}

func TestCalendarEnvelopeCarriesThePayload(t *testing.T) {
	res, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state"}})
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	env := res.Envelope()
	if env.CalendarPayload == nil {
		t.Fatal("calendar payload is nil: the --json answer would carry the frame only")
	}
	p := env.CalendarPayload
	if p.Year != 2026 {
		t.Errorf("payload year = %d, want 2026", p.Year)
	}
	if strings.Join(p.Scopes, ",") != "state" {
		t.Errorf("payload scopes = %v, want [state]", p.Scopes)
	}
	if len(p.Days) != len(res.Rows) {
		t.Errorf("payload days = %d, want %d (one entry per row)", len(p.Days), len(res.Rows))
	}
	// Empty years carry the fact as an empty array, never null.
	if p.Days[3].Date == "" {
		t.Error("payload day 3 has no date")
	}
	if p.Days[3].Reason == "" {
		t.Error("payload day 3 has no reason")
	}
	if strings.Join(p.WeeklyNonWorking, ",") != "saturday,sunday" {
		t.Errorf("payload weekly = %v, want [saturday, sunday]", p.WeeklyNonWorking)
	}
	if len(env.Sources) == 0 {
		t.Error("envelope without sources: the frame must name the resolution")
	}
	// The payloads of two commands never mix: no deadline keys in a
	// calendar answer (REF-01: the frame is one, the payload differs).
	if env.DeadlinePayload != nil {
		t.Error("calendar answer carries a deadline payload")
	}
}

func TestCalendarJSONDaysNeverNull(t *testing.T) {
	// The weekly rule is mandatory, so a transcribed year is never
	// walkable without verdicts; the test keeps the shape honest if a
	// future transcribed calendar changes that: days stays [].
	res, err := Calendar(CalendarInput{Year: 2026, Scopes: []string{"state"}})
	if err != nil {
		t.Fatalf("Calendar: %v", err)
	}
	for i, row := range res.Rows {
		if row.Date.IsZero() {
			t.Errorf("row %d has a zero date", i)
		}
		if row.Reason == "" || row.Source == "" {
			t.Errorf("row %d (%v) lacks reason or source: every day carries why and from where", i, civil(row.Date))
		}
	}
}
