// Package plazos owns the deadline computation engine.
//
// The highest-risk pure code in the project (AGENTS.md §5.4): it must never
// import net/http or os nor call time.Now (ARCH-01) — today's date enters as
// an argument — and every rule first lands as a reference case in
// testdata/plazos/ with its legal text in docs/plazos.md. Without a calendar
// for a year/scope the result is calendar_missing or status: assumed, never
// a silent deadline.
//
// Slice A of PLZ-01 (odd/tasks/PLZ-01-motor.md) implements the day units of
// art. 30 Ley 39/2015: business days and natural days, the start rule of
// art. 30.3, the deferral of a natural-day deadline that falls on a
// non-working day (art. 30.5) and the scope conflict of art. 30.6 with two
// injected calendars. Months, years and hours are later slices and are
// refused with pending_human_decision until they land.
package plazos
