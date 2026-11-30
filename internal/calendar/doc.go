// Package calendar owns loading and validation of data/calendarios.
//
// High-risk pure code (AGENTS.md §5.4): it must never import net/http or os
// nor call time.Now (ARCH-01) — today's date enters as an argument — and it
// must never invent a non-business day: a day exists only if the year/scope
// YAML in data/calendarios/ carries it with its official URL. Nothing
// implemented yet (OPS-01 skeleton); calendars arrive with SPIKE-03.
package calendar
