package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// menuEntry is one row of the start menu: the key pressed, the view
// named in the title bar and the one-line description taken from
// docs/ARRANQUE.md §5.4.
type menuEntry struct {
	key  string
	name string
	desc string
}

// menu of the five data views plus the help (§5.4, literal). Navigation
// is not in this delivery: pressing a key answers with the status line;
// the views arrive with TUI-03..TUI-05.
var menu = []menuEntry{
	{"1", "Trámites", "buscador `/`, filtros por ámbito y comunidad, detalle con `enter`"},
	{"2", "Oficinas", "por provincia y municipio, detalle con `enter`"},
	{"3", "Plazos", "calculadora interactiva: fecha, cantidad, unidad y ámbito; el calendario del mes se redibuja con `←`/`→`"},
	{"4", "Calendario", "inhábiles por año y ámbito"},
	{"5", "Datos", "fecha de cada instantánea y `u` para actualizar"},
	{"?", "Ayuda", ""},
}

// banner is the original drawing of the opening (S3, H-04): a ventanilla,
// a civil servant behind the bars and a stamp coming down to the desk.
// No shield, no institutional logo, no institutional colour; 6 lines of
// 13 cells.
var banner = []string{
	"╭───────────╮",
	"│ ▐█▐█ ╭──╮ │",
	"│▐█▌▐█▌│▉▉│ │",
	"│▐█▌▐█▌╰──╯ │",
	"│▐█ ▐█ ════ │",
	"╰───────────╯",
}

// bannerStamp is the stamp head of the drawing, styled in its own colour.
const bannerStamp = "▉▉"

// bannerTitle is `TRAMITES-CLI` above the drawing, letter-spaced.
var bannerTitle = strings.Join(strings.Split("TRAMITES-CLI", ""), " ")

// startMenuBody renders the opening screen inside the frame: the banner
// title, the drawing and the menu of views. Everything wraps or clips
// whole-word to the inner width, so the body never overflows.
func startMenuBody(status string, inner int) []string {
	var body []string
	body = append(body, "")
	body = append(body, centered(bannerTitle, bannerWidth(), inner, styleView)...)
	body = append(body, "")
	for _, line := range banner {
		body = append(body, centeredLiteral(withStamp(line), bannerWidth(), inner)...)
	}
	body = append(body, "")
	for _, entry := range menu {
		body = append(body, ind(2)+styleKey.Render(entry.key)+"  "+styleView.Render(entry.name))
		for _, line := range wrapWords(entry.desc, inner-6) {
			body = append(body, ind(6)+styleDim.Render(line))
		}
	}
	if status != "" {
		body = append(body, "")
		for _, line := range wrapWords(status, inner-2) {
			body = append(body, ind(1)+styleStamp.Render(line))
		}
	}
	return body
}

// withStamp styles a banner line plain, giving the stamp head its colour.
func withStamp(line string) string {
	i := strings.Index(line, bannerStamp)
	if i < 0 {
		return styleKey.Render(line)
	}
	return styleKey.Render(line[:i]) +
		styleStamp.Render(line[i:i+len(bannerStamp)]) +
		styleKey.Render(line[i+len(bannerStamp):])
}

// bannerWidth is the drawing width in cells: one measure, one source.
func bannerWidth() int {
	return Width(banner[0])
}

// centered styles plain text and indents it to the middle of the row.
func centered(text string, w, inner int, style lipgloss.Style) []string {
	return []string{ind(maxInt((inner-w)/2, 0)) + style.Render(text)}
}

// centeredLiteral keeps an already styled line and centres it with plain
// spaces, keeping the exact cell width.
func centeredLiteral(styled string, w, inner int) []string {
	return []string{ind(maxInt((inner-w)/2, 0)) + pad(styled, w)}
}
