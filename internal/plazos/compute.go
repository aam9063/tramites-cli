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

// Whose deadline the entry is (the four-row table of docs/plazos.md
// §3.2).
const (
	// DeadlineOfInterestedParty: the deadline is the interested party's,
	// who has to comply with it. It is what art. 30.3 and letter b) of
	// art. 31.2 speak of, and the default when the entry says nothing.
	DeadlineOfInterestedParty = "interested_party"
	// DeadlineOfAdministration: the deadline is one the Administration
	// itself has to comply with (art. 31.2.c: its count starts at the
	// date and hour of the filing in the electronic register).
	DeadlineOfAdministration = "administration"
)

// Status is the conceptual state of one computation result (T1 of PLZ-01).
// The rest of the contract is defined here once, and later slices produce
// the states their rules reach.
type Status string

const (
	StatusComputed        Status = "computed"
	StatusCalendarMissing Status = "calendar_missing"
	// StatusAssumed: the 00:00 first hour of an electronic register open
	// 24 hours a day (art. 31.2.a, docs/plazos.md §3.3). It is what the
	// register-relocation results carry, and it never means "guessed
	// holidays": that emergency exit has its own status.
	StatusAssumed Status = "assumed"
	// StatusProvisional: a computed deadline counted under the
	// AssumeNoHolidays resolution (REF-08, docs/plazos.md §3.6). It states
	// only what the count used: the Saturdays and Sundays of art. 30.2's
	// own wording and no declared holiday, whether or not a calendar
	// covers the years of the computation (S4: the result is marked as a
	// whole, never half-official). It says nothing about art. 31.2 —
	// StatusAssumed keeps its meaning there — and it is not legal
	// advice: the notification and the organ decide, never this result
	// (S6).
	StatusProvisional            Status = "provisional"
	StatusNoDeadline             Status = "no_deadline"
	StatusPendingHumanDecision   Status = "pending_human_decision"
	StatusExtensionAfterDeadline Status = "extension_after_deadline"
	// StatusInputRejected: the entry itself is not a deadline the article
	// allows to count, rejected before any computation. Art. 30.1 forbids
	// hour deadlines longer than 24 hours — such periods are expressed in
	// days (case plz24, docs/plazos.md §2.1) — and art. 32.1 caps an
	// extension at half of the deadline: a grant beyond the cap is
	// rejected, with the maximum in the hint (docs/plazos.md §3.0
	// decision 2).
	StatusInputRejected Status = "input_rejected"
	// StatusComputedWithExternalRule: a computed deadline that leaned on
	// articles outside arts. 30-31 — the extension of art. 32 and the
	// appeal deadlines of arts. 122.1 and 124.1 (docs/plazos.md §3.1). The
	// result still carries the full computed explanation: rule, start,
	// skipped days, deadline.
	StatusComputedWithExternalRule Status = "computed_with_external_rule"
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
	// article31_2 is the general rule the electronic registers are ruled
	// by for deadline counting: the official date and hour of the
	// electronic seat of access (art. 31.2, first paragraph), which is
	// what measures a filing made on a working day (docs/plazos.md
	// §3.2, row 2).
	article31_2 = "art. 31.2"
	// article31_2c starts the count of the deadlines that the
	// Administration itself has to comply with at the date and hour of
	// the filing in the electronic register (docs/plazos.md §3.2,
	// row 4), without letter b)'s restriction to working days.
	article31_2c = "art. 31.2.c"
	// articleAppeal covers the appeal deadlines of the Ley 39/2015 arts.
	// 122.1 and 124.1, outside the arts. 30-31 this project transcribes;
	// the cases declare that external dependency (docs/plazos.md §3.1).
	articleAppeal = "arts. 122.1 y 124.1"
	// article32_1 and article32_3 carry the extension rules of art. 32
	// (slice D): the cap of half the deadline with its notification (32.1)
	// and the requirement that request and decision precede the deadline,
	// 'un plazo vencido no se amplía' (32.3). Both live outside arts.
	// 30-31; the cases declare that external dependency.
	article32_1 = "art. 32.1"
	article32_3 = "art. 32.3"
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
	// DeadlineOf says whose deadline the entry computes (docs/plazos.md
	// §3.2, rows of the table): the interested party (the default, what
	// arts. 30.3 and 31.2.b speak of) or the Administration itself, whose
	// count starts at the effective instant of the filing (art. 31.2.c).
	DeadlineOf string
	// DeadlineKind and ActKind carry the appeal-deadline entries that live
	// outside arts. 30-31 (arts. 122.1 and 124.1): an express act gets a
	// counted base deadline; a presumed act has no closed deadline
	// (docs/plazos.md §3.1 point 5).
	DeadlineKind string
	ActKind      string
	// Extension is the explicit entry of an art. 32 extension agreement
	// (slice D). The engine never applies an extension on its own: without
	// an entry the deadline computed is the original one and nothing else
	// (docs/plazos.md §3.1 point 1).
	Extension *Extension
	// AssumeNoHolidays is the emergency exit of REF-08 (docs/plazos.md
	// §3.6; the --assume-no-holidays flag is wired in PR B). When it is
	// true the count takes no verdict from the injected calendars: it
	// counts Saturdays and Sundays and no declared holiday for every year
	// and scope, and the result comes out marked provisional as a whole
	// (S4) with a warning naming the years and scopes that had no
	// transcribed calendar (S5). When it is false nothing changes: a day
	// the calendar cannot answer for is still a calendar_missing result,
	// exactly as before.
	AssumeNoHolidays bool
}

// Extension is the explicit entry of an extension agreement under art. 32
// (slice D). RequestedOn alone records a request, which neither suspends
// the deadline nor is deemed granted (art. 32.3): the engine computes the
// original deadline and attaches the extension_not_assumed notice.
// GrantedOn turns the entry into a granted agreement: the engine then
// checks that the agreement was notified (art. 32.1) and that the grant
// precedes the deadline (art. 32.3), capping the amount at half of the
// deadline (docs/plazos.md §3.0).
type Extension struct {
	// RequestedOn: the day the extension was requested (art. 32.3).
	RequestedOn Date
	// GrantedOn: the day the extension was granted; the zero value marks
	// an entry that carries a request only.
	GrantedOn Date
	// AgreementNotified: art. 32.1 'el acuerdo se notificará'. A granted
	// agreement marked as not notified is not applied; the extension error
	// of art. 32.3 (grant on or after the deadline) is answered first.
	AgreementNotified bool
	// Amount of the extension in its unit.
	Amount int
	// Unit the extension is measured in; it must match the unit of the
	// deadline it extends for the cap of art. 32.1 to be computable.
	Unit Unit
}

// SkippedDay is one day excluded from the count, with its motive, its
// source and, in art. 32 extension computations, the period it belongs to
// (AGENTS.md §9: "días saltados con motivo y fuente").
type SkippedDay struct {
	Date   Date
	Motive Motive
	Source string
	// Phase marks which period the day belongs to: the original
	// deadline's walk ("original_deadline") or the extension's count
	// ("extension"). Set only by an art. 32 extension computation.
	Phase string
}

// Phases of an art. 32 extension computation (slice D).
const (
	phaseOriginalDeadline = "original_deadline"
	phaseExtension        = "extension"
)

// extensionNotAssumedNotice is the owner's literal wording (docs/plazos.md
// §3.1 point 4): a request for extension does not suspend the deadline and
// is not deemed granted. It states a fact of arts. 32.1 and 32.3, not
// advice, and its Spanish wording is quoted, not translated.
const extensionNotAssumedNotice = "extension_not_assumed: una solicitud de ampliación no suspende el plazo ni se entiende concedida (art. 32.1 y art. 32.3)"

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
	OnTime bool
	// OriginalDeadline is the deadline the entry produced before an art. 32
	// extension — or the deadline a refused extension would have extended.
	// Every extension result explains itself against it: the granted days
	// run from the day after it (docs/plazos.md §3.0 decision 1).
	OriginalDeadline *Date
	// ExtensionCap is the amount art. 32.1 admits as extension of this
	// deadline: half of it, rounded down (docs/plazos.md §3.1 point 2). It
	// is set when a granted extension is computed and when one is rejected
	// for exceeding the cap.
	ExtensionCap *ExtensionCap
	// Extension echoes the granted extension entry a result either applied
	// (computed_with_external_rule) or refused (extension_after_deadline,
	// input_rejected), so the refusal says exactly what it declined.
	Extension *ExtensionRecord
	Warnings  []string // extra explanations the caller must surface
	// Unanswered are the days the calendar could not answer for, in the
	// order they were hit; it stays empty when every day was answered.
	// It is structural context for the caller — the app layer names the
	// year and the scope that lack a transcription from it (REF-02) —
	// and is never mapped into the JSON envelope.
	Unanswered []Date
}

// ExtensionCap is the maximum extension art. 32.1 admits for a deadline:
// half of it, rounded down (docs/plazos.md §3.1 point 2, a marked
// interpretation: 'no exceda' fixes a ceiling).
type ExtensionCap struct {
	Amount int
	Unit   Unit
	// Note states for the reader why the cap is what it is.
	Note string
}

// ExtensionRecord echoes a granted extension entry of art. 32 that a
// result either applied or refused (docs/plazos.md §3.1 points 1 and 3).
type ExtensionRecord struct {
	RequestedOn Date
	GrantedOn   Date
	Amount      int
	Unit        Unit
	// Applied: whether the engine counted the extension (true in a
	// computed_with_external_rule result) or refused it.
	Applied bool
}

// Compute resolves the deadline of in: the day and month/year units of
// art. 30, the hour unit of art. 30.1, the placement of an electronic
// filing (art. 31.2.b), the appeal deadlines outside arts. 30-31 and the
// extensions of art. 32 (slice D). It is a pure function: no os, no
// net/http, no time.Now, no map iteration for ordering.
func Compute(in Input) Result {
	res := computeInput(in)
	if in.AssumeNoHolidays {
		return markProvisional(in, res)
	}
	return res
}

// computeInput is the resolution Compute used to be, without the
// AssumeNoHolidays closure the wrapper above applies (REF-08, S4): the
// result a computed path returns internally is marked once, at the top,
// so no branch of the engine carries the flag by itself.
func computeInput(in Input) Result {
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

	// An art. 32 extension entry (slice D) layers on top of the computed
	// art. 30 deadline; without one the original deadline is all there is.
	if in.Extension != nil {
		return computeExtension(in, articles)
	}
	return computeBase(in, articles)
}

// computeBase dispatches the deadline units of art. 30: business and
// natural days, months and years, and (art. 30.1) hours. The art. 32
// extension flow layers on top of it.
func computeBase(in Input, articles []string) Result {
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
		return computeMonthsYears(in, withArticles(articles, article30_4))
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
	return withArticles(articles, article)
}

// withArticles appends article citations to a fresh slice.
func withArticles(articles []string, more ...string) []string {
	out := make([]string, 0, len(articles)+len(more))
	out = append(out, articles...)
	return append(out, more...)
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

// computeHours computes the interested party's hours deadline of art. 30.1,
// counted from the very instant of the trigger (see hoursCount).
func computeHours(in Input, articles []string) Result {
	return hoursCount(in, articles, DateTime{On: in.OccurredOn, Time: in.OccurredTime})
}

// hoursCount computes a deadline measured in hours (art. 30.1, case
// plz21 and docs/plazos.md §2.1) that starts at the instant start. Two
// entries share it — the rules of art. 30.1 are the same for both; only
// the starting instant differs:
//
//   - the interested party's hours deadline, which starts at the hour and
//     minute of the trigger itself — not the day after, unlike the day
//     units of art. 30.3 (called by computeHours);
//   - the Administration's own deadline, which starts at the effective
//     instant of the filing (art. 31.2.c, called by
//     computeAdministrationDeadline, docs/plazos.md §3.2 row 4).
//
// Only the hours of a working day are working hours. The marked
// interpretation of §2.1 fixes the working band of a working day to its
// whole civil day (00:00 to 24:00), so the walk of hoursWalk consumes the
// rest of the starting day first, records every non-working day it crosses
// in skipped[] (the clock does not run there, cases plz22 and plz26) and
// resumes at 00:00 of the next working day. Over 24 hours art. 30.1 says
// the deadline must be expressed in days, so the entry is rejected with
// input_rejected and nothing is computed (case plz24); exactly 24 hours
// stands (case plz23).
func hoursCount(in Input, articles []string, start DateTime) Result {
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
	if !start.Time.valid() {
		return refusal(out, "invalid hour or minute for the time of the trigger (art. 30.1 counts from the hour and minute of the notification)")
	}

	res := Result{
		Articles: out,
		Rule:     strings.Join(out, " + "),
		StartsAt: &start,
		Skipped:  []SkippedDay{},
		Warnings: []string{},
	}
	deadlineAt, unanswered, why := hoursWalk(in, &res, start)
	if why != "" {
		return withCalendarMissing(res, why, unanswered)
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
// calendar cannot answer for some day, that day plus an explanatory
// warning instead (no deadline may ever be invented then).
func hoursWalk(in Input, res *Result, start DateTime) (DateTime, Date, string) {
	remaining := in.Amount * 60 // art. 30.1 counts hour by hour, minute by minute
	day := start.On
	cursor := start.Time.Hour*60 + start.Time.Minute
	for {
		verdict, ok := in.dayOff(day)
		if !ok {
			return DateTime{}, day, "the calendar cannot say whether " + day.String() + " is working"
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
				return DateTime{On: day.AddDays(1)}, Date{}, ""
			}
			return DateTime{On: day, Time: TimeOfDay{Hour: total / 60, Minute: total % 60}}, Date{}, ""
		}
		remaining -= ahead
		day = day.AddDays(1)
		cursor = 0
	}
}

// computeFiling resolves an entry of the electronic register (art. 31.2)
// by the four-row table of docs/plazos.md §3.2, which distinguishes the
// rows by the unit of the deadline, by whether the filing fell on a
// working day, and by whose deadline it is (input DeadlineOf):
//
//   - rows 1 to 3 are the interested party's. A deadline in days, filed on
//     a non-working day, is relocated to the first hour of the next
//     working day (art. 31.2.b, row 1, cases plz16 and plz28). An hours
//     deadline filed on a non-working day has no textual rule and is
//     refused (row 3, case plz17). An hours deadline filed on a working
//     day is computed and compared (row 2, cases plz34 and plz35).
//   - row 4 is the Administration's own deadline: the count starts at the
//     effective instant of the filing (art. 31.2.c,
//     computeAdministrationDeadline, case plz36).
//
// The calendar consulted is the single one of the register's owner: art.
// 31.3 makes it the only calendar of the electronic registers, without
// the art. 30.6 comparison. A filing made on a working day counts at its
// own effective instant; a filing made on a non-working day counts at the
// first hour (00:00, an assumption marked in §3.3, since the register is
// open 24 hours a day by art. 31.2.a) of the first working day after it.
// Every crossed non-working day is recorded in skipped[] with motive and
// source.
func computeFiling(in Input) Result {
	// Row 4 takes its own path: art. 31.2.c fixes where the
	// Administration's count starts, and letter b) does not apply to it.
	if in.DeadlineOf == DeadlineOfAdministration {
		return computeAdministrationDeadline(in)
	}
	if in.DeadlineOf != "" && in.DeadlineOf != DeadlineOfInterestedParty {
		return refusal([]string{article31_2b},
			"unknown deadline owner "+in.DeadlineOf+": a register deadline is either the interested party's or the Administration's (docs/plazos.md §3.2)")
	}
	if in.FiledAt.On.isZero() {
		return refusal([]string{article31_2b}, "an electronic filing entry needs the instant of the filing (filed_at, art. 31.2)")
	}
	switch in.Unit {
	case UnitHour:
		// The hours rows ask one day only: whether the filing day is
		// working (art. 31.3: the one calendar of the register). Under
		// AssumeNoHolidays the weekends-only resolution answers it without
		// consulting anyone (in.dayOff, REF-08).
		if v, ok := in.dayOff(in.FiledAt.On); ok {
			if v.NonWorking {
				// §3.2 row 3: interested party, hours, filing on a
				// non-working day. No legal source resolves the case, so
				// the engine refuses — the behaviour plz17 pins.
				return refusal([]string{article31_2b, article30_1},
					"the electronic filing fell on a non-working day with an hours deadline: art. 31.2.b limits the relocation to deadlines fixed in working days and art. 30.1 does not resolve the case either, so the engine declines to compute (docs/plazos.md §3.2, row 3)")
			}
			// §3.2 row 2: the filing day is working, letter b) has
			// nothing to relocate, and the entry is computed.
			return computeInterestedHoursFiling(in)
		}
		return withCalendarMissing(Result{
			Articles: []string{article31_2b, article30_1},
			Rule:     strings.Join([]string{article31_2b, article30_1}, " + "),
			Skipped:  []SkippedDay{},
			Warnings: []string{},
		}, "the calendar cannot say whether the filing day "+in.FiledAt.On.String()+" is working, so the engine cannot say which row of docs/plazos.md §3.2 the entry falls in", in.FiledAt.On)
	case "", UnitBusinessDay:
		// The exercised paths: the case files give the underlying deadline
		// day without a unit, and deadlines in working days are what letter
		// b) covers.
	default:
		return refusal([]string{article31_2b},
			"art. 31.2.b restricts the relocation of a filing to deadlines fixed in working days; a "+string(in.Unit)+" deadline is outside its wording (docs/plazos.md §2.9)")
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
		verdict, ok := in.dayOff(day) // art. 31.3's single calendar; under AssumeNoHolidays the weekends-only verdict (REF-08)
		if !ok {
			return withCalendarMissing(res, "the calendar cannot say whether "+day.String()+" is working", day)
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

// computeInterestedHoursFiling implements row 2 of the table in
// docs/plazos.md §3.2: an hours deadline of the interested party, filed
// electronically on a working day. Letter b) of art. 31.2 relocates only
// filings made on non-working days, so nothing is relocated here; art.
// 31.2 rules the count by the official date and hour of the electronic
// seat, which is the very instant of the filing, and art. 30.1 counts the
// deadline from the hour and minute of the notification of the act. The
// result is the comparison of both instants: the deadline stays computed
// and on_time says whether the filing precedes or equals the closing
// instant (cases plz34 and plz35). If the count crosses days the calendar
// cannot answer for, the result is calendar_missing and on_time is left
// unstated.
func computeInterestedHoursFiling(in Input) Result {
	if in.OccurredOn.isZero() || !in.OccurredTime.valid() {
		return refusal([]string{article31_2, article30_1},
			"an interested-party hours deadline counts from the hour and minute of the notification of the act (art. 30.1): the entry needs the date and time of that notification")
	}
	res := computeHours(in, []string{article31_2})
	if res.Status == StatusComputed && res.DeadlineAt != nil {
		res.OnTime = !in.FiledAt.after(*res.DeadlineAt)
	}
	return res
}

// administrationHoursInterpretation is the reading of row 4 of
// docs/plazos.md §3.2 that the text does not fix, carried in the warnings
// with the document's own wording quoted: only the hours of working days
// run, and when the filing falls on a non-working day the first counted
// hour is the first of a working day — the reading plz22 and plz27
// already declare for art. 30.1. It is doctrine, not law.
const administrationHoursInterpretation = "interpretation (marked, docs/plazos.md §3.2 row 4): for a deadline the Administration itself has to comply with, the count starts at the effective instant of the filing (art. 31.2.c) and only the hours of working days run (art. 30.1); when the filing falls on a non-working day the first counted hour is the first of the next working day (la primera hora contada es la primera de un día hábil)"

// computeAdministrationDeadline implements row 4 of the table in
// docs/plazos.md §3.2: a deadline the Administration itself has to comply
// with (art. 31.2.c, case plz36). The count starts at the effective
// instant of the filing, and the single calendar of the register's owner
// answers for the days (art. 31.3: no art. 30.6 comparison). For an hours
// deadline only the hours of working days run, and when the filing falls
// on a non-working day the first counted hour is the first hour of the
// next working day — a reading the document marks as an interpretation,
// carried in the warnings of every computed result.
func computeAdministrationDeadline(in Input) Result {
	if in.FiledAt.On.isZero() {
		return refusal([]string{article31_2c},
			"an Administration deadline starts at the effective instant of the filing (art. 31.2.c): the entry needs filed_at")
	}
	if in.Amount < 1 {
		return refusal([]string{article31_2c}, "amount must be at least 1")
	}
	switch in.Unit {
	case UnitHour:
		res := hoursCount(in, []string{article31_2c}, in.FiledAt)
		if res.Status == StatusComputed {
			res.Warnings = append(res.Warnings, administrationHoursInterpretation)
		}
		return res
	case UnitBusinessDay:
		// The day count keeps the start rule of art. 30.3: art. 31.2.c
		// fixes the instant the Administration's count runs from, and the
		// days of art. 30.2 are counted from the day after it.
		res := computeBusinessDays(in, in.FiledAt.On.AddDays(1), withArticles([]string{article31_2c}, article30_2, article30_3))
		if res.Status == StatusComputed {
			res.Warnings = append(res.Warnings, administrationHoursInterpretation)
		}
		return res
	default:
		return refusal([]string{article31_2c},
			"row 4 of docs/plazos.md §3.2 (the Administration's own deadline) is implemented for deadlines in hours and in business days; a "+string(in.Unit)+" deadline has no reference case and no transcribed rule here, so the engine declines to compute")
	}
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
		if !knownTrigger(in.Trigger) {
			return refusal(articles, "unknown trigger "+string(in.Trigger)+": appeal deadlines compute from the notification or publication of the act (arts. 122.1 and 124.1, art. 30.3)")
		}
		if in.Amount < 1 {
			return refusal(articles, "amount must be at least 1")
		}
		if in.Extension != nil && !in.Extension.GrantedOn.isZero() {
			return refusal(withArticles(articles, article32_1),
				"an appeal deadline carries a granted extension entry, but docs/plazos.md §3.1 point 4 fixes the engine's output for appeal deadlines to the base deadline of arts. 122.1 and 124.1 with the extension_not_assumed notice; applying a granted extension to an appeal deadline needs the owner's decision, so the engine declines")
		}
		// The base period of the express act is counted with the rules of
		// arts. 30.3 and 30.4 (docs/plazos.md §3.1 point 4), and the notice
		// is added always: even the explicit request record of an extension
		// neither suspends the deadline nor is deemed granted.
		res := computeBase(in, articles)
		if res.Status != StatusComputed {
			return res
		}
		res.Status = StatusComputedWithExternalRule
		res.Warnings = append(res.Warnings, extensionNotAssumedNotice)
		return res
	default:
		return refusal(articles, "unknown act kind "+in.ActKind+": appeal deadlines need act_kind express or presumed (arts. 122.1 and 124.1)")
	}
}

// computeExtension layers an art. 32 extension entry on an art. 30
// deadline (slice D, docs/plazos.md §3.0). The owner's three decisions
// drive it:
//
//  1. the granted days run from the day after the original deadline — a
//     marked interpretation, art. 32 does not fix the day they start on;
//  2. a request beyond half of the deadline (rounded down) is refused
//     with input_rejected and the hint states the maximum — the amount is
//     never trimmed in silence into a date the user did not ask for;
//  3. over a deadline of months or years the cap cannot be computed from
//     the text — pending_human_decision.
//
// The extension itself is an explicit entry with the date it was granted:
// without it the original deadline is computed and nothing else happens.
func computeExtension(in Input, articles []string) Result {
	ext := in.Extension
	if ext.Amount < 1 {
		return refusal(withArticle(articles, article32_1), "an extension entry must request at least one day (art. 32.1)")
	}
	if !ext.GrantedOn.isZero() && !ext.RequestedOn.isZero() && ext.RequestedOn.After(ext.GrantedOn) {
		return refusal(withArticle(articles, article32_1),
			"the extension entry says it was granted on "+ext.GrantedOn.String()+" and requested on "+ext.RequestedOn.String()+": a grant cannot precede the request it answers, so the entry is self-contradictory and the engine will not use it")
	}

	// The grant date is what makes the entry a granted extension (art. 32,
	// docs/plazos.md §3.1 point 1). Without it the entry records a request
	// only: art. 32.3 says the request neither suspends the deadline nor is
	// deemed granted, so the original deadline stands and the result says
	// so.
	if ext.GrantedOn.isZero() {
		res := computeBase(in, articles)
		if res.Status == StatusComputed {
			res.Warnings = append(res.Warnings, extensionNotAssumedNotice)
		}
		return res
	}

	switch in.Unit {
	case UnitHour:
		return refusal(withArticles(articles, article30_1, article32_1),
			"no reference case and no transcription covers the extension of a deadline fixed in hours (art. 30.1), and the cap of art. 32.1 cannot be applied to a 24-hour span without guessing, so the engine declines to compute (docs/plazos.md §3.0)")
	case UnitMonth, UnitYear:
		// The art. 32.3 gate compares the grant with the day the deadline
		// really expires — which is the anchored day pushed by art. 30.5 when
		// that day is non-working, not the nominal anchor. "El vencimiento del
		// plazo" in art. 32.3 is the date the deadline falls on, and the
		// engine's own result for the same entry is the pushed one; using the
		// nominal date told a user with a valid grant that the deadline had
		// already passed. docs/plazos.md §3.0 (cabo suelto, reading proposed by
		// the owner) and plz37 rest on this.
		base := computeBase(in, monthsArticles(in))
		if base.Status != StatusComputed || base.Deadline == nil {
			return base
		}
		if r, hit := extensionAfterDeadline(in, monthsArticles(in), *base.Deadline); hit {
			return r
		}
		// The refusal states which deadline the grant was compared with:
		// the real one — the anchored day as art. 30.5 pushed it — which is
		// exactly what the gate above checked (case plz37).
		pendingCap := refusal(withArticles(monthsArticles(in), article32_1),
			"the cap of an extension over a deadline of months or years cannot be computed: the text does not say how half a month or half a year is parted (docs/plazos.md §3.0, decision 3), so the engine declines and no deadline for the extension is computed")
		real := *base.Deadline
		pendingCap.OriginalDeadline = &real
		return pendingCap
	case UnitBusinessDay, UnitNaturalDay:
		if ext.Unit != in.Unit {
			return refusal(withArticle(articles, article32_1),
				"the extension entry is measured in "+string(ext.Unit)+" while the deadline is measured in "+string(in.Unit)+"; art. 32.1 caps the extension at half of the deadline, so the units must match for the cap to be computable")
		}
		base := computeBase(in, articles)
		if base.Status != StatusComputed {
			// calendar_missing or a refused entry: the extension rests on a
			// deadline that does not exist, so the base refusal stands.
			return base
		}
		if r, hit := extensionAfterDeadline(in, base.Articles, *base.Deadline); hit {
			return r
		}
		if !ext.AgreementNotified {
			return refusal(withArticle(articles, article32_1),
				"the extension entry carries a granted date but marks the agreement as not notified; art. 32.1 requires the agreement to be notified ('el acuerdo se notificará'), so the engine declines to apply it")
		}
		capAmount := extensionCap(in.Amount)
		if ext.Amount > capAmount {
			return rejectedExtension(in, base.Deadline, articles, capAmount)
		}
		return applyExtension(in, base, capAmount)
	default:
		return refusal(withArticle(articles, article32_1),
			"unit "+string(in.Unit)+" is not implemented by this engine: PLZ-01 implements business and natural days, months, years and hours")
	}
}

// extensionCap is the ceiling art. 32.1 sets: half of the deadline,
// rounded down (owner decisions in docs/plazos.md §3.0; the
// interpretation is marked in §3.1 point 2: 'no exceda' fixes a ceiling,
// so 2.5 days of a five-day deadline admit at most 2). This is the only
// place the cap is computed.
func extensionCap(amount int) int {
	return amount / 2
}

// extensionAfterDeadline answers whether a granted extension came on or
// after the deadline it would extend (art. 32.3: 'un plazo vencido no se
// amplía'): when it did, the engine refuses to compute any extension and
// says why (case plz32, docs/plazos.md §3.1 point 3).
func extensionAfterDeadline(in Input, articles []string, original Date) (Result, bool) {
	ext := in.Extension
	if original.After(ext.GrantedOn) {
		return Result{}, false
	}
	orig := original
	arts := withArticles(articles, article32_3)
	return Result{
		Status:           StatusExtensionAfterDeadline,
		Articles:         arts,
		Rule:             strings.Join(arts, " + "),
		OriginalDeadline: &orig,
		Extension: &ExtensionRecord{
			RequestedOn: ext.RequestedOn,
			GrantedOn:   ext.GrantedOn,
			Amount:      ext.Amount,
			Unit:        ext.Unit,
		},
		Skipped: []SkippedDay{},
		Warnings: []string{
			"extension_after_deadline: the extension was granted on " + ext.GrantedOn.String() +
				", on or after the original deadline (" + orig.String() + "); art. 32.3 requires the request and the decision before the deadline and rules that 'un plazo vencido no se amplía', so no extension is computed (docs/plazos.md §3.1 point 3)",
		},
	}, true
}

// rejectedExtension refuses a granted extension that asks for more than
// the cap: owner decision 2 (docs/plazos.md §3.0) rejects the entry with
// input_rejected and states the maximum in the hint, never trimming the
// request in silence.
func rejectedExtension(in Input, original *Date, articles []string, capAmount int) Result {
	ext := in.Extension
	orig := *original
	arts := withArticles(articles, article32_1)
	ceiling := ExtensionCap{
		Amount: capAmount,
		Unit:   in.Unit,
		Note:   "the maximum extension of art. 32.1 is half of the deadline, rounded down (interpretation marked in docs/plazos.md §3.1 point 2)",
	}
	return Result{
		Status:           StatusInputRejected,
		Articles:         arts,
		Rule:             strings.Join(arts, " + "),
		OriginalDeadline: &orig,
		ExtensionCap:     &ceiling,
		Extension: &ExtensionRecord{
			RequestedOn: ext.RequestedOn,
			GrantedOn:   ext.GrantedOn,
			Amount:      ext.Amount,
			Unit:        ext.Unit,
		},
		Skipped: []SkippedDay{},
		Warnings: []string{
			"input_rejected: the extension of " + itoa(ext.Amount) + " " + string(ext.Unit) +
				" exceeds the cap of art. 32.1 (half of the " + itoa(in.Amount) + "-" + string(in.Unit) + " deadline, rounded down): the maximum is " + itoa(capAmount) + " " + string(in.Unit),
		},
	}
}

// applyExtension counts the granted extension days from the day after the
// original deadline — the marked interpretation of owner decision 1
// (docs/plazos.md §3.0) — over an already computed base result. The
// skipped days of the original walk carry the phase original_deadline and
// the ones of the extension's own count the phase extension.
func applyExtension(in Input, base Result, capAmount int) Result {
	ext := in.Extension
	original := *base.Deadline

	res := Result{
		StartsOn: base.StartsOn,
		Skipped:  []SkippedDay{},
		Warnings: base.Warnings,
	}
	for _, s := range base.Skipped {
		s.Phase = phaseOriginalDeadline
		res.Skipped = append(res.Skipped, s)
	}
	res.Warnings = append(res.Warnings,
		"interpretation (marked, docs/plazos.md §3.0 decision 1 and its loose end): the granted extension days run from the day after the original deadline as it really falls — that is, after the art. 30.5 push when the anchored day is non-working; art. 32 does not fix the day they start on")
	res.OriginalDeadline = &original
	res.ExtensionCap = &ExtensionCap{
		Amount: capAmount,
		Unit:   in.Unit,
		Note:   "the maximum extension of art. 32.1 is half of the deadline, rounded down (interpretation marked in docs/plazos.md §3.1 point 2)",
	}
	res.Extension = &ExtensionRecord{
		RequestedOn: ext.RequestedOn,
		GrantedOn:   ext.GrantedOn,
		Amount:      ext.Amount,
		Unit:        ext.Unit,
		Applied:     true,
	}

	var deadline Date
	var extended bool
	if ext.Unit == UnitBusinessDay {
		// Same walk as the base business-day count (art. 30.2): every
		// non-working day is skipped with its motive and source, now in
		// the extension's own phase.
		day := original.AddDays(1)
		counted := 0
		for counted < ext.Amount {
			verdict, ok := in.dayOff(day)
			if !ok {
				res.Articles = base.Articles
				res.Rule = strings.Join(base.Articles, " + ")
				return withCalendarMissing(res, "the calendar cannot say whether "+day.String()+" is working", day)
			}
			if verdict.NonWorking {
				res.Skipped = append(res.Skipped, SkippedDay{Date: day, Motive: verdict.Motive, Source: sourceOf(verdict, "calendar"), Phase: phaseExtension})
			} else {
				counted++
			}
			day = day.AddDays(1)
		}
		deadline = day.AddDays(-1)
	} else {
		// A natural-day extension counts its whole civil days from the day
		// after the original deadline; art. 30.5 pushes a non-working last
		// day, as the base count did.
		var why string
		var unanswered Date
		deadline, res, extended, why, unanswered = pushToWorkingDay(in, res, original.AddDays(ext.Amount))
		if why != "" {
			res.Articles = base.Articles
			res.Rule = strings.Join(base.Articles, " + ")
			return withCalendarMissing(res, why, unanswered)
		}
		for i := range res.Skipped {
			if res.Skipped[i].Phase == "" {
				res.Skipped[i].Phase = phaseExtension
			}
		}
	}

	arts := base.Articles
	if extended {
		arts = withArticle(arts, article30_5)
	}
	arts = withArticles(arts, article32_1)
	res.Articles = arts
	res.Rule = strings.Join(arts, " + ")
	res.Deadline = &deadline
	res.Status = StatusComputedWithExternalRule
	return res
}

// itoa is the tiny integer formatter the refusals use.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// dayOff consults the calendar(s) for one civil day. With a body calendar
// it applies art. 30.6 as two lookups: a day working on one side and
// non-working on the other is non-working in any case, with motive
// scope_conflict. ok is false when a consulted calendar cannot answer.
func (in Input) dayOff(day Date) (DayVerdict, bool) {
	// REF-08 (docs/plazos.md §3.6, S4): under AssumeNoHolidays the count
	// takes no verdict from the calendars — Saturdays and Sundays and no
	// declared holiday. The calendars are asked only after the count, for
	// coverage, so the warning can name what lacked a transcription.
	if in.AssumeNoHolidays {
		return assumedDayOff(day)
	}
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
			Source:     sourceOf(residence, scopeInterestedParty) + "+" + sourceOf(seat, scopeBody),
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
			return withCalendarMissing(res, "the calendar cannot say whether "+day.String()+" is working", day)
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
	deadline, res, extended, why, unanswered := pushToWorkingDay(in, res, nominal)
	if why != "" {
		return withCalendarMissing(res, why, unanswered)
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
	deadline, res, extended, why, unanswered := pushToWorkingDay(in, res, nominal)
	if why != "" {
		return withCalendarMissing(res, why, unanswered)
	}
	return finishComputed(res, deadline, extended, articles)
}

// pushToWorkingDay applies art. 30.5 to a nominal deadline: while it falls
// on a non-working day, each day is recorded in skipped[] with its motive
// and source and the deadline moves to the next civil day, until it
// reaches the first working day. It returns the final deadline, the result
// with the skipped walk filled in, whether art. 30.5 fired (so it can be
// cited in Articles), and — when the calendar cannot answer (ok false, in
// that case no deadline may ever be reported) — an explanatory warning
// plus the day it could not answer for.
func pushToWorkingDay(in Input, res Result, nominal Date) (Date, Result, bool, string, Date) {
	extended := false
	deadline := nominal
	for {
		verdict, ok := in.dayOff(deadline)
		if !ok {
			return Date{}, res, extended, "the calendar cannot say whether " + deadline.String() + " is working", deadline
		}
		if !verdict.NonWorking {
			return deadline, res, extended, "", Date{}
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
// calendar_missing outcome: no deadline is invented (AGENTS.md §9). day is
// the day the calendar could not answer for, recorded in Unanswered so the
// caller can name year and scope without parsing the warning (REF-02).
func withCalendarMissing(res Result, why string, day Date) Result {
	res.Status = StatusCalendarMissing
	res.Deadline = nil
	res.Unanswered = append(res.Unanswered, day)
	res.Warnings = append(res.Warnings, "calendar_missing: "+why)
	return res
}
