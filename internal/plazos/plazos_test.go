package plazos

import (
	"strings"
	"testing"
	"time"
)

// missingCalendar answers nothing: the engine must refuse to compute and
// must never invent a deadline (AGENTS.md §9, docs/plazos.md §2.2).
type missingCalendar struct{}

func (missingCalendar) NonWorking(Date) (DayVerdict, bool) {
	return DayVerdict{}, false
}

func TestCalendarMissingRefusesDeadline(t *testing.T) {
	for name, tc := range map[string]struct {
		calendar Calendar
		unit     Unit
	}{
		"nil calendar":              {nil, UnitBusinessDay},
		"calendar cannot answer":    {missingCalendar{}, UnitBusinessDay},
		"nil calendar, natural day": {nil, UnitNaturalDay},
	} {
		t.Run(name, func(t *testing.T) {
			res := Compute(Input{
				Trigger:    TriggerNotification,
				OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
				Amount:     5,
				Unit:       tc.unit,
				Calendar:   tc.calendar,
			})
			if res.Status != StatusCalendarMissing {
				t.Errorf("want status %q, got %q", StatusCalendarMissing, res.Status)
			}
			if res.Deadline != nil {
				t.Errorf("calendar_missing must not invent a deadline, got %s", res.Deadline.String())
			}
			if len(res.Warnings) == 0 {
				t.Error("calendar_missing must carry an explanatory warning")
			}
			// AGENTS.md §5.1: every result names the articles that apply.
			if len(res.Articles) == 0 {
				t.Error("calendar_missing must still record the applicable articles")
			}
		})
	}
}

// missingBodyCalendar answers for the interested side but not for the organ
// seat: art. 30.6 needs both profiles, so the result is calendar_missing.
type missingBodyCalendar struct{}

func (missingBodyCalendar) NonWorking(Date) (DayVerdict, bool) {
	return DayVerdict{}, false
}

func TestBodyCalendarMissingRefusesDeadline(t *testing.T) {
	res := Compute(Input{
		Trigger:      TriggerNotification,
		OccurredOn:   Date{Year: 2031, Month: 3, Day: 3},
		Amount:       5,
		Unit:         UnitBusinessDay,
		Calendar:     fixtureCalendar{excludedWeekdays: weekdaySet([]string{"saturday", "sunday"})},
		BodyCalendar: missingBodyCalendar{},
	})
	if res.Status != StatusCalendarMissing {
		t.Errorf("want status %q, got %q", StatusCalendarMissing, res.Status)
	}
	if res.Deadline != nil {
		t.Errorf("want no deadline, got %s", res.Deadline.String())
	}
}

func TestRefusedInputs(t *testing.T) {
	cal := fixtureCalendar{excludedWeekdays: weekdaySet([]string{"saturday", "sunday"})}

	t.Run("amount below 1", func(t *testing.T) {
		res := Compute(Input{
			Trigger: TriggerNotification, OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
			Amount: 0, Unit: UnitBusinessDay, Calendar: cal,
		})
		if res.Status != StatusPendingHumanDecision {
			t.Errorf("want status %q, got %q", StatusPendingHumanDecision, res.Status)
		}
		if res.Deadline != nil {
			t.Errorf("refused input must not produce a deadline, got %s", res.Deadline.String())
		}
	})

	t.Run("unknown trigger", func(t *testing.T) {
		res := Compute(Input{
			Trigger: Trigger("court_filing"), OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
			Amount: 5, Unit: UnitBusinessDay, Calendar: cal,
		})
		if res.Status != StatusPendingHumanDecision {
			t.Errorf("want status %q, got %q", StatusPendingHumanDecision, res.Status)
		}
	})

	t.Run("unit from a later slice", func(t *testing.T) {
		res := Compute(Input{
			Trigger: TriggerNotification, OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
			Amount: 2, Unit: Unit("hour"), Calendar: cal,
		})
		if res.Status != StatusPendingHumanDecision {
			t.Errorf("want status %q, got %q", StatusPendingHumanDecision, res.Status)
		}
		if res.Deadline != nil {
			t.Errorf("refused input must not produce a deadline, got %s", res.Deadline.String())
		}
		if !strings.Contains(strings.Join(res.Warnings, " "), "hour") {
			t.Errorf("warning must name the unsupported unit, got %v", res.Warnings)
		}
	})
}

// TestMonthsNeedTheCalendarToo: a month deadline is not exempt from the
// no-calendar rule just because most of its arithmetic is civil. Without a
// calendar the engine cannot know whether the nominal day is working, so it
// must refuse rather than hand out a date (AGENTS.md §9).
func TestMonthsNeedTheCalendarToo(t *testing.T) {
	for name, cal := range map[string]Calendar{
		"nil calendar":           nil,
		"calendar cannot answer": missingCalendar{},
	} {
		t.Run(name, func(t *testing.T) {
			res := Compute(Input{
				Trigger:    TriggerNotification,
				OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
				Amount:     2,
				Unit:       UnitMonth,
				Calendar:   cal,
			})
			if res.Status != StatusCalendarMissing {
				t.Fatalf("want %q, got %q", StatusCalendarMissing, res.Status)
			}
			if res.Deadline != nil {
				t.Errorf("calendar_missing must not invent a deadline, got %s", res.Deadline.String())
			}
		})
	}
}

// TestMonthDeadlineWithScopeConflict: art. 30.6 applies to month deadlines as
// well — the shared push consults both sides on the nominal day. The conflict
// must be a day that is working for one side and non-working for the other: a
// Saturday where both sides say "non-working" is not a conflict, it is a
// weekend.
func TestMonthDeadlineWithScopeConflict(t *testing.T) {
	// Notification 2031-03-05 + 2 months → nominal 2031-05-05, a Monday and a
	// working day for the interested party. The body declares it a holiday, so
	// art. 30.6 turns it into a non-working day and the deadline moves.
	res := Compute(Input{
		Trigger:      TriggerNotification,
		OccurredOn:   Date{Year: 2031, Month: 3, Day: 5},
		Amount:       2,
		Unit:         UnitMonth,
		Calendar:     weekendCalendar{},
		BodyCalendar: bodyHolidayCalendar{},
	})
	if res.Status != StatusComputed {
		t.Fatalf("want %q, got %q", StatusComputed, res.Status)
	}
	if res.Deadline == nil {
		t.Fatal("want a deadline")
	}
	if got := res.Deadline.String(); got != "2031-05-06" {
		t.Errorf("deadline = %s, want 2031-05-06 (5 May non-working by art. 30.6)", got)
	}
	if len(res.Skipped) != 1 || res.Skipped[0].Motive != MotiveScopeConflict {
		t.Errorf("want one scope_conflict skip, got %+v", res.Skipped)
	}
}

// weekendCalendar answers only the weekly rule, like a calendar with no
// declared holidays.
type weekendCalendar struct{}

func (weekendCalendar) NonWorking(d Date) (DayVerdict, bool) {
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return DayVerdict{NonWorking: true, Motive: MotiveWeekend, Source: "fixture"}, true
	}
	return DayVerdict{NonWorking: false}, true
}

// bodyHolidayCalendar is a calendar for the body's scope: weekends plus one
// holiday that falls on a Saturday, which the interested party's calendar
// treats as a working day.
type bodyHolidayCalendar struct{}

func (bodyHolidayCalendar) NonWorking(d Date) (DayVerdict, bool) {
	if d.Year == 2031 && d.Month == 5 && d.Day == 5 {
		return DayVerdict{NonWorking: true, Motive: MotiveHoliday, Source: "fixture"}, true
	}
	return weekendCalendar{}.NonWorking(d)
}
