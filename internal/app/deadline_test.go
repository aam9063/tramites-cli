package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// The reference dates of these tests come from the real transcribed
// calendars compiled into the binary (data/calendarios/). Every expected
// value was verified by hand against the rotation of arts. 30 and 31 of
// Ley 39/2015 as transcribed in docs/plazos.md, the same independent
// reproduction the review of CAL-01 did for its integration case.

// exampleCase is the §5.2 entry shape with the real calendars: the
// notification on Friday 2026-12-18 and ten business days in the AGE.
func exampleCase() DeadlineInput {
	return DeadlineInput{
		From:   "2026-12-18",
		Amount: 10,
		Unit:   "business_days",
		Scopes: []string{"state"},
	}
}

func TestDeadlineComputesTheArranqueExample(t *testing.T) {
	res, err := Deadline(exampleCase())
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if res.Status != string(plazos.StatusComputed) {
		t.Fatalf("status = %s, want computed", res.Status)
	}
	if want := "2026-12-18"; civil(res.From) != want {
		t.Errorf("from = %s, want %s", civil(res.From), want)
	}
	if want := "2026-12-19"; civil(res.StartsOn) != want {
		t.Errorf("starts_on = %s, want 2026-12-19 (art. 30.3)", civil(res.StartsOn))
	}
	if !res.HasDeadline {
		t.Fatal("HasDeadline = false, want true")
	}
	if want := "2027-01-05"; civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s (the same date the §5.2 example draws)", civil(res.Deadline), want)
	}

	// Every skipped day of the walk, weekends and declared holidays
	// alike, carries motive, transcribed reason and provenance.
	wantSkipped := []string{
		"2026-12-19", "2026-12-20", "2026-12-25",
		"2026-12-26", "2026-12-27",
		"2027-01-01", "2027-01-02", "2027-01-03",
	}
	if len(res.Skipped) != len(wantSkipped) {
		t.Fatalf("len(skipped) = %d (%v), want %d", len(res.Skipped), rowDates(res.Skipped), len(wantSkipped))
	}
	for i, row := range res.Skipped {
		if got := civil(row.Date); got != wantSkipped[i] {
			t.Errorf("skipped[%d] = %s, want %s", i, got, wantSkipped[i])
		}
	}
	christmas := res.Skipped[2]
	if christmas.Motive != string(plazos.MotiveHoliday) {
		t.Errorf("25 dec motive = %q, want %q", christmas.Motive, plazos.MotiveHoliday)
	}
	if want := "Día 25: Inhábil en todo el territorio nacional."; christmas.Reason != want {
		t.Errorf("25 dec reason = %q, want the transcribed text %q", christmas.Reason, want)
	}
	if want := "Estado"; christmas.Scope != want {
		t.Errorf("25 dec scope = %q, want %q", christmas.Scope, want)
	}
	if want := "BOE-A-2025-23702"; christmas.Source != want {
		t.Errorf("25 dec source = %q, want the resolution identifier %q", christmas.Source, want)
	}
	newYear := res.Skipped[5]
	if want := "BOE-A-2026-23826"; newYear.Source != want {
		t.Errorf("1 jan source = %q, want %q", newYear.Source, want)
	}
	if newYear.Reason != "Día 1: Inhábil en todo el territorio nacional." {
		t.Errorf("1 jan reason = %q", newYear.Reason)
	}

	// Rule and articles of the walk are carried whole (P-07: without the
	// rule, there is no result).
	if res.Rule == "" {
		t.Error("rule is empty")
	}
	for _, art := range []string{"art. 30.2", "art. 30.3"} {
		if !strings.Contains(res.Rule, art) {
			t.Errorf("rule %q does not name %s", res.Rule, art)
		}
	}
	if len(res.Articles) < 2 {
		t.Errorf("articles = %v, want one per applied article", res.Articles)
	}
}

func TestDeadlineCrossesIntoAnotherYear(t *testing.T) {
	// The analogue of plz02 (year crossing) over the real calendars:
	// notification on Monday 2026-12-28, ten business days in the AGE.
	// Hand count: 29-30-31 (three), skip 1 Jan (Día 1) and the weekend
	// that follows, then 4, 5 counted, 6 skipped (Día 6, Epiphany),
	// 7-8 counted, skip the weekend, then 11, 12, 13: the tenth counted
	// day is Wednesday 2027-01-13.
	res, err := Deadline(DeadlineInput{
		From:   "2026-12-28",
		Amount: 10,
		Unit:   "business_days",
		Scopes: []string{"state"},
	})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if want := "2027-01-13"; civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s", civil(res.Deadline), want)
	}
	got := res.Sources
	if len(got) != 2 {
		t.Fatalf("len(sources) = %d, want the two AGE resolutions (2026 and 2027): %+v", len(got), got)
	}
	ids := map[string]bool{}
	for _, s := range got {
		ids[s.URL] = true
	}
	if len(ids) != 2 {
		t.Errorf("source URLs = %v, want two distinct resolutions", ids)
	}
}

func TestDeadlineMissingCalendarEndsInCalendarMissing(t *testing.T) {
	// The analogue of the §6.3 error sample: a regional scope the year
	// the count needs is not transcribed for — never a guessed deadline.
	_, err := Deadline(DeadlineInput{
		From:   "2027-03-10",
		Amount: 10,
		Unit:   "business_days",
		Scopes: []string{"region:AN"},
	})
	if err == nil {
		t.Fatal("Deadline: nil error, want calendar_missing")
	}
	e, ok := err.(errs.Error) //nolint:errorlint // the constructor returns the concrete type
	if !ok || e.Type != errs.TypeCalendarMissing {
		t.Fatalf("error = %v (%T), want type calendar_missing", err, err)
	}
	if e.ExitCode != errs.ExitNotFound {
		t.Errorf("exit code = %d, want 4", e.ExitCode)
	}
	if !strings.Contains(e.Message, "2027") {
		t.Errorf("message %q must name the year without a calendar", e.Message)
	}
	if e.Hint == "" {
		t.Error("hint is empty: the §6.3 contract carries one")
	}
}

// REF-02: the calendar_missing message of deadline names the year and the
// scope that lack a transcription (§6.3), the way the calendar command's
// own message does, and keeps the day the engine could not answer for.
func TestDeadlineMissingCalendarNamesYearAndScope(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2027-03-10",
		Amount: 10,
		Unit:   "business_days",
		Scopes: []string{"region:AN"},
	})
	if err == nil {
		t.Fatal("Deadline: nil error, want calendar_missing")
	}
	e, ok := err.(errs.Error) //nolint:errorlint // the constructor returns the concrete type
	if !ok || e.Type != errs.TypeCalendarMissing {
		t.Fatalf("error = %v (%T), want type calendar_missing", err, err)
	}
	// The day is the first unanswered one: what the message named before
	// this change (the first counted day, art. 30.3), kept as it was.
	for _, want := range []string{"2027", "region:AN", "2027-03-11"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("message %q must name %s", e.Message, want)
		}
	}
}

func TestDeadlineMonthsAnchorsAndPushesOffANonWorkingDay(t *testing.T) {
	// The analogue of plz07 + plz10 + plz14 with the real calendars:
	// one month from 2027-01-31 anchors at the nonexistent 31 February,
	// falls on the last day of February — a Sunday — and art. 30.5
	// pushes the deadline to Monday 2027-03-01.
	res, err := Deadline(DeadlineInput{
		From:   "2027-01-31",
		Amount: 1,
		Unit:   "months",
		Scopes: []string{"state"},
	})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if want := "2027-03-01"; civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s", civil(res.Deadline), want)
	}
	if len(res.Skipped) != 1 || civil(res.Skipped[0].Date) != "2027-02-28" {
		t.Errorf("skipped = %v, want only the pushed Sunday", rowDates(res.Skipped))
	}
	if !strings.Contains(res.Rule, "art. 30.4") || !strings.Contains(res.Rule, "art. 30.5") {
		t.Errorf("rule = %q, want art. 30.4 and the art. 30.5 push", res.Rule)
	}
}

func TestDeadlineNaturalDaysCountWeekendsToo(t *testing.T) {
	// The analogue of plz01/plz04 for the natural-day unit: every
	// calendar day counts, so the weekend is skipped by nobody.
	res, err := Deadline(DeadlineInput{
		From:   "2026-12-18",
		Amount: 10,
		Unit:   "calendar_days",
		Scopes: []string{"state"},
	})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if want := "2026-12-28"; civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s", civil(res.Deadline), want)
	}
	if len(res.Skipped) != 0 {
		t.Errorf("skipped = %v, want none: only an inhábil last day would add entries", rowDates(res.Skipped))
	}
}

func TestDeadlineDualScopeAppliesArt306(t *testing.T) {
	// Notification on Thursday 2026-12-03, three business days, AGE and
	// Andalucía: the Monday 2026-12-07 is working in the AGE calendar
	// and declared non-working by the Andalusian order (Constitución,
	// displaced from the Sunday 6), so art. 30.6 makes it non-working in
	// any case. The 8 falls in both calendars. Deadline: 2026-12-10.
	res, err := Deadline(DeadlineInput{
		From:   "2026-12-03",
		Amount: 3,
		Unit:   "business_days",
		Scopes: []string{"state", "region:AN"},
	})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if want := "2026-12-10"; civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s", civil(res.Deadline), want)
	}
	var conflict *SkippedRow
	for i, row := range res.Skipped {
		if civil(row.Date) == "2026-12-07" {
			conflict = &res.Skipped[i]
		}
	}
	if conflict == nil {
		t.Fatalf("no row for 2026-12-07 in %v", rowDates(res.Skipped))
	}
	if conflict.Motive != string(plazos.MotiveScopeConflict) {
		t.Errorf("7 dec motive = %q, want scope_conflict", conflict.Motive)
	}
	if want := "Inhábil por conflicto de ámbitos (art. 30.6)"; conflict.Reason != want {
		t.Errorf("7 dec reason = %q, want %q", conflict.Reason, want)
	}
	// The organ seat's side is the one that declared the day: its own
	// resolution is the provenance.
	if want := "BOJA-2025-187-26"; conflict.Source != want {
		t.Errorf("7 dec source = %q, want the Andalusian identifier %q", conflict.Source, want)
	}
	if conflict.Scope != "Andalucía" {
		t.Errorf("7 dec scope = %q, want the declaring side %q", conflict.Scope, "Andalucía")
	}
}

func TestDeadlineExtraInhabilAddsUserDays(t *testing.T) {
	// A user-added day is skipped and marked as such (§5.3): never an
	// official holiday in the output.
	res, err := Deadline(DeadlineInput{
		From:            "2026-12-18",
		Amount:          8,
		Unit:            "business_days",
		Scopes:          []string{"state"},
		ExtraNonWorking: []string{"2026-12-22"},
	})
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if want := "2027-01-04"; civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s (the user day shifts the walk past 1 Jan)", civil(res.Deadline), want)
	}
	var user *SkippedRow
	for i, row := range res.Skipped {
		if civil(row.Date) == "2026-12-22" {
			user = &res.Skipped[i]
		}
	}
	if user == nil {
		t.Fatalf("2026-12-22 missing from %v", rowDates(res.Skipped))
	}
	if user.Reason != "Añadido por el usuario (--extra-inhabil)" {
		t.Errorf("reason = %q, want the user-added marking", user.Reason)
	}
	if user.Source != "--extra-inhabil" {
		t.Errorf("source = %q, want --extra-inhabil, never an official citation", user.Source)
	}
}

func TestDeadlineSourcesCarryTheCitations(t *testing.T) {
	res, err := Deadline(exampleCase())
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	if want := "2026-11-30"; res.DataAsOf != want {
		t.Errorf("data_as_of = %q, want the transcription date %q", res.DataAsOf, want)
	}
	for i, s := range res.Sources {
		if s.Name == "" || s.Citation == "" {
			t.Errorf("source %d = %+v, want name and citation (BOE requires the citation)", i, s)
		}
		if !strings.HasPrefix(s.Name, "Resolución de") {
			t.Errorf("source %d name = %q, want the literal resolution name", i, s.Name)
		}
	}
	env := res.Envelope()
	if env.Meta.DataAsOf != res.DataAsOf {
		t.Errorf("envelope data_as_of = %q, want %q", env.Meta.DataAsOf, res.DataAsOf)
	}
	if len(env.Warnings) == 0 {
		t.Fatal("envelope warnings empty, want at least the orientative notice")
	}
	if env.Warnings[0].Code != "orientative" {
		t.Errorf("warning code = %q, want orientative", env.Warnings[0].Code)
	}
	if !strings.Contains(env.Warnings[0].Message, "Orientativo") {
		t.Errorf("warning message = %q", env.Warnings[0].Message)
	}
}

// TestDeadlineEnvelopeCarriesThePayload pins the §4.3 payload (REF-01):
// the engine's answer travels whole in the envelope, in the CLI's input
// vocabulary, with civil ISO dates and the frame untouched.
func TestDeadlineEnvelopeCarriesThePayload(t *testing.T) {
	res, err := Deadline(exampleCase())
	if err != nil {
		t.Fatalf("Deadline: %v", err)
	}
	p := res.Envelope().DeadlinePayload
	if p == nil {
		t.Fatal("envelope carries no deadline payload, want the §4.3 shape")
	}
	if want := string(plazos.StatusComputed); p.Status != want {
		t.Errorf("payload status = %q, want %q", p.Status, want)
	}
	if p.Rule != res.Rule {
		t.Errorf("payload rule = %q, want the engine's rule verbatim", p.Rule)
	}
	if want := "2026-12-19"; p.StartsOn != want {
		t.Errorf("payload starts_on = %q, want %q (Saturday does not count, art. 30.2)", p.StartsOn, want)
	}
	if want := "2027-01-05"; p.Deadline != want {
		t.Errorf("payload deadline = %q, want %q", p.Deadline, want)
	}
	if want := "2026-12-18"; p.Input.From != want {
		t.Errorf("payload input.from = %q, want the entered date %q", p.Input.From, want)
	}
	if p.Input.Amount != 10 || p.Input.Unit != "business_days" {
		t.Errorf("payload input = %+v, want the entered units verbatim", p.Input)
	}
	if len(p.Input.Scopes) != 1 || p.Input.Scopes[0] != "state" {
		t.Errorf("payload input.scopes = %v, want the entered tokens", p.Input.Scopes)
	}
	if p.Input.ExtraNonWorking == nil {
		t.Error("payload input.extra_non_working = nil, want an empty array on the wire")
	}
	if len(p.Skipped) != len(res.Skipped) {
		t.Fatalf("payload skipped = %d days, want the %d the engine skipped", len(p.Skipped), len(res.Skipped))
	}
	first := p.Skipped[0]
	if want := "2026-12-19"; first.Date != want {
		t.Errorf("payload skipped[0].date = %q, want %q", first.Date, want)
	}
	if first.Reason != "Fin de semana" {
		t.Errorf("payload skipped[0].reason = %q, want the display reason", first.Reason)
	}
	if first.Source != "BOE-A-2025-23702" {
		t.Errorf("payload skipped[0].source = %q, want the resolution identifier (§4.3)", first.Source)
	}
}

// --- validation: a wrong entry is a usage error, never a guess ---

func TestDeadlineRejectsHoursUnit(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2026-12-18",
		Amount: 5,
		Unit:   "hours",
		Scopes: []string{"state"},
	})
	assertUsage(t, err, "hours")
}

func TestDeadlineRejectsUnknownUnit(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From: "", Amount: 1, Unit: "weeks", Scopes: []string{"state"},
	})
	assertUsage(t, err, "business_days")
}

func TestDeadlineRejectsUnknownScope(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2026-01-08",
		Amount: 1,
		Unit:   "business_days",
		Scopes: []string{"region:XX"},
	})
	assertUsage(t, err, "region:AN")
	if !strings.Contains(err.(errs.Error).Message, "state") {
		t.Error("the error must name the scopes that exist today")
	}
}

func TestDeadlineRejectsMoreThanTwoScopes(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2026-01-08",
		Amount: 1,
		Unit:   "business_days",
		Scopes: []string{"state", "region:AN", "region:AR"},
	})
	assertUsage(t, err, "two")
}

func TestDeadlineRejectsDuplicatedScope(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2026-01-08",
		Amount: 1,
		Unit:   "business_days",
		Scopes: []string{"state", "state"},
	})
	assertUsage(t, err, "different")
}

func TestDeadlineRejectsBadDate(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "18/12/2026",
		Amount: 1,
		Unit:   "business_days",
		Scopes: []string{"state"},
	})
	assertUsage(t, err, "YYYY-MM-DD")
}

func TestDeadlineRejectsZeroAmount(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2026-12-18",
		Amount: 0,
		Unit:   "business_days",
		Scopes: []string{"state"},
	})
	assertUsage(t, err, "--amount")
}

func TestDeadlineRejectsBadExtraDate(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:            "2026-12-18",
		Amount:          1,
		Unit:            "business_days",
		Scopes:          []string{"state"},
		ExtraNonWorking: []string{"19-12-2026"},
	})
	assertUsage(t, err, "YYYY-MM-DD")
}

func assertUsage(t *testing.T, err error, needle string) {
	t.Helper()
	if err == nil {
		t.Fatalf("nil error, want a usage error naming %q", needle)
	}
	e, ok := err.(errs.Error) //nolint:errorlint // the constructor returns the concrete type
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error = %v (%T), want type usage", err, err)
	}
	if e.ExitCode != errs.ExitUsage {
		t.Errorf("exit code = %d, want 2", e.ExitCode)
	}
	if !strings.Contains(e.Message, needle) {
		t.Errorf("message %q does not name %q", e.Message, needle)
	}
}

// TestDeadlineCalendarMissingIsTheManualExample ties the §6.3 example to the
// failure this command really produces (REF-05). Its input is the captured one:
// region:AN has no transcribed calendar for 2028 (data/calendarios/), which is
// the precondition that makes this the calendar_missing case; transcribing that
// calendar moves the example with it. The manual quotes one
// calendar_missing envelope as the contract example and its golden is
// testdata/render/error-calendar-missing.json; before REF-05 that example was
// invented (a Spanish message and a flag the binary never had), so nothing
// could notice it drifting. A reworded message or hint now breaks here until
// the example, its golden and the captured output are regenerated together.
func TestDeadlineCalendarMissingIsTheManualExample(t *testing.T) {
	_, failure := Deadline(DeadlineInput{
		From:   "2028-01-10",
		Amount: 5,
		Unit:   "business_days",
		Scopes: []string{"region:AN"},
	})
	var e errs.Error
	if !errors.As(failure, &e) {
		t.Fatalf("Deadline: error %v (%T), want the typed calendar_missing failure", failure, failure)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "render", "error-calendar-missing.json"))
	if err != nil {
		t.Fatalf("read the §6.3 example golden: %v", err)
	}
	var golden struct {
		Error errs.Error `json:"error"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatalf("decode the §6.3 example golden: %v", err)
	}
	if e != golden.Error {
		t.Errorf("the §6.3 example and the real failure disagree: real %#v, want %#v", e, golden.Error)
	}
}

// REF-08: the --assume-no-holidays emergency exit reaches the engine
// through this use case and comes back marked provisional, never silent.
// The entry is the plz38 reference case (docs/plazos.md §3.6): the
// notification of 2031-12-10 crossing into 2032, a civil year no state
// calendar of the binary covers.
func TestDeadlineAssumeNoHolidaysComputesProvisional(t *testing.T) {
	res, err := Deadline(DeadlineInput{
		From:             "2031-12-10",
		Amount:           17,
		Unit:             "business_days",
		Scopes:           []string{"state"},
		AssumeNoHolidays: true,
	})
	if err != nil {
		t.Fatalf("Deadline with the flag: %v", err)
	}
	if res.Status != "provisional" {
		t.Errorf("status = %s, want provisional (REF-08 S3)", res.Status)
	}
	if want := "2032-01-02"; !res.HasDeadline || civil(res.Deadline) != want {
		t.Errorf("deadline = %s, want %s (plz38)", civil(res.Deadline), want)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "calendar_assumed") {
		t.Errorf("warnings = %v, want the engine's calendar_assumed one (S5)", res.Warnings)
	}
	for _, d := range []string{"2031-12-13", "2031-12-20", "2031-12-27", "2031-12-28"} {
		if !containsDate(res.Skipped, d) {
			t.Errorf("skipped = %v, must jump the non-countable day %s", rowDates(res.Skipped), d)
		}
	}
	for _, row := range res.Skipped {
		if row.Motive != "weekend" {
			t.Errorf("skipped day %s carries motive %s, want weekend only: under the flag no declared holiday is subtracted", civil(row.Date), row.Motive)
		}
	}
	// The count took no verdict from any calendar, so no official source
	// may be cited for it and no snapshot can stamp its data (P-05, P-06).
	if len(res.Sources) != 0 || res.DataAsOf != "" {
		t.Errorf("sources = %v data_as_of = %q, want none: no calendar contributed a verdict", res.Sources, res.DataAsOf)
	}
}

func containsDate(rows []SkippedRow, d string) bool {
	for _, r := range rows {
		if civil(r.Date) == d {
			return true
		}
	}
	return false
}

// Without the flag the same entry stays exactly the calendar_missing
// failure it was before REF-08: the flag is the only exit and it never
// changes a computation without being asked for.
func TestDeadlineWithoutTheFlagStaysCalendarMissing(t *testing.T) {
	_, err := Deadline(DeadlineInput{
		From:   "2031-12-10",
		Amount: 17,
		Unit:   "business_days",
		Scopes: []string{"state"},
	})
	var e errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeCalendarMissing {
		t.Fatalf("error = %v (%T), want typed calendar_missing", err, err)
	}
}

// --- helpers ---

func civil(t time.Time) string { return t.UTC().Format("2006-01-02") }

func rowDates(rows []SkippedRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, civil(r.Date))
	}
	return out
}
