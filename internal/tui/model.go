package tui

import (
	"io"

	"github.com/charmbracelet/bubbletea"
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
// them; navigation arrives with TUI-03..TUI-05.
func viewsFoot() []string {
	names := make([]string, 0, 5)
	for _, entry := range menu[:5] {
		names = append(names, entry.key+" "+entry.name)
	}
	return names
}

// viewStart names the opening screen in the title bar; the data views
// add their names on arrival (TUI-03..TUI-05).
const viewStart = "inicio"

// statusNotReady answers a menu key for now: the views are TUI-03 to
// TUI-05 and this delivery is the shell. The line speaks to the person in
// front of the terminal, so the ticket numbers stay here and out of it.
const statusNotReady = "esa vista todavía no está disponible"

// Model is the shell the views will inherit: width, the view named in
// the title bar, the filters it carries and the status line under the
// menu. No search and no calculation live here — every data view will
// fetch through internal/app (S4, ARCH-01).
type Model struct {
	Width   int      // cells of the frame, clamped to 40..140
	Height  int      // rows of the terminal, kept for the views
	Name    string   // view named in the title bar
	Filters []string // active filters, shown after the view
	Status  string   // transient line under the menu
}

// New returns the model at its opening: the start menu and no filters.
func New() Model {
	return Model{Width: defaultOuter, Name: viewStart}
}

// Init starts the program; the alt screen takes over the rendering.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update turns the terminal keys into the shell's two behaviours so far:
// resizing refits the frame to the cells reported, `q`, `esc` and `ctrl+c`
// quit cleanly, and the menu keys say the view is not ready yet.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "1", "2", "3", "4", "5", "?":
			m.Status = statusNotReady
			return m, nil
		}
	}
	return m, nil
}

// View draws one frame: start menu inside, title bar naming the view and
// the active filters, shortcut bar degrading by priority at the foot.
func (m Model) View() string {
	body := startMenuBody(m.Status, contentWidth(m.Width), bodyRows(m.Height))
	return Frame(m.Width, m.Name, m.Filters, body, openingFoot())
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
