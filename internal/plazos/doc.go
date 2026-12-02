// Package plazos owns the deadline computation engine.
//
// The highest-risk pure code in the project (AGENTS.md §5.4): it must never
// import net/http or os nor call time.Now (ARCH-01) — today's date enters as
// an argument — and every rule first lands as a reference case in
// testdata/plazos/ with its legal text in docs/plazos.md. Without a calendar
// for a year/scope the result is calendar_missing, never a silent deadline;
// the one way out is Input.AssumeNoHolidays, which counts weekends only and
// comes back provisional with its warning (REF-08, docs/plazos.md §3.6).
//
// Slice A of PLZ-01 (odd/tasks/PLZ-01-motor.md) implements the day units of
// art. 30 Ley 39/2015: business days and natural days, the start rule of
// art. 30.3, the deferral of a natural-day deadline that falls on a
// non-working day (art. 30.5) and the scope conflict of art. 30.6 with two
// injected calendars. Slice B adds the months and years of art. 30.4 with
// their anchor on the day of the notification. Slice C adds the hour unit
// of art. 30.1 (no more than 24 hours, working hours only), the placement
// of an electronic filing on a non-working day (art. 31.2.b) and the
// no_deadline result of an appeal against a presumed act (arts. 122.1 and
// 124.1). Slice D completes the contract with the extensions of art. 32:
// an explicit entry with its grant date, the cap of half the deadline
// rounded down (docs/plazos.md §3.0), the extension_after_deadline error
// of art. 32.3 and the computed_with_external_rule status of the results
// that lean on articles outside arts. 30-31.
package plazos
