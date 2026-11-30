package model

// The calendar payload (CMD-01b): the answer to "which days of the year
// are non-working, and why". The calendar command has no §4.3 of its
// own, so the shape is modelled by analogy with the deadline payload;
// because the two payloads share one JSON object (one value, REF-01),
// the calendar echo names its year and territories directly at the top
// level instead of reusing deadline's `input` echo object — a second
// `input` of the same object would be a field conflict in the shared
// struct. Plain data: no logic, and no os, no net/http, no time.Now
// (ARCH-01).

// CalendarPayload is the calendar answer. internal/app composes it from
// the walked year; the success envelope embeds it, and a nil payload
// leaves the envelope with the frame only (no field of this type is
// invented for a command that did not query a calendar).
type CalendarPayload struct {
	// Year is the civil year the query asked for, echoed as the number
	// itself.
	Year int `json:"year"`
	// Scopes are the territories as entered, in order: the first is the
	// interested party's calendar, the second the organ seat's (art.
	// 30.6), the deadline input's vocabulary.
	Scopes []string `json:"scopes"`
	// Days lists every non-working day of the whole civil year, in
	// chronological order; an empty array says "the transcribed calendar
	// declares no non-working day" as a fact of that year, never null.
	Days []CalendarDay `json:"days"`
	// WeeklyNonWorking is the calendar's own weekly rule, as transcribed
	// in data/calendarios/ (the YAML `weekly_non_working` tokens, deduped
	// and sorted): the days of week that are non-working without being
	// declared one by one. Every transcribed calendar declares the rule
	// (internal/calendar validation), so this array is never empty in a
	// success answer.
	WeeklyNonWorking []string `json:"weekly_non_working"`
}

// CalendarDay is one non-working day: the ISO date, the engine's motive
// token (a program reads why from the token: weekend, holiday or
// scope_conflict, art. 30.6), the transcribed Spanish reason the
// calendar carries, and the source as the identifier of the official
// resolution that declares it — the same wire vocabulary and provenance
// the deadline payload's skipped[] entries use, so the two commands can
// never disagree about one day.
type CalendarDay struct {
	Date   string `json:"date"`
	Motive string `json:"motive"`
	Reason string `json:"reason"`
	Source string `json:"source"`
}
