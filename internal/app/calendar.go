package app

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// The calendar command's use case (CMD-01b T1): walk one civil year over
// the consultation chain the deadline command already answers through,
// and return every non-working day with its motive and its source. The
// verdicts come from the same lookups internal/plazos consumes, so
// `deadline` and `calendar` can never disagree about one day: same
// loaded calendars, same art. 30.6 union, same display resolution.

// CalendarInput is one calendar query as the CLI writes it: a civil year
// and the territory or territories of §5.1 (`state[,region:XX]`).
type CalendarInput struct {
	// Year is the civil year to list, as entered with --year.
	Year int
	// Scopes are the territories in the order entered: the first is the
	// interested party's calendar, the second — when present — the organ
	// seat's (art. 30.6). The same vocabulary and limits as the deadline
	// command's --scope resolve (resolveScopes).
	Scopes []string
}

// CalendarResult is what internal/cli renders and serialises: every
// non-working day of the year in the same display vocabulary the
// deadline rows use (SkippedRow: motive, transcribed reason, territory
// and provenance), beside the weekly rule as transcribed and the §6.1
// frame's sources[]. The CLI quotes what this result carries and
// computes nothing (T2 rule).
type CalendarResult struct {
	Year   int
	Scopes []string
	// Rows are the year's non-working days, chronological, in the
	// deadline rows' shape: the two commands show one verdict the same
	// way. An empty slice states the fact "the transcribed calendar
	// declares no non-working day" — it can only result from a future
	// calendar without the weekly rule, which internal/calendar refuses
	// today.
	Rows []SkippedRow
	// WeeklyTokens is the union of the weekly rules of the calendars the
	// query served (`saturday`, `sunday`, as transcribed; deduped, sorted
	// alphabetically), so no reader has to infer the rule.
	WeeklyTokens []string

	// Sources, DataAsOf and AttributionLines are the provenance of the
	// calendars the query actually consulted, with the citations each
	// source demands (P-05), as the deadline result's own fields are.
	Sources          []model.Source
	DataAsOf         string
	DataAsOfTime     time.Time
	AttributionLines []string
}

// Envelope assembles the §6.1 success envelope for this result: the
// CORE-01 frame with the CMD-01b calendar payload at the top level (S4),
// built from what CalendarResult already carries. The wire keeps the
// engine's motive tokens; the frame carries no deadline payload.
func (r CalendarResult) Envelope() model.Envelope {
	scopes := make([]string, len(r.Scopes))
	copy(scopes, r.Scopes)
	days := make([]model.CalendarDay, 0, len(r.Rows))
	for _, row := range r.Rows {
		days = append(days, model.CalendarDay{
			Date:   civilISO(row.Date),
			Motive: row.Motive,
			Reason: row.Reason,
			Source: row.Source,
		})
	}
	weekly := r.WeeklyTokens
	if weekly == nil {
		weekly = []string{}
	}
	return model.Envelope{
		Meta: model.Meta{DataAsOf: r.DataAsOf},
		CalendarPayload: &model.CalendarPayload{
			Year:             r.Year,
			Scopes:           scopes,
			Days:             days,
			WeeklyNonWorking: weekly,
		},
		Sources: r.Sources,
	}
}

// hintCalendarMissing is the hint of the calendar command's
// calendar_missing failure: the same never-guessed stance as the
// deadline hint, without ITS payload vocabulary (no deadline is being
// computed here).
const hintCalendarQuery = "Days are listed only where a calendar is transcribed. " +
	"Query a year and a territory the transcribed calendars cover, or wait " +
	"for the calendar to be published and transcribed."

// Calendar walks one civil year over the same consultation chain the
// deadline command answers through, and returns every non-working day
// with its motive and its source (T1). A year or territory without a
// transcribed calendar is a calendar_missing failure (S5): the days are
// never guessed, and the year is never walked half-covered.
func Calendar(in CalendarInput) (CalendarResult, error) {
	if in.Year < 1 || in.Year > 9999 {
		return CalendarResult{}, errs.Usage(
			fmt.Sprintf("invalid --year %d: enter a civil year between 1 and 9999", in.Year),
			"For example --year 2027.")
	}
	scopes, err := resolveScopes(in.Scopes)
	if err != nil {
		return CalendarResult{}, err
	}

	// The calendars: the same embedded documents, parsed once, exactly as
	// the deadline command loads them.
	loaded, err := loadCalendars()
	if err != nil {
		return CalendarResult{}, err
	}

	// Coverage first (S5): the deadline engine discovers a missing
	// calendar mid-walk, but this query names the whole year up front, so
	// missing scopes surface by name before anything is listed. Both
	// sides of a dual entry must be transcribed: art. 30.6 compares two
	// calendars, and half a comparison is no answer.
	missing := make([]string, 0, len(scopes))
	for _, token := range scopes {
		if !yearCovered(loaded, token, in.Year) {
			missing = append(missing, token)
		}
	}
	if len(missing) > 0 {
		return CalendarResult{}, errs.CalendarMissing(
			fmt.Sprintf("no non-working-day calendar is transcribed for %d in %s",
				in.Year, strings.Join(missing, ", ")),
			hintCalendarQuery)
	}

	wired, err := wireCalendars(loaded, scopes, nil)
	if err != nil {
		return CalendarResult{}, err
	}

	raw := make([]plazos.SkippedDay, 0, 104)
	for d := (plazos.Date{Year: in.Year, Month: 1, Day: 1}); d.Year == in.Year; d = d.AddDays(1) {
		verdict, ok := yearDayVerdict(wired, d)
		if !ok {
			return CalendarResult{}, errs.Internal(
				fmt.Sprintf("no calendar answers %s although the coverage check passed", d),
				"Report this: the coverage check and the walk must agree.")
		}
		if !verdict.NonWorking {
			continue
		}
		raw = append(raw, plazos.SkippedDay{Date: d, Motive: verdict.Motive, Source: verdict.Source})
	}

	used := usedCalendars(wired, loaded)
	byURL := calendarsBySourceURL(used)
	rows := make([]SkippedRow, 0, len(raw))
	for _, s := range raw {
		rows = append(rows, skippedRow(s, used, byURL, wired))
	}

	sources, attributions := provenance(used)
	out := CalendarResult{
		Year:             in.Year,
		Scopes:           scopes,
		Rows:             rows,
		WeeklyTokens:     weeklyTokens(used),
		Sources:          sources,
		AttributionLines: attributions,
	}
	stamp := newestTranscription(used)
	out.DataAsOf = stamp
	if desk, err := plazos.ParseDate(stamp); err == nil {
		out.DataAsOfTime = asCivilTime(desk)
	}
	return out, nil
}

// yearCovered reports whether some loaded calendar answers for the
// scope and year named. Reading the parsed set directly keeps the error
// right where the whole query is known: no day of the year is walked
// half-covered.
func yearCovered(loaded []loadedCalendar, token string, year int) bool {
	for _, l := range loaded {
		if string(l.cal.Scope) == token && l.cal.Year == year {
			return true
		}
	}
	return false
}

// yearDayVerdict consults the day the way the engine does for the same
// chain (internal/plazos/compute.go, Input.dayOff, mirrored here because
// the engine's walk starts at a trigger day and this query owns a whole
// year): one scope answers directly; with two scopes art. 30.6 applies —
// a day working on one side and non-working on the other is non-working
// in any case, and a day both sides declare answers with the interested
// side's motive and both resolutions' provenance.
func yearDayVerdict(wired []wiredScope, day plazos.Date) (plazos.DayVerdict, bool) {
	residence, ok := wired[0].recorder.NonWorking(day)
	if !ok {
		return plazos.DayVerdict{}, false
	}
	if len(wired) < 2 {
		return residence, true
	}
	seat, ok := wired[1].recorder.NonWorking(day)
	if !ok {
		return plazos.DayVerdict{}, false
	}
	switch {
	case !residence.NonWorking && !seat.NonWorking:
		return plazos.DayVerdict{}, true
	case residence.NonWorking && seat.NonWorking:
		return plazos.DayVerdict{
			NonWorking: true,
			Motive:     residence.Motive,
			Source:     residence.Source + "+" + seat.Source,
		}, true
	default:
		// Art. 30.6: the side source token the display resolution reads.
		side := "calendar:interested_party"
		if !residence.NonWorking {
			side = "calendar:body"
		}
		return plazos.DayVerdict{NonWorking: true, Motive: plazos.MotiveScopeConflict, Source: side}, true
	}
}

// weeklyTokens is the union of the weekly rules of the used calendars,
// as their transcription names the days of week, deduped and sorted
// alphabetically so the wire order does not wobble with the walk.
func weeklyTokens(used []loadedCalendar) []string {
	seen := make(map[string]bool, 2)
	for _, l := range used {
		for _, w := range l.cal.WeeklyNonWorking {
			seen[strings.ToLower(w.String())] = true
		}
	}
	out := make([]string, 0, len(seen))
	for token := range seen {
		out = append(out, token)
	}
	sort.Strings(out)
	return out
}
