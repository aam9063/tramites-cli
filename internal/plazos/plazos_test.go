package plazos

import (
	"strings"
	"testing"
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
