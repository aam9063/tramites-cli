package plazos

// Motive names why a day is excluded from the count (docs/plazos.md §2.2
// and the skipped[] entries of the reference cases).
type Motive string

const (
	// MotiveWeekend: a Saturday or Sunday, excluded by art. 30.2.
	MotiveWeekend Motive = "weekend"
	// MotiveHoliday: a festivo declared by an official calendar loaded
	// from data/calendarios/ (SPIKE-03 transcription).
	MotiveHoliday Motive = "holiday"
	// MotiveFixtureHoliday: a non-working day declared by hand only in a
	// test case calendar, never a real Spanish holiday.
	MotiveFixtureHoliday Motive = "fixture_holiday"
	// MotiveScopeConflict: art. 30.6 — the day is working for one side and
	// non-working for the other, so it is non-working in any case.
	MotiveScopeConflict Motive = "scope_conflict"
)

// DayVerdict is one answer of a Calendar: whether the requested civil day
// is non-working for that calendar, why, and where the answer comes from
// (AGENTS.md §9: every skipped day carries motive and source).
type DayVerdict struct {
	NonWorking bool
	Motive     Motive // meaningful when NonWorking is true
	Source     string // provenance of the answer, e.g. the calendar's scope
}

// Calendar is the injected, pure source of non-working days (art. 30.7).
// The engine never reads a file and never touches the network: the caller
// injects the already-transcribed official calendar (or, in tests, a
// fixture double declared inside the case).
//
// One instance answers for one scope. Art. 30.6 passes two instances (the
// interested party's residence and the organ seat) as two lookups.
type Calendar interface {
	// NonWorking reports whether day is non-working for this calendar.
	//
	// ok is false when this calendar cannot answer for the given date —
	// for example a year or territory it does not cover. The engine then
	// reports status calendar_missing and never invents a deadline.
	NonWorking(day Date) (DayVerdict, bool)
}
