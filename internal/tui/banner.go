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
	// `1` Trámites stays written the way §5.4 designs it, marked as blocked
	// by the source: the SIA catalogue does not exist yet (TUI-04b L1).
	{"1", "Trámites", "buscador `/`, filtros por ámbito y comunidad, detalle con `enter` · sin catálogo del SIA todavía (bloqueado por la fuente)"},
	// `2` passes to Unidades: what the DIR3 download really brings (TUI-04b S1).
	{"2", "Unidades", "buscador `/` por código DIR3 o por nombre, detalle con `enter`, con la jerarquía de la raíz a la unidad"},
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

// bannerTitle is `TRAMITES-CLI` above the drawing, letter-spaced so it
// reads as the wordmark of the opening rather than as a command line.
const bannerTitle = "T R A M I T E S - C L I"

// startMenuBody renders the opening screen inside the frame: the banner
// title, the drawing and the menu of views. Everything wraps or clips
// whole-word to the inner width, so the body never overflows.
func startMenuBody(status string, inner, height int) []string {
	rich := append(startMenuHead(inner), startMenuEntries(inner, true)...)
	rich = append(rich, startMenuStatus(status, inner)...)
	if height <= 0 || len(rich) <= height {
		return rich
	}
	// A short terminal is not a broken one. The decoration goes before the
	// information: first the drawing leaves and the descriptions stay, then
	// the descriptions, and only a screen that cannot hold the menu at all
	// is cut.
	withDesc := append([]string{}, startMenuEntries(inner, true)...)
	withDesc = append(withDesc, startMenuStatus(status, inner)...)
	if len(withDesc) <= height {
		return withDesc
	}
	compact := append(startMenuHead(inner), startMenuEntries(inner, false)...)
	compact = append(compact, startMenuStatus(status, inner)...)
	if len(compact) <= height {
		return compact
	}
	plain := startMenuEntries(inner, false)
	plain = append(plain, startMenuStatus(status, inner)...)
	if len(plain) <= height {
		return plain
	}
	if height < 1 {
		return nil
	}
	cut := append([]string{}, plain[:height]...)
	cut[height-1] = styleDim.Render("…") // the list continues below
	return cut
}

// startMenuHead is the banner title over the drawing, with air around both.
func startMenuHead(inner int) []string {
	body := []string{"", centered(bannerTitle, Width(bannerTitle), inner, styleView)[0], ""}
	for _, line := range banner {
		body = append(body, centeredLiteral(withStamp(line), bannerWidth(), inner)...)
	}
	return append(body, "")
}

// startMenuEntries is the menu list; withDesc adds each view's §5.4 line
// under its name, which is what a short terminal gives up first.
func startMenuEntries(inner int, withDesc bool) []string {
	body := make([]string, 0, len(menu))
	for _, entry := range menu {
		body = append(body, ind(2)+styleKey.Render(entry.key)+"  "+styleView.Render(entry.name))
		if !withDesc || entry.desc == "" {
			continue
		}
		for _, line := range wrapWords(entry.desc, inner-6) {
			body = append(body, ind(6)+styleDim.Render(line))
		}
	}
	return body
}

// startMenuStatus is the transient line under the menu, wrapped to width.
func startMenuStatus(status string, inner int) []string {
	if status == "" {
		return nil
	}
	body := []string{""}
	for _, line := range wrapWords(status, inner-2) {
		body = append(body, ind(1)+styleStamp.Render(line))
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
