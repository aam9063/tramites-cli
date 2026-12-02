package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// The Ayuda view (T2, S2): the keys of the shell, the four
// presentations and the three notices the project owes on every
// output. Every sentence is copied verbatim from where it already
// lives (S5): the not-affiliation and not-advice wordings of
// docs/ARRANQUE.md §1.1/§2.6, AGENTS.md §9 and internal/app's own
// orientative warning, and the presentation list of AGENTS.md. Nothing
// is computed or answered here, and it needs no snapshot: it is the
// view that opens with no ask behind it (S3).

// updateAyuda turns the keys into the view's behaviours (S2): `esc`
// returns to the menu and `q`/`ctrl+c` quit; the rest is read-only.
func (m *Model) updateAyuda(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return *m, tea.Quit
	case "esc":
		m.Name = viewStart
		return *m, nil
	}
	return *m, nil
}

// openAyuda enters the Ayuda view (S2): it asks nothing, so it returns
// no command, and the menu's transient line is cleared like every
// opening view does.
func (m *Model) openAyuda() tea.Cmd {
	m.Name = viewAyuda
	m.Status = ""
	return nil
}

// notices are the three aviso lines the help owes (S5), each one the
// verbatim sentence that already lives in docs/ARRANQUE.md §1.1/§2.6,
// AGENTS.md §9 and internal/app's orientative warning.
var notices = []string{
	"Proyecto independiente, sin vinculación con ninguna Administración.",
	"No es asesoramiento jurídico.",
	"Orientativo. Manda lo que diga la notificación y el órgano.",
}

// presentations names the four presentations of the three answers, the
// list AGENTS.md opens with.
const presentations = "texto legible en español (por defecto) · --json · " +
	"MCP (tramites mcp, stdio) · TUI (tramites sin argumentos en una terminal)"

// escapedKeys is the shell's own key line: the trio that leaves and the
// one that walks back (docs/ARRANQUE.md §5.4).
const escapedKeys = "q, esc y ctrl+c salen · esc vuelve al menú desde una vista"

// viewKeys are the per-view key lines, copied from the usage lines the
// views themselves draw (S2).
var viewKeys = []string{
	"Plazos: tab ↓↑ mueven el foco · espacio cicla unidad y ámbito · enter calcula · ← → cambian el mes de la rejilla",
	"Calendario: ← → y las cifras cambian el año · espacio cicla el ámbito · enter recarga",
	"Datos: u abre la confirmación de la descarga · enter la ejecuta · esc cancela o vuelve",
}

// ayudaBody draws the help inside the frame. A terminal too short
// gives the per-view key lines up first (they repeat the views' own
// usage lines), then cuts from the foot — the notices at the head
// survive every cut, because they are the information (S4).
func ayudaBody(inner, height int) []string {
	full := ayudaLines(inner, true)
	if height <= 0 || len(full) <= height {
		return full
	}
	compact := ayudaLines(inner, false)
	if len(compact) <= height {
		return compact
	}
	return cutTail(compact, height)
}

// ayudaLines is the view's body: the three notices lead (S5), the four
// presentations follow, and the keys close it; with detail the keys add
// the per-view lines the views' own usage lines carry.
func ayudaLines(inner int, detail bool) []string {
	body := []string{}
	for _, notice := range notices {
		body = append(body, wrapLines(notice, 1, inner)...)
	}
	body = append(body, "")
	body = append(body, helpHeading("las cuatro presentaciones", inner)...)
	body = append(body, wrapLines(presentations, 1, inner)...)
	body = append(body, "")
	body = append(body, helpHeading("las teclas", inner)...)
	body = append(body, wrapLines(escapedKeys, 1, inner)...)
	if detail {
		for _, line := range viewKeys {
			body = append(body, wrapLines(line, 1, inner)...)
		}
	}
	return body
}

// helpHeading renders one section heading of the help. The plain
// string rides in the value so wrapLines can budget it before styling,
// like the other body lines do.
func helpHeading(name string, inner int) []string {
	body := wrapLines(name, 1, inner)
	for i := range body {
		body[i] = styleView.Render(body[i])
	}
	return body
}
