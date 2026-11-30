package output

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The palette (§5.2 "paleta propia") and the state symbols. Rendering
// never auto-detects colour: detection belongs to the caller through
// DetectColor and Mode.Color, so a piped run and a NO_COLOR run render
// the same bytes.

func init() {
	// output applies styles only when the caller said Color, and it must
	// then always emit the requested colour rather than downgrading it
	// through lipgloss's terminal auto-detection (which would strip
	// escapes in tests and pipes and make the contract untestable).
	lipgloss.SetColorProfile(termenv.TrueColor)
}

// Mode is the dressing a renderer needs: the target width in terminal
// cells, whether colour escapes are allowed, whether symbols must stay
// ASCII, and how many spaces each line is prefixed with.
type Mode struct {
	Width  int  // target line width, 40 to 140 columns
	Color  bool // SGR colour escapes allowed
	ASCII  bool // ASCII substitutes for the UTF-8 symbols
	Indent int  // spaces prefixed to every produced line
}

// narrowBelow is the vertical-layout threshold of §5.2: below 60 columns
// the layout goes vertical.
const narrowBelow = 60

// Narrow reports whether the mode demands the vertical layout.
func (m Mode) Narrow() bool { return m.Width < narrowBelow }

// cells is the width a renderer has to work with once its indent is paid.
func (m Mode) cells() int {
	w := m.Width - m.Indent
	if w < 1 {
		w = 1
	}
	return w
}

// DetectColor reports whether colour may be used: NO_COLOR anywhere in
// the environment turns it off.
func DetectColor() bool {
	_, ok := os.LookupEnv("NO_COLOR")
	return !ok
}

// Glyph is a state symbol of §5.2 ("estados con texto y símbolo"). Every
// glyph has one UTF-8 and one ASCII form, both exactly one cell wide; the
// ASCII form is a substitute with the same meaning, never a different
// one.
type Glyph uint8

// The glyph set. GlyphStatus shares the counted-day symbol because both
// states say "this is fine and part of the run".
const (
	GlyphNone     Glyph = iota // 0 — the sentinel "no symbol", never a weekend
	GlyphNotify                // ○ / o — the day the notification lands (start)
	GlyphCounted               // ● / * — a working day inside the counted run
	GlyphInhabil               // ✕ / x — a non-working day with a motivo
	GlyphWeekend               // · / - — fin de semana
	GlyphDeadline              // ◆ / # — the deadline, highlighted
	GlyphStatus   Glyph = GlyphCounted
)

// Symbol returns the glyph in UTF-8 or in its ASCII substitute.
func (g Glyph) Symbol(ascii bool) string {
	if ascii {
		switch g {
		case GlyphNotify:
			return "o"
		case GlyphCounted:
			return "*"
		case GlyphInhabil:
			return "x"
		case GlyphWeekend:
			return "-"
		case GlyphDeadline:
			return "#"
		}
		return ""
	}
	switch g {
	case GlyphNotify:
		return "○"
	case GlyphCounted:
		return "●"
	case GlyphInhabil:
		return "✕"
	case GlyphWeekend:
		return "·"
	case GlyphDeadline:
		return "◆"
	}
	return ""
}

// glyphNames are the legend texts, in the canonical order of the §5.2
// example: notificación, hábil contado, inhábil, fin de semana,
// vencimiento.
var glyphNames = []struct {
	g    Glyph
	name string
}{
	{GlyphNotify, "notificación"},
	{GlyphCounted, "día hábil contado"},
	{GlyphInhabil, "inhábil"},
	{GlyphWeekend, "fin de semana"},
	{GlyphDeadline, "vencimiento"},
}

// The palette. Dark-terminal tones of our own, the institutional look
// stays out (§2.6): no escudos, no logos, nothing official.
const (
	colorTitle   = "#E6B673" // headings and the calendar title
	colorNotify  = "#61AFEF" // start-day marks
	colorCounted = "#98C379" // counted working days
	colorInhabil = "#E06C75" // non-working days
	colorDimmed  = "#7E8791" // weekends, keys and the footer
)

// Renderers resolve their palette here. lipgloss carries the table work
// of §5.2 and the styles; output owns the deciding between colour and
// plain, so the escape sequence application below is the only path.
var (
	styleTitle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorTitle))
	styleKey    = lipgloss.NewStyle().Foreground(lipgloss.Color(colorDimmed))
	styleDimmed = lipgloss.NewStyle().Foreground(lipgloss.Color(colorDimmed))
	styleNotify = lipgloss.NewStyle().Foreground(lipgloss.Color(colorNotify))
	styleCount  = lipgloss.NewStyle().Foreground(lipgloss.Color(colorCounted))
	styleInhab  = lipgloss.NewStyle().Foreground(lipgloss.Color(colorInhabil))
	styleEnd    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorTitle))
)

// styled applies a style to s only when the mode allows colour. An
// empty string stays empty: no escape pair around nothing.
func styled(m Mode, st lipgloss.Style, s string) string {
	if !m.Color || s == "" {
		return s
	}
	return st.Render(s)
}

// glyphStyle maps a glyph to its style in the palette.
func glyphStyle(g Glyph) lipgloss.Style {
	switch g {
	case GlyphNotify:
		return styleNotify
	case GlyphCounted:
		return styleCount
	case GlyphInhabil:
		return styleInhab
	case GlyphWeekend:
		return styleDimmed
	case GlyphDeadline:
		return styleEnd
	}
	return lipgloss.NewStyle()
}
