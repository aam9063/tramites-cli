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
	// TriggerElectronicFiling: the filing of a document in an electronic
	// register (art. 31.2). It does not fire a count of units: it places
	// the filing in time, which is what the relocation of letter b) does.
	TriggerElectronicFiling Trigger = "electronic_filing"
)

// Unit says how a deadline is measured. Slices A and B of PLZ-01 implement
// the two day units of art. 30.2 and the month and year units of art. 30.4;
// slice C adds the hour unit of art. 30.1.
type Unit string

const (
	// UnitBusinessDay: días hábiles (art. 30.2, first paragraph). Saturdays,
	// Sundays and declared holidays are excluded from the count.
	UnitBusinessDay Unit = "business_day"
	// UnitNaturalDay: días naturales, declared by a law or by the law of
	// the European Union (art. 30.2, second paragraph). It is an entry of
	// the computation, never an inference.
	UnitNaturalDay Unit = "natural_day"
	// UnitMonth: plazo de meses. Art. 30.4 anchors the deadline to the day
	// of the notification in the target month, not to the day the count
	// starts on (docs/plazos.md §2.4, §3.8).
	UnitMonth Unit = "month"
	// UnitYear: plazo de años. Same art. 30.4 anchor as UnitMonth, on the
	// target year.
	UnitYear Unit = "year"
	// UnitHour: plazo por horas (art. 30.1, slice C). The count starts at
	// the hour and minute of the trigger itself — not the day after — and
	// only the hours of working days are working hours. Over 24 hours the
	// article says the deadline must be expressed in days.
	UnitHour Unit = "hour"
)

// Status is the conceptual state of one computation result (T1 of PLZ-01).
// The rest of the contract is defined here once, and later slices produce
// the states their rules reach.
type Status string

const (
	StatusComputed               Status = "computed"
	StatusCalendarMissing        Status = "calendar_missing"
	StatusAssumed                Status = "assumed"
	StatusNoDeadline             Status = "no_deadline"
	StatusPendingHumanDecision   Status = "pending_human_decision"
	StatusExtensionAfterDeadline Status = "extension_after_deadline"
	// StatusInputRejected: the entry itself is not a deadline the article
	// allows to count, rejected before any computation. Art. 30.1 forbids
	// hour deadlines longer than 24 hours — such periods are expressed in
	// days (case plz24, docs/plazos.md §2.1).
	StatusInputRejected Status = "input_rejected"
)

// Articles cited by computations. Their canonical order follows the
// declaration order of art. 30; the citation names the article each result
// applied (AGENTS.md §5.1: no deadline without the rule that produced it).
const (
	article30_1 = "art. 30.1"
	article30_2 = "art. 30.2"
	article30_3 = "art. 30.3"
	article30_4 = "art. 30.4"
	article30_5 = "art. 30.5"
	article30_6 = "art. 30.6"
	// article31_2b relocates an electronic filing made on a non-working
	// day to the first hour of the next working day — but only for
	// deadlines fixed in working days (docs/plazos.md §2.9).
	article31_2b = "art. 31.2.b"
	// articleAppeal covers the appeal deadlines of the Ley 39/2015 arts.
	// 122.1 and 124.1, outside the arts. 30-31 this project transcribes;
	// the cases declare that external dependency (docs/plazos.md §3.1).
	articleAppeal = "arts. 122.1 y 124.1"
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
	// OccurredTime is the hour and minute of the trigger for an UnitHour
	// deadline (art. 30.1 counts from that very instant, not from the next
	// day as art. 30.3 does for the day units).
	OccurredTime TimeOfDay
	// FiledAt is the instant of the electronic filing for a
	// TriggerElectronicFiling entry (art. 31.2: the official date and time
	// of the electronic seat).
	FiledAt DateTime
	// FilingDeadline is the day the underlying deadline ran out; art.
	// 31.2.b places the filing in time against that day.
	FilingDeadline Date
	// DeadlineKind and ActKind carry the appeal-deadline entries that live
	// outside arts. 30-31 (arts. 122.1 and 124.1): an express act gets a
	// counted base deadline (slice D); a presumed act has no closed
	// deadline (docs/plazos.md §3.1 point 5).
	DeadlineKind string
	ActKind      string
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
	Rule     string   // articles applied, joined " + "
	Articles []string // each article this computation applied
	StartsOn Date     // first day the count starts on (art. 30.3)
	// StartsAt is the instant the count starts on for an UnitHour deadline
	// (art. 30.1: the hour and minute of the trigger itself).
	StartsAt *DateTime
	Skipped  []SkippedDay // chronological, deterministic order
	Deadline *Date        // only for a computed day/month/year deadline
	// DeadlineAt is the closing instant of a computed hour deadline (a
	// civil date plus its time).
	DeadlineAt *DateTime
	// EffectiveFilingAt is the instant art. 31.2.b places an electronic
	// filing made on a non-working day at: the first hour (00:00, assumed,
	// docs/plazos.md §3.3) of the first working day after it.
	EffectiveFilingAt *DateTime
	// OnTime states whether the filing counts as presented within its
	// deadline: the relocated instant (00:00 of the first working day)
	// precedes the end of that same day, which is where art. 30.5 pushes
	// the underlying deadline when the last day was non-working.
	OnTime   bool
	Warnings []string // extra explanations the caller must surface
}

// Compute resolves the deadline of in: the day and month/year units of
// art. 30, the hour unit of art. 30.1, the placement of an electronic
// filing (art. 31.2.b) and the appeal deadlines outside arts. 30-31. It is
// a pure function: no os, no net/http, no time.Now, no map iteration for
// ordering.
func Compute(in Input) Result {
	// Entries governed outside the day-count articles are resolved first:
	// art. 31.2.b places an electronic filing in time (it repositions an
	// instant, it does not count units), and the appeal deadlines of arts.
	// 122.1/124.1 live outside arts. 30-31 altogether.
	if in.Trigger == TriggerElectronicFiling {
		return computeFiling(in)
	}
	if in.DeadlineKind != "" {
		return computeAppeal(in)
	}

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
	case UnitMonth, UnitYear:
		return computeMonthsYears(in, monthsArticles(in))
	case UnitHour:
		return computeHours(in, articles)
	default:
		return refusal(articles, "unit "+string(in.Unit)+" is not implemented by this engine: PLZ-01 implements business and natural days, months, years and hours")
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
	// Month and year units are governed by art. 30.4 and build their own
	// list in monthsArticles, so citing 30.2 in a refused month input
	// would name an article that does not apply.
	switch in.Unit {
	case UnitBusinessDay, UnitNaturalDay:
		articles = append(articles, article30_2)
	}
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

// monthsArticles builds the article list of a month or year computation:
// art. 30.6 when two calendars enter, and art. 30.4 for the unit itself.
// The start rule (art. 30.3) and the deferral (art. 30.5, when it fires)
// are appended by finishComputed.
func monthsArticles(in Input) []string {
	articles := make([]string, 0, 2)
	if in.BodyCalendar != nil {
		articles = append(articles, article30_6)
	}
	return withArticle(articles, article30_4)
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

// minutesPerDay is the civil length of one day in minutes: the working
// band of a working day, whole in the marked interpretation recorded in
// docs/plazos.md §2.1 (the text sets no time band inside the day).
const minutesPerDay = 24 * 60

// computeHours computes a deadline measured in hours (art. 30.1, case
// plz21 and docs/plazos.md §2.1). Two text facts drive it: the count starts
// at the hour and minute of the trigger itself — not the day after, unlike
// the day units of art. 30.3 — and only the hours of a working day are
// working hours. The marked interpretation of §2.1 fixes the working band
// of a working day to its whole civil day (00:00 to 24:00), so the walk of
// hoursWalk consumes the rest of the trigger day first, records every
// non-working day it crosses in skipped[] (the clock does not run there,
// cases plz22 and plz26) and resumes at 00:00 of the next working day.
// Over 24 hours art. 30.1 says the deadline must be expressed in days, so
// the entry is rejected with input_rejected and nothing is computed (case
// plz24); exactly 24 hours stands (case plz23).
func computeHours(in Input, articles []string) Result {
	out := withArticle(articles, article30_1)
	if in.Amount > 24 {
		return Result{
			Status:   StatusInputRejected,
			Articles: out,
			Rule:     strings.Join(out, " + "),
			Skipped:  []SkippedDay{},
			Warnings: []string{"a deadline in hours cannot last more than 24 hours (art. 30.1: hours periods 'no podrán tener una duración superior a veinticuatro horas, en cuyo caso se expresarán en días'); express it in days"},
		}
	}
	if !in.OccurredTime.valid() {
		return refusal(out, "invalid hour or minute for the time of the trigger (art. 30.1 counts from the hour and minute of the notification)")
	}

	start := DateTime{On: in.OccurredOn, Time: in.OccurredTime}
	res := Result{
		Articles: out,
		Rule:     strings.Join(out, " + "),
		StartsAt: &start,
		Skipped:  []SkippedDay{},
		Warnings: []string{},
	}
	deadlineAt, why := hoursWalk(in, &res, start)
	if why != "" {
		return withCalendarMissing(res, why)
	}
	res.DeadlineAt = &deadlineAt
	res.Status = StatusComputed
	return res
}

// hoursWalk advances a working-hours account through the civil calendar:
// it runs every remaining working minute of the current working day, stops
// on every non-working day (recorded in res.Skipped with motive and
// source) and continues at 00:00 of the next day. The count starts at the
// very trigger instant. It returns the closing instant and, when the
// calendar cannot answer for some day, an explanatory warning instead (no
// deadline may ever be invented then).
func hoursWalk(in Input, res *Result, start DateTime) (DateTime, string) {
	remaining := in.Amount * 60 // art. 30.1 counts hour by hour, minute by minute
	day := start.On
	cursor := start.Time.Hour*60 + start.Time.Minute
	for {
		verdict, ok := in.dayOff(day)
		if !ok {
			return DateTime{}, "the calendar cannot say whether " + day.String() + " is working"
		}
		if verdict.NonWorking {
			// A non-working day has no working hours at all: the clock does
			// not run and the day is recorded like any other skipped day.
			res.Skipped = append(res.Skipped, SkippedDay{Date: day, Motive: verdict.Motive, Source: sourceOf(verdict, "calendar")})
			day = day.AddDays(1)
			cursor = 0
			continue
		}
		ahead := minutesPerDay - cursor
		if remaining <= ahead {
			total := cursor + remaining
			if total == minutesPerDay {
				// The count exhausts the working day: its closing instant is
				// the boundary 24:00 of the working day, written as 00:00 of
				// the next civil day whatever that next day is (the marked
				// interpretation recorded in case plz26).
				return DateTime{On: day.AddDays(1)}, ""
			}
			return DateTime{On: day, Time: TimeOfDay{Hour: total / 60, Minute: total % 60}}, ""
		}
		remaining -= ahead
		day = day.AddDays(1)
		cursor = 0
	}
}

// computeFiling places an electronic filing in time (art. 31.2.b, cases
// plz16 and plz28, docs/plazos.md §2.9). A filing made on a working day
// counts at its own effective instant; a filing made on a non-working day
// counts at the first hour (00:00, an assumption marked in §3.3, since the
// register is open 24 hours a day by art. 31.2.a) of the first working day
// after it. The calendar consulted is the single one of the register's
// owner: art. 31.3 makes it the only calendar of the electronic registers,
// without the art. 30.6 comparison. Every crossed non-working day is
// recorded in skipped[] with motive and source. The letter b) limits the
// relocation to deadlines "fixed in working days", so an hour deadline
// filed on a non-working day has no rule: the engine refuses instead of
// guessing (case plz17, §3.2).
func computeFiling(in Input) Result {
	switch in.Unit {
	case UnitHour:
		// §3.2 fixes the non-working case. The working-day case is not
		// covered by any rule or reference case either, so the engine declines
		// in both worlds — but it must say which world it is in: the first
		// version asserted "fell on a non-working day" without asking the
		// calendar, which is a lie whenever the filing was on a working day.
		if in.Calendar != nil {
			if v, ok := in.Calendar.NonWorking(in.FiledAt.On); ok && !v.NonWorking {
				return refusal([]string{article31_2b, article30_1},
					"an hours deadline filed electronically on a working day has no rule in art. 31.2.b, which only speaks of filings on non-working days; no reference case covers it, so the engine declines to compute until the owner decides (docs/plazos.md §3.2)")
			}
		}
		return refusal([]string{article31_2b, article30_1},
			"the electronic filing fell on a non-working day with an hours deadline: art. 31.2.b limits the relocation to deadlines fixed in working days and art. 30.1 does not resolve the case either, so the engine declines to compute (docs/plazos.md §3.2)")
	case "", UnitBusinessDay:
		// The exercised paths: the case files give the underlying deadline
		// day without a unit, and deadlines in working days are what letter
		// b) covers.
	default:
		return refusal([]string{article31_2b},
			"art. 31.2.b restricts the relocation of a filing to deadlines fixed in working days; a "+string(in.Unit)+" deadline is outside its wording (docs/plazos.md §2.9)")
	}
	if in.FiledAt.On.isZero() {
		return refusal([]string{article31_2b}, "an electronic filing entry needs the instant of the filing (filed_at, art. 31.2)")
	}
	if in.FilingDeadline.isZero() {
		return refusal([]string{article31_2b}, "an electronic filing entry needs the day the underlying deadline ran out, or the engine cannot state whether the filing is in time")
	}

	onTime := !in.FiledAt.On.After(in.FilingDeadline)
	day := in.FiledAt.On
	res := Result{
		Articles: []string{article31_2b},
		Rule:     article31_2b,
		Skipped:  []SkippedDay{},
		Warnings: []string{},
	}
	for {
		verdict, ok := lookup(in.Calendar, day)
		if !ok {
			return withCalendarMissing(res, "the calendar cannot say whether "+day.String()+" is working")
		}
		if !verdict.NonWorking {
			break
		}
		res.Skipped = append(res.Skipped, SkippedDay{Date: day, Motive: verdict.Motive, Source: sourceOf(verdict, "calendar")})
		day = day.AddDays(1)
	}
	effective := DateTime{On: day}
	if day == in.FiledAt.On {
		// The filing day itself is working: art. 31.2.b does not relocate
		// it, and the register counts it at its own effective instant (art.
		// 31.2 preamble: the official date and time of the seat).
		effective = in.FiledAt
	} else {
		res.Warnings = append(res.Warnings,
			"assumed: the first hour of a register open 24 hours a day (art. 31.2.a) is taken as 00:00 of the first working day (docs/plazos.md §3.3)")
	}
	res.StartsOn = day
	res.EffectiveFilingAt = &effective
	res.OnTime = onTime
	res.Status = StatusComputed
	return res
}

// computeAppeal resolves the appeal deadlines that the Ley 39/2015 fixes
// outside arts. 30-31 (docs/plazos.md §3.1). An appeal against a presumed
// act has no closed deadline: arts. 122.1 and 124.1 allow it "at any
// moment" from the day after the administrative silence takes effect, so
// the engine reports no_deadline and returns no date instead of counting
// one (case plz31). The counted deadlines against an express act belong to
// slice D together with the extension rules of §3.0.
func computeAppeal(in Input) Result {
	articles := []string{articleAppeal}
	switch {
	case in.DeadlineKind != "appeal":
		return refusal(articles, "unknown deadline kind "+in.DeadlineKind+": this engine only resolves appeal deadlines (arts. 122.1 and 124.1)")
	case in.ActKind == "presumed":
		return Result{
			Status:   StatusNoDeadline,
			Articles: articles,
			Rule:     strings.Join(articles, " + "),
			Skipped:  []SkippedDay{},
			Warnings: []string{"the act is presumed (administrative silence): under arts. 122.1 and 124.1 the appeal may be filed at any time from the day after the silence takes effect — no closed deadline exists, so no one is computed (articles outside arts. 30-31; docs/plazos.md §3.1 point 5)"},
		}
	case in.ActKind == "express":
		return refusal(articles, "appeal against an express act (arts. 122.1 and 124.1): computed by slice D of PLZ-01 with the extension rules of docs/plazos.md §3.0")
	default:
		return refusal(articles, "unknown act kind "+in.ActKind+": appeal deadlines need act_kind express or presumed (arts. 122.1 and 124.1)")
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
	nominal := in.OccurredOn.AddDays(in.Amount)
	deadline, res, extended, why := pushToWorkingDay(in, res, nominal)
	if why != "" {
		return withCalendarMissing(res, why)
	}
	return finishComputed(res, deadline, extended, articles)
}

// computeMonthsYears computes a deadline measured in months or years
// (art. 30.4). Following docs/plazos.md §2.4 and §3.8, the anchor is the
// day of the notification, publication or administrative silence — not the
// day the count starts on: the deadline falls on that same day of month in
// the target month or year, or on the last day of that month when the day
// does not exist. The count still starts on the day after the event
// (art. 30.3), and a non-working deadline day defers under art. 30.5, the
// uniform reading recorded in §2.4 (cases plz10 and plz14). Months and
// years never walk skipped[] day by day; only an art. 30.5 push adds
// entries there.
func computeMonthsYears(in Input, articles []string) Result {
	res := baseResult(articles, in.OccurredOn.AddDays(1))

	nominal := anchoredDeadline(in.OccurredOn, in.Amount, in.Unit)
	deadline, res, extended, why := pushToWorkingDay(in, res, nominal)
	if why != "" {
		return withCalendarMissing(res, why)
	}
	return finishComputed(res, deadline, extended, articles)
}

// pushToWorkingDay applies art. 30.5 to a nominal deadline: while it falls
// on a non-working day, each day is recorded in skipped[] with its motive
// and source and the deadline moves to the next civil day, until it
// reaches the first working day. It returns the final deadline, the result
// with the skipped walk filled in, whether art. 30.5 fired (so it can be
// cited in Articles), and an explanatory warning when the calendar cannot
// answer (ok false — in that case no deadline may ever be reported).
func pushToWorkingDay(in Input, res Result, nominal Date) (Date, Result, bool, string) {
	extended := false
	deadline := nominal
	for {
		verdict, ok := in.dayOff(deadline)
		if !ok {
			return Date{}, res, extended, "the calendar cannot say whether " + deadline.String() + " is working"
		}
		if !verdict.NonWorking {
			return deadline, res, extended, ""
		}
		extended = true
		res.Skipped = append(res.Skipped, SkippedDay{Date: deadline, Motive: verdict.Motive, Source: sourceOf(verdict, "calendar")})
		deadline = deadline.AddDays(1)
	}
}

// finishComputed closes a computed result: it cites art. 30.5 when the
// push fired and always the start rule (art. 30.3), and reports the
// deadline with status computed.
func finishComputed(res Result, deadline Date, extended bool, articles []string) Result {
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
