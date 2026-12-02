package app

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/data/calendarios"
	"github.com/aam9063/tramites-cli/internal/calendar"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// DeadlineInput is one deadline query as the CLI writes it. Its
// vocabulary is the CLI's (docs/ARRANQUE.md §5.1), never the engine's:
// Deadline translates at the boundary and the engine keeps its own unit
// names (S2).
type DeadlineInput struct {
	// From is the civil date (YYYY-MM-DD) of the event that starts the
	// deadline: the notification, publication or administrative silence
	// of art. 30.3. This command enters trigger events as notifications;
	// there is no flag for the other two yet, and the help says so.
	From string
	// Amount of units to count, at least 1.
	Amount int
	// Unit in the CLI's spellings: business_days, calendar_days, months
	// or years.
	Unit string
	// Scopes are the territories in the order entered: the first is the
	// interested party's calendar, the second — when present — the organ
	// seat's (art. 30.6).
	Scopes []string
	// ExtraNonWorking are user-added non-working dates (the
	// --extra-inhabil flag of §5.3). They are marked as user-added in
	// every output and never presented as official data.
	ExtraNonWorking []string
	// AssumeNoHolidays is the emergency exit of REF-08
	// (docs/plazos.md §3.6): with it the count takes no verdict from any
	// calendar — Saturdays and Sundays and no declared holiday, for
	// every year and scope — and the result is marked provisional as a
	// whole, with the engine's own calendar_assumed warning. Without it
	// nothing changes: a missing calendar stays calendar_missing.
	AssumeNoHolidays bool
}

// motiveUserAdded names a user-added non-working day at the engine's
// Motive vocabulary level (§5.3: added by the user, never official). It
// lives here because the engine itself has no such entry: its own motives
// name only the motives the law declares.
const motiveUserAdded plazos.Motive = "user_added"

// hintCalendarMissing is the hint of a calendar_missing failure (§6.3).
// It deliberately does not name a flag this command does not have.
const hintCalendarMissing = "The result is never guessed: no deadline is computed without the" +
	" official calendar. Query a scope and a period the transcribed calendars" +
	" cover, or wait for the calendar to be published and transcribed."

// territoryNames is the Spanish display name of each scope token, for the
// heading and the skipped-days table. It is presentational vocabulary
// only — the wire keeps the tokens — and the names are the ones the YAML
// headers of data/calendarios/ transcribe; a new transcribed scope adds a
// row here.
var territoryNames = map[string]string{
	"state":     "Estado",
	"region:AN": "Andalucía",
	"region:AR": "Aragón",
	"region:AS": "Asturias",
}

// TerritoryName is the Spanish display name of a scope token, for the
// renderer and the heading; the wire and the engine keep the token
// itself, and a token with no transcribed name shows as the token.
func TerritoryName(token string) string {
	if name, ok := territoryNames[token]; ok {
		return name
	}
	return token
}

// SkippedRow is one skipped day for the renderer and the reader: the
// engine's verdict beside the display vocabulary resolved — the
// transcribed reason text, the territory's Spanish name, and the
// provenance as the resolution identifier or URL the citation needs.
type SkippedRow struct {
	Date   time.Time
	Motive string // the engine's motive token (weekend, holiday, scope_conflict, user_added)
	Reason string // Spanish, verbatim from the transcription when the day has one
	Scope  string // the Spanish territory name, or the user-added marking
	Source string // resolution identifier when resolvable, else the official URL
}

// DeadlineResult is what internal/cli renders and serialises. It carries
// the engine's explanation whole — rule, start, skipped days, deadline
// (P-07: without an explanation there is no result) — beside the display
// queries the renderer needs and the §6.1 envelope fields. internal/cli
// never imports the pure packages behind these fields; app does, once.
type DeadlineResult struct {
	Status   string
	Rule     string
	Articles []string
	Input    DeadlineInput

	// Civil dates at midnight UTC: the weekdays of the readable output
	// come from these, never from the wall clock.
	From     time.Time
	StartsOn time.Time
	// Deadline is the computed day deadline; HasDeadline says whether
	// one exists. An hours deadline is refused by this command today.
	Deadline    time.Time
	HasDeadline bool

	Skipped []SkippedRow

	// CountedSpan says the renderer may mark every day between StartsOn
	// and Deadline as counted (the day units of art. 30.2); months and
	// years count no days one by one, so they mark nothing.
	// CountedNaturally adds that the run covers weekends too.
	CountedUnit      bool
	CountedNaturally bool

	// Warnings are the engine's own notices, verbatim.
	Warnings []string

	// Sources is the provenance of the calendars the computation actually
	// consulted, with the citation each source demands (P-05); DataAsOf
	// the newest transcription date among them (P-06).
	Sources          []model.Source
	DataAsOf         string
	DataAsOfTime     time.Time
	AttributionLines []string
}

// Envelope assembles the §6.1 success envelope for this result: the
// CORE-01 frame — schema_version (stamped by internal/output), meta,
// sources[] and warnings[] — with the §4.3 deadline payload fused into
// the same top-level object (S2, REF-01), built from what DeadlineResult
// already carries. The engine is not touched here.
func (r DeadlineResult) Envelope() model.Envelope {
	warnings := make([]model.Warning, 0, len(r.Warnings)+1)
	warnings = append(warnings, model.Warning{
		Code: "orientative",
		Message: "Orientativo. Manda lo que diga la notificación y el órgano." +
			" No es asesoramiento jurídico.",
	})
	for _, w := range r.Warnings {
		code, message := w, ""
		if i := strings.Index(w, ": "); i > 0 && i < 40 {
			code, message = w[:i], w[i+2:]
		}
		warnings = append(warnings, model.Warning{Code: code, Message: message})
	}
	payload := &model.DeadlinePayload{
		Input:   r.inputEcho(),
		Rule:    r.Rule,
		Status:  r.Status,
		Skipped: payloadDays(r.Skipped),
	}
	if !r.StartsOn.IsZero() {
		payload.StartsOn = civilISO(r.StartsOn)
	}
	// A deadline exists only when the engine computed one: HasDeadline
	// guards the field, so nothing absent appears as a fabricated date —
	// and a refusal never reaches this path (§6.3 carries it instead).
	if r.HasDeadline {
		payload.Deadline = civilISO(r.Deadline)
	}
	return model.Envelope{
		Meta:            model.Meta{DataAsOf: r.DataAsOf},
		DeadlinePayload: payload,
		Sources:         r.Sources,
		Warnings:        warnings,
	}
}

// inputEcho is the §4.3 input: the CLI entry verbatim, with the arrays
// the manual shows as arrays even when they carry nothing punctured
// (§4.3 shows extra_non_working: []).
func (r DeadlineResult) inputEcho() model.DeadlineInput {
	eo := r.Input.ExtraNonWorking
	if eo == nil {
		eo = []string{}
	}
	return model.DeadlineInput{
		From:            r.Input.From,
		Amount:          r.Input.Amount,
		Unit:            r.Input.Unit,
		Scopes:          r.Input.Scopes,
		ExtraNonWorking: eo,
	}
}

// payloadDays maps the skipped rows to the wire shape: ISO date, the
// transcribed reason text, and the source the citation needs (the
// resolution identifier or URL the row already carries).
func payloadDays(rows []SkippedRow) []model.SkippedDay {
	out := make([]model.SkippedDay, 0, len(rows))
	for _, s := range rows {
		out = append(out, model.SkippedDay{
			Date:   civilISO(s.Date),
			Reason: s.Reason,
			Source: s.Source,
		})
	}
	return out
}

// civilISO renders a civil date at midnight UTC as its ISO form. The
// midnight keeps the civil day: no zone conversion ever happens here.
func civilISO(t time.Time) string { return t.Format("2006-01-02") }

// cliUnits maps the CLI unit spellings of docs/ARRANQUE.md §5.1 to the
// engine's own Unit names, which are never renamed: this is the boundary
// translation of S2 (docs/plazos.md and internal/plazos own the engine
// set). hours stays out of the map: art. 30.1 counts hours deadlines from
// the hour and minute of the trigger, and this command's entry carries a
// date only, so resolveUnit refuses it instead of inventing a time.
var cliUnits = map[string]plazos.Unit{
	"business_days": plazos.UnitBusinessDay,
	"calendar_days": plazos.UnitNaturalDay,
	"months":        plazos.UnitMonth,
	"years":         plazos.UnitYear,
}

// loadedCalendar is one parsed calendar plus the display queries the
// result builder needs a handful of times.
type loadedCalendar struct {
	cal  calendar.Calendar
	days map[plazos.Date]calendar.Day
}

// Deadline computes one deadline end to end: it validates the CLI entry,
// resolves the transcribed calendars for the requested territories, hands
// them to internal/plazos and builds the result the renderer and the JSON
// envelope serve. The command itself computes nothing (T1 rule).
func Deadline(in DeadlineInput) (DeadlineResult, error) {
	unit, err := resolveUnit(in.Unit)
	if err != nil {
		return DeadlineResult{}, err
	}
	from, err := parseEntryDate(in.From, "--from")
	if err != nil {
		return DeadlineResult{}, err
	}
	if in.Amount < 1 {
		return DeadlineResult{}, errs.Usage("--amount must be at least 1", "")
	}
	scopes, err := resolveScopes(in.Scopes)
	if err != nil {
		return DeadlineResult{}, err
	}
	extra, err := resolveExtraDays(in.ExtraNonWorking)
	if err != nil {
		return DeadlineResult{}, err
	}

	// The calendars: every embedded document, parsed once per call. A
	// transcription that internal/calendar rejects is a build-data bug
	// and comes out as an internal error, never silently skipped.
	loaded, err := loadCalendars()
	if err != nil {
		return DeadlineResult{}, err
	}

	// One consultation chain per requested scope, in the entry order.
	wired, err := wireCalendars(loaded, scopes, extra)
	if err != nil {
		return DeadlineResult{}, err
	}

	res := plazos.Compute(plazos.Input{
		Trigger:          plazos.TriggerNotification,
		OccurredOn:       from,
		Amount:           in.Amount,
		Unit:             unit,
		Calendar:         wired[0].recorder,
		BodyCalendar:     secondCalendar(wired),
		AssumeNoHolidays: in.AssumeNoHolidays,
	})

	// Only the computed, computed_with_external_rule and provisional
	// statuses are reachable through this command: the trigger is fixed,
	// the amount and date are validated above, and the hours unit is
	// refused before the engine. The provisional status is what the
	// AssumeNoHolidays exit marks a successful walk with (REF-08).
	switch res.Status {
	case plazos.StatusComputed, plazos.StatusComputedWithExternalRule, plazos.StatusProvisional:
	case plazos.StatusCalendarMissing:
		// The §6.3 envelope already carries the type, so the message stays
		// the plain fact: which year and territory lack a transcription,
		// and which day could not be answered (REF-02).
		return DeadlineResult{}, calendarMissingError(loaded, scopes, res)
	default:
		return DeadlineResult{}, errs.Internal(
			fmt.Sprintf("the engine returned status %s, which this command cannot produce: %s",
				res.Status, strings.Join(res.Warnings, "; ")), "")
	}

	return buildResult(in, wired, loaded, res, from), nil
}

// failedInternal guard for wireCalendars errors.

// calendarMissingMessage composes the §6.3 message of a deadline
// calendar_missing failure (REF-02): the years the engine could not get
// answered and the entered scopes that lack a transcribed calendar for
// them — named through the same coverage check the calendar command names
// its own failures with (yearCovered), never a second rule — plus the
// first unanswered day, which is the information the message carried
// before REF-02. Without an unanswered day, or when no entered scope
// lacks the coverage the message would name, the engine's own warning
// stands rather than a guessed year or scope.
// calendarMissingError turns the engine's miss into the typed §6.3 failure,
// naming the year, the scopes that lack coverage and the day that could not be
// answered (REF-02). When the engine hands no day over, its own warning stands
// rather than a guessed year.
func calendarMissingError(loaded []loadedCalendar, scopes []string, res plazos.Result) error {
	engineWarning := strings.TrimPrefix(strings.Join(res.Warnings, "; "), string(plazos.StatusCalendarMissing)+": ")
	if len(res.Unanswered) == 0 {
		return errs.CalendarMissing(engineWarning, hintCalendarMissing)
	}
	years := make([]int, 0, len(res.Unanswered))
	seenYear := map[int]bool{}
	for _, d := range res.Unanswered {
		if !seenYear[d.Year] {
			seenYear[d.Year] = true
			years = append(years, d.Year)
		}
	}
	sort.Ints(years)
	missing := make([]string, 0, len(scopes))
	for _, token := range scopes {
		for _, year := range years {
			if !yearCovered(loaded, token, year) {
				missing = append(missing, token)
				break
			}
		}
	}
	if len(missing) == 0 {
		// The engine missed a day the coverage check says is covered: the two
		// disagree, and a calendar_missing here would blame the data for an app
		// defect. calendar reports the same disagreement the same way.
		return errs.Internal(
			fmt.Sprintf("no entered scope answers %s although the coverage check passed", res.Unanswered[0]),
			"Report this: the coverage check and the walk must agree.")
	}
	yearTokens := make([]string, len(years))
	for i, y := range years {
		yearTokens[i] = strconv.Itoa(y)
	}
	return errs.CalendarMissing(fmt.Sprintf("no non-working-day calendar is transcribed for %s in %s, so the engine cannot say whether %s is working",
		strings.Join(yearTokens, ", "), strings.Join(missing, ", "), res.Unanswered[0].String()), hintCalendarMissing)
}

// wiredScope is one requested territory with its consultation chain.
type wiredScope struct {
	scope    calendar.Scope
	recorder *consulted
}

// secondCalendar returns the organ seat's consulted calendar, or nil when
// the entry named one territory only (no art. 30.6 comparison).
func secondCalendar(wired []wiredScope) plazos.Calendar {
	if len(wired) < 2 {
		return nil
	}
	return wired[1].recorder
}

// consulted is a plazos.Calendar that remembers which civil years it was
// really asked about, so provenance names the resolutions the computation
// consulted, not every calendar transcribed.
type consulted struct {
	scope calendar.Scope
	inner plazos.Calendar
	years map[int]bool
}

func (c *consulted) NonWorking(day plazos.Date) (plazos.DayVerdict, bool) {
	v, ok := c.inner.NonWorking(day)
	if ok {
		c.years[day.Year] = true
	}
	return v, ok
}

// wireCalendars builds one consultation chain per requested scope, in the
// entry order: the official lookup inside, the user-added days over it,
// and the consulted recorder on the outside.
func wireCalendars(loaded []loadedCalendar, scopes []string, extra map[plazos.Date]bool) ([]wiredScope, error) {
	nets := make([]calendar.Calendar, 0, len(loaded))
	for _, l := range loaded {
		nets = append(nets, l.cal)
	}
	idx, err := calendar.NewIndex(nets...)
	if err != nil {
		return nil, err
	}
	out := make([]wiredScope, 0, len(scopes))
	for _, token := range scopes {
		inner := idx.NewLookup(calendar.Scope(token))
		out = append(out, wiredScope{
			scope:    calendar.Scope(token),
			recorder: &consulted{scope: calendar.Scope(token), inner: withExtraDays(inner, extra), years: map[int]bool{}},
		})
	}
	return out, nil
}

// withExtraDays layers the user-added non-working days over an official
// lookup. The official verdict always wins when it can answer: a user
// day may never relabel an official one (§5.3), and a user day answers
// only where the official calendar says working.
func withExtraDays(official plazos.Calendar, extra map[plazos.Date]bool) plazos.Calendar {
	return extraDayLookup{official: official, extra: extra}
}

type extraDayLookup struct {
	official plazos.Calendar
	extra    map[plazos.Date]bool
}

var _ plazos.Calendar = extraDayLookup{}

func userAddedVerdict() plazos.DayVerdict {
	return plazos.DayVerdict{
		NonWorking: true,
		Motive:     motiveUserAdded,
		Source:     "--extra-inhabil",
	}
}

func (l extraDayLookup) NonWorking(day plazos.Date) (plazos.DayVerdict, bool) {
	v, ok := l.official.NonWorking(day)
	if !ok {
		return plazos.DayVerdict{}, false
	}
	if v.NonWorking {
		return v, true
	}
	if l.extra[day] {
		return userAddedVerdict(), true
	}
	return v, true
}

func resolveUnit(name string) (plazos.Unit, error) {
	if name == "hours" {
		return "", errs.Usage(
			"hours deadlines are not computed by this command yet: art. 30.1 counts the hours from the hour and minute of the notification, and the CLI supplies a date only",
			"Express the deadline in business_days or calendar_days, or wait for the flag that carries the time.")
	}
	if u, ok := cliUnits[name]; ok {
		return u, nil
	}
	return "", errs.Usage(
		fmt.Sprintf("unknown --unit %q: the accepted spellings are business_days, calendar_days, months, years, hours", name),
		"The engine's own names (business_day, natural_day, month, year, hour) are translated at this boundary; see the help.")
}

func parseEntryDate(s, flag string) (plazos.Date, error) {
	d, perr := plazos.ParseDate(s)
	if perr != nil {
		return plazos.Date{}, errs.Usage(
			fmt.Sprintf("invalid %s date %q: use the YYYY-MM-DD civil form", flag, s),
			"For example "+flag+" 2026-12-18.")
	}
	return d, nil
}

// knownScopeTokens is the set of scopes some transcribed calendar covers,
// as data rather than a hand-kept list: a new YAML file extends it, and
// the usage error of an unknown token names exactly what exists.
func knownScopeTokens() map[string]bool {
	out := make(map[string]bool)
	for _, name := range calendarios.Names() {
		if strings.HasSuffix(name, "embed.go") {
			continue
		}
		out[scopeOfName(name)] = true
	}
	return out
}

func knownList() string {
	tokens := make([]string, 0)
	for t := range knownScopeTokens() {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	return strings.Join(tokens, ", ")
}

func resolveScopes(tokens []string) ([]string, error) {
	if len(tokens) == 0 {
		return nil, errs.Usage("--scope is required: name at least one territory", "")
	}
	seen := map[string]bool{}
	for _, t := range tokens {
		if seen[t] {
			return nil, errs.Usage(
				fmt.Sprintf("--scope names %q twice: the two territories must be different", t),
				"The first is the interested party's calendar, the second the organ seat's (art. 30.6).")
		}
		seen[t] = true
	}
	if len(tokens) > 2 {
		return nil, errs.Usage(
			"--scope accepts at most two territories",
			"The first is the interested party's calendar, the second the organ seat's (art. 30.6).")
	}
	known := knownScopeTokens()
	for _, t := range tokens {
		if !known[t] {
			return nil, errs.Usage(
				fmt.Sprintf("unknown scope %q; the territories transcribed today are: %s", t, knownList()),
				"New territories arrive as transcribed YAML files and are never guessed.")
		}
	}
	return tokens, nil
}

func resolveExtraDays(dates []string) (map[plazos.Date]bool, error) {
	out := make(map[plazos.Date]bool, len(dates))
	for _, raw := range dates {
		d, err := plazos.ParseDate(raw)
		if err != nil {
			return nil, errs.Usage(
				fmt.Sprintf("invalid --extra-inhabil date %q: use the YYYY-MM-DD civil form", raw),
				"For example --extra-inhabil 2027-03-19,2027-06-24.")
		}
		out[d] = true
	}
	return out, nil
}

func loadCalendars() ([]loadedCalendar, error) {
	names := calendarios.Names()
	out := make([]loadedCalendar, 0, len(names))
	for _, name := range names {
		cal, err := calendar.Parse(calendarios.YAML()[name])
		if err != nil {
			return nil, err
		}
		days := make(map[plazos.Date]calendar.Day, len(cal.Days))
		for _, d := range cal.Days {
			days[d.Date] = d
		}
		out = append(out, loadedCalendar{cal: cal, days: days})
	}
	return out, nil
}

// buildResult turns the engine result and the consulted calendars into
// the display queries the renderer and the envelope serve.
func buildResult(in DeadlineInput, wired []wiredScope, loaded []loadedCalendar, res plazos.Result, from plazos.Date) DeadlineResult {
	used := usedCalendars(wired, loaded)
	// Under AssumeNoHolidays the count took no verdict from any calendar
	// (the engine's coverage probe used them only to name what was
	// missing), so no official source can be cited for the deadline and
	// no snapshot stamps its data: the P-05 provenance names what the
	// answer came from, and it came from nothing official — the weekend
	// rows carry the assumed count's own source and the warnings state
	// the missing coverage.
	if in.AssumeNoHolidays {
		used = nil
	}
	out := DeadlineResult{
		Status:   string(res.Status),
		Rule:     res.Rule,
		Articles: res.Articles,
		Input:    in,
		From:     asCivilTime(from),
		StartsOn: asCivilTime(res.StartsOn),
		Skipped:  buildSkippedRows(res, used, wired),
		Warnings: res.Warnings,
	}
	if res.Deadline != nil {
		out.Deadline = asCivilTime(*res.Deadline)
		out.HasDeadline = true
	}
	switch in.Unit {
	case "business_days":
		out.CountedUnit = true
	case "calendar_days":
		out.CountedUnit, out.CountedNaturally = true, true
	}
	out.Sources, out.AttributionLines = provenance(used)
	if len(used) > 0 {
		stamp := newestTranscription(used)
		out.DataAsOf = stamp
		if d, err := plazos.ParseDate(stamp); err == nil {
			out.DataAsOfTime = asCivilTime(d)
		}
	}
	return out
}

// usedCalendars narrows the parsed set to the scopes entered and the
// years the computation really consulted.
func usedCalendars(wired []wiredScope, loaded []loadedCalendar) []loadedCalendar {
	var out []loadedCalendar
	for _, w := range wired {
		for _, l := range loaded {
			if l.cal.Scope == w.scope && w.recorder.years[l.cal.Year] {
				out = append(out, l)
			}
		}
	}
	return out
}

// provenance builds the §6.1 sources block and the footer lines from the
// calendars actually used. Sources dedupe by resolution and URL, in the
// walked order.
func provenance(used []loadedCalendar) ([]model.Source, []string) {
	type key struct{ resolution, url string }
	seen := make(map[key]bool, len(used))
	attributionSeen := make(map[string]bool, len(used))
	sources := make([]model.Source, 0, len(used))
	attributions := make([]string, 0, len(used))
	for _, l := range used {
		src := l.cal.Source
		k := key{src.Resolution, src.URL}
		if seen[k] {
			continue
		}
		seen[k] = true
		sources = append(sources, model.Source{
			Name:     src.Resolution,
			URL:      src.URL,
			Citation: src.Attribution,
		})
		// The footer names every distinct attribution once: two
		// transcriptions of one source repeat the same citation, which the
		// reading does not need and the citation does not demand.
		if !attributionSeen[src.Attribution] {
			attributionSeen[src.Attribution] = true
			attributions = append(attributions, src.Attribution)
		}
	}
	return sources, attributions
}

// newestTranscription returns the newest transcription date among the
// used calendars: data_as_of is the date the served data was transcribed.
func newestTranscription(used []loadedCalendar) string {
	sorted := make([]string, 0, len(used))
	for _, l := range used {
		sorted = append(sorted, l.cal.Source.TranscriptionDate)
	}
	sort.Strings(sorted)
	return sorted[len(sorted)-1]
}

// buildSkippedRows returns every skipped day of the walk, in the
// engine's chronological order, with the display vocabulary resolved.
func buildSkippedRows(res plazos.Result, used []loadedCalendar, wired []wiredScope) []SkippedRow {
	byURL := calendarsBySourceURL(used)
	rows := make([]SkippedRow, 0, len(res.Skipped))
	for _, s := range res.Skipped {
		rows = append(rows, skippedRow(s, used, byURL, wired))
	}
	return rows
}

// calendarsBySourceURL indexes the used calendars by the URL of their
// resolution: the weekend verdicts carry that URL as their provenance.
func calendarsBySourceURL(used []loadedCalendar) map[string][]loadedCalendar {
	b := make(map[string][]loadedCalendar, len(used))
	for _, l := range used {
		if l.cal.Source.URL == "" {
			continue
		}
		b[l.cal.Source.URL] = append(b[l.cal.Source.URL], l)
	}
	return b
}

// skippedRow resolves one skipped day's display vocabulary.
func skippedRow(s plazos.SkippedDay, used []loadedCalendar, byURL map[string][]loadedCalendar, wired []wiredScope) SkippedRow {
	row := SkippedRow{
		Date:   asCivilTime(s.Date),
		Motive: string(s.Motive),
	}
	switch s.Motive {
	case plazos.MotiveWeekend:
		// Fin de semana. The provenance is the weekly rule of the
		// calendar(s) whose resolution URL the verdict carries; two
		// scopes in the entry join both sides, residence first.
		row.Reason = "Fin de semana"
		row.Scope = joinLabels(calendarsForParts(s.Source, byURL))
		if row.Scope == "" {
			// The assumed count of REF-08: the verdict came from no
			// calendar, so no territory can be named as the declarer.
			row.Scope = "Sin calendario consultado"
		}
		row.Source = joinIdentifiers(partsOf(s.Source), used)
	case plazos.MotiveHoliday:
		// Declared non-working day: the transcribed reason text of the
		// declaring calendar(s), verbatim, and the identifier of the
		// resolution it points at.
		declarers := declaringCalendars(s.Date, used, partsOf(s.Source))
		row.Scope = joinLabels(declarers)
		row.Reason = firstReason(declarers, s.Date)
		row.Source = joinSourceParts(partsOf(s.Source), used)
	case plazos.MotiveScopeConflict:
		// Art. 30.6: the engine names the side that declared the day.
		// The declaring calendar's own day provenance is the citation.
		row.Reason = "Inhábil por conflicto de ámbitos (art. 30.6)"
		scope := conflictSideScope(s.Source, wired)
		declarers := declaringCalendars(s.Date, ofScope(used, scope), nil)
		row.Scope = TerritoryName(string(scope))
		row.Source = identifierOfDay(declarers, s.Date)
	case plazos.MotiveFixtureHoliday:
		// The engine has no fixture path through this command; keep the
		// token visible rather than rename it (P-04).
		row.Reason = string(s.Motive)
		row.Source = s.Source
	default:
		row.Reason = string(s.Motive)
		row.Source = s.Source
	}
	// User-added days enter as their own motive.
	if s.Motive == motiveUserAdded {
		row.Reason = "Añadido por el usuario (--extra-inhabil)"
		row.Scope = "Añadido por el usuario"
		row.Source = "--extra-inhabil"
	}
	return row
}

// partsOf splits a composite verdict source ("urlA+urlB") into parts.
func partsOf(source string) []string {
	return strings.Split(source, "+")
}

// calendarsForParts returns the used calendars whose source URL is one of
// the given parts, in parts order.
func calendarsForParts(source string, byURL map[string][]loadedCalendar) []loadedCalendar {
	var out []loadedCalendar
	for _, part := range partsOf(source) {
		out = append(out, byURL[part]...)
	}
	return out
}

func joinLabels(cals []loadedCalendar) string {
	names := make([]string, 0, len(cals))
	for _, l := range cals {
		names = append(names, TerritoryName(string(l.cal.Scope)))
	}
	return strings.Join(names, " + ")
}

// joinIdentifiers maps each part to the identifier of the calendar that
// owns that resolution URL; a part with no owner stays as it is.
func joinIdentifiers(parts []string, used []loadedCalendar) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, identifierOfURL(part, used))
	}
	return strings.Join(out, " + ")
}

func joinSourceParts(parts []string, used []loadedCalendar) string {
	return joinIdentifiers(parts, used)
}

func identifierOfURL(url string, used []loadedCalendar) string {
	for _, l := range used {
		if l.cal.Source.URL == url {
			return l.cal.Source.Identifier
		}
	}
	return url // the citation the caller needs when no identifier resolves it
}

// declaringCalendars returns the used calendars that declare the given
// date, restricted to the given provenance parts when non-nil; with nil
// parts, every declarer of the date.
func declaringCalendars(date plazos.Date, used []loadedCalendar, parts []string) []loadedCalendar {
	var out []loadedCalendar
	for _, l := range used {
		if _, ok := l.days[date]; !ok {
			continue
		}
		if parts != nil && !contains(parts, l.cal.Source.URL) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// firstReason returns the transcribed reason text of the day in the first
// declaring calendar that carries it.
func firstReason(cals []loadedCalendar, date plazos.Date) string {
	for _, l := range cals {
		if d, ok := l.days[date]; ok && d.Reason != "" {
			return d.Reason
		}
	}
	return ""
}

// identifierOfDay returns the provenance the declarers give the day: the
// identifier of the resolution the day's URL points at, or the URL.
func identifierOfDay(cals []loadedCalendar, date plazos.Date) string {
	for _, l := range cals {
		if d, ok := l.days[date]; ok {
			return identifierOfURL(d.URL, usedOf(cals))
		}
	}
	if len(cals) > 0 {
		return cals[0].cal.Source.Identifier
	}
	return ""
}

func usedOf(cals []loadedCalendar) []loadedCalendar { return cals }

// conflictSideScope resolves the engine's art. 30.6 side token to the
// scope it names: calendar:interested_party is the first entered scope,
// calendar:body the second.
func conflictSideScope(source string, wired []wiredScope) calendar.Scope {
	switch source {
	case "calendar:body":
		if len(wired) > 1 {
			return wired[1].scope
		}
	case "calendar:interested_party":
		if len(wired) > 0 {
			return wired[0].scope
		}
	}
	return ""
}

func ofScope(used []loadedCalendar, scope calendar.Scope) []loadedCalendar {
	var out []loadedCalendar
	for _, l := range used {
		if l.cal.Scope == scope {
			out = append(out, l)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// scopeOfName resolves a calendar document name ("2026/region-AN.yaml")
// to its scope token: state keeps the token, regions carry region:CODE.
func scopeOfName(name string) string {
	base := name
	if i := strings.LastIndexByte(base, '/'); i >= 0 {
		base = base[i+1:]
	}
	base = strings.TrimSuffix(base, ".yaml")
	if strings.HasPrefix(base, "region-") {
		return "region:" + strings.TrimPrefix(base, "region-")
	}
	return base
}

// asCivilTime places a civil date at midnight UTC: its weekday is the
// civil one and no zone conversion ever happens (the readable hour of
// Madrid belongs to counts in hours, which this command does not serve).
func asCivilTime(d plazos.Date) time.Time {
	return time.Date(d.Year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
}
