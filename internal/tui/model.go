package tui

import (
	"io"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
)

// foot of the opening screen: the five views named the way the menu
// names them (no view is active yet, so none is bracketed) and the S6
// hint chain, ranked: `q salir` never drops, `esc volver` leaves before
// `? ayuda`.
func openingFoot() Foot {
	return Foot{
		Views: viewsFoot(),
		Hints: []Hint{
			{Shortcut: Shortcut{Key: "q", Label: "salir"}, Rank: 0},
			{Shortcut: Shortcut{Key: "esc", Label: "volver"}, Rank: 3},
			{Shortcut: Shortcut{Key: "?", Label: "ayuda"}, Rank: 9},
		},
	}
}

// viewsFoot names the five data views of §5.4 as the foot bar carries
// them; the two views of this delivery are on screen already, the other
// three arrive with TUI-04 and TUI-05.
func viewsFoot() []string {
	names := make([]string, 0, 5)
	for _, entry := range menu[:5] {
		names = append(names, entry.key+" "+entry.name)
	}
	return names
}

// viewStart names the opening screen in the title bar; every data view
// of this delivery names itself under viewPlazos, viewCalendario,
// viewDatos and viewAyuda.
const viewStart = "inicio"

// statusNotReady answers a menu key whose view the source cannot feed
// yet: Trámites waits for the SIA catalogue, which no download carries
// today (TUI-04b L1). The line speaks to the person in front of the
// terminal, so the ticket numbers stay here and out of it.
const statusNotReady = "esa vista todavía no está disponible"

// The five views this delivery line carves out (S1, S2): the units of
// DIR3, the deadline calculator, the year's calendar, the snapshot page
// and the help.
const (
	viewPlazos     = "Plazos"
	viewCalendario = "Calendario"
	viewUnidades   = "Unidades"
	viewDatos      = "Datos"
	viewAyuda      = "Ayuda"
)

// Model is the shell the views live in: width, the view named in
// the title bar, the filters it carries and the status line under the
// menu. No search and no calculation live here — the views fetch
// through internal/app with the calls injected below (S3, ARCH-01), so
// the tests substitute them and no test needs a terminal.
type Model struct {
	Width   int      // cells of the frame, clamped to 40..140
	Height  int      // rows of the terminal, kept for the views
	Name    string   // view named in the title bar
	Filters []string // active filters, shown after the view
	Status  string   // transient line under the menu

	// The use cases of internal/app the views consume, injected so
	// the tests replace them (S5, S6): New wires the real ones.
	Deadline    deadlineFn
	Calendar    calendarFn
	DataStatus  dataStatusFn
	DataUpdate  dataUpdateFn
	SearchUnits unitSearchFn
	Unit        unitDetailFn

	// The per-view state. Each view keeps its own loading and error
	// state (S5); the shell never computes a date of its own.
	plazos     plazosView
	calendario calendarView
	datos      datosView
	unidades   unidadesView

	// seq is the request identity of the async answers that carry no
	// other identity of their own (S6): the Datos view's status asks
	// and confirmed downloads are tagged with it, and the counter never
	// goes back, so an answer left in flight when a view reopened finds
	// a request the model no longer waits for and is never installed.
	seq int

	// The year the Calendario view opens on: the current one. The app
	// answers honestly when the transcribed calendars do not cover it
	// (S5), and the tests set it explicitly.
	year int
}

// New returns the model at its opening: the start menu, no filters and
// the real use cases of internal/app behind the two data views.
func New() Model {
	return Model{
		Width:       defaultOuter,
		Name:        viewStart,
		Deadline:    app.Deadline,
		Calendar:    app.Calendar,
		DataStatus:  app.DataStatus,
		DataUpdate:  app.DataUpdate,
		SearchUnits: app.SearchUnits,
		Unit:        app.Unit,
		year:        time.Now().Year(),
	}
}

// Init starts the program; the alt screen takes over the rendering.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update turns the terminal into the shell: resizing refits the frame to
// the cells reported, the menu keys open the two views this delivery
// brings and answer the others, the views own their keys while they are
// on screen (esc back to the menu, q and ctrl+c quit), and every answer
// of internal/app flows in as its own message (S1, S5).
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
		return m, nil
	case deadlineMsg:
		return m, m.answerDeadline(msg)
	case monthMsg:
		m.answerMonth(msg)
		return m, nil
	case yearMsg:
		m.answerYear(msg)
		return m, nil
	case dataStatusMsg:
		m.answerDatosStatus(msg)
		return m, nil
	case dataUpdateMsg:
		return m, m.answerDatosUpdate(msg)
	case unitSearchMsg:
		m.answerUnidadesSearch(msg)
		return m, nil
	case unitDetailMsg:
		m.answerUnidadesDetail(msg)
		return m, nil
	case tea.KeyMsg:
		switch m.Name {
		case viewPlazos:
			return m.updatePlazos(msg)
		case viewCalendario:
			return m.updateCalendario(msg)
		case viewDatos:
			return m.updateDatos(msg)
		case viewUnidades:
			return m.updateUnidades(msg)
		case viewAyuda:
			return m.updateAyuda(msg)
		}
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "3":
			cmd := m.openPlazos()
			return m, cmd
		case "4":
			cmd := m.openCalendario()
			return m, cmd
		case "5":
			cmd := m.openDatos()
			return m, cmd
		case "2":
			cmd := m.openUnidades()
			return m, cmd
		case "?":
			cmd := m.openAyuda()
			return m, cmd
		case "1":
			m.Status = statusNotReady
			return m, nil
		}
	}
	return m, nil
}

// View draws one frame: the view named in the title bar inside (the
// start menu, Plazos or Calendario), the active filters, and the
// shortcut bar degrading by priority at the foot with the current view
// bracketed.
func (m Model) View() string {
	inner := contentWidth(m.Width)
	var body []string
	switch m.Name {
	case viewPlazos:
		body = plazosBody(m.plazos, inner, bodyRows(m.Height))
	case viewCalendario:
		body = calendarioBody(m.calendario, m.year, inner, bodyRows(m.Height))
	case viewDatos:
		body = datosBody(m.datos, inner, bodyRows(m.Height))
	case viewUnidades:
		body = unidadesBody(m.unidades, inner, bodyRows(m.Height))
	case viewAyuda:
		body = ayudaBody(inner, bodyRows(m.Height))
	default:
		body = startMenuBody(m.Status, inner, bodyRows(m.Height))
	}
	return Frame(m.Width, m.Name, m.Filters, body, viewFoot(m))
}

// viewFoot is the foot bar of a view: the same ranked hint chain as the
// opening, with the view on screen bracketed. The opening names itself
// `[inicio]`, so an empty current view keeps that behaviour.
func viewFoot(m Model) Foot {
	foot := openingFoot()
	for _, entry := range menu {
		if entry.name == m.Name {
			foot.Current = entry.key + " " + entry.name
			break
		}
	}
	return foot
}

// Run opens the program on the streams cmd/tramites gives it (already
// checked to be a terminal): stdin feeds the keys, stdout carries the
// frames, the alt screen restores the terminal on the way out. It owns
// no other exit path: a nil result is a normal quit, code 0.
func Run(in io.Reader, out io.Writer) error {
	program := tea.NewProgram(New(),
		tea.WithAltScreen(),
		tea.WithInput(in),
		tea.WithOutput(out),
	)
	_, err := program.Run()
	return err
}
