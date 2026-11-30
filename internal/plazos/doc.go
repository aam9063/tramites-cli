// Package plazos owns the deadline computation engine.
//
// The highest-risk pure code in the project (AGENTS.md §5.4): it must never
// import net/http or os nor call time.Now (ARCH-01) — today's date enters as
// an argument — and every rule first lands as a reference case in
// testdata/plazos/ with its legal text in docs/plazos.md. Without a calendar
// for a year/scope the result is calendar_missing or status: assumed, never
// a silent deadline. Nothing implemented yet (OPS-01 skeleton).
package plazos
