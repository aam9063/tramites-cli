package plazos

import (
	"strings"
	"time"
)

// The AssumeNoHolidays resolution (REF-08, docs/plazos.md §3.6): one
// emergency exit, never silent. With the flag the count takes no verdict
// from the calendars — Saturdays and Sundays and no declared holiday, for
// every year and scope (S4) — and the result is marked provisional as a
// whole, with a warning that names the years and scopes that had no
// transcribed calendar in the same tokens the calendar_missing path
// already names (S5). No non-working day is ever invented: the resolution
// only stops subtracting the ones the calendars would declare (P-09).

// assumedSource is the provenance of every skipped day an
// AssumeNoHolidays count records: nothing was consulted, so no calendar
// can be named as the source of the answer.
const assumedSource = "assume_no_holidays"

// assumedWarningCode is the code of the warning every computed result
// under AssumeNoHolidays carries (S5); the caller surfaces it beside the
// provisional status, in text, JSON and MCP alike (PR B).
const assumedWarningCode = "calendar_assumed"

// Scope role tokens of the injected calendars. dayOff records them in the
// sources of its art. 30.6 days, and the assumed warning names them as
// the scopes whose calendar was never consulted.
const (
	scopeInterestedParty = "calendar:interested_party"
	scopeBody            = "calendar:body"
)

// assumedDayOff is the verdict the count runs on with AssumeNoHolidays:
// Saturdays and Sundays are the only non-working days of art. 30.2's own
// wording, everything else counts. It answers for every day, so a count
// under the flag never stops mid-walk for a missing calendar.
func assumedDayOff(day Date) (DayVerdict, bool) {
	if w := day.Weekday(); w == time.Saturday || w == time.Sunday {
		return DayVerdict{NonWorking: true, Motive: MotiveWeekend, Source: assumedSource}, true
	}
	return DayVerdict{}, true
}

// markProvisional closes a computed result of an AssumeNoHolidays entry:
// whatever the walk produced under the weekends-only resolution is marked
// provisional as a whole (S4) and carries the calendar_assumed warning,
// which names the years and scopes that had no transcribed calendar (S5).
// Results that computed nothing — refusals, rejections, calendar_missing,
// no_deadline — keep their own status: there is no count to mark, and
// their warnings already state why.
func markProvisional(in Input, res Result) Result {
	switch res.Status {
	case StatusComputed, StatusComputedWithExternalRule:
		// A count ran: mark it as a whole (S4).
	default:
		return res
	}
	res.Status = StatusProvisional
	first, last := assumedSpan(in, res)
	years, scopes := uncoveredYears(in, first, last)
	res.Warnings = append(res.Warnings, assumedWarning(years, scopes))
	return res
}

// assumedSpan returns the civil days a computed result crossed: the first
// and last of every instant the result names — the start of the count,
// the deadline it produced, the filing instant, the relocation target —
// so no civil year the count touched escapes the coverage probe.
func assumedSpan(in Input, res Result) (Date, Date) {
	var days []Date
	add := func(d Date) {
		if !d.isZero() {
			days = append(days, d)
		}
	}
	add(res.StartsOn)
	if res.StartsAt != nil {
		add(res.StartsAt.On)
	}
	add(in.FiledAt.On)
	if res.Deadline != nil {
		add(*res.Deadline)
	}
	if res.DeadlineAt != nil {
		add(res.DeadlineAt.On)
	}
	if len(days) == 0 {
		return Date{}, Date{}
	}
	first, last := days[0], days[0]
	for _, d := range days[1:] {
		if d.After(last) {
			last = d
		}
		if first.After(d) {
			first = d
		}
	}
	return first, last
}

// uncoveredYears names, in the vocabulary of the calendar_missing path
// (REF-02), the civil years of the span that no injected calendar answers
// for, and the scope roles that lack the answer. One probe per year and
// scope; the verdicts of the answers are discarded — the count never used
// them (S4), the probe exists only for the warning to name the coverage
// it lacks. Years go ascending, scopes in input order: no map iteration
// (the engine must stay deterministic).
func uncoveredYears(in Input, from, to Date) (years []int, scopes []string) {
	if from.isZero() || to.Year < from.Year {
		return nil, nil
	}
	for year := from.Year; year <= to.Year; year++ {
		probe := from
		if year != from.Year {
			probe = Date{Year: year, Month: 1, Day: 1}
		}
		_, interestedOK := lookup(in.Calendar, probe)
		bodyOK := in.BodyCalendar == nil
		if in.BodyCalendar != nil {
			_, bodyOK = lookup(in.BodyCalendar, probe)
		}
		if interestedOK && bodyOK {
			continue
		}
		years = append(years, year)
		if in.Calendar != nil && !interestedOK && !slicesContainsScope(scopes, scopeInterestedParty) {
			scopes = append(scopes, scopeInterestedParty)
		}
		if in.BodyCalendar != nil && !bodyOK && !slicesContainsScope(scopes, scopeBody) {
			scopes = append(scopes, scopeBody)
		}
	}
	return years, scopes
}

// slicesContainsScope is the tiny membership test the scope list needs:
// each scope role may appear once, however many years lack it.
func slicesContainsScope(scopes []string, token string) bool {
	for _, s := range scopes {
		if s == token {
			return true
		}
	}
	return false
}

// assumedWarning composes the calendar_assumed warning (S5). It always
// says what the count used — Saturdays and Sundays, no declared holiday —
// with the §3.6 promise quoted as written; when the coverage probe found
// years and scopes with no transcription, it names them with the same
// words the calendar_missing path names them by.
// assumedWarning is the one warning a provisional computation carries (S5):
// it says what was counted and what coverage was missing, in English like
// every other program message (AGENTS.md §6.4), with no advice and no
// invented day (S6). The rationale — P-09, docs/plazos.md §3.6 — belongs to
// the documentation, not to the string a person reads.
func assumedWarning(years []int, scopes []string) string {
	base := assumedWarningCode + ": the result is provisional: only Saturdays and Sundays were counted as non-working, and no declared holiday"
	if len(years) == 0 {
		return base + "; the transcribed calendars were not consulted, so their declared non-working days were not subtracted"
	}
	yearTokens := make([]string, len(years))
	for i, y := range years {
		yearTokens[i] = itoa(y)
	}
	missing := "; no non-working-day calendar is transcribed for " + strings.Join(yearTokens, ", ")
	if len(scopes) > 0 {
		missing += " in " + strings.Join(scopes, ", ")
	}
	return base + missing
}
