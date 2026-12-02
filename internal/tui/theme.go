// Package tui owns the Bubbletea/Lipgloss interface.
//
// Views follow existing patterns (async load, loading and error states,
// common frame) and must not run their own calculations: they consult
// internal/app (ARCH-01). The shell (TUI-01) lives here: model, theme,
// frame and the start menu; the data views arrive with TUI-03..TUI-05.
package tui

import "github.com/charmbracelet/lipgloss"

// Dark palette of the project (H-04: no institutional colours). Warm
// accents over plain background; every style is composed from these
// roles only, so the theme lives in one place.
const (
	colorAccent  = "179" // warm yellow: keys, box strokes of the banner
	colorHeading = "208" // orange: the view name in the title bar
	colorStamp   = "212" // pink: the stamp of the banner, nothing else
	colorMuted   = "244" // dim gray: descriptions, filters, shortcuts
	colorBar     = "240" // near-black gray: the frame border
)

var (
	styleBorder = lipgloss.NewStyle().Foreground(lipgloss.Color(colorBar))
	styleView   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorHeading))
	styleDim    = lipgloss.NewStyle().Foreground(lipgloss.Color(colorMuted))
	styleKey    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorAccent))
	styleStamp  = lipgloss.NewStyle().Foreground(lipgloss.Color(colorStamp))
)
