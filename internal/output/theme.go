package output

import (
	"io"
	"os"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The palette (§5.2 "paleta propia") and the state symbols. Rendering
// never auto-detects colour: detection belongs to the caller through
// DetectColor and Mode.Color, so a piped run and a NO_COLOR run render
// the same bytes.

// Mode is the dressing a renderer needs: the target width in terminal
// cells, whether colour escapes are allowed, whether symbols must stay
// ASCII, and how many spaces each line is prefixed with.
type Mode struct {
	Width  int  // target line width, 40 to 140 columns
	Color  bool // SGR colour escapes allowed
	ASCII  bool // ASCII substitutes for the UTF-8 symbols
	Indent int  // spaces prefixed to every produced line
}

// The ASCII rule (§5.2 "alternativa ASCII"): ASCII mode means no
// box-drawing, no emoji and no non-ASCII symbols — Spanish text keeps
// its accents, because transliterating "días" to "dias" would corrupt
// the language of the product. Every glyph and the · separator render
// in their ASCII substitutes (· becomes -, as GlyphWeekend does), and a
// page never mixes the two sets on the same lines.
//
// text applies that rule to a piece of caller-provided Spanish text. It
// is a symbol substitution, not a transliteration: accented letters and
// the es-ES words pass through untouched.
func (m Mode) text(s string) string {
	if !m.ASCII {
		return s
	}
	return strings.ReplaceAll(s, "·", "-")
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

// styleSet is the palette built for one colour decision. Colour is a
// property of the call, never a process-wide state: lipgloss styles
// resolve through a renderer whose colour profile follows Mode.Color —
// TrueColor when the caller allowed colour, Ascii when it did not — so
// the package pins nothing global. Importing it no longer flips the
// default lipgloss renderer, and the TUI (or any other lipgloss user of
// the process) keeps its own detection intact.
type styleSet struct {
	title  lipgloss.Style
	key    lipgloss.Style
	dimmed lipgloss.Style
	notify lipgloss.Style
	count  lipgloss.Style
	inhab  lipgloss.Style
	end    lipgloss.Style
}

// glyph resolves a glyph's style from this palette.
func (p styleSet) glyph(g Glyph) lipgloss.Style {
	switch g {
	case GlyphNotify:
		return p.notify
	case GlyphCounted:
		return p.count
	case GlyphInhabil:
		return p.inhab
	case GlyphWeekend:
		return p.dimmed
	case GlyphDeadline:
		return p.end
	}
	return lipgloss.NewStyle()
}

// newStyleSet builds the palette for one profile. The profile is pinned
// explicitly on this call-local renderer so the styles always emit what
// the caller asked for, never a downgraded auto-detection of whatever
// terminal a test or a pipe ran in.
func newStyleSet(p termenv.Profile) styleSet {
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(p)
	return styleSet{
		title:  renderer.NewStyle().Bold(true).Foreground(lipgloss.Color(colorTitle)),
		key:    renderer.NewStyle().Foreground(lipgloss.Color(colorDimmed)),
		dimmed: renderer.NewStyle().Foreground(lipgloss.Color(colorDimmed)),
		notify: renderer.NewStyle().Foreground(lipgloss.Color(colorNotify)),
		count:  renderer.NewStyle().Foreground(lipgloss.Color(colorCounted)),
		inhab:  renderer.NewStyle().Foreground(lipgloss.Color(colorInhabil)),
		end:    renderer.NewStyle().Bold(true).Foreground(lipgloss.Color(colorTitle)),
	}
}

// Mode.Color is the only thing that decides colour in this package: two
// palettes, one per decision, built once and reused read-only.
var (
	stylesOnce  sync.Once
	colorStyles styleSet
	plainStyles styleSet
)

// stylesFor resolves the palette the call renders with.
func stylesFor(m Mode) styleSet {
	stylesOnce.Do(func() {
		colorStyles = newStyleSet(termenv.TrueColor)
		plainStyles = newStyleSet(termenv.Ascii)
	})
	if m.Color {
		return colorStyles
	}
	return plainStyles
}

// styled applies a style to s only when the mode allows colour. An
// empty string stays empty: no escape pair around nothing.
func styled(m Mode, st lipgloss.Style, s string) string {
	if !m.Color || s == "" {
		return s
	}
	return st.Render(s)
}
