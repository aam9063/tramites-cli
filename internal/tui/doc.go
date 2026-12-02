// Package tui owns the Bubbletea/Lipgloss interface.
//
// Views follow existing patterns (async load, loading and error states,
// common frame) and must not run their own calculations: they consult
// internal/app (ARCH-01). Files:
//
//   - model.go: the Bubbletea model of the shell (TUI-01): opening menu,
//     quit keys and the Run entry point cmd/tramites calls with streams
//     it already checked to be a terminal.
//   - frame.go: the common frame — rounded border, title bar naming the
//     view and its filters, body, shortcut bar degrading by priority
//     (q salir, esc volver, ? ayuda), assembled at an exact cell width.
//   - theme.go and width.go: the dark palette and the cell measuring,
//     clipping and whole-word wrapping helpers (x/ansi is the only
//     source of width).
//   - banner.go: the opening banner and the menu with the five views of
//     docs/ARRANQUE.md §5.4.
//
// No search and no calculation live here: data views consult
// internal/app. They arrive with TUI-03..TUI-05.
package tui
