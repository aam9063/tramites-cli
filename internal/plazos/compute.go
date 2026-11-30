package plazos

import (
	"strings"
)

// Trigger names the event that fires the deadline (art. 30.3). The caller
// supplies the date the event happened; the engine never finds that date
// by itself.
type Trigger string

const (
	TriggerNotification          Trigger = "notification"
	TriggerPublication           Trigger = "publication"
	TriggerAdministrativeSilence Trigger = "administrative_silence"
)

// Unit says how a deadline is measured. Slice A of PLZ-01 implements only
// the two day units of art. 30.2; months, years (art. 30.4) and hours
// (art. 30.1) are later slices and are refused with pending_human_decision.
type Unit string

const (
	// UnitBusinessDay: días hábiles (art. 30.2, first paragraph). Saturdays,
	// Sundays and declared holidays are excluded from the count.
	UnitBusinessDay Unit = "business_day"
	// UnitNaturalDay: días naturales, declared by a law or by the law of
	// the European Union (art. 30.2, second paragraph). It is an entry of
	// the computation, never an inference.
	UnitNaturalDay Unit = "natural_day"
)

// Status is the conceptual state of one computation result (T1 of PLZ-01).
// Slice A only reaches StatusComputed and StatusCalendarMissing; the rest
// of the contract is defined here once, and later slices produce them.
type Status string

const (
	StatusComputed               Status = "computed"
	StatusCalendarMissing        Status = "calendar_missing"
	StatusAssumed                Status = "assumed"
	StatusNoDeadline             Status = "no_deadline"
	StatusPendingHumanDecision   Status = "pending_human_decision"
	StatusExtensionAfterDeadline Status = "extension_after_deadline"
)

// Articles cited by day computations (their canonical order follows the
// declaration order of art. 30). Every result records the articles it
// applied (AGENTS.md §5.1: no deadline without the rule that produced it).
const (
	article30_2 = "art. 30.2"
	article30_3 = "art. 30.3"
	article30_5 = "art. 30.5"
	article30_6 = "art. 30.6"
)

// Input is one deadline-computation request for the day units of art. 30.
// Everything enters as an argument: civil dates, no today's date, no files,
// no network, and the calendars injected read-only.
type Input struct {
	// Trigger names the event that started the deadline (art. 30.3).
	Trigger Trigger
	// OccurredOn is the civil date of that event: the notification or
	// publication of the act, or the day of estimation or rejection by
	// administrative silence.
	OccurredOn Date
	// Amount of units to count; it must be at least 1.
	Amount int
	// Unit measures the deadline (art. 30.2 for days).
	Unit Unit
	// Calendar answers for the interested party side (or for the only
	// calendar of the computation when art. 30.6 does not apply).
	Calendar Calendar
	// BodyCalendar answers for the organ seat. When it is not nil, art.
	// 30.6 applies: a day working on one side and non-working on the other
	// is non-working in any case.
	BodyCalendar Calendar
}

// SkippedDay is one day excluded from the count, with its motive and its
// source (AGENTS.md §9: "días saltados con motivo y fuente").
type SkippedDay struct {
	Date   Date
	Motive Motive
	Source string
}

// Result is one deadline computation. A computed result always carries the
// rule, the start day, the skipped days with motive and source, and the
// deadline (AGENTS.md §5.1 and docs/ARRANQUE.md §5.1). Without an able
// calendar the result is calendar_missing and there is no deadline.
type Result struct {
	Status   Status
	Rule     string       // articles applied, joined " + "
	Articles []string     // each article this computation applied
	StartsOn Date         // first day the count starts on (art. 30.3)
	Skipped  []SkippedDay // chronological, deterministic order
	Deadline *Date        // only when Status is computed or assumed
	Warnings []string     // extra explanations the caller must surface
}

// Compute resolves the deadline of in for the day units of art. 30. It is
// a pure function: no os, no net/http, no time.Now, no map iteration for
// ordering.
func Compute(in Input) Result {
	articles := appliedArticles(in)

	// Input sanity: refuse anything that would force a guess instead of
	// silently bending the entry (docs/plazos.md §2).
	if !knownTrigger(in.Trigger) {
		return refusal(articles, "unknown trigger "+string(in.Trigger)+": only notification, publication and administrative_silence are recognized (art. 30.3)")
	}
	if in.Amount < 1 {
		return refusal(articles, "amount must be at least 1")
	}

	// Art. 30.3: the count starts on the day after the notification,
	// publication or administrative silence, whether or not that day is
	// itself working (cases plz03 and plz19 skip the first counted day).
	startsOn := in.OccurredOn.AddDays(1)

	switch in.Unit {
	case UnitBusinessDay:
		return computeBusinessDays(in, startsOn, withArticle(articles, article30_3))
	case UnitNaturalDay:
		return computeNaturalDays(in, startsOn, articles)
	default:
		return refusal(articles, "unit "+string(in.Unit)+" is not implemented yet: months, years and hours are later slices of PLZ-01")
	}
}

// appliedArticles records which articles this computation applies, in the
// canonical order of art. 30.
func appliedArticles(in Input) []string {
	articles := make([]string, 0, 4)
	if in.BodyCalendar != nil {
		articles = append(articles, article30_6)
	}
	// Art. 30.2 rules both day units: it excludes the non-working days
	// from business days and it is what lets natural days be an entry.
	articles = append(articles, article30_2)
	return articles
}

func knownTrigger(t Trigger) bool {
	switch t {
	case TriggerNotification, TriggerPublication, TriggerAdministrativeSilence:
		return true
	default:
		return false
	}
}

// withArticle appends one article citation to a fresh slice.
func withArticle(articles []string, article string) []string {
	out := make([]string, len(articles), len(articles)+1)
	copy(out, articles)
	return append(out, article)
}

// refusal builds a result for an input the engine declines to compute: no
// deadline is ever invented for it.
func refusal(articles []string, warning string) Result {
	return Result{
		Status:   StatusPendingHumanDecision,
		Articles: articles,
		Rule:     strings.Join(articles, " + "),
		Skipped:  []SkippedDay{},
		Warnings: []string{warning},
	}
}

// dayOff consults the calendar(s) for one civil day. With a body calendar
// it applies art. 30.6 as two lookups: a day working on one side and
// non-working on the other is non-working in any case, with motive
// scope_conflict. ok is false when a consulted calendar cannot answer.
func (in Input) dayOff(day Date) (DayVerdict, bool) {
	residence, ok := lookup(in.Calendar, day)
	if !ok {
		return DayVerdict{}, false
	}
	if in.BodyCalendar == nil {
		return residence, true
	}
	seat, ok := lookup(in.BodyCalendar, day)
	if !ok {
		return DayVerdict{}, false
	}

	switch {
	case !residence.NonWorking && !seat.NonWorking:
		return DayVerdict{}, true
	case residence.NonWorking && seat.NonWorking:
		// Both calendars declare it non-working: no art. 30.6 conflict;
		// the interested side answers and the seat side is recorded too.
		return DayVerdict{
			NonWorking: true,
			Motive:     residence.Motive,
			Source:     sourceOf(residence, "calendar:interested_party") + "+" + sourceOf(seat, "calendar:body"),
		}, true
	default:
		// Art. 30.6: a day working for one side and non-working for the
		// other is non-working in any case (cases plz18 and plz19).
		nonWorkingSide := "calendar:interested_party"
		if !residence.NonWorking {
			nonWorkingSide = "calendar:body"
		}
		return DayVerdict{NonWorking: true, Motive: MotiveScopeConflict, Source: nonWorkingSide}, true
	}
}

func lookup(c Calendar, day Date) (DayVerdict, bool) {
	if c == nil {
		return DayVerdict{}, false
	}
	return c.NonWorking(day)
}

func sourceOf(v DayVerdict, fallback string) string {
	if v.Source == "" {
		return fallback
	}
	return v.Source
}

// computeBusinessDays counts business days (art. 30.2): Saturdays,
// Sundays and declared non-working days are excluded one by one, each
// with its motive and source. The last counted day is working by
// construction, so art. 30.5 never extends a business-day deadline.
func computeBusinessDays(in Input, startsOn Date, articles []string) Result {
	res := baseResult(articles, startsOn)

	day := startsOn
	counted := 0
	for counted < in.Amount {
		verdict, ok := in.dayOff(day)
		if !ok {
			return withCalendarMissing(res, "the calendar cannot say whether "+day.String()+" is working")
		}
		if verdict.NonWorking {
			res.Skipped = append(res.Skipped, SkippedDay{Date: day, Motive: verdict.Motive, Source: sourceOf(verdict, "calendar")})
		} else {
			counted++
		}
		day = day.AddDays(1)
	}

	deadline := day.AddDays(-1)
	res.Deadline = &deadline
	res.Status = StatusComputed
	return res
}

// computeNaturalDays counts natural days (art. 30.2, second paragraph):
// every calendar day counts, weekends and holidays included; the calendar
// is consulted only around the deadline itself (case plz06 states this
// explicitly). Art. 30.5 then defers a deadline that falls on a
// non-working day to the first working day after it, one day at a time,
// with every jump recorded in skipped[].
func computeNaturalDays(in Input, startsOn Date, articles []string) Result {
	res := baseResult(articles, startsOn)

	// Counted day number k is the civil date OccurredOn + k, so the
	// nominal deadline of an Amount of natural days is OccurredOn + Amount.
	deadline := in.OccurredOn.AddDays(in.Amount)

	extended := false
	for {
		verdict, ok := in.dayOff(deadline)
		if !ok {
			return withCalendarMissing(res, "the calendar cannot say whether "+deadline.String()+" is working")
		}
		if !verdict.NonWorking {
			break
		}
		extended = true
		res.Skipped = append(res.Skipped, SkippedDay{Date: deadline, Motive: verdict.Motive, Source: sourceOf(verdict, "calendar")})
		deadline = deadline.AddDays(1)
	}

	out := articles
	if extended {
		// Art. 30.5 acted on this result: cite it before the start rule.
		out = withArticle(out, article30_5)
	}
	out = withArticle(out, article30_3)
	res.Articles = out
	res.Rule = strings.Join(out, " + ")
	res.Deadline = &deadline
	res.Status = StatusComputed
	return res
}

// baseResult fixes the deterministic empty shapes of a result.
func baseResult(articles []string, startsOn Date) Result {
	return Result{
		Articles: articles,
		Rule:     strings.Join(articles, " + "),
		StartsOn: startsOn,
		Skipped:  []SkippedDay{},
		Warnings: []string{},
	}
}

// withCalendarMissing turns a partial result into the explicit
// calendar_missing outcome: no deadline is invented (AGENTS.md §9).
func withCalendarMissing(res Result, why string) Result {
	res.Status = StatusCalendarMissing
	res.Deadline = nil
	res.Warnings = append(res.Warnings, "calendar_missing: "+why)
	return res
}
