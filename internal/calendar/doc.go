// Package calendar owns loading and validation of data/calendarios.
//
// High-risk pure code (AGENTS.md §5.4): it must never import net/http or os
// nor call time.Now (ARCH-01) — today's date enters as an argument — and it
// must never invent a non-business day: a day exists only if the year/scope
// YAML in data/calendarios/ carries it with its official URL.
//
// Shape (CAL-01): Parse takes the bytes of one state.yaml and returns a
// validated Calendar; NewIndex indexes calendars by scope and year; a
// Lookup pinned to one scope satisfies plazos.Calendar, answering
// ok=false where the calendar cannot answer so the engine reports
// calendar_missing instead of a deadline. Reading the files and embedding
// them into the binary belong to the serving layer; this package
// receives data, not paths.
package calendar
