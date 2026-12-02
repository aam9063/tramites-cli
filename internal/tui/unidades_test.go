package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
)

// The Unidades view without a terminal (TUI-04b T3, S5): the searcher on
// both criteria, the selection on the results, the detail with the literal
// fields and the hierarchy tree, the empty, data_missing and not_found
// states, the esc dance, the staleness of both calls and the frame's exact
// width and height budget. Both app calls are injected: no test touches the
// store, the network or a terminal.

// twoUnits are the results the search stub answers with: the identifier and
// the name each record declares, exactly the pair the view lists.
var twoUnits = []app.UnitRef{
	{Dir3: "E03168301", Name: "Secretaría General de Hacienda"},
	{Dir3: "E03168302", Name: "Dirección General de Hacienda"},
}

// countSearch counts the SearchUnits calls its stub receives and answers
// with fn or err. The query and the limit travel with the call, so a test
// can pin that the view delegates exactly what the person typed.
type countSearch struct {
	calls     int
	lastQuery string
	lastLimit int
	fn        func(query string) []app.UnitRef
	err       error
}

func (c *countSearch) stub(query string, limit int) ([]app.UnitRef, error) {
	c.calls++
	c.lastQuery, c.lastLimit = query, limit
	if c.err != nil {
		return nil, c.err
	}
	if c.fn != nil {
		return c.fn(query), nil
	}
	return twoUnits, nil
}

// countUnitDetail counts the Unit calls its stub receives and answers with
// fn or err. The view only ever looks a unit up with WithTree: the tree is
// what the detail owes.
type countUnitDetail struct {
	calls int
	last  app.UnitInput
	fn    func(calls int, in app.UnitInput) app.UnitResult
	err   error
}

func (c *countUnitDetail) stub(in app.UnitInput) (app.UnitResult, error) {
	c.calls++
	c.last = in
	if c.err != nil {
		return app.UnitResult{}, c.err
	}
	if c.fn != nil {
		return c.fn(c.calls, in), nil
	}
	return stubUnitDetail(in), nil
}

// stubUnitDetail is a unit the Unit use case can answer with: the literal
// fields a DIR3 record transcribes and a three-level tree whose first
// ancestor is outside the snapshot — it keeps the name its child declared
// and the mark that says so.
func stubUnitDetail(in app.UnitInput) app.UnitResult {
	return app.UnitResult{
		Payload: model.UnitPayload{
			Dir3:           in.Dir3,
			Name:           "Subdirección General de Hacienda",
			Level:          "3",
			Administration: "1",
			EntityType:     "MN",
			State:          "V",
			OfficialSince:  "01/12/24",
			TaxID:          "S1234567A",
			Parent:         &model.UnitRef{Dir3: "EA0008567", Name: "Ministerio de Hacienda"},
			Root:           &model.UnitRef{Dir3: "EA0008567", Name: "Ministerio de Hacienda"},
			Tree: []model.UnitNode{
				{Dir3: "DESAPARECIDA", Name: "Unidad que ya no está"},
				{Dir3: "E03168301", Name: "Secretaría General de Hacienda", InSnapshot: true},
				{Dir3: in.Dir3, Name: "Subdirección General de Hacienda", InSnapshot: true},
			},
		},
		DataAsOf: "2026-11-30",
		Sources: []model.Source{{
			Name:     "Directorio Común de Unidades Orgánicas y Oficinas (DIR3)",
			Citation: "Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública",
		}},
	}
}

// openUnidadesWithStub opens the Unidades view on a model whose app calls
// are the stubs. Opening asks nothing: the searcher waits for the query.
func openUnidadesWithStub(t *testing.T, s *countSearch, u *countUnitDetail) (tea.Model, Model) {
	t.Helper()
	m := New()
	if s != nil {
		m.SearchUnits = s.stub
	}
	if u != nil {
		m.Unit = u.stub
	}
	updated, cmd := press(t, m, "2")
	if cmd != nil {
		t.Error("`2` must open Unidades without asking anything yet")
	}
	return updated, updated.(Model)
}

// searchUnidadesByName walks the searcher to the name criterion, types the
// query and commits the search, as a person looks a denomination up.
func searchUnidadesByName(t *testing.T, mtea tea.Model) (tea.Model, tea.Cmd) {
	t.Helper()
	updated, _ := press(t, mtea, "tab") // criterion: nombre
	updated, _ = press(t, updated, "hacienda")
	return press(t, updated, "enter")
}

// searchUnidadesByCode types a DIR3 code on the code criterion and commits
// it, as a person opens a unit they already know by identifier.
func searchUnidadesByCode(t *testing.T, mtea tea.Model) (tea.Model, tea.Cmd) {
	t.Helper()
	updated, _ := press(t, mtea, "E03168302")
	return press(t, updated, "enter")
}

func TestUnidadesOpensOnTheSearcher(t *testing.T) {
	mtea, model := openUnidadesWithStub(t, &countSearch{}, &countUnitDetail{})
	if model.Name != viewUnidades {
		t.Fatalf("`2` must open Unidades, view = %q", model.Name)
	}
	if model.Status != "" {
		t.Errorf("opening a view must clear the menu status, got %q", model.Status)
	}
	// The searcher is on screen: both criteria named, the active one
	// bracketed. The opening criterion is the first of §5.4's wording.
	view := viewJoined(t, mtea)
	for _, want := range []string{"criterio", "código DIR3", "nombre", "[código DIR3]"} {
		if !strings.Contains(view, want) {
			t.Errorf("the searcher lost %q:\n%s", want, view)
		}
	}
	// tab switches the criterion and shows the new one active.
	updated, _ := press(t, mtea, "tab")
	view = viewJoined(t, updated)
	if !strings.Contains(view, "[nombre]") {
		t.Errorf("tab must move the criterion to nombre, shown:\n%s", view)
	}
	if strings.Contains(view, "[código DIR3]") {
		t.Errorf("código DIR3 must lose the bracket when nombre is active:\n%s", view)
	}
	// And two tab presses walk back to código DIR3.
	updated, _ = press(t, updated, "tab")
	if !strings.Contains(viewJoined(t, updated), "[código DIR3]") {
		t.Error("two tab presses must return to código DIR3")
	}
}

func TestUnidadesSearchByNameListsTheStoreResults(t *testing.T) {
	s := &countSearch{}
	mtea, _ := openUnidadesWithStub(t, s, &countUnitDetail{})
	updated, cmd := searchUnidadesByName(t, mtea)
	if cmd == nil {
		t.Fatal("enter with a query must fire the search")
	}
	if s.calls != 0 {
		t.Errorf("the search runs inside the command, not on enter: calls = %d", s.calls)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Errorf("while the search is in flight the view must show cargando…:\n%s", view)
	}
	updated = runCmd(t, updated, cmd)
	if s.calls != 1 {
		t.Fatalf("enter must search once, got %d calls", s.calls)
	}
	if s.lastQuery != "hacienda" {
		t.Errorf("the view must search exactly what was typed, got %q", s.lastQuery)
	}
	if s.lastLimit <= 0 {
		t.Errorf("the view must ask a positive limit, got %d", s.lastLimit)
	}
	// The results are the rows the app handed over, the selection first
	// with its marker, and nothing invented beyond them.
	view := viewJoined(t, updated)
	for _, want := range []string{"> E03168301", "Secretaría General de Hacienda", "E03168302", "Dirección General de Hacienda"} {
		if !strings.Contains(view, want) {
			t.Errorf("the results lost %q:\n%s", want, view)
		}
	}
}

func TestUnidadesSelectionMovesAndEnterOpensTheDetail(t *testing.T) {
	s := &countSearch{}
	u := &countUnitDetail{}
	mtea, _ := openUnidadesWithStub(t, s, u)
	updated, cmd := searchUnidadesByName(t, mtea)
	updated = runCmd(t, updated, cmd)
	if sel := updated.(Model).unidades.sel; sel != 0 {
		t.Fatalf("a fresh search must select the first result, got %d", sel)
	}
	// down moves the selection and the marker follows it.
	updated, _ = press(t, updated, "down")
	view := viewJoined(t, updated)
	if !strings.Contains(view, "> E03168302") || strings.Contains(view, "> E03168301") {
		t.Errorf("down must move the marker to the second row:\n%s", view)
	}
	// up moves it back.
	updated, _ = press(t, updated, "up")
	if !strings.Contains(viewJoined(t, updated), "> E03168301") {
		t.Error("up must move the marker back to the first row")
	}
	// enter opens the detail of the selection, asked with the tree.
	updated, cmd = press(t, updated, "enter")
	if cmd == nil {
		t.Fatal("enter on a selection must fire the detail ask")
	}
	if u.calls != 0 {
		t.Errorf("the detail runs inside the command, not on enter: calls = %d", u.calls)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Errorf("while the detail is in flight the view must show cargando…:\n%s", view)
	}
	updated = runCmd(t, updated, cmd)
	if u.calls != 1 {
		t.Fatalf("enter must open the detail once, got %d calls", u.calls)
	}
	if u.last.Dir3 != "E03168301" {
		t.Errorf("the detail must ask for the selected unit, got %q", u.last.Dir3)
	}
	if !u.last.WithTree {
		t.Error("the detail must ask for the hierarchy the view draws")
	}
	assertUnitDetailOnScreen(t, updated)
}

// assertUnitDetailOnScreen asserts the detail's own block: the literal
// fields the use case returned, each tree step with its snapshot mark, the
// declared name of the ancestor this snapshot does not hold, and the
// provenance footer the app carried. A reference the record does not carry
// (here the EDP) is absent, never invented.
func assertUnitDetailOnScreen(t *testing.T, mtea tea.Model) {
	t.Helper()
	view := viewJoined(t, mtea)
	for _, want := range []string{
		"Subdirección General de Hacienda", // the name, verbatim
		"Nivel", "Administración", "Tipo de entidad", "Estado",
		"Alta oficial", "01/12/24", "NIF/CIF", "S1234567A",
		"Superior", "Ministerio de Hacienda (EA0008567)",
		"Principal",
		"Jerarquía · de la raíz a la unidad:",
		"DESAPARECIDA", "Unidad que ya no está", // the child-declared name kept
		"fuera de la instantánea", // the mark of the absent ancestor
		"en la instantánea",       // and of the present ones
		"E03168301",
		"Origen de los datos: Agencia Estatal de Administración Digital",
		// The provenance footer: the attribution above, the transcription
		// stamp below — the wrap may split between them, so the stamp alone
		// pins the footer.
		"2026-11-30",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the detail lost %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "cargando…") {
		t.Error("a loaded detail must not still say cargando…")
	}
	if strings.Contains(view, "EDP") {
		t.Error("the record carries no EDP, so the field must not appear")
	}
}

func TestUnidadesDetailByCodeSearchesTheIdentifier(t *testing.T) {
	s := &countSearch{}
	u := &countUnitDetail{}
	mtea, _ := openUnidadesWithStub(t, s, u)
	// The code criterion opens with the identifier search: a known code
	// goes through the detail ask, the text search is not reached at all.
	updated, cmd := searchUnidadesByCode(t, mtea)
	if cmd == nil {
		t.Fatal("enter with a DIR3 code must fire the detail ask")
	}
	if u.calls != 0 {
		t.Errorf("the detail runs inside the command, not on enter: calls = %d", u.calls)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Errorf("while the lookup is in flight the view must show cargando…:\n%s", view)
	}
	updated = runCmd(t, updated, cmd)
	if u.calls != 1 {
		t.Fatalf("enter must ask the unit once, got %d calls", u.calls)
	}
	if u.last.Dir3 != "E03168302" || !u.last.WithTree {
		t.Errorf("the lookup = %+v, want the typed identifier and the tree", u.last)
	}
	if s.calls != 0 {
		t.Errorf("the code criterion must not reach the text search, got %d calls", s.calls)
	}
	assertUnitDetailOnScreen(t, updated)
}

func TestUnidadesUnknownCodeIsNotFound(t *testing.T) {
	u := &countUnitDetail{err: errs.NotFound(
		`no organic unit "E99999999" in the local DIR3 snapshot`,
		"check the identifier against the DIR3 directory, or run tramites data update to refresh the snapshot")}
	mtea, _ := openUnidadesWithStub(t, &countSearch{}, u)
	updated, cmd := searchUnidadesByCode(t, mtea)
	if cmd == nil {
		t.Fatal("enter with a DIR3 code must fire the detail ask")
	}
	updated = runCmd(t, updated, cmd)
	view := viewJoined(t, updated)
	for _, want := range []string{
		`no organic unit "E99999999" in the local DIR3 snapshot`,
		"check the identifier against the DIR3 directory",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the not_found state lost its own text %q:\n%s", want, view)
		}
	}
	// The failure is drawn on the seeker, never as a detail of an invented
	// unit: no fields, no tree, no row.
	for _, absent := range []string{"Jerarquía", "Subdirección", "> E0316"} {
		if strings.Contains(view, absent) {
			t.Errorf("the not_found state must not draw %q:\n%s", absent, view)
		}
	}
}

func TestUnidadesWithoutResultsSaysSo(t *testing.T) {
	s := &countSearch{fn: func(string) []app.UnitRef { return nil }}
	mtea, _ := openUnidadesWithStub(t, s, &countUnitDetail{})
	updated, cmd := searchUnidadesByName(t, mtea)
	if cmd == nil {
		t.Fatal("enter with a query must fire the search")
	}
	updated = runCmd(t, updated, cmd)
	view := viewJoined(t, updated)
	if !strings.Contains(view, "sin resultados") {
		t.Errorf("an empty result must say so, view:\n%s", view)
	}
	// The state carries the query it answered, and never an invented row.
	if !strings.Contains(view, "hacienda") {
		t.Errorf("the empty state must name the query:\n%s", view)
	}
	if strings.Contains(view, "E0316") {
		t.Errorf("an empty result must not draw a made-up row:\n%s", view)
	}
	// And enter with no results to open asks nothing of the detail.
	updated, _ = press(t, updated, "down")
	_, cmd = press(t, updated, "enter")
	if cmd != nil {
		t.Error("enter without a selection must ask nothing")
	}
}

func TestUnidadesWithoutSnapshotShowsTypedError(t *testing.T) {
	s := &countSearch{err: errs.DataMissing(
		"there is no local snapshot yet: nothing has been downloaded",
		"Run `tramites data update` to download it.")}
	mtea, _ := openUnidadesWithStub(t, s, &countUnitDetail{})
	updated, cmd := searchUnidadesByName(t, mtea)
	if cmd == nil {
		t.Fatal("enter with a query must fire the search")
	}
	updated = runCmd(t, updated, cmd)
	view := viewJoined(t, updated)
	for _, want := range []string{
		"there is no local snapshot yet: nothing has been downloaded",
		"Run `tramites data update` to download it.",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the data_missing state lost its own text %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "E0316") {
		t.Errorf("without a snapshot no row can exist:\n%s", view)
	}
}

func TestUnidadesEscWalksDetailThenListThenMenu(t *testing.T) {
	s := &countSearch{}
	u := &countUnitDetail{}
	mtea, _ := openUnidadesWithStub(t, s, u)
	updated, cmd := searchUnidadesByName(t, mtea)
	updated = runCmd(t, updated, cmd)
	// Down to the second row, then into its detail.
	updated, _ = press(t, updated, "down")
	updated, cmd = press(t, updated, "enter")
	updated = runCmd(t, updated, cmd)
	if view := updated.(Model); view.Name != viewUnidades {
		t.Fatalf("the detail must stay in Unidades, view = %q", view.Name)
	}
	if !strings.Contains(viewJoined(t, updated), "Jerarquía") {
		t.Fatal("precondition: the detail must be on screen")
	}
	// esc returns to the list with the search intact: same rows, same
	// query, same criterion.
	updated, cmd = press(t, updated, "esc")
	if cmd != nil {
		t.Error("esc from the detail must ask nothing")
	}
	view := viewJoined(t, updated)
	if strings.Contains(view, "Jerarquía") {
		t.Error("esc from the detail must leave the detail")
	}
	for _, want := range []string{"hacienda", "E03168302", "[nombre]"} {
		if !strings.Contains(view, want) {
			t.Errorf("esc must keep the list intact, lost %q:\n%s", want, view)
		}
	}
	// A second esc returns to the menu.
	updated, cmd = press(t, updated, "esc")
	if cmd != nil {
		t.Error("esc from the list must ask nothing")
	}
	if view := updated.(Model); view.Name != viewStart {
		t.Errorf("the second esc must return to the menu, view = %q", view.Name)
	}
}

func TestUnidadesEnterWithoutQueryAsksNothing(t *testing.T) {
	s := &countSearch{}
	u := &countUnitDetail{}
	mtea, _ := openUnidadesWithStub(t, s, u)
	updated, cmd := press(t, mtea, "enter")
	if cmd != nil {
		t.Error("enter with an empty query must ask nothing")
	}
	if s.calls != 0 || u.calls != 0 {
		t.Errorf("enter with an empty query must not call the app, got %d search and %d detail calls", s.calls, u.calls)
	}
	if view := viewJoined(t, updated); strings.Contains(view, "cargando") {
		t.Error("nothing was asked, so nothing can be loading")
	}
}

func TestStaleUnidadesSearchAnswerIsDropped(t *testing.T) {
	s := &countSearch{}
	mtea, _ := openUnidadesWithStub(t, s, &countUnitDetail{})
	updated, _ := searchUnidadesByName(t, mtea) // the ask stays in flight
	updated, _ = press(t, updated, "esc")       // to the menu, unanswered
	updated, _ = press(t, updated, "2")         // a fresh view
	model := updated.(Model)
	if model.seq <= 1 {
		t.Fatalf("the reopened view must move the request identity, seq = %d", model.seq)
	}
	if model.unidades.query != "" {
		t.Fatalf("the reopened view must start from a fresh searcher, query = %q", model.unidades.query)
	}
	// The stale search lands on the fresh view: it must not paint anything.
	updated, _ = updated.Update(unitSearchMsg{seq: model.seq - 1, refs: twoUnits})
	view := viewJoined(t, updated)
	if strings.Contains(view, "E03168301") {
		t.Errorf("a stale answer for a view the person left must be dropped:\n%s", view)
	}
	if !strings.Contains(view, "[código DIR3]") {
		t.Error("the fresh view must still be its own fresh searcher")
	}
	// The fresh view's own search lands and paints its rows.
	updated, cmd := searchUnidadesByName(t, updated)
	updated = runCmd(t, updated, cmd)
	if s.calls != 1 {
		t.Fatalf("only the fresh view's own ask must have run, got %d calls", s.calls)
	}
	if s.lastQuery != "hacienda" {
		t.Errorf("the fresh ask must carry its own query, got %q", s.lastQuery)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "> E03168301") {
		t.Errorf("the fresh answer must be the one on screen:\n%s", view)
	}
}

func TestLeavingADetailInFlightDropsItsLateAnswer(t *testing.T) {
	u := &countUnitDetail{}
	mtea, _ := openUnidadesWithStub(t, &countSearch{}, u)
	// The detail ask is in flight and the person leaves it: `esc` must end the
	// wait, not only hide the detail (review of TUI-04b, finding 1).
	updated, cmdOld := searchUnidadesByCode(t, mtea)
	updated, _ = press(t, updated, "esc")
	if model := updated.(Model); model.unidades.exploring || model.unidades.loading {
		t.Fatalf("esc must leave the detail and stop waiting for it")
	}
	// The late answer lands afterwards and must not drag the person back.
	updated, _ = updated.Update(cmdOld())
	if u.calls != 1 {
		t.Fatalf("one ask must have fired, got %d", u.calls)
	}
	model := updated.(Model)
	if model.unidades.exploring || model.unidades.detail != nil {
		t.Errorf("the late answer opened a detail nobody asked for: %s", viewJoined(t, updated))
	}
	if view := viewJoined(t, updated); strings.Contains(view, "cargando…") {
		t.Errorf("nothing is loading once the person left: %s", view)
	}
}

func TestTheDetailScreenIgnoresTheSearcher(t *testing.T) {
	u := &countUnitDetail{}
	s := &countSearch{}
	mtea, _ := openUnidadesWithStub(t, s, u)
	updated, cmd := searchUnidadesByCode(t, mtea)
	updated = runCmd(t, updated, cmd)
	before := viewJoined(t, updated)
	if !updated.(Model).unidades.exploring {
		t.Fatalf("precondition: the detail must hold the screen")
	}
	// Every searcher key is inert while the detail is on screen: behind it the
	// person cannot see the query, the criterion or the selection, so editing
	// them would be editing something invisible (review, finding 3).
	for _, key := range []string{"backspace", "3", "tab", "enter", "up", "down", "x"} {
		next, cmd := press(t, updated, key)
		if cmd != nil {
			t.Errorf("%q must ask nothing while the detail holds the screen", key)
		}
		if got := viewJoined(t, next); got != before {
			t.Errorf("%q changed the detail screen: %s", key, got)
		}
		updated = next
	}
	if u.calls != 1 {
		t.Errorf("only the opening lookup may have run, got %d", u.calls)
	}
	if s.calls != 0 {
		t.Errorf("no search may fire behind the detail, got %d", s.calls)
	}
}

func TestUnidadesQuitKeys(t *testing.T) {
	mtea, _ := openUnidadesWithStub(t, &countSearch{}, &countUnitDetail{})
	for _, name := range []string{"q", "ctrl+c"} {
		_, cmd := press(t, mtea, name)
		if cmd == nil {
			t.Errorf("key %q must quit the program, got no command", name)
		}
	}
	// ctrl+c also quits from inside the detail.
	updated, cmd := searchUnidadesByCode(t, mtea)
	updated = runCmd(t, updated, cmd)
	_, cmd = press(t, updated, "ctrl+c")
	if cmd == nil {
		t.Error("ctrl+c inside the detail must quit")
	}
}

func TestUnidadesWidthInCells(t *testing.T) {
	// Every state of the view keeps the §5.2 width contract at the four
	// required widths: every frame row is exactly that width in cells.
	s := &countSearch{}
	u := &countUnitDetail{}
	empty, _ := openUnidadesWithStub(t, s, u)

	inFlight, cmd := searchUnidadesByName(t, empty)
	results := runCmd(t, inFlight, cmd)
	detailInFlight, dcmd := press(t, results, "enter")
	detail := runCmd(t, detailInFlight, dcmd)

	missed := &countSearch{fn: func(string) []app.UnitRef { return nil }}
	missedView, _ := openUnidadesWithStub(t, missed, u)
	missedInFlight, mcmd := searchUnidadesByName(t, missedView)
	missedOut := runCmd(t, missedInFlight, mcmd)

	snapless := &countSearch{err: errs.DataMissing(
		"there is no local snapshot yet: nothing has been downloaded",
		"Run `tramites data update` to download it.")}
	snaplessView, _ := openUnidadesWithStub(t, snapless, u)
	snapInFlight, scmd := searchUnidadesByName(t, snaplessView)
	snapOut := runCmd(t, snapInFlight, scmd)

	lost := &countUnitDetail{err: errs.NotFound(
		`no organic unit "E99999999" in the local DIR3 snapshot`,
		"check the identifier against the DIR3 directory, or run tramites data update to refresh the snapshot")}
	lostView, _ := openUnidadesWithStub(t, s, lost)
	lostInFlight, lcmd := searchUnidadesByCode(t, lostView)
	lostOut := runCmd(t, lostInFlight, lcmd)

	states := []struct {
		name   string
		model  tea.Model
		want   string
		absent string
	}{
		{"buscador vacío", empty, "[código DIR3]", "cargando"},
		{"búsqueda en vuelo", inFlight, "cargando…", ""},
		{"resultados", results, "> E03168301", "cargando"},
		{"detalle en vuelo", detailInFlight, "cargando…", ""},
		{"detalle", detail, "Jerarquía · de la raíz a la unidad:", "cargando"},
		{"sin resultados", missedOut, "sin resultados", "E0316"},
		{"sin instantánea", snapOut, "there is no local snapshot", "E0316"},
		{"no encontrado", lostOut, "no organic unit", "Subdirección"},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			for _, width := range []int{40, 60, 100, 140} {
				m := st.model.(Model)
				m.Height = 60 // a tall terminal: the body draws whole
				m.Width = width
				for i, line := range strings.Split(m.View(), "\n") {
					if got := Width(line); got != width {
						t.Errorf("width %d: row %d is %d cells, want %d: %q", width, i, got, width, line)
					}
				}
			}
			view := viewJoined(t, st.model.(Model))
			if !strings.Contains(view, st.want) {
				t.Errorf("the state lost %q:\n%s", st.want, view)
			}
			if st.absent != "" && strings.Contains(view, st.absent) {
				t.Errorf("the state must not draw %q:\n%s", st.absent, view)
			}
		})
	}
}

func TestUnidadesHeightBudget(t *testing.T) {
	// The list states keep the give-up order of the other views: the
	// decoration leaves first, the searcher last, and nothing ever
	// overflows the frame.
	s := &countSearch{}
	u := &countUnitDetail{}
	empty, _ := openUnidadesWithStub(t, s, u)
	inFlight, cmd := searchUnidadesByName(t, empty)
	results := runCmd(t, inFlight, cmd)

	lists := map[string]Model{
		"buscador":   empty.(Model),
		"resultados": results.(Model),
	}
	for height := 60; height >= 7; height-- {
		for name, mod := range lists {
			mod.Height = height
			mod.Width = 100
			lines := strings.Split(mod.View(), "\n")
			if len(lines) > height {
				t.Fatalf("%s: height %d drew %d rows", name, height, len(lines))
			}
			if height >= 13 { // contour rows the keepers need to be on screen
				want := []string{"criterio"}
				if name == "resultados" {
					want = append(want, "búsqueda")
				}
				for _, keeper := range want {
					if !strings.Contains(mod.View(), keeper) {
						t.Errorf("%s: height %d lost %q", name, height, keeper)
					}
				}
			}
		}
	}
	// And the detail keeps its own budget: the literal fields lead, the
	// tree may leave, and the frame never grows beyond the terminal.
	detailInFlight, dcmd := searchUnidadesByCode(t, empty)
	detail := runCmd(t, detailInFlight, dcmd)
	cutSeen := false
	for height := 60; height >= 7; height-- {
		mod := detail.(Model)
		mod.Height = height
		mod.Width = 100
		lines := strings.Split(mod.View(), "\n")
		if len(lines) > height {
			t.Fatalf("detalle: height %d drew %d rows", height, len(lines))
		}
		if height >= 13 && (!strings.Contains(mod.View(), "Dir3") || !strings.Contains(mod.View(), "Subdirección")) {
			t.Errorf("detalle: height %d lost the unit's own fields", height)
		}
		if strings.Contains(mod.View(), "…") && len(lines) == height {
			cutSeen = true
		}
	}
	if !cutSeen {
		t.Error("the height walk never reached the cut drawing")
	}
}

// TestADetailAskEndsASearchInFlight pins the other half of the review's finding
// 2: when a later ask supersedes a search, the searcher must not keep saying
// `cargando…` forever behind a list nobody will refresh — the stale answer is
// dropped by the counter, so its own flag is cleared where it stops being owed.
func TestADetailAskEndsASearchInFlight(t *testing.T) {
	_, model := openUnidadesWithStub(t, &countSearch{}, &countUnitDetail{})
	// A name search goes out and is left in flight.
	updated, cmdSearch := searchUnidadesByName(t, model)
	if cmdSearch == nil {
		t.Fatal("the name criterion must fire a search")
	}
	if !updated.(Model).unidades.searching {
		t.Fatalf("precondition: the search must be in flight")
	}
	// Another ask lands before it: the typed value as a code.
	updated, _ = press(t, updated, "tab") // back to the code criterion
	updated, cmdDetail := press(t, updated, "enter")
	if cmdDetail == nil {
		t.Fatal("the code criterion must look the typed value up")
	}
	if model := updated.(Model); model.unidades.searching {
		t.Errorf("the superseded search must not keep the list loading")
	}
}
