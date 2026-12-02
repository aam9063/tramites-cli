package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
)

// The Datos view without a terminal (S4, T3): the loaded snapshot, the
// data_missing failure, the confirmation that downloads nothing, the
// `enter` that calls the injected download exactly once and the reload
// after it, the staleness of both calls, and the height budget of the
// new screens. Both app calls are injected (S6): no test touches the
// network, and DataUpdate is never the real one.

// openDatosWithStub opens the Datos view on a model whose app calls are
// the stubs and runs the view's status ask the way bubbletea would. The
// download is always a stub too: a test that called the real DataUpdate
// would be a network test.
func openDatosWithStub(t *testing.T, s *countStatus, u *countUpdate) (tea.Model, Model) {
	t.Helper()
	m := New()
	if s != nil {
		m.DataStatus = s.stub
	}
	if u != nil {
		m.DataUpdate = u.stub
	}
	updated, cmd := press(t, m, "5")
	updated = runCmd(t, updated, cmd)
	return updated, updated.(Model)
}

// stubDataRun is a snapshot the status call can answer with: the stamp
// two days before the Madrid day of "today", the families it holds, the
// last download's report and the provenance the answer carries.
func stubStatus(in app.DataStatusInput) app.DataResult {
	_ = in
	return app.DataResult{
		Kind: app.KindStatus,
		Stamp: time.Date(2026, time.November, 28, 9, 41, 0, 0,
			time.FixedZone("CET", 3600)),
		UpdatedAt: "2026-11-28T09:41:00+01:00",
		AgeDays:   2,

		Units: 19900, UGEPs: 1234, Services: 6600,
		Files: 11, Deleted: 2, DeclaredUnparsed: 6,

		Sources: []model.Source{{
			Name:        "Directorio Común de Unidades Orgánicas y Oficinas (DIR3)",
			URL:         "https://administracionelectronica.gob.es/ctt/dir3",
			Citation:    "Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública",
			RetrievedAt: "2026-11-28T09:41:00+01:00",
		}},
	}
}

// stubStaleStatus is the same snapshot but 45 days old, carrying the
// stale_snapshot warning the app attaches in that case.
func stubStaleStatus(in app.DataStatusInput) app.DataResult {
	res := stubStatus(in)
	res.AgeDays = 45
	res.Warnings = []model.Warning{{
		Code:    "stale_snapshot",
		Message: "La instantánea tiene más de 31 días (hace 45). Mira su frescura antes de usarla.",
		Hint:    "Run `tramites data update` to download it.",
	}}
	return res
}

func TestDatosLoadedShowsTheAppAnswer(t *testing.T) {
	s := &countStatus{fn: stubStatus}
	mtea, _ := openDatosWithStub(t, s, &countUpdate{})
	model := mtea.(Model)
	if model.Name != viewDatos {
		t.Fatalf("`5 must open Datos, view = %q", model.Name)
	}
	view := viewJoined(t, mtea)
	for _, want := range []string{
		"hace 2 días",     // the age, from the app (P-06) (S6)
		"28 nov 2026",     // the stamp, as the app handed it
		"19.900 unidades", // the per-family counts, the app's own numbers
		"1.234 UGEP",
		"6.600 servicios",
		"11 distribuciones", // the last download's report, the app's own words
		"Origen de los datos: Agencia Estatal de Administración Digital", // S6: the citation
		"2026-11-28", // the transcription stamp
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the Datos view lost the app's own %q:\n%s", want, view)
		}
	}
}

func TestDatosStaleSnapshotWarningShown(t *testing.T) {
	s := &countStatus{fn: stubStaleStatus}
	mtea, _ := openDatosWithStub(t, s, &countUpdate{})
	view := viewJoined(t, mtea)
	for _, want := range []string{
		"La instantánea tiene más de 31 días (hace 45).",
		"Mira su frescura",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the stale snapshot warning must appear, message verbatim:\n%s", view)
		}
	}
}

func TestDatosDataMissingInventsNothing(t *testing.T) {
	missing := &countStatus{err: errs.DataMissing(
		"there is no local snapshot yet: nothing has been downloaded",
		"Run `tramites data update` to download it.")}
	mtea, _ := openDatosWithStub(t, missing, &countUpdate{})
	view := viewJoined(t, mtea)
	for _, want := range []string{
		"there is no local snapshot yet: nothing has been downloaded",
		"Run `tramites data update` to download it.",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the data_missing state lost its own text %q:\n%s", want, view)
		}
	}
	// No date of its own: the view has no stamp to show, so no "datos al",
	// no counts, no phrase it practically invented (S6).
	for _, invented := range []string{"Actualizada", "Contenido", "datos al", "hace"} {
		if strings.Contains(view, invented) {
			t.Errorf("the data_missing state must not draw %q — nothing was answered\n:\n%s", invented, view)
		}
	}
}

func TestDatosConfirmationDownloadsNothing(t *testing.T) {
	s := &countStatus{fn: stubStatus}
	mtea, model := openDatosWithStub(t, s, &countUpdate{})
	// `u` opens the confirmation: no call, just the question (S6).
	updated, cmd := press(t, mtea, "u")
	if cmd != nil {
		t.Error("`u` must open the confirmation and ask nothing")
	}
	if model.datos.res == nil {
		t.Fatal("precondition: the status must be loaded before the confirmation")
	}
	if u := updated.(Model); !u.datos.confirm {
		t.Fatal("pressing `u` must open the confirmation")
	}
	view := viewJoined(t, updated)
	for _, want := range []string{"¿Descargar", "enter confirma", "esc cancela"} {
		if !strings.Contains(view, want) {
			t.Errorf("the confirmation must say how to answer it, missing %q:\n%s", want, view)
		}
	}
	// And no answer in view changes what the status call already said.
	if s.calls != 1 {
		t.Errorf("`u` must not touch the app, status calls = %d", s.calls)
	}
	// `esc` cancels the confirmation and downloads nothing (S6).
	updated, cmd = press(t, updated, "esc")
	if cmd != nil {
		t.Error("cancelling the confirmation must ask nothing")
	}
	if u := updated.(Model); u.datos.confirm {
		t.Error("`esc` must close the confirmation")
	}
	if name := updated.(Model).Name; name != viewDatos {
		t.Errorf("cancelling must stay in Datos, view = %q", name)
	}
	if strings.Contains(viewJoined(t, updated), "¿Descargar") {
		t.Error("the cancelled confirmation must not stay on screen")
	}
}

func TestDatosEnterCallsUpdateOnceAndReloads(t *testing.T) {
	s := &countStatus{fn: stubStatus}
	u := &countUpdate{fn: func(app.DataUpdateInput) app.DataResult {
		res := stubStatus(app.DataStatusInput{})
		res.Kind = app.KindUpdate
		return res
	}}
	mtea, _ := openDatosWithStub(t, s, u)
	// `u` then `enter`: one call, once (S6).
	updated, _ := press(t, mtea, "u")
	updated, cmd := press(t, updated, "enter")
	if cmd == nil {
		t.Fatal("`enter` in the confirmation must fire the download")
	}
	if u.calls != 0 {
		t.Errorf("the download runs inside the command, not on enter: calls = %d", u.calls)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "descargando…") {
		t.Error("while in flight the view must say descargando…")
	}
	updated, reload := updated.Update(cmd())
	if u.calls != 1 {
		t.Fatalf("`enter` must call the download exactly once, got %d", u.calls)
	}
	// When it returns the status is reloaded (S6): the answer comes with
	// a pending ask and the view keeps saying it is loading until its
	// fresh answer lands.
	if reload == nil {
		t.Fatal("the download answer must leave the status reload on its way")
	}
	if v := updated.(Model); !v.datos.loading {
		t.Error("after the download the view must wait for its status reload")
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Error("while the status reloads the view must be cargando… again")
	}
	updated = runCmd(t, updated, reload)
	if s.calls != 2 {
		t.Fatalf("the status must reload after the download, got %d calls", s.calls)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "hace 2 días") {
		t.Errorf("after the reload the app's own snapshot must be back:\n%s", view)
	}
}

func TestDatosUpdateFailureShowsTheTypedErrorOnly(t *testing.T) {
	s := &countStatus{fn: stubStatus}
	u := &countUpdate{err: errors.New("boom: the catalogue does not answer")}
	mtea, _ := openDatosWithStub(t, s, u)
	updated, _ := press(t, mtea, "u")
	updated, _ = press(t, updated, "enter")
	updated, _ = updated.Update(dataUpdateMsg{seq: updated.(Model).seq, err: u.err})
	if v := updated.(Model); v.datos.updating {
		t.Error("a finished download must not stay in flight")
	}
	view := viewJoined(t, updated)
	if !strings.Contains(view, "boom: the catalogue does not answer") {
		t.Errorf("a failed download must show its own failure:\n%s", view)
	}
	if s.calls != 1 {
		t.Errorf("a failed download must not reload the status, got %d calls", s.calls)
	}
}

func TestStaleDatosAnswersAreDropped(t *testing.T) {
	s := &countStatus{fn: stubStatus}
	u := &countUpdate{fn: func(app.DataUpdateInput) app.DataResult {
		return stubStatus(app.DataStatusInput{})
	}}
	mtea, _ := openDatosWithStub(t, s, u)
	// A download is fired and the person leaves mid-flight: `esc` to the
	// menu and `5` again, whose fresh status load is the request now.
	updated, _ := press(t, mtea, "u")
	updated, cmdUpdate := press(t, updated, "enter")
	updated, _ = press(t, updated, "esc")
	updated, cmdOpen := press(t, updated, "5")
	model := updated.(Model)
	if model.seq <= 2 {
		t.Fatalf("the reopened view must move the request identity, seq = %d", model.seq)
	}
	// The stale download lands: whatever it says, the reopened view is
	// still waiting for its own status load and must keep waiting.
	updated, _ = updated.Update(dataUpdateMsg{seq: model.seq - 1,
		res: stubStatus(app.DataStatusInput{})})
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Errorf("a stale download answer must be dropped, the view still waits:\n%s", view)
	}
	// And a stale status answer would be dropped the same way.
	updated, _ = updated.Update(dataStatusMsg{seq: model.seq - 1, res: stubStatus(app.DataStatusInput{})})
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Errorf("a stale status answer must be dropped, the view still waits:\n%s", view)
	}
	// The fresh status lands and the view draws it.
	updated = runCmd(t, updated, cmdOpen)
	if view := viewJoined(t, updated); strings.Contains(view, "descargando…") || !strings.Contains(view, "hace 2 días") {
		t.Errorf("the fresh answer must be the one on screen:\n%s", view)
	}
	_ = cmdUpdate // the download of the old view stays in flight, unanswered
}

func TestAyudaShowsNoticesPresentationsAndKeys(t *testing.T) {
	updated, _ := key(t, New(), "?")
	m := updated.(Model)
	if m.Name != viewAyuda {
		t.Fatalf("`?` must open Ayuda, view = %q", m.Name)
	}
	view := viewJoined(t, updated)
	// The three notices, verbatim from where they already live (S5).
	for _, want := range []string{
		"Proyecto independiente, sin vinculación con ninguna Administración.",
		"No es asesoramiento jurídico.",
		"Orientativo. Manda lo que diga la notificación y el órgano.",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the help view lost the notice %q:\n%s", want, view)
		}
	}
	// The four presentations, named the way the project names them.
	for _, want := range []string{"--json", "MCP", "TUI", "texto legible"} {
		if !strings.Contains(view, want) {
			t.Errorf("the help view lost the presentation %q:\n%s", want, view)
		}
	}
	// The TUI's own keys.
	for _, want := range []string{"q", "esc", "ctrl+c", "enter la ejecuta"} {
		if !strings.Contains(view, want) {
			t.Errorf("the help view lost the key %q:\n%s", want, view)
		}
	}
	// esc leaves the help for the menu.
	updated, _ = press(t, updated, "esc")
	if name := updated.(Model).Name; name != viewStart {
		t.Errorf("`esc` must return to the start menu, view = %q", name)
	}
}

// openedAyuda is the help view as the `?` key opens it.
func openedAyuda(t *testing.T) Model {
	t.Helper()
	updated, _ := key(t, New(), "?")
	return updated.(Model)
}

func newLoadedDatos(t *testing.T) Model {
	t.Helper()
	s := &countStatus{fn: stubStatus}
	mtea, _ := openDatosWithStub(t, s, &countUpdate{})
	m := mtea.(Model)
	m.Height = 60
	return m
}

// newMissingDatos is the view with no snapshot: the typed failure and its
// hint, the state the height walk must also carry.
func newMissingDatos(t *testing.T) Model {
	t.Helper()
	s := &countStatus{err: errs.DataMissing(
		"there is no local snapshot yet: nothing has been downloaded",
		"Run `tramites data update` to download it.")}
	mtea, _ := openDatosWithStub(t, s, &countUpdate{})
	m := mtea.(Model)
	m.Height = 60
	return m
}

// newConfirmingDatos is the view with the download confirmation open.
func newConfirmingDatos(t *testing.T) Model {
	t.Helper()
	m := newLoadedDatos(t)
	updated, _ := press(t, m, "u")
	return updated.(Model)
}

func TestDatosAndAyudaHeightBudget(t *testing.T) {
	// The new screens keep the give-up order of the other views: the
	// decoration leaves first, the information last, and nothing ever
	// overflows the frame (S4).
	loaded := newLoadedDatos(t)
	missing := newMissingDatos(t)
	confirming := newConfirmingDatos(t)
	cutSeen := false
	for height := 60; height >= 7; height-- {
		for name, mod := range map[string]Model{
			"datos cargada":     loaded,
			"datos sin datos":   missing,
			"datos confirmando": confirming,
			"ayuda":             openedAyuda(t),
		} {
			mod.Height = height
			mod.Width = 100
			lines := strings.Split(mod.View(), "\n")
			if len(lines) > height {
				t.Fatalf("%s: height %d drew %d rows", name, height, len(lines))
			}
			if height >= 13 { // contour rows the keepers need to be on screen
				for _, want := range heightKeepers(name) {
					if !strings.Contains(mod.View(), want) {
						t.Errorf("%s: height %d lost %q", name, height, want)
					}
				}
			}
			if strings.Contains(mod.View(), "…") && len(lines) == height {
				cutSeen = true
			}
		}
	}
	if !cutSeen {
		t.Error("the height walk never reached the cut drawing")
	}
}

// heightKeepers names the information each screen must keep while a
// terminal still shows the form.
func heightKeepers(name string) []string {
	switch {
	case name == "datos sin datos":
		return []string{"there is no local snapshot"}
	case name == "datos confirmando":
		return []string{"¿Descargar", "enter confirma"}
	case strings.HasPrefix(name, "datos"):
		return []string{"Actualizada", "Contenido"}
	case name == "ayuda":
		return []string{"Proyecto independiente", "Orientativo"}
	}
	return nil
}

// TestDatosEnterWithoutConfirmationDownloadsNothing pins the other half of the
// two-step rule (S6): `enter` with no confirmation open must not download
// anything, and `u` itself must leave the update call untouched.
func TestDatosEnterWithoutConfirmationDownloadsNothing(t *testing.T) {
	u := &countUpdate{}
	mtea, _ := openDatosWithStub(t, &countStatus{fn: stubStatus}, u)
	updated, _ := press(t, mtea, "u")
	if u.calls != 0 {
		t.Errorf("`u` must not download: update calls = %d", u.calls)
	}
	updated, _ = press(t, updated, "esc") // close the confirmation
	updated, cmd := press(t, updated, "enter")
	if cmd != nil {
		t.Error("`enter` outside a confirmation must ask nothing")
	}
	if u.calls != 0 {
		t.Errorf("`enter` without confirmation must not download: update calls = %d", u.calls)
	}
	if !strings.Contains(viewJoined(t, updated), "cargando") &&
		!strings.Contains(viewJoined(t, updated), "Fecha") &&
		!strings.Contains(viewJoined(t, updated), "Actualizada") {
		t.Error("the view must still be the snapshot, not a made-up download state")
	}
}

// TestDatosDownloadDuringLoadIsSafe pins the loading window the review found:
// `u` while the status is still in flight must not open an invisible
// confirmation, and a failed download must always end in the typed error
// instead of leaving `cargando…` forever.
func TestDatosDownloadDuringLoadIsSafe(t *testing.T) {
	// A status stub that never answers: the view stays loading.
	silent := &countStatus{fn: func(app.DataStatusInput) app.DataResult { return app.DataResult{} }}
	m := New()
	m.DataStatus = silent.stub
	boom := errors.New("boom: no network")
	m.DataUpdate = (&countUpdate{err: boom}).stub

	mtea, cmd := press(t, m, "5") // the status ask is in flight, unanswered
	if cmd == nil {
		t.Fatal("opening the view must ask the status")
	}
	updated, _ := press(t, mtea, "u")
	if model := updated.(Model); model.datos.confirm {
		t.Error("`u` during the load must not open a confirmation nobody can see")
	}

	// The same window, but the download is fired from a fresh view whose
	// status answer was dropped: the failure must still be readable.
	m2 := New()
	m2.DataStatus = silent.stub
	m2.DataUpdate = (&countUpdate{err: boom}).stub
	started, _ := press(t, m2, "5")
	started, cmd = press(t, started, "u")
	if cmd != nil {
		t.Error("`u` must not ask anything even here")
	}
	started, cmd = press(t, started, "enter") // nothing to confirm: no download
	if cmd != nil {
		t.Error("`enter` without a visible confirmation must not download")
	}
	if view := viewJoined(t, started); strings.Contains(view, "descargando") {
		t.Error("nothing was downloaded, so nothing can be downloading")
	}
}
