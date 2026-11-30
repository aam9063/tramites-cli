package calendar

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// mustDate parses the canonical YYYY-MM-DD form or fails the test.
func mustDate(t *testing.T, s string) plazos.Date {
	t.Helper()
	d, err := plazos.ParseDate(s)
	if err != nil {
		t.Fatalf("test bug: bad date literal %q: %v", s, err)
	}
	return d
}

// wantsInternal asserts the error is a typed internal failure: a broken
// calendar is the program's problem, not the user's.
func wantsInternal(t *testing.T, err error) errs.Error {
	t.Helper()
	if err == nil {
		t.Fatal("expected a typed error, got nil")
	}
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("error %v is not an errs.Error", err)
	}
	if typed.Type != errs.TypeInternal {
		t.Errorf("error type = %q, want %q", typed.Type, errs.TypeInternal)
	}
	return typed
}

// sampleYAML builds a state.yaml document: a valid default whose scope,
// year, weekly rule and day blocks can each be replaced by a variant.
func sampleYAML(t *testing.T, header, weeklyBlock, dayBlocks string) []byte {
	t.Helper()
	// header is "<scope>\n<year>"; the two lines are each a YAML key.
	return []byte("scope: " + strings.Replace(header, "\n", "\nyear: ", 1) + `
source:
  resolution: Resolución de prueba, de la Secretaría de Estado
  identifier: TEST-1
  publication_date: "2026-11-24"
  url: https://example.test/boe/TEST-1
  attribution: "Fuente de los datos: ejemplo de prueba"
  transcription_date: "2026-11-30"` + weeklyBlock + `
days:` + dayBlocks)
}

func sampleValid(t *testing.T) []byte {
	t.Helper()
	return sampleYAML(t, stateHeader, stateWeekly, sampleDayBlock)
}

const (
	stateHeader    = "state\n2026"
	stateWeekly    = "\nweekly_non_working: [saturday, sunday]"
	sampleDayBlock = `
  - date: 2026-01-01
    reason: "Inhábil en todo el territorio nacional."
    url: https://example.test/boe/TEST-1`
)

// --- the repository gate (wired into scripts/check.sh) ---

// TestRepositoryCalendarsLoadAndValidate loads every YAML file under
// data/calendarios/ — the real transcription — and demands both a clean
// parse and a clean validation. A real file failing here is reported,
// never loosened around (CAL-01 rules: the file is the source of truth).
func TestRepositoryCalendarsLoadAndValidate(t *testing.T) {
	cals := repositoryCalendars(t)

	years := map[int]bool{}
	for i := range cals {
		years[cals[i].Year] = true
	}
	for _, want := range []int{2026, 2027} {
		if !years[want] {
			t.Errorf("calendar for year %d expected among the loaded files", want)
		}
	}

	idx, err := NewIndex(cals...)
	if err != nil {
		t.Fatalf("indexing the real calendars: %v", err)
	}
	lookup := idx.NewLookup(ScopeState)

	v, ok := lookup.NonWorking(mustDate(t, "2026-01-01"))
	if !ok || !v.NonWorking {
		t.Errorf("2026-01-01: %+v ok=%v, want a non-working answer", v, ok)
	}
	v, ok = lookup.NonWorking(mustDate(t, "2026-02-16"))
	if !ok {
		t.Fatalf("2026-02-16: lookup refused the answer, want ok")
	}
	if v.NonWorking {
		t.Errorf("2026-02-16: %+v, want a working day", v)
	}
}

// repositoryCalendars reads and validates every YAML under
// ../../data/calendarios/, failing the test on the first broken file.
func repositoryCalendars(t *testing.T) []Calendar {
	t.Helper()
	root := filepath.Join("..", "..", "data", "calendarios")
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}
	if len(files) == 0 {
		t.Fatalf("no YAML calendars under %s", root)
	}
	var cals []Calendar
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		cal, err := Parse(data)
		if err != nil {
			t.Fatalf("%s failed to load and validate: %v", path, err)
		}
		if err := Validate(cal); err != nil {
			t.Fatalf("%s did not validate: %v", path, err)
		}
		cals = append(cals, cal)
	}
	return cals
}

// --- each hard rule of the validator ---

// TestParseRefusesBrokenCalendars is table-driven over the validation
// rules. The weekly-rule and motive cases are the RED guards for the two
// PLZ-01 gaps: if either requirement were dropped, its case still fails.
func TestParseRefusesBrokenCalendars(t *testing.T) {
	day := func(date, reason, url string) string {
		return fmt.Sprintf("\n  - date: %s\n    reason: \"%s\"\n    url: %s", date, reason, url)
	}
	cases := []struct {
		name    string
		weekly  string
		days    []string
		scope   string
		wantMsg string
	}{
		{
			name:    "no weekly rule is refused (PLZ-01 gap 1)",
			weekly:  "",
			days:    []string{day("2026-01-01", "Inhábil en todo el territorio nacional.", "https://example.test/boe/TEST-1")},
			scope:   "state",
			wantMsg: "weekly_non_working",
		},
		{
			name:    "day without motive is refused (PLZ-01 gap 2)",
			weekly:  stateWeekly,
			days:    []string{day("2026-01-01", "", "https://example.test/boe/TEST-1")},
			scope:   "state",
			wantMsg: "motive",
		},
		{
			name:    "day without official URL is refused",
			weekly:  stateWeekly,
			days:    []string{day("2026-01-01", "Inhábil en todo el territorio nacional.", "")},
			scope:   "state",
			wantMsg: "URL",
		},
		{
			name:    "31 february is refused",
			weekly:  stateWeekly,
			days:    []string{day(`"2026-02-31"`, "Inhábil en todo el territorio nacional.", "https://example.test/boe/TEST-1")},
			scope:   "state",
			wantMsg: "is not a valid calendar date",
		},
		{
			name:   "31 february outside quotes is refused at decode time",
			weekly: stateWeekly,
			days:   []string{day("2026-02-31", "Inhábil en todo el territorio nacional.", "https://example.test/boe/TEST-1")},
			scope:  "state",
		},
		{
			name:   "duplicated date is refused",
			weekly: stateWeekly,
			days: []string{
				day("2026-01-01", "Inhábil en todo el territorio nacional.", "https://example.test/boe/TEST-1"),
				day("2026-01-01", "Otro motivo distinto.", "https://example.test/boe/TEST-1"),
			},
			scope:   "state",
			wantMsg: "duplicated",
		},
		{
			name:    "unknown weekly token is refused",
			weekly:  "\nweekly_non_working: [saturday, sabbath]",
			days:    []string{day("2026-01-01", "Inhábil en todo el territorio nacional.", "https://example.test/boe/TEST-1")},
			scope:   "state",
			wantMsg: "weekly_non_working",
		},
		{
			name:   "missing scope is refused",
			weekly: stateWeekly,
			days:   []string{day("2026-01-01", "Inhábil en todo el territorio nacional.", "https://example.test/boe/TEST-1")},
			scope:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := sampleYAML(t, tc.scope+"\n2026", tc.weekly, strings.Join(tc.days, ""))
			_, err := Parse(data)
			typed := wantsInternal(t, err)
			if tc.wantMsg != "" && !strings.Contains(typed.Message, tc.wantMsg) {
				t.Errorf("error message %q does not mention %q", typed.Message, tc.wantMsg)
			}
		})
	}
}

// --- the plazos.Calendar contract ---

// TestLookupAnswersTheEngine covers the plazos.Calendar contract: motive
// and source for declared days, a working day, and ok=false — engine
// calendar_missing — when the year is not loaded.
func TestLookupAnswersTheEngine(t *testing.T) {
	cal, err := Parse(sampleValid(t))
	if err != nil {
		t.Fatalf("sample failed to parse: %v", err)
	}
	idx, err := NewIndex(cal)
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	var lookup plazos.Calendar = idx.NewLookup(ScopeState)

	v, ok := lookup.NonWorking(mustDate(t, "2026-01-01"))
	if !ok {
		t.Fatalf("2026-01-01: lookup refused the answer, want ok")
	}
	if !v.NonWorking || v.Motive != plazos.MotiveHoliday || v.Source != "https://example.test/boe/TEST-1" {
		t.Errorf("2026-01-01: %+v, want non-working holiday with the day's URL as source", v)
	}

	v, ok = lookup.NonWorking(mustDate(t, "2026-02-16"))
	if !ok {
		t.Fatalf("2026-02-16: lookup refused the answer, want ok")
	}
	if v.NonWorking {
		t.Errorf("2026-02-16: %+v, want a working day", v)
	}

	if _, ok := lookup.NonWorking(mustDate(t, "2029-05-02")); ok {
		t.Errorf("2029-05-02: lookup answered without a calendar for that year, want ok=false")
	}
}

// TestWeeklyRuleIsTheWeekendMotive pins 25 December 2027 against the real
// 2027 file: a Saturday, deliberately absent from days[], non-working
// because of the weekly rule — motive weekend, never holiday.
func TestWeeklyRuleIsTheWeekendMotive(t *testing.T) {
	cals := repositoryCalendars(t)
	var cal2027 Calendar
	for _, c := range cals {
		if c.Year == 2027 {
			cal2027 = c
		}
	}
	day := mustDate(t, "2027-12-25")
	if day.Weekday() != time.Saturday {
		t.Fatalf("test premise: 2027-12-25 must be Saturday, got %s", day.Weekday())
	}
	for _, d := range cal2027.Days {
		if d.Date == day {
			t.Fatalf("test premise: %s must be absent from days[]", day)
		}
	}
	idx, err := NewIndex(cals...)
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	v, ok := idx.NewLookup(ScopeState).NonWorking(day)
	if !ok {
		t.Fatalf("2027-12-25: lookup refused, want ok")
	}
	if !v.NonWorking {
		t.Errorf("2027-12-25: %+v, want non-working", v)
	}
	if v.Motive != plazos.MotiveWeekend {
		t.Errorf("2027-12-25: motive %q, want %q — non-working because of the weekly rule", v.Motive, plazos.MotiveWeekend)
	}
	if v.Source == "" {
		t.Errorf("2027-12-25: empty source")
	}
}

// TestNeverReturnsAnEmptyMotive sweeps every day of the covered years:
// any non-working verdict carries motive and source (requirement 2 at
// the point of use).
func TestNeverReturnsAnEmptyMotive(t *testing.T) {
	cals := repositoryCalendars(t)
	idx, err := NewIndex(cals...)
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	lookup := idx.NewLookup(ScopeState)
	for _, cal := range cals {
		for m := 1; m <= 12; m++ {
			for d := 1; d <= 31; d++ {
				day, err := plazos.ParseDate(fmt.Sprintf("%d-%02d-%02d", cal.Year, m, d))
				if err != nil {
					continue // the day does not exist; no verdict possible
				}
				verdict, ok := lookup.NonWorking(day)
				if !ok {
					t.Fatalf("%s: calendar for year %d must be loaded", day, day.Year)
				}
				if verdict.NonWorking && (verdict.Motive == "" || verdict.Source == "") {
					t.Errorf("%s: non-working verdict %+v has no motive or no source", day, verdict)
				}
			}
		}
	}
}

// --- index construction ---

// TestIndexRefusesDuplicateScopeYear: the lookup would have to guess.
func TestIndexRefusesDuplicateScopeYear(t *testing.T) {
	cal, err := Parse(sampleValid(t))
	if err != nil {
		t.Fatalf("sample: %v", err)
	}
	dup, err := Parse(sampleValid(t))
	if err != nil {
		t.Fatalf("sample: %v", err)
	}
	_, err = NewIndex(cal, dup)
	wantsInternal(t, err)
}

// TestValidateInsistsOnWeeklyRule is requirement 1 checked directly on a
// Calendar value, not only through YAML decoding.
func TestValidateInsistsOnWeeklyRule(t *testing.T) {
	cal := Calendar{
		Scope: ScopeState,
		Year:  2026,
		Source: Source{
			URL: "https://example.test/boe/TEST-1",
		},
		Days: []Day{{
			Date:   mustDate(t, "2026-01-01"),
			Reason: "Inhábil en todo el territorio nacional.",
			URL:    "https://example.test/boe/TEST-1",
		}},
	}
	typed := wantsInternal(t, Validate(cal))
	if !strings.Contains(typed.Message, "weekly_non_working") {
		t.Errorf("error message %q does not mention weekly_non_working", typed.Message)
	}

	cal.WeeklyNonWorking = []time.Weekday{time.Saturday, time.Sunday}
	if err := Validate(cal); err != nil {
		t.Errorf("calendar with the weekly rule refused: %v", err)
	}
}

// TestScopeAndYearResolution: the lookup keys are (scope, year); a second
// scope's calendar does not answer for the first one.
func TestScopeAndYearResolution(t *testing.T) {
	aut, err := Parse(sampleYAML(t, "autonomic\n2026", stateWeekly, sampleDayBlock))
	if err != nil {
		t.Fatalf("autonomic sample: %v", err)
	}
	cal, err := Parse(sampleValid(t))
	if err != nil {
		t.Fatalf("sample: %v", err)
	}
	idx, err := NewIndex(cal, aut)
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	v, ok := idx.NewLookup(ScopeState).NonWorking(mustDate(t, "2026-01-01"))
	if !ok || !v.NonWorking {
		t.Errorf("state lookup: %+v ok=%v, want non-working", v, ok)
	}
	// The autonomic calendar answers a different timestamp... no: it
	// answers its own year, but only its own scope.
	if _, ok := idx.NewLookup("local").NonWorking(mustDate(t, "2026-01-01")); ok {
		t.Errorf("local scope answered while no local calendar is loaded, want ok=false")
	}
}

// TestHolidayOnAWeekendIsAccepted: a real holiday can fall on a Saturday — 28
// February 2026 is Día de Andalucía — and the official resolution lists it. The
// first version of this validator refused such days, which meant it refused
// real official data. What must still hold is that the day keeps its motive and
// its own URL, so nothing is invented.
func TestHolidayOnAWeekendIsAccepted(t *testing.T) {
	doc := sampleYAML(t, "region:AN"+"\n"+"2026", stateWeekly, `
  - date: 2026-02-28
    reason: "Día de Andalucía."
    url: https://example.test/boja/TEST-1`)

	cal, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("a declared holiday on a Saturday must be accepted, got: %v", err)
	}
	if len(cal.Days) != 1 {
		t.Fatalf("want the day kept, got %d days", len(cal.Days))
	}
	if cal.Days[0].Reason == "" || cal.Days[0].URL == "" {
		t.Errorf("the day must keep its motive and URL, got %+v", cal.Days[0])
	}
}

// TestRegionalCalendarsKeepTheNationalWorkingDays: a regional calendar answers
// only for itself — there is no fallback to the state file — so a regional file
// that forgets a national holiday makes the engine count that day as working
// for that scope. This guards the next batches: every regional calendar must
// declare every national day that falls on a weekday.
//
// National days that fall on a weekend are excluded from the check on purpose:
// communities move or substitute them (1 November 2026 is a Sunday and the
// files declare 2 November instead), and that is declared day by day in each
// file.
func TestRegionalCalendarsKeepTheNationalWorkingDays(t *testing.T) {
	cals := repositoryCalendars(t)

	national := map[int][]Day{}
	for _, c := range cals {
		if c.Scope != ScopeState {
			continue
		}
		for _, d := range c.Days {
			if wd := d.Date.Weekday(); wd != time.Saturday && wd != time.Sunday {
				national[c.Year] = append(national[c.Year], d)
			}
		}
	}
	if len(national) == 0 {
		t.Fatal("no state calendar found: the cross-check would pass over nothing")
	}

	for _, c := range cals {
		if c.Scope == ScopeState {
			continue
		}
		declared := map[plazos.Date]bool{}
		for _, d := range c.Days {
			declared[d.Date] = true
		}
		for _, nat := range national[c.Year] {
			if !declared[nat.Date] {
				t.Errorf("%s %d does not declare the national day %s (%s): a regional calendar has no fallback to the state file, so that day would be counted as working",
					c.Scope, c.Year, nat.Date, nat.Reason)
			}
		}
	}
}
