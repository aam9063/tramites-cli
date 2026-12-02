package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/model"
)

// The Unidades view (TUI-04b T2, S2): the organic units the DIR3 snapshot
// holds, opened by the identifier itself or searched by name through the
// injected internal/app calls (ARCH-01). The view states nothing of its
// own: every row comes from the search answer, every field and every tree
// step from the unit answer (S4), and the states the source cannot feed —
// no snapshot, no results, an unknown identifier — are drawn so, never
// invented (S5).

// unitCriteria are the two criteria the `tab` cycle switches between, in
// the order §5.4 names them.
var unitCriteria = []string{"código DIR3", "nombre"}

// The criteria indices of unitCriteria.
const (
	unByCode = 0
	unByName = 1
)

// unidadesLimit is the limit the searcher asks for: the cap of answers
// one screen lists without any scrolling of its own.
const unidadesLimit = 20

// unidadesView is the state of the Unidades view: the searcher (criterion,
// focus and query) with the search in flight or its answer, and the detail
// the someone opened. Each side keeps its own loading and error state
// (S5): a stuck search never hides an open detail and a failed lookup
// never invents a unit.
type unidadesView struct {
	criterion int    // the active criterion, an index into unitCriteria
	typing    bool   // the searcher holds the focus
	query     string // what the searcher carries, edited one rune at a time

	searching bool // a name search is in flight: cargando…
	searchErr error
	empty     bool
	refs      []app.UnitRef
	sel       int

	exploring bool // the detail holds the screen
	loading   bool // a detail ask is in flight: cargando…
	detailErr error
	detail    *app.UnitResult
}

// openUnidades enters the Unidades view (S1): a fresh searcher, no ask in
// flight. The view asks nothing on the way in, so the person's first `enter`
// is the first thing it fires; whatever answer is still in flight for a view
// the person left finds a request the counter has left behind and is dropped.
func (m *Model) openUnidades() tea.Cmd {
	m.Name = viewUnidades
	m.Status = ""
	m.unidades = unidadesView{typing: true}
	m.seq++
	return nil
}

// updateUnidades turns the keys into the view's behaviours (S1): runes and
// `/` edit the query, `tab` switches the criterion, `enter` searches or
// opens the detail, `↑`/`↓` move the selection, `esc` walks detail → list →
// menu and `q`/`ctrl+c` quit.
func (m *Model) updateUnidades(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	v := &m.unidades
	if key := msg.String(); key == "q" || key == "ctrl+c" {
		return *m, tea.Quit
	}
	// The detail holds the screen: nothing else may edit the searcher the
	// person cannot see. Left unguarded, the arrows moved an invisible
	// selection and `enter` opened a row nobody was looking at.
	if v.exploring {
		if msg.String() != "esc" {
			return *m, nil
		}
		v.exploring = false
		// An answer still on its way to the detail just left must not drag
		// the person back: the counter leaves it behind.
		if v.loading {
			m.seq++
			v.loading = false
		}
		return *m, nil
	}
	switch msg.String() {
	case "q", "ctrl+c":
		return *m, tea.Quit
	case "esc":
		m.Name = viewStart
		return *m, nil
	case "tab":
		v.criterion = (v.criterion + 1) % len(unitCriteria)
		return *m, nil
	case "/":
		v.typing = true
		return *m, nil
	case "enter":
		return m.unidadesEnter()
	case "up", "down":
		v.unidadesMove(msg.String() == "down")
		v.typing = false
		return *m, nil
	case "backspace":
		if v.query == "" {
			return *m, nil
		}
		v.typing = true
		runes := []rune(v.query)
		v.query = string(runes[:len(runes)-1])
		return *m, nil
	default:
		if runes := msg.Runes; len(runes) > 0 {
			v.typing = true
			v.query += string(runes)
		}
	}
	return *m, nil
}

// unidadesMove steps the selection over the results the app answered, and
// stands still where there is nothing to step over.
func (v *unidadesView) unidadesMove(down bool) {
	if len(v.refs) == 0 {
		return
	}
	switch {
	case down && v.sel < len(v.refs)-1:
		v.sel++
	case !down && v.sel > 0:
		v.sel--
	}
}

// unidadesEnter commits the searcher on `enter`: the code criterion looks
// the typed identifier up with the unit use case; the name criterion fires
// the search while the searcher holds the focus and opens the selected
// result otherwise (S1). An empty query asks nothing of internal/app (S5).
func (m *Model) unidadesEnter() (tea.Model, tea.Cmd) {
	v := &m.unidades
	if v.criterion == unByCode {
		code := strings.TrimSpace(v.query)
		if code == "" {
			return *m, nil
		}
		return *m, m.lookupUnit(code)
	}
	if v.typing {
		query := strings.TrimSpace(v.query)
		if query == "" {
			return *m, nil
		}
		// The focus leaves the searcher for the results, so the next
		// `enter` opens a selection instead of repeating the search (S1).
		v.typing = false
		v.searching, v.searchErr = true, nil
		v.refs, v.empty, v.sel = nil, false, 0
		m.seq++
		return *m, fetchUnitSearch(m.SearchUnits, query, unidadesLimit, m.seq)
	}
	if len(v.refs) == 0 || v.sel >= len(v.refs) {
		return *m, nil
	}
	return *m, m.lookupUnit(v.refs[v.sel].Dir3)
}

// lookupUnit opens the detail of one identifier: a fresh ask with the
// identity it answers, leaving whatever older detail or failure behind.
func (m *Model) lookupUnit(dir3 string) tea.Cmd {
	v := &m.unidades
	v.exploring, v.loading, v.detailErr, v.detail = true, true, nil, nil
	// The search in flight, if any, is superseded: its answer will be dropped
	// by the counter, so its own flag is cleared here or nobody would ever
	// clear it and the list would keep saying cargando… behind the detail.
	v.searching = false
	m.seq++
	return fetchUnitDetail(m.Unit, app.UnitInput{Dir3: dir3, WithTree: true}, m.seq)
}

// answerUnidadesSearch takes a name search's answer: one whose request
// identity the model no longer waits for is dropped untouched — the state
// it would overwrite is a newer request's, or the fresh state of a reopened
// view. The rest is the typed failure or the rows the store matched, never
// one and the other (S5).
func (m *Model) answerUnidadesSearch(msg unitSearchMsg) {
	if msg.seq != m.seq {
		return // the view has already moved on
	}
	v := &m.unidades
	v.searching = false
	if msg.err != nil {
		v.searchErr, v.empty, v.refs = msg.err, false, nil
		return
	}
	v.searchErr = nil
	if len(msg.refs) == 0 {
		v.empty, v.refs = true, nil
		return
	}
	v.empty = false
	v.refs = msg.refs
	v.sel = 0
}

// answerUnidadesDetail takes a unit answer: dropped untouched when it is
// stale, and otherwise the detail the view draws — or the typed failure on
// the seeker, never a detail of an invented unit (S5).
func (m *Model) answerUnidadesDetail(msg unitDetailMsg) {
	if msg.seq != m.seq {
		return // the view has already moved on
	}
	v := &m.unidades
	v.loading = false
	if msg.err != nil {
		v.detailErr, v.detail, v.exploring = msg.err, nil, false
		return
	}
	v.detailErr, v.detail, v.exploring = nil, &msg.res, true
}

// unidadesBody draws the view inside the frame: the usage line, the
// searcher with its criterion, the state line, the results or the detail
// (S1, S5). A terminal too short gives the usage line up first, like the
// other views give their decoration up (S4).
func unidadesBody(v unidadesView, inner, height int) []string {
	full := unidadesLines(v, inner, true)
	if height <= 0 || len(full) <= height {
		return full
	}
	compact := unidadesLines(v, inner, false)
	if len(compact) <= height {
		return compact
	}
	return cutTail(compact, height)
}

// unidadesLines is the view's body. With detail it carries the usage line;
// without it the decoration goes first and the state leads. The detail
// holds the whole body when it is on screen: the fields, the tree and the
// provenance are the answer, and the seeker returns with `esc`.
func unidadesLines(v unidadesView, inner int, detail bool) []string {
	body := []string{}
	if detail {
		body = append(body, wrapLines("tab alterna código y nombre · `/` entra en el buscador · enter busca o abre · esc vuelve", 1, inner)...)
		body = append(body, "")
	}
	if v.exploring {
		return append(body, unidadDetailLines(v.detail, inner)...)
	}
	body = append(body, unidadesCriterionLine(v.criterion))
	body = append(body, unidadesSearchLine(v))
	body = append(body, unidadesStateBlock(v, inner)...)
	body = append(body, unidadesResultRows(v, inner)...)
	return body
}

// unidadesCriterionLine names the two criteria, the active one bracketed
// the way the foot bar brackets the view on screen.
func unidadesCriterionLine(active int) string {
	parts := make([]string, 0, len(unitCriteria))
	for i, name := range unitCriteria {
		if i == active {
			parts = append(parts, styleView.Render("["+name+"]"))
			continue
		}
		parts = append(parts, styleDim.Render(name))
	}
	return ind(1) + "criterio " + strings.Join(parts, " · ")
}

// unidadesSearchLine is the query the person is editing, with the cursor
// and the `>` marker while the searcher holds the focus.
func unidadesSearchLine(v unidadesView) string {
	return fieldRow("búsqueda", v.query, v.typing, v.typing)
}

// unidadesStateBlock is the line under the searcher: cargando… while the
// call is in flight, the typed failure or the empty answer the app gave,
// and nothing when there is nothing to say (S5). A failed lookup is drawn
// here too, on the seeker where the person can read it.
func unidadesStateBlock(v unidadesView, inner int) []string {
	switch {
	case v.searching:
		return []string{ind(1) + styleDim.Render("cargando…")}
	case v.searchErr != nil:
		return errorBlock(v.searchErr, inner)
	case v.detailErr != nil:
		return errorBlock(v.detailErr, inner)
	case v.empty:
		return wrapLines("sin resultados para «"+v.query+"».", 1, inner)
	}
	return nil
}

// unidadesResultRows draws the answers of the last search: each row with
// the identifier and the name the record declares, the selected one marked,
// and nothing drawn when there is nothing to draw (S5).
func unidadesResultRows(v unidadesView, inner int) []string {
	body := make([]string, 0, len(v.refs))
	for i, ref := range v.refs {
		text := ref.Dir3
		if ref.Name != "" {
			text += " · " + ref.Name
		}
		lines := wrapLines(text, 3, inner)
		if i == v.sel {
			lines[0] = ind(1) + styleKey.Render("> ") + strings.TrimPrefix(lines[0], ind(3))
		}
		body = append(body, lines...)
	}
	return body
}

// unidadDetailLines draws what internal/app answered for the unit (S4):
// the literal fields of the record, then the hierarchy from the root down
// to the unit, each step marked in or outside the snapshot and an absent
// ancestor keeping the name its child declared, then the provenance
// footer. While the ask is in flight it says so, and it draws nothing of a
// record the app did not return (S5).
func unidadDetailLines(res *app.UnitResult, inner int) []string {
	if res == nil {
		return []string{ind(1) + styleDim.Render("cargando…")}
	}
	p := res.Payload
	body := append([]string{},
		unidadLabeled("Dir3", p.Dir3, inner)...)
	body = append(body, unidadLabeled("Nombre", p.Name, inner)...)
	// The columns the record does not transcribe are absent from the
	// screen, never guessed (P-04, the rule the unit commands keep).
	optional := []struct{ label, value string }{
		{"Nivel", p.Level},
		{"Administración", p.Administration},
		{"Tipo de entidad", p.EntityType},
		{"Estado", p.State},
		{"Alta oficial", p.OfficialSince},
		{"NIF/CIF", p.TaxID},
		{"Superior", unidadRefPhrase(p.Parent)},
		{"Principal", unidadRefPhrase(p.Root)},
		{"EDP", unidadRefPhrase(p.EDP)},
	}
	for _, field := range optional {
		if field.value != "" {
			body = append(body, unidadLabeled(field.label, field.value, inner)...)
		}
	}
	if len(p.Tree) > 0 {
		body = append(body, "")
		body = append(body, wrapLines("Jerarquía · de la raíz a la unidad:", 1, inner)...)
		for _, node := range p.Tree {
			body = append(body, unidadTreeLine(node, inner)...)
		}
	}
	body = append(body, "")
	body = append(body, provenanceLines(unidadCitations(res), res.DataAsOf, inner)...)
	return body
}

// unidadTreeLine is one step of the hierarchy: the identifier, the name its
// own record (or its child) declares, and the mark that says whether this
// snapshot holds the step's record.
func unidadTreeLine(node model.UnitNode, inner int) []string {
	parts := []string{node.Dir3}
	if node.Name != "" {
		parts = append(parts, node.Name)
	}
	parts = append(parts, unidadSnapshotPhrase(node.InSnapshot))
	return wrapLines(strings.Join(parts, " · "), 3, inner)
}

// unidadSnapshotPhrase says whether this snapshot holds the step's record,
// in the words the tree of the unit commands carries.
func unidadSnapshotPhrase(in bool) string {
	if in {
		return "en la instantánea"
	}
	return "fuera de la instantánea"
}

// unidadRefPhrase names a related unit as the record carries it: the
// denomination with the identifier beside it, never a lookup.
func unidadRefPhrase(ref *model.UnitRef) string {
	if ref == nil {
		return ""
	}
	if ref.Name == "" {
		return ref.Dir3
	}
	return ref.Name + " (" + ref.Dir3 + ")"
}

// unidadCitations collects the citations of the sources the answer carried.
func unidadCitations(res *app.UnitResult) []string {
	var out []string
	for _, source := range res.Sources {
		if source.Citation != "" {
			out = append(out, source.Citation)
		}
	}
	return out
}

// unidadLabelWidth is the label column of the detail fields, as wide as its
// widest label: one measure, one source (the datosLabelWidth rule).
var unidadLabelWidth = Width("Tipo de entidad")

// unidadLabeled renders one labelled line of the detail, wrapped with the
// continuation lines kept in line.
func unidadLabeled(label, value string, inner int) []string {
	return wrapLines(pad(label, unidadLabelWidth)+"  "+value, 1, inner)
}
