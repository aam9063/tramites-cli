package tui

import (
	"fmt"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The Datos view (T1, S1): the snapshot the app reports — its stamp and
// age, what it holds per family, the last download's report, the
// staleness warning when it has one and the provenance lines — beside
// the confirmation the download needs (S6): `u` opens it, `esc` cancels
// it and downloads nothing, `enter` fires internal/app.DataUpdate once
// and the status reloads when it returns. With no snapshot the typed
// data_missing failure is drawn with its hint and no invented date
// (S3): every line on screen comes from internal/app.

// datosView is the state of the Datos view: the status in flight or its
// answer, the download in flight, the confirmation the person opened
// with `u` and the failure of the last call. Each side keeps its own
// loading and error state (S5): a stuck status never hides a finished
// download and a failed download never invents a stamp.
type datosView struct {
	loading  bool // a DataStatus call is in flight: cargando…
	updating bool // a confirmed DataUpdate call is in flight: descargando…
	confirm  bool // the person opened the confirmation with `u`
	err      error
	res      *app.DataResult
}

// openDatos enters the Datos view (S1): fresh state and the status
// asked to internal/app right away (S5).
func (m *Model) openDatos() tea.Cmd {
	m.Name = viewDatos
	m.Status = ""
	m.datos = datosView{}
	return m.datosStatusReload()
}

// datosStatusReload fires a status ask and marks it in flight. The
// request identity is the model's counter (S6): a monotonically
// increasing seq that no reopen ever resets, so an answer that arrives
// after the person left the view is dropped instead of installed.
func (m *Model) datosStatusReload() tea.Cmd {
	v := &m.datos
	v.loading, v.updating, v.confirm, v.err = true, false, false, nil
	m.seq++
	return fetchDataStatus(m.DataStatus, m.seq)
}

// updateDatos turns the keys into the view's behaviours (S6): `u`
// opens the confirmation and downloads nothing, `enter` inside it
// fires the download once, `esc` cancels the confirmation or returns
// to the menu, and `q`/`ctrl+c` quit.
func (m *Model) updateDatos(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	v := &m.datos
	switch msg.String() {
	case "q", "ctrl+c":
		return *m, tea.Quit
	case "esc":
		if v.confirm {
			v.confirm = false
			return *m, nil
		}
		m.Name = viewStart
		return *m, nil
	case "u":
		// Nothing is asked of a download while the view is still loading the
		// status: the confirmation would be invisible under `cargando…` and the
		// person would be confirming something they cannot see.
		if !v.confirm && !v.updating && !v.loading {
			v.confirm = true
		}
		return *m, nil
	case "enter":
		if v.confirm && !v.updating {
			return m.datosEnter()
		}
	}
	return *m, nil
}

// datosEnter fires the confirmed download exactly once (S6): the input
// captured here travels with the injected call, and the answer reloads
// the status when it returns.
func (m *Model) datosEnter() (tea.Model, tea.Cmd) {
	v := &m.datos
	v.confirm, v.updating, v.err = false, true, nil
	m.seq++
	return *m, fetchDataUpdate(m.DataUpdate, m.seq)
}

// answerDatosStatus takes a status answer: one whose request identity
// the model no longer waits for is dropped untouched (S6), the rest is
// the snapshot the app reported or its typed failure (S5).
func (m *Model) answerDatosStatus(msg dataStatusMsg) {
	if msg.seq != m.seq {
		return // the view has already moved on
	}
	v := &m.datos
	v.loading = false
	if msg.err != nil {
		v.err, v.res = msg.err, nil
		return
	}
	v.err, v.res = nil, &msg.res
}

// answerDatosUpdate takes a download answer: dropped like the status
// when it is stale (the download of a view the person left draws
// nothing), and when it is fresh a failure shows itself typed — never
// a fake stamp — while a success reloads the status (S6).
func (m *Model) answerDatosUpdate(msg dataUpdateMsg) tea.Cmd {
	if msg.seq != m.seq {
		return nil // the view has already moved on
	}
	v := &m.datos
	v.updating = false
	// A failed download ends the wait as much as a good one: leaving `loading`
	// on would keep the view on `cargando…` forever and hide the typed error
	// the person needs to read (S6).
	v.loading = false
	if msg.err != nil {
		v.err = msg.err
		return nil
	}
	v.res = &msg.res
	return m.datosStatusReload()
}

// datosBody draws the view inside the frame: the usage line, the state
// line, the snapshot's own counts and the provenance (S1, S5). A
// terminal too short gives the usage line up first, like the other
// views give their decoration up (S4).
func datosBody(v datosView, inner, height int) []string {
	full := datosLines(v, inner, true)
	if height <= 0 || len(full) <= height {
		return full
	}
	compact := datosLines(v, inner, false)
	if len(compact) <= height {
		return compact
	}
	return cutTail(compact, height)
}

// datosLines is the view's body: with detail it carries the usage line;
// without it the decoration goes first and state, snapshot and
// provenance lead.
func datosLines(v datosView, inner int, detail bool) []string {
	body := []string{}
	if detail {
		body = append(body, wrapLines("u abre la confirmación de la descarga · enter la ejecuta · esc cancela o vuelve", 1, inner)...)
		body = append(body, "")
	}
	body = append(body, datosStateBlock(v, inner)...)
	body = append(body, datosResultBlock(v.res, inner)...)
	return body
}

// datosStateBlock is the line between the usage and the snapshot: the
// confirmation the person opened, descargando… while the download is in
// flight (S6), cargando… while the status is, and the typed failure of
// the last call otherwise (S5).
func datosStateBlock(v datosView, inner int) []string {
	switch {
	case v.confirm:
		// An opened confirmation wins over the wait: it is something the person
		// asked for and must be able to see and cancel.
		body := wrapLines("¿Descargar la instantánea de los datos ahora?", 1, inner)
		body[0] = styleView.Render(body[0])
		return append(body, wrapLines("enter confirma · esc cancela", 1, inner)...)
	case v.updating:
		return []string{ind(1) + styleDim.Render("descargando…")}
	case v.loading:
		return []string{ind(1) + styleDim.Render("cargando…")}
	case v.err != nil:
		return errorBlock(v.err, inner)
	}
	return nil
}

// datosResultBlock draws what internal/app answered (S1): the stamp
// with its age (P-06), what the snapshot holds per family, the last
// download's report, every warning verbatim beside its hint, and the
// provenance footer the app's sources demand. Without a result nothing
// is drawn — with no snapshot the view invents no date (S3, S6).
func datosResultBlock(res *app.DataResult, inner int) []string {
	if res == nil {
		return nil
	}
	body := append([]string{""},
		datosLabeled("Actualizada", stampPhrase(res), inner)...)
	body = append(body, datosLabeled("Contenido", heldPhrase(res), inner)...)
	body = append(body, datosLabeled("Última descarga", runPhrase(res), inner)...)
	for _, warning := range res.Warnings {
		body = append(body, warningLines(warning, inner)...)
	}
	body = append(body, provenanceLines(datosCitation(res), res.Stamp.Format("2006-01-02"), inner)...)
	return body
}

// datosCitation is the citation the snapshot's sources demand, the one
// provenance line the app carries for this answer.
func datosCitation(res *app.DataResult) []string {
	var out []string
	for _, source := range res.Sources {
		if source.Citation != "" {
			out = append(out, source.Citation)
		}
	}
	return out
}

// datosLabelWidth is the label column of the Datos block, as wide as
// its widest label: one measure, one source.
var datosLabelWidth = Width("Última descarga")

// datosLabeled renders one labelled line "label  value", wrapped with
// the continuation lines kept in line, with the label column of this
// view's own fields.
func datosLabeled(label, value string, inner int) []string {
	return wrapLines(pad(label, datosLabelWidth)+"  "+value, 1, inner)
}

// stampPhrase says when the snapshot was taken the way the data command
// of the readable CLI phrases it: "hoy a las 09:41 (30 nov 2026)",
// "ayer" the day after, "hace N días" beyond that, measured in Madrid
// civil days the app already counted. ARCH-01 keeps internal/cli out of
// reach of internal/tui, so the phrase is spelled beside its only TUI
// use rather than duplicated a third time through an import.
func stampPhrase(res *app.DataResult) string {
	clock := "a las " + output.FormatClockES(output.AsMadrid(res.Stamp))
	switch res.AgeDays {
	case 0:
		return "hoy " + clock + " (" + output.FormatStampES(res.Stamp) + ")"
	case 1:
		return "ayer " + clock + " (" + output.FormatStampES(res.Stamp) + ")"
	default:
		return "hace " + strconv.Itoa(res.AgeDays) + " días (" +
			output.FormatDateShortES(res.Stamp) + " " + clock + ")"
	}
}

// heldPhrase is what the snapshot holds now: one line per record
// family, the families the app counted.
func heldPhrase(res *app.DataResult) string {
	return esNumber(res.Units) + " unidades · " +
		esNumber(res.UGEPs) + " UGEP · " +
		esNumber(res.Services) + " servicios"
}

// runPhrase is what the last successful download did, the app's own
// report: the files it read, the records it dropped and the declared
// distributions no reader covers.
func runPhrase(res *app.DataResult) string {
	return fmt.Sprintf("%s distribuciones leídas · %s registros eliminados · %s declaradas sin lector",
		esNumber(res.Files), esNumber(res.Deleted), esNumber(res.DeclaredUnparsed))
}

// esNumber renders a count with the Spanish thousands separator, as the
// ordinary reading of a listing needs ("19.900"). Like the phrases
// above it lives here because ARCH-01 forbids the internal/cli import.
func esNumber(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}
	return esNumber(n/1000) + "." + fmt.Sprintf("%03d", n%1000)
}
