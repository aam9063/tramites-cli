// Package app is the single doorway for queries, calculations and data
// updates.
//
// Per docs/ARRANQUE.md §8.2, internal/cli, internal/mcp, internal/tui and
// internal/watch must all consult through app (ARCH-01). It owns the
// deadline use case (CMD-01): the CLI's entry, the transcribed calendars
// served to internal/calendar, and the call to internal/plazos — the
// command layer computes nothing by itself.
package app
