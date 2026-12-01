package plazos

import (
	"testing"
	"time"
)

// Slice D unit tests: the extension rules of docs/plazos.md §3.0 that the
// four extension cases (plz29, plz30, plz32, plz33) do not exhaust on
// their own. The cases are the contract; these tests pin the entry
// behaviour around them.

// A granted extension that asks beyond the cap is refused with
// input_rejected and the hint states the maximum (owner decision 2,
// docs/plazos.md §3.0): the request is never trimmed into a date the user
// did not ask for.
func TestExtensionBeyondCapIsRejected(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     10,
		Unit:       UnitBusinessDay,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn:       Date{Year: 2031, Month: 3, Day: 10},
			GrantedOn:         Date{Year: 2031, Month: 3, Day: 12},
			AgreementNotified: true,
			Amount:            6,
			Unit:              UnitBusinessDay,
		},
	})
	if res.Status != StatusInputRejected {
		t.Fatalf("want %q, got %q (%+v)", StatusInputRejected, res.Status, res)
	}
	if res.Deadline != nil {
		t.Errorf("a rejected extension computes no extended deadline, got %s", res.Deadline.String())
	}
	if res.OriginalDeadline == nil || res.OriginalDeadline.String() != "2031-03-17" {
		t.Errorf("the refusal must say which deadline the entry aimed at, got %v", res.OriginalDeadline)
	}
	if res.ExtensionCap == nil || res.ExtensionCap.Amount != 5 {
		t.Errorf("the result must carry the cap of 5, got %+v", res.ExtensionCap)
	}
	if !warningsContain(res.Warnings, "maximum is 5 business_day") {
		t.Errorf("the hint must state the maximum, got %v", res.Warnings)
	}
}

// A granted extension exactly on the deadline it would extend is on or
// after the deadline: art. 32.3 refuses it (§3.1 point 3, 'igual o
// posterior'), case plz32 exercises the strictly-after side.
func TestExtensionGrantOnDeadlineDayIsAfterDeadlineError(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     2,
		Unit:       UnitBusinessDay,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn:       Date{Year: 2031, Month: 3, Day: 4},
			GrantedOn:         Date{Year: 2031, Month: 3, Day: 5},
			AgreementNotified: true,
			Amount:            1,
			Unit:              UnitBusinessDay,
		},
	})
	if res.Status != StatusExtensionAfterDeadline {
		t.Fatalf("want %q, got %q (%+v)", StatusExtensionAfterDeadline, res.Status, res)
	}
	if res.Deadline != nil || res.StartsOn != (Date{}) {
		t.Errorf("the error result carries neither deadline nor start")
	}
	if res.OriginalDeadline == nil || res.OriginalDeadline.String() != "2031-03-05" {
		t.Errorf("want the original deadline 2031-03-05, got %v", res.OriginalDeadline)
	}
	if !slicesArticle(res.Articles, article32_3) {
		t.Errorf("the error must cite art. 32.3, got %v", res.Articles)
	}
}

// An extension over a deadline measured in months or years is refused with
// pending_human_decision (owner decision 3, docs/plazos.md §3.0): the text
// does not say how half a month is parted, so the engine declines.
func TestExtensionOfMonthDeadlineIsPendingHumanDecision(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     2,
		Unit:       UnitMonth,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn:       Date{Year: 2031, Month: 3, Day: 5},
			GrantedOn:         Date{Year: 2031, Month: 3, Day: 7},
			AgreementNotified: true,
			Amount:            1,
			Unit:              UnitMonth,
		},
	})
	if res.Status != StatusPendingHumanDecision {
		t.Fatalf("want %q, got %q (%+v)", StatusPendingHumanDecision, res.Status, res)
	}
	if res.Deadline != nil {
		t.Errorf("a pending extension computes no deadline, got %s", res.Deadline.String())
	}
	if !warningsContain(res.Warnings, "months or years") {
		t.Errorf("the refusal must name the month/year limit, got %v", res.Warnings)
	}
}

// A request-only extension entry (no granted date) is not an extension
// (art. 32.3): the original deadline stands and the result carries the
// extension_not_assumed notice with the owner's literal wording
// (docs/plazos.md §3.1 point 4).
func TestRequestOnlyExtensionKeepsTheOriginalDeadline(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     5,
		Unit:       UnitBusinessDay,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn: Date{Year: 2031, Month: 3, Day: 5},
			Amount:      2,
			Unit:        UnitBusinessDay,
		},
	})
	if res.Status != StatusComputed {
		t.Fatalf("want %q, got %q (%+v)", StatusComputed, res.Status, res)
	}
	if res.Deadline == nil || res.Deadline.String() != "2031-03-10" {
		t.Errorf("the original deadline must stand, got %v", res.Deadline)
	}
	if !warningsContain(res.Warnings, extensionNotAssumedNotice) {
		t.Errorf("the notice must carry the extension_not_assumed wording, got %v", res.Warnings)
	}
}

// A granted extension whose agreement is marked as not notified is not an
// extension the engine applies (art. 32.1: 'el acuerdo se notificará').
func TestGrantedExtensionWithoutNotifiedAgreementIsRefused(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     10,
		Unit:       UnitBusinessDay,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn:       Date{Year: 2031, Month: 3, Day: 5},
			GrantedOn:         Date{Year: 2031, Month: 3, Day: 7},
			AgreementNotified: false,
			Amount:            4,
			Unit:              UnitBusinessDay,
		},
	})
	if res.Status != StatusPendingHumanDecision {
		t.Fatalf("want %q, got %q (%+v)", StatusPendingHumanDecision, res.Status, res)
	}
	if res.Deadline != nil {
		t.Errorf("a refused agreement computes no deadline, got %s", res.Deadline.String())
	}
}

// No reference case and no transcription covers the extension of a
// deadline fixed in hours: the engine declines instead of inventing a rule.
func TestExtensionOfHourDeadlineIsRefused(t *testing.T) {
	res := Compute(Input{
		Trigger:      TriggerNotification,
		OccurredOn:   Date{Year: 2031, Month: 3, Day: 5},
		OccurredTime: TimeOfDay{Hour: 10, Minute: 42},
		Amount:       6,
		Unit:         UnitHour,
		Calendar:     weekendCalendar{},
		Extension: &Extension{
			RequestedOn:       Date{Year: 2031, Month: 3, Day: 5},
			GrantedOn:         Date{Year: 2031, Month: 3, Day: 6},
			AgreementNotified: true,
			Amount:            2,
			Unit:              UnitHour,
		},
	})
	if res.Status != StatusPendingHumanDecision {
		t.Fatalf("want %q, got %q (%+v)", StatusPendingHumanDecision, res.Status, res)
	}
}

// With natural days the granted extension counts the granted amount of
// natural days from the day after the original deadline — the same marked
// interpretation as the business-day case.
func TestNaturalDayExtensionRunsFromTheDayAfterTheOriginalDeadline(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     3,
		Unit:       UnitNaturalDay,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn:       Date{Year: 2031, Month: 3, Day: 4},
			GrantedOn:         Date{Year: 2031, Month: 3, Day: 5},
			AgreementNotified: true,
			Amount:            1,
			Unit:              UnitNaturalDay,
		},
	})
	if res.Status != StatusComputedWithExternalRule {
		t.Fatalf("want %q, got %q (%+v)", StatusComputedWithExternalRule, res.Status, res)
	}
	// Original deadline 2031-03-06, one natural day after it: 2031-03-07.
	if res.Deadline == nil || res.Deadline.String() != "2031-03-07" {
		t.Errorf("want the extended deadline 2031-03-07, got %v", res.Deadline)
	}
	if res.OriginalDeadline == nil || res.OriginalDeadline.String() != "2031-03-06" {
		t.Errorf("want the original deadline 2031-03-06, got %v", res.OriginalDeadline)
	}
}

// slicesArticle reports whether the article list carries one citation.
func slicesArticle(articles []string, article string) bool {
	for _, a := range articles {
		if a == article {
			return true
		}
	}
	return false
}

// TestExtensionGateUsesTheRealDeadline (plz37, docs/plazos.md §3.0 loose end):
// when the anchored day is non-working, art. 30.5 pushes the deadline, and the
// art. 32.3 gate must compare the grant with the day the deadline really
// expires — not with the nominal anchor. Before this, a grant falling between
// the nominal and the pushed day was refused with a claim ("el plazo ya venció")
// that was false.
func TestExtensionGateUsesTheRealDeadline(t *testing.T) {
	// Notification 2031-04-11 + 1 month anchors to Sunday 2031-05-11; with
	// Monday 05-12 a holiday, art. 30.5 pushes the deadline to Tuesday 05-13.
	cal := holidayCalendar{
		"2031-05-12": {NonWorking: true, Motive: MotiveHoliday, Source: "fixture"},
	}
	base := Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 4, Day: 11},
		Amount:     1,
		Unit:       UnitMonth,
		Calendar:   cal,
	}
	res := Compute(base)
	if res.Deadline == nil || res.Deadline.String() != "2031-05-13" {
		t.Fatalf("base deadline = %v, want 2031-05-13 (Sunday pushed by the Monday holiday)", res.Deadline)
	}

	// A grant on the holiday, one day before the real deadline, is in time.
	withExt := base
	withExt.Extension = &Extension{
		RequestedOn: Date{Year: 2031, Month: 5, Day: 5},
		GrantedOn:   Date{Year: 2031, Month: 5, Day: 12},
		Amount:      1,
		Unit:        UnitMonth,
	}
	got := Compute(withExt)
	if got.Status == StatusExtensionAfterDeadline {
		t.Fatalf("a grant before the real deadline must not be reported as after it (it was dated against the nominal anchor): %+v", got.Warnings)
	}
	if got.Status != StatusPendingHumanDecision {
		t.Errorf("want the month-cap refusal %q, got %q", StatusPendingHumanDecision, got.Status)
	}

	// A grant on the real deadline day is after it, and must fire.
	lateExt := base
	lateExt.Extension = &Extension{
		RequestedOn: Date{Year: 2031, Month: 5, Day: 5},
		GrantedOn:   Date{Year: 2031, Month: 5, Day: 13},
		Amount:      1,
		Unit:        UnitMonth,
	}
	if late := Compute(lateExt); late.Status != StatusExtensionAfterDeadline {
		t.Errorf("a grant on the deadline day must fire %q, got %q", StatusExtensionAfterDeadline, late.Status)
	}
}

// TestContradictoryExtensionEntryIsRefused: a grant dated before its own
// request is not a decision the law describes; the engine refuses rather than
// computing on nonsense.
func TestContradictoryExtensionEntryIsRefused(t *testing.T) {
	res := Compute(Input{
		Trigger:    TriggerNotification,
		OccurredOn: Date{Year: 2031, Month: 3, Day: 3},
		Amount:     10,
		Unit:       UnitBusinessDay,
		Calendar:   weekendCalendar{},
		Extension: &Extension{
			RequestedOn: Date{Year: 2031, Month: 3, Day: 12},
			GrantedOn:   Date{Year: 2031, Month: 3, Day: 9},
			Amount:      2,
			Unit:        UnitBusinessDay,
		},
	})
	if res.Status != StatusPendingHumanDecision && res.Status != StatusInputRejected {
		t.Fatalf("a contradictory entry must be refused, got %q", res.Status)
	}
	if !warningsContain(res.Warnings, "cannot precede the request") {
		t.Errorf("the refusal must say why; warnings were %v", res.Warnings)
	}
}

// holidayCalendar answers weekends from the weekly rule plus whatever extra
// non-working days the test declares, which is what a real calendar looks like.
type holidayCalendar map[string]DayVerdict

func (h holidayCalendar) NonWorking(d Date) (DayVerdict, bool) {
	if v, ok := h[d.String()]; ok {
		return v, true
	}
	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return DayVerdict{NonWorking: true, Motive: MotiveWeekend, Source: "fixture"}, true
	}
	return DayVerdict{NonWorking: false}, true
}
