package plazos

import (
	"strings"
	"testing"
)

// REF-08 (docs/plazos.md §3.6): the only emergency exit and always
// marked. These tests pin the engine at its public interface — Compute —
// which is what the app layer consumes; PR B wires the flag and the JSON
// and MCP contracts on top of this, and must not change it.

// uncoveredCalendar stands for a transcribed calendar that does not cover
// one civil year: it answers everywhere for 2031 and cannot answer for
// 2032 (the year the case plz38 walks into).
type uncoveredCalendar struct{}

func (uncoveredCalendar) NonWorking(day Date) (DayVerdict, bool) {
	if day.Year == 2032 {
		return DayVerdict{}, false
	}
	return weekendCalendar{}.NonWorking(day)
}

// plz38WithoutFlag is the same entry the reference case plz38 carries,
// without the flag: a clock of 17 working days notified on 2031-12-10 that
// walks into the year with no transcribed calendar.
func plz38WithoutFlag() Input {
	return Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 12, Day: 10},
		Amount:     17,
		Unit:       UnitBusinessDay,
		Calendar:   uncoveredCalendar{},
	}
}

// TestWithoutTheFlagCalendarMissingStands (S5, T4): without the flag the
// same input is still the calendar_missing outcome — nothing is computed,
// and the day the walk could not get answered for is handed over the way
// the REF-02 path already does.
func TestWithoutTheFlagCalendarMissingStands(t *testing.T) {
	res := Compute(plz38WithoutFlag())
	if res.Status != StatusCalendarMissing {
		t.Fatalf("want status %q, got %q", StatusCalendarMissing, res.Status)
	}
	if res.Deadline != nil {
		t.Errorf("calendar_missing must not invent a deadline, got %s", res.Deadline.String())
	}
	if want := (Date{Year: 2032, Month: 1, Day: 1}); len(res.Unanswered) != 1 || res.Unanswered[0] != want {
		t.Errorf("Unanswered = %v, want exactly [%s]", res.Unanswered, want)
	}
}

// refCaseSkipped is the skip list case plz38 pins: the six Saturdays and
// Sundays the walk crossed before its last two working days fell in 2032.
var refCaseSkipped = []string{
	"2031-12-13", "2031-12-14", "2031-12-20",
	"2031-12-21", "2031-12-27", "2031-12-28",
}

// TestAssumeNoHolidaysMarksTheWholeResult (S4, T4/T3): with the flag the
// count consults no calendar and subtracts no declared holiday — only the
// Saturdays and Sundays it crosses, all six of them in 2031, none in
// January — comes out provisional as a whole, and the warning (S5) names
// the year without a transcribed calendar and the scope role, the same
// tokens the calendar_missing path names.
func TestAssumeNoHolidaysMarksTheWholeResult(t *testing.T) {
	in := plz38WithoutFlag()
	in.AssumeNoHolidays = true
	res := Compute(in)
	if res.Status != StatusProvisional {
		t.Errorf("want status %q, got %q", StatusProvisional, res.Status)
	}
	if res.Deadline == nil || res.Deadline.String() != "2032-01-02" {
		t.Errorf("want deadline 2032-01-02, got %v", res.Deadline)
	}
	if len(res.Skipped) != len(refCaseSkipped) {
		t.Fatalf("want %d skipped days, got %d: %+v", len(refCaseSkipped), len(res.Skipped), skipStrings(res.Skipped))
	}
	for i, want := range refCaseSkipped {
		if got := res.Skipped[i]; got.Date.String() != want {
			t.Errorf("skipped[%d]: want %s, got %s", i, want, got.Date.String())
		}
		if got := res.Skipped[i]; got.Motive != MotiveWeekend {
			t.Errorf("skipped[%d] %s: want motive %q, got %q", i, want, MotiveWeekend, got.Motive)
		}
	}
	if len(res.Unanswered) != 0 {
		t.Errorf("Unanswered = %v, want empty: nothing was consulted", res.Unanswered)
	}
	joined := strings.Join(res.Warnings, " ")
	if !strings.Contains(joined, "calendar_assumed") {
		t.Errorf("want the calendar_assumed warning, got %v", res.Warnings)
	}
	if !strings.Contains(joined, "2032") || !strings.Contains(joined, "calendar:interested_party") {
		t.Errorf("the warning must name the year and the scope that lacks a calendar, got %v", res.Warnings)
	}
}

// TestAssumeNoHolidaysDropsDeclaredHolidays (S4, T4): the flag counts
// Saturdays and Sundays and NO declared holiday even for a computation
// whose calendar is complete — the result is marked as a whole, never
// half-official. Without the flag the same entry keeps the fixture
// holiday in the walk: the old behaviour must not change.
func TestAssumeNoHolidaysDropsDeclaredHolidays(t *testing.T) {
	in := Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3}, // a Monday
		Amount:     5,
		Unit:       UnitBusinessDay,
		Calendar: fixtureCalendar{
			excludedWeekdays: weekdaySet([]string{"saturday", "sunday"}),
			excludedDates:    dateSet([]string{"2031-03-05"}, "fixture"),
		},
	}

	t.Run("without the flag the declared holiday is subtracted", func(t *testing.T) {
		res := Compute(in)
		if res.Status != StatusComputed {
			t.Fatalf("want %q, got %q", StatusComputed, res.Status)
		}
		if res.Deadline == nil || res.Deadline.String() != "2031-03-11" {
			t.Errorf("want deadline 2031-03-11, got %v", res.Deadline)
		}
		if len(res.Skipped) != 3 {
			t.Errorf("want 3 skipped days (fixture holiday plus the weekend), got %+v", res.Skipped)
		}
	})

	t.Run("with the flag the declared holiday counts", func(t *testing.T) {
		flagged := in
		flagged.AssumeNoHolidays = true
		res := Compute(flagged)
		if res.Status != StatusProvisional {
			t.Fatalf("want %q, got %q", StatusProvisional, res.Status)
		}
		if res.Deadline == nil || res.Deadline.String() != "2031-03-10" {
			t.Errorf("the declared holiday must not be subtracted; want deadline 2031-03-10, got %v", res.Deadline)
		}
		if len(res.Skipped) != 2 {
			t.Errorf("want exactly the weekend skipped, got %+v", res.Skipped)
		}
		for _, s := range res.Skipped {
			if s.Motive != MotiveWeekend {
				t.Errorf("a declared holiday must not appear under the flag, got %+v", s)
			}
		}
		if len(res.Unanswered) != 0 {
			t.Errorf("Unanswered = %v, want empty: the calendar answers for every day", res.Unanswered)
		}
		if !strings.Contains(strings.Join(res.Warnings, " "), "calendar_assumed") {
			t.Errorf("the whole result must carry the calendar_assumed warning, got %v", res.Warnings)
		}
	})
}

// holidayWindowCalendar is a transcribed calendar with one declared holiday
// inside the window the two-scope test counts: underneath the flag that
// holiday must not subtract a day, so a leak would show up as a "holiday"
// motive in the skipped rows.
type holidayWindowCalendar struct{}

func (holidayWindowCalendar) NonWorking(day Date) (DayVerdict, bool) {
	if day.Year == 2031 && day.Month == 12 && day.Day == 15 {
		return DayVerdict{NonWorking: true, Motive: MotiveHoliday, Source: "BOE-TEST-0001"}, true
	}
	return weekendCalendar{}.NonWorking(day)
}

// TestAssumeNoHolidaysTwoScopesConsultNothing pins the art. 30.6 pair and the
// provenance of every skipped day under the flag: with two calendars in play,
// no verdict comes from either of them — the declared holiday they carry is
// not subtracted — every skip says where its answer came from, and the result
// is still marked and warned as a whole.
func TestAssumeNoHolidaysTwoScopesConsultNothing(t *testing.T) {
	withFlag := Input{
		Trigger:          TriggerNotification,
		OccurredOn:       Date{Year: 2031, Month: 12, Day: 10},
		Amount:           8,
		Unit:             UnitBusinessDay,
		Calendar:         holidayWindowCalendar{},
		BodyCalendar:     holidayWindowCalendar{},
		AssumeNoHolidays: true,
	}
	res := Compute(withFlag)
	if res.Status != StatusProvisional {
		t.Fatalf("status = %s, want provisional", res.Status)
	}
	if len(res.Skipped) == 0 {
		t.Fatal("the window crosses a weekend, so something must be skipped")
	}
	for _, row := range res.Skipped {
		if row.Motive != MotiveWeekend {
			t.Errorf("skipped %s: motive = %q, want only weekends under the flag (a declared holiday was subtracted)", row.Date, row.Motive)
		}
		if !strings.Contains(row.Source, assumedSource) {
			t.Errorf("skipped %s: source = %q, want it to name %q", row.Date, row.Source, assumedSource)
		}
	}
	warned := false
	for _, w := range res.Warnings {
		if strings.HasPrefix(w, assumedWarningCode+":") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("a provisional result must carry the %s warning, got %v", assumedWarningCode, res.Warnings)
	}

	// The same entry without the flag does subtract the declared holiday: that
	// is what makes the assertion above mean something.
	withFlag.AssumeNoHolidays = false
	plain := Compute(withFlag)
	holidaySeen := false
	for _, row := range plain.Skipped {
		if row.Motive == MotiveHoliday {
			holidaySeen = true
		}
	}
	if !holidaySeen {
		t.Error("without the flag the declared holiday must be subtracted; the contrast is what pins the flag")
	}
}

// TestAssumeNoHolidaysNamesTheUncoveredBodySide pins the second half of the
// coverage probe (native review R3-001): when only the organ's calendar is
// missing for a year, the warning must name that side, not the interested
// party's.
func TestAssumeNoHolidaysNamesTheUncoveredBodySide(t *testing.T) {
	res := Compute(Input{
		Trigger:          TriggerNotification,
		OccurredOn:       Date{Year: 2031, Month: 12, Day: 10},
		Amount:           17,
		Unit:             UnitBusinessDay,
		Calendar:         weekendCalendar{},
		BodyCalendar:     uncoveredCalendar{},
		AssumeNoHolidays: true,
	})
	if res.Status != StatusProvisional {
		t.Fatalf("status = %s, want provisional", res.Status)
	}
	var warning string
	for _, w := range res.Warnings {
		if strings.HasPrefix(w, assumedWarningCode+":") {
			warning = w
		}
	}
	if warning == "" {
		t.Fatalf("a provisional result must carry the %s warning, got %v", assumedWarningCode, res.Warnings)
	}
	if !strings.Contains(warning, scopeBody) {
		t.Errorf("the warning must name the uncovered side %q, got %q", scopeBody, warning)
	}
	if !strings.Contains(warning, "2032") {
		t.Errorf("the warning must name the uncovered year, got %q", warning)
	}
	if strings.Contains(warning, scopeInterestedParty) {
		t.Errorf("the interested party's calendar is transcribed for every year crossed; the warning names it anyway: %q", warning)
	}
}
