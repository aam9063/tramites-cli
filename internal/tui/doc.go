// Package tui owns the Bubbletea/Lipgloss interface.
//
// Views follow existing patterns (async load, loading and error states,
// common frame) and must not run their own calculations: they consult
// internal/app (ARCH-01). No views yet (OPS-01 skeleton).
package tui
