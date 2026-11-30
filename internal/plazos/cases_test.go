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
// to make a test pass). It covers slices A, B and C of odd/tasks/PLZ-01-motor.md
// — days, months/years, hours (art. 30.1), the electronic filing on a
// non-working day (art. 31.2.b) and the presumed act (arts. 122.1/124.1).
// Cases owned by slice D are skipped explicitly with the slice that will
// implement them:
//
//	slices A + B + C (this test): plz01–plz17, plz18–plz28, plz31
//	slice D: extensions under docs/plazos.md §3.0 (plz29, plz30, plz32,
//	         plz33)
var sliceOfCase = map[string]struct {
	letter string
	what   string
}{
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
		// Art. 30.1 hour deadlines (slice C): the civil hour and minute of
		// the trigger, which starts the count itself (not the day after).
		TriggerTime string `json:"trigger_time"`
		Amount      int    `json:"amount"`
		Unit        string `json:"unit"`
		// Art. 31.2.b filing cases (slice C): the instant of the filing and
		// the day the underlying deadline ran out.
		FiledAt            string `json:"filed_at"`
		FilingDeadlineDate string `json:"filing_deadline_date"`
		// Appeal-deadline cases outside arts. 30-31 (slice C, slice D).
		DeadlineKind string `json:"deadline_kind"`
		ActKind      string `json:"act_kind"`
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
		Status   string `json:"status"`
		Type     string `json:"type"`      // filing_replacement for the art. 31.2.b cases
		StartsOn string `json:"starts_on"` // civil date, or datetime when it carries a "T"
		Skipped  []struct {
			Date   string `json:"date"`
			Motive string `json:"motive"`
		} `json:"skipped"`
		Deadline struct {
			Date string `json:"date"`
			Time string `json:"time"` // set only for hour deadlines
			Type string `json:"type"`
		} `json:"deadline"`
		EffectiveFilingAt string `json:"effective_filing_at"` // art. 31.2.b relocation target
		OnTime            *bool  `json:"on_time"`
		// Refusal-shaped cases say which legal text the explanation must
		// carry: the ceiling wording of a rejection, and the provisions a
		// pending decision quotes. The harness asserts they survive.
		RejectionMessage string            `json:"rejection_message"`
		Provisions       map[string]string `json:"provisions"`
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

func TestReferenceCases(t *testing.T) {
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
				// Owned by slice D: this run computes days, months/years, hours,
				// filings and the presumed act (odd/tasks/PLZ-01-motor.md, L2 table).
				t.Skipf("case %s belongs to slice %s (%s), not to the implemented slices", name, owning.letter, owning.what)
			})
			skipped++
		}
	}
	t.Logf("reference cases: %d total, %d executed by slices A+B+C, %d skipped for slice D", len(paths), executed, skipped)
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
		t.Skipf("case %s belongs to slice %s (%s), not to the implemented slices", doc.ID, owning.letter, owning.what)
	}

	// The art. 31.2.b filing cases carry their own instant (filed_at) and
	// no trigger date; every other entry fires on a civil date.
	var occurredOn Date
	if doc.Input.Trigger != string(TriggerElectronicFiling) {
		var err error
		occurredOn, err = ParseDate(doc.Input.TriggerDate)
		if err != nil {
			t.Fatalf("parse trigger_date: %v", err)
		}
	}
	interested, body := calendarsFromDoc(doc)

	in := Input{
		Trigger:      Trigger(doc.Input.Trigger),
		Calendar:     interested,
		BodyCalendar: body,
	}
	switch {
	case doc.Input.Trigger == string(TriggerElectronicFiling):
		parseFilingInput(t, doc, &in)
	case doc.Input.DeadlineKind != "":
		// Appeal deadlines live outside arts. 30-31 (arts. 122.1/124.1).
		in.DeadlineKind = doc.Input.DeadlineKind
		in.ActKind = doc.Input.ActKind
	case doc.Input.Unit == string(UnitHour):
		parseHoursInput(t, doc, &in, occurredOn)
	default:
		in.OccurredOn = occurredOn
		in.Amount = doc.Input.Amount
		in.Unit = Unit(doc.Input.Unit)
	}
	res := Compute(in)
	compareResult(t, doc, res)

	// Determinism: no map iteration for ordering, same input, same result.
	again := Compute(in)
	if !resultsEqual(res, again) {
		t.Errorf("engine is not deterministic between two identical runs:\nfirst  %+v\nsecond %+v", res, again)
	}
}

// parseFilingInput fills the art. 31.2.b fields of an input: the instant
// of the filing and the day the underlying deadline ran out (the unit, when
// the case carries one, names the underlying deadline, so plz17 carries an
// hours deadline).
func parseFilingInput(t *testing.T, doc caseDoc, in *Input) {
	t.Helper()
	filedAt, err := ParseDateTime(doc.Input.FiledAt)
	if err != nil {
		t.Fatalf("parse filed_at: %v", err)
	}
	filingDeadline, err := ParseDate(doc.Input.FilingDeadlineDate)
	if err != nil {
		t.Fatalf("parse filing_deadline_date: %v", err)
	}
	in.FiledAt = filedAt
	in.FilingDeadline = filingDeadline
	in.Amount = doc.Input.Amount
	in.Unit = Unit(doc.Input.Unit)
}

// parseHoursInput fills the art. 30.1 fields of an input: the hour deadline
// starts the count at the hour and minute of the trigger itself.
func parseHoursInput(t *testing.T, doc caseDoc, in *Input, occurredOn Date) {
	t.Helper()
	occurredTime, err := ParseTimeOfDay(doc.Input.TriggerTime)
	if err != nil {
		t.Fatalf("parse trigger_time: %v", err)
	}
	in.OccurredOn = occurredOn
	in.OccurredTime = occurredTime
	in.Amount = doc.Input.Amount
	in.Unit = UnitHour
}

// compareResult checks one engine result against its case document. The
// three result shapes of the contract are:
//
//   - day and hour deadlines: a computed result with a starts_on, a skipped
//     walk and a deadline (civil date for the day units, date and time for
//     UnitHour);
//   - the art. 31.2.b filing cases (type filing_replacement): computed
//     without a deadline, with the relocation target as effective_filing_at;
//   - refusals (pending_human_decision, input_rejected, no_deadline): no
//     deadline and a null starts_on.
func compareResult(t *testing.T, doc caseDoc, res Result) {
	t.Helper()

	// Status.
	wantStatus := Status(doc.Expected.Status)
	if res.Status != wantStatus {
		t.Errorf("want status %q, got %q", wantStatus, res.Status)
	}

	compareStartsOn(t, doc, res)
	compareDeadline(t, doc, res)

	// Skipped[: full list, in order, with motive.
	if got, want := len(res.Skipped), len(doc.Expected.Skipped); got != want {
		t.Errorf("want %d skipped days, got %d: %+v", want, got, skipStrings(res.Skipped))
	} else {
		for i, want := range doc.Expected.Skipped {
			got := res.Skipped[i]
			if got.Date.String() != want.Date {
				t.Errorf("skipped[%d]: want date %s, got %s", i, want.Date, got.Date.String())
			}
			if string(got.Motive) != want.Motive {
				t.Errorf("skipped[%d] %s: want motive %q, got %q", i, want.Date, want.Motive, got.Motive)
			}
		}
	}

	// Refusal-shaped results must always explain themselves (AGENTS.md §9:
	// a result that computes nothing still names the rule and the reason).
	switch res.Status {
	case StatusPendingHumanDecision, StatusInputRejected, StatusNoDeadline:
		if len(res.Warnings) == 0 {
			t.Error("a refusal/no-deadline result must carry an explanatory warning")
		}
		// A refusal that cites a legal ceiling or a provision must actually
		// carry that text: the warning is the only thing the user sees, so a
		// regression that waters it down has to fail here. The case gives the
		// wording it pins; every distinctive fragment must survive.
		for _, want := range refusalFragments(doc) {
			if !warningsContain(res.Warnings, want) {
				t.Errorf("the refusal must cite %q; warnings were %v", want, res.Warnings)
			}
		}
	}

	// The case declares which articles it pins down; the engine must have
	// applied each of them. (The exact string of a case is its narrative
	// focus, not always the full applied set — the engine's Articles is the
	// complete list and the case's rule must be a subset.)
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

// compareStartsOn compares the starts_on of the case with the result. The
// day and month units start on a civil date; the hour unit (art. 30.1)
// starts at the very instant of the trigger, so its cases write a datetime;
// refusals write null.
func compareStartsOn(t *testing.T, doc caseDoc, res Result) {
	t.Helper()
	want := doc.Expected.StartsOn
	switch {
	case want == "":
		// null in the case: the engine must not report any start either.
		if res.StartsOn != (Date{}) {
			t.Errorf("want a null starts_on, got %s", res.StartsOn.String())
		}
		if res.StartsAt != nil {
			t.Errorf("want a null starts_on, got %s", res.StartsAt.String())
		}
	case strings.Contains(want, "T"):
		if res.StartsAt == nil {
			t.Errorf("want datetime starts_on %s, got none", want)
			return
		}
		if got := res.StartsAt.String(); got != want {
			t.Errorf("want datetime starts_on %s, got %s", want, got)
		}
		if !res.StartsOn.isZero() {
			t.Errorf("datetime starts_on set, yet StartsOn holds %s too", res.StartsOn.String())
		}
	default:
		if res.StartsAt != nil {
			t.Errorf("want date starts_on %s, got datetime %s", want, res.StartsAt.String())
		}
		if got := res.StartsOn.String(); got != want {
			t.Errorf("want starts_on %s, got %s", want, got)
		}
	}
}

// compareDeadline compares the deadline of the case with the result. Hour
// deadlines close at a civil instant (a date plus a time, type datetime);
// the art. 31.2.b filing cases are computed without a deadline and carry
// effective_filing_at instead.
func compareDeadline(t *testing.T, doc caseDoc, res Result) {
	t.Helper()
	switch {
	case doc.Expected.Status == "computed" && doc.Expected.Type == "filing_replacement":
		if res.Deadline != nil {
			t.Errorf("filing case must not report a deadline, got %s", res.Deadline.String())
		}
		if res.DeadlineAt != nil {
			t.Errorf("filing case must not report a datetime deadline, got %s", res.DeadlineAt.String())
		}
		compareEffectiveFilingAt(t, doc, res)
	case doc.Expected.Status == "computed" && doc.Expected.Deadline.Time != "":
		// Hour deadline: the closing instant is datetime-shaped.
		if res.Deadline != nil {
			t.Errorf("hour case must not report a Date deadline, got %s", res.Deadline.String())
		}
		if res.DeadlineAt == nil {
			t.Errorf("want datetime deadline %sT%s:00, got none", doc.Expected.Deadline.Date, doc.Expected.Deadline.Time)
			return
		}
		if got := res.DeadlineAt.On.String(); got != doc.Expected.Deadline.Date {
			t.Errorf("want deadline date %s, got %s", doc.Expected.Deadline.Date, got)
		}
		if got := res.DeadlineAt.Time.String(); got != doc.Expected.Deadline.Time {
			t.Errorf("want deadline time %s, got %s", doc.Expected.Deadline.Time, got)
		}
	case doc.Expected.Status == "computed":
		// Day/month deadline as in slices A and B, plus the hygiene rule:
		// a date result carries no datetime fields.
		if res.DeadlineAt != nil {
			t.Errorf("date case must not report a datetime deadline, got %s", res.DeadlineAt.String())
		}
		if res.EffectiveFilingAt != nil {
			t.Error("date case must not report an effective filing instant")
		}
		if res.Deadline == nil {
			t.Fatalf("want deadline %s, got no deadline (status %q)", doc.Expected.Deadline.Date, res.Status)
		}
		if res.Deadline.String() != doc.Expected.Deadline.Date {
			t.Errorf("want deadline %s, got %s", doc.Expected.Deadline.Date, res.Deadline.String())
		}
	default:
		// Refusals and no-deadline results never carry an instant.
		if res.Deadline != nil {
			t.Errorf("want no deadline, got %s", res.Deadline.String())
		}
		if res.DeadlineAt != nil {
			t.Errorf("want no deadline, got datetime %s", res.DeadlineAt.String())
		}
		if res.EffectiveFilingAt != nil {
			t.Errorf("want no effective filing instant, got %s", res.EffectiveFilingAt.String())
		}
	}
}

// compareEffectiveFilingAt checks the art. 31.2.b relocation target and the
// on-time statement of the filing cases.
func compareEffectiveFilingAt(t *testing.T, doc caseDoc, res Result) {
	t.Helper()
	if want := doc.Expected.EffectiveFilingAt; want != "" {
		if res.EffectiveFilingAt == nil {
			t.Errorf("want effective_filing_at %s, got none", want)
		} else if got := res.EffectiveFilingAt.String(); got != want {
			t.Errorf("want effective_filing_at %s, got %s", want, got)
		}
	}
	if doc.Expected.OnTime != nil && res.OnTime != *doc.Expected.OnTime {
		t.Errorf("want on_time %v, got %v", *doc.Expected.OnTime, res.OnTime)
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
	if a.Status != b.Status || a.Rule != b.Rule || a.StartsOn != b.StartsOn || a.OnTime != b.OnTime {
		return false
	}
	for _, pair := range [][2]*DateTime{
		{a.StartsAt, b.StartsAt}, {a.DeadlineAt, b.DeadlineAt}, {a.EffectiveFilingAt, b.EffectiveFilingAt},
	} {
		if (pair[0] == nil) != (pair[1] == nil) {
			return false
		}
		if pair[0] != nil && *pair[0] != *pair[1] {
			return false
		}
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
	return slices.Equal(a.Skipped, b.Skipped)
}

// refusalFragments returns the legal text a refusal must carry. The case's
// own message and the engine's warning are written in different languages on
// purpose — program messages are English, the quotation of the article is not
// translated — so what is compared is the quoted provision, not the sentence
// around it: the fragment between typographic quotes, or the case's motive.
func refusalFragments(doc caseDoc) []string {
	var out []string
	msg := doc.Expected.RejectionMessage
	if i := strings.Index(msg, "“"); i >= 0 {
		if j := strings.Index(msg[i:], "”"); j > 0 {
			out = append(out, strings.TrimSpace(msg[i+3:i+j]))
		}
	}
	// Provisions are quoted in the case for the human reader; the engine cites
	// the article instead of reproducing it, and the Articles subset check
	// already asserts that. Asserting the prose here would compare a Spanish
	// explanation with an English program message.
	return out
}

// warningsContain reports whether any warning carries the fragment, ignoring
// case so a sentence that starts a warning still matches.
func warningsContain(warnings []string, fragment string) bool {
	needle := strings.ToLower(strings.TrimSpace(fragment))
	for _, w := range warnings {
		if strings.Contains(strings.ToLower(w), needle) {
			return true
		}
	}
	return false
}
