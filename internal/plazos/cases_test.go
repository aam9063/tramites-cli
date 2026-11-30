package plazos

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// This test runs the reference cases of testdata/plazos/ against the engine
// (docs/plazos.md §5: the cases are the contract, and no case is ever edited
// to make a test pass). It covers slice A of odd/tasks/PLZ-01-motor.md —
// business days and natural days only. Cases owned by the other slices are
// skipped explicitly with the slice that will implement them:
//
//	slice A (this test): plz01–plz06, plz15, plz18–plz20
//	slice B: months and years with the anchoring of art. 30.4 (plz07–plz14,
//	         plz25)
//	slice C: hours (24-hour limit, over-24 refused, art. 30.1), electronic
//	         filing on a non-working day (art. 31.2.b) and the presumed act
//	         (plz16, plz17, plz21–plz24, plz26–plz28, plz31)
//	slice D: extensions under docs/plazos.md §3.0 (plz29, plz30, plz32,
//	         plz33)
var sliceOfCase = map[string]struct {
	letter string
	what   string
}{
	"plz07": {"B", "months (art. 30.4)"},
	"plz08": {"B", "months (art. 30.4)"},
	"plz09": {"B", "months crossing the year (art. 30.4)"},
	"plz10": {"B", "months on a weekend (art. 30.4 + 30.5)"},
	"plz11": {"B", "months anchored to the notification day (art. 30.4)"},
	"plz12": {"B", "years (art. 30.4)"},
	"plz13": {"B", "years after a leap year (art. 30.4)"},
	"plz14": {"B", "years on a Sunday (art. 30.4 + 30.5)"},
	"plz25": {"B", "months with a nonexistent day (art. 30.4)"},
	"plz16": {"C", "electronic filing on a non-working day (art. 31.2.b)"},
	"plz17": {"C", "electronic filing on a non-working day, hours (art. 31.2.b + 30.1)"},
	"plz21": {"C", "hours within one working day (art. 30.1)"},
	"plz22": {"C", "hours across a weekend (art. 30.1)"},
	"plz23": {"C", "hours exactly 24 (art. 30.1)"},
	"plz24": {"C", "hours over 24 refused (art. 30.1)"},
	"plz26": {"C", "hours crossing the year (art. 30.1)"},
	"plz27": {"C", "hours across midnight (art. 30.1)"},
	"plz28": {"C", "electronic filing at year end (art. 31.2.b)"},
	"plz31": {"C", "presumed act: no deadline (arts. 122.1, 124.1)"},
	"plz29": {"D", "extension of half the deadline (art. 32.1)"},
	"plz30": {"D", "appeal deadlines with extension notice (arts. 122.1, 124.1)"},
	"plz32": {"D", "extension granted after the deadline (art. 32.3)"},
	"plz33": {"D", "extension cap: half of 5 business days (art. 32.1)"},
}

// caseDoc mirrors one JSON file of testdata/plazos/ (docs/plazos.md §5).
type caseDoc struct {
	ID      string `json:"id"`
	RuleRef string `json:"rule_ref"`
	Input   struct {
		Trigger     string `json:"trigger"`
		TriggerDate string `json:"trigger_date"`
		Amount      int    `json:"amount"`
		Unit        string `json:"unit"`
		// Art. 30.6 profiles: names of the two calendars of the case.
		InterestedPartyCalendar string `json:"interested_party_calendar"`
		BodyCalendar            string `json:"body_calendar"`
	} `json:"input"`
	Calendar struct {
		Kind             string   `json:"kind"`
		ExcludedWeekdays []string `json:"excluded_weekdays"`
		ExcludedDates    []string `json:"excluded_dates"`
		Scopes           map[string]struct {
			ExcludedDates []string `json:"excluded_dates"`
		} `json:"scopes"`
	} `json:"calendar"`
	Expected struct {
		Rule     string `json:"rule"`
		StartsOn string `json:"starts_on"`
		Skipped  []struct {
			Date   string `json:"date"`
			Motive string `json:"motive"`
		} `json:"skipped"`
		Deadline struct {
			Date string `json:"date"`
			Type string `json:"type"`
		} `json:"deadline"`
		Status string `json:"status"`
	} `json:"expected"`
}

// fixtureCalendar adapts the calendar a case declares to the Calendar
// injection of the engine. It is a pure in-memory test double: it never
// touches files or the network.
type fixtureCalendar struct {
	excludedDates    map[string]bool
	excludedWeekdays map[time.Weekday]bool
	source           string
}

func (c fixtureCalendar) NonWorking(day Date) (DayVerdict, bool) {
	src := c.source
	if src == "" {
		src = "calendar"
	}
	if c.excludedDates[day.String()] {
		return DayVerdict{NonWorking: true, Motive: MotiveFixtureHoliday, Source: src}, true
	}
	if c.excludedWeekdays[day.Weekday()] {
		return DayVerdict{NonWorking: true, Motive: MotiveWeekend, Source: src}, true
	}
	return DayVerdict{}, true
}

var weekdayNames = map[string]time.Weekday{
	"monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday,
	"thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday,
	"sunday": time.Sunday,
}

func weekdaySet(names []string) map[time.Weekday]bool {
	set := make(map[time.Weekday]bool, len(names))
	for _, n := range names {
		day, ok := weekdayNames[strings.ToLower(strings.TrimSpace(n))]
		if !ok {
			panic(fmt.Sprintf("test calendar: unknown weekday %q", n))
		}
		set[day] = true
	}
	return set
}

func dateSet(dates []string, kind string) map[string]bool {
	set := make(map[string]bool, len(dates))
	for _, d := range dates {
		if _, err := ParseDate(d); err != nil {
			panic(fmt.Sprintf("test calendar %s: invalid date %q", kind, d))
		}
		set[d] = true
	}
	return set
}

// calendarsFromDoc builds the injected calendars of a case: one per art.
// 30.6 side when the case declares two profiles, otherwise a single one.
func calendarsFromDoc(doc caseDoc) (interested, body Calendar) {
	if doc.Input.BodyCalendar == "" {
		return fixtureCalendar{
			excludedDates:    dateSet(doc.Calendar.ExcludedDates, doc.Calendar.Kind),
			excludedWeekdays: weekdaySet(doc.Calendar.ExcludedWeekdays),
		}, nil
	}
	interestedScopes := doc.Calendar.Scopes["interested_party"]
	bodyScopes := doc.Calendar.Scopes["body"]
	return fixtureCalendar{
			excludedDates:    dateSet(interestedScopes.ExcludedDates, doc.Calendar.Kind),
			excludedWeekdays: weekdaySet(doc.Calendar.ExcludedWeekdays),
			source:           "calendar:interested_party",
		}, fixtureCalendar{
			excludedDates:    dateSet(bodyScopes.ExcludedDates, doc.Calendar.Kind),
			excludedWeekdays: weekdaySet(doc.Calendar.ExcludedWeekdays),
			source:           "calendar:body",
		}
}

// ruleArticles extracts the article citations of a rule string such as
// "art. 30.6 + art. 30.3".
var ruleArticles = regexp.MustCompile(`art\. 30\.\d`)

func TestReferenceCasesSliceA(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "testdata", "plazos", "*.json"))
	if err != nil {
		t.Fatalf("glob reference cases: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("no reference cases found under testdata/plazos/")
	}

	executed := 0
	skipped := 0
	for _, p := range paths {
		p := p
		base := strings.TrimSuffix(filepath.Base(p), ".json")
		name := strings.SplitN(base, "-", 2)[0] // "plz01" from "plz01-business-days-simple"

		owning, skip := sliceOfCase[name]
		if !skip {
			t.Run(name, func(t *testing.T) { runCase(t, p) })
			executed++
		} else {
			t.Run(name, func(t *testing.T) {
				// Owned by another slice: slice A computes days only
				// (odd/tasks/PLZ-01-motor.md, L2 table).
				t.Skipf("case %s belongs to slice %s (%s), not to slice A (days only)", name, owning.letter, owning.what)
			})
			skipped++
		}
	}
	t.Logf("reference cases: %d total, %d executed by slice A, %d skipped for slices B/C/D", len(paths), executed, skipped)
}

func runCase(t *testing.T, path string) {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read case: %v", err)
	}
	var doc caseDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse case %s: %v", path, err)
	}
	prefix := strings.SplitN(doc.ID, "-", 2)[0]
	if owning, skip := sliceOfCase[prefix]; skip {
		t.Skipf("case %s belongs to slice %s (%s), not to slice A (days only)", doc.ID, owning.letter, owning.what)
	}

	occurredOn, err := ParseDate(doc.Input.TriggerDate)
	if err != nil {
		t.Fatalf("parse trigger_date: %v", err)
	}
	interested, body := calendarsFromDoc(doc)

	input := Input{
		Trigger:      Trigger(doc.Input.Trigger),
		OccurredOn:   occurredOn,
		Amount:       doc.Input.Amount,
		Unit:         Unit(doc.Input.Unit),
		Calendar:     interested,
		BodyCalendar: body,
	}
	res := Compute(input)
	compareResult(t, doc, res)

	// Determinism: no map iteration for ordering, same input, same result.
	again := Compute(input)
	if !resultsEqual(res, again) {
		t.Errorf("engine is not deterministic between two identical runs:\nfirst  %+v\nsecond %+v", res, again)
	}
}

func compareResult(t *testing.T, doc caseDoc, res Result) {
	t.Helper()

	// Status.
	wantStatus := Status(doc.Expected.Status)
	if res.Status != wantStatus {
		t.Errorf("want status %q, got %q", wantStatus, res.Status)
	}

	// Starts_on (art. 30.3): present even in skips, never edited.
	if res.StartsOn.String() != doc.Expected.StartsOn {
		t.Errorf("want starts_on %s, got %s", doc.Expected.StartsOn, res.StartsOn.String())
	}

	// Deadline: only a computed case has one.
	if doc.Expected.Status == "computed" {
		if res.Deadline == nil {
			t.Fatalf("want deadline %s, got no deadline (status %q)", doc.Expected.Deadline.Date, res.Status)
		}
		if res.Deadline.String() != doc.Expected.Deadline.Date {
			t.Errorf("want deadline %s, got %s", doc.Expected.Deadline.Date, res.Deadline.String())
		}
	} else if res.Deadline != nil {
		t.Errorf("want no deadline, got %s", res.Deadline.String())
	}

	// Skipped[: full list, in order, with motive.
	if got, want := len(res.Skipped), len(doc.Expected.Skipped); got != want {
		t.Errorf("want %d skipped days, got %d: %+v", want, got, skipStrings(res.Skipped))
		return
	}
	for i, want := range doc.Expected.Skipped {
		got := res.Skipped[i]
		if got.Date.String() != want.Date {
			t.Errorf("skipped[%d]: want date %s, got %s", i, want.Date, got.Date.String())
		}
		if string(got.Motive) != want.Motive {
			t.Errorf("skipped[%d] %s: want motive %q, got %q", i, want.Date, want.Motive, got.Motive)
		}
	}

	// Rule: the case declares which articles it pins down; the engine must
	// have applied each of them. (The exact string of a case is its
	// narrative focus, not always the full applied set — the engine's
	// Articles is the complete list and the case's rule must be a subset.)
	applied := make(map[string]bool, len(res.Articles))
	for _, art := range res.Articles {
		applied[art] = true
	}
	for _, art := range ruleArticles.FindAllString(doc.Expected.Rule, -1) {
		if !applied[art] {
			t.Errorf("expected rule cites %s but the engine did not apply it (applied: %v)", art, res.Articles)
		}
	}
}

func skipStrings(sk []SkippedDay) []string {
	out := make([]string, len(sk))
	for i, d := range sk {
		out[i] = d.Date.String() + "/" + string(d.Motive)
	}
	return out
}

func resultsEqual(a, b Result) bool {
	if a.Status != b.Status || a.Rule != b.Rule || a.StartsOn != b.StartsOn {
		return false
	}
	if (a.Deadline == nil) != (b.Deadline == nil) {
		return false
	}
	if a.Deadline != nil && *a.Deadline != *b.Deadline {
		return false
	}
	if !slices.Equal(a.Articles, b.Articles) || !slices.Equal(a.Warnings, b.Warnings) {
		return false
	}
	if !slices.Equal(a.Skipped, b.Skipped) {
		return false
	}
	return true
}
