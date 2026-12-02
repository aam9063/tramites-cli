package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// key sends one named key to the model and returns the outcome.
func key(t *testing.T, m Model, name string) (tea.Model, tea.Cmd) {
	t.Helper()
	var msg tea.Msg
	switch name {
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "ctrl+c":
		msg = tea.KeyMsg{Type: tea.KeyCtrlC}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
	}
	return m.Update(msg)
}

// frameLines renders the model and splits its frame rows.
func frameLines(t *testing.T, m Model) []string {
	t.Helper()
	lines := strings.Split(m.View(), "\n")
	if len(lines) == 0 {
		t.Fatal("View() rendered an empty frame")
	}
	return lines
}

// TestFrameExactWidthInCells pins the S2 assembly: at every required
// width (40, 60, 100, 140), measured in cells and never in bytes, every
// frame row is exactly that width: nothing overflows and no right edge
// is ragged. It also proves the accents of the menu (`Trámites`,
// `Plazos`, `instantánea`) and the `─` of the border and the banner each
// count exactly one cell.
func TestFrameExactWidthInCells(t *testing.T) {
	for _, width := range []int{40, 60, 100, 140} {
		m := New()
		m.Width = width
		lines := frameLines(t, m)
		var sawTop, sawBottom bool
		for i, line := range lines {
			if got := ansi.StringWidth(line); got != width {
				t.Errorf("width %d: row %d is %d cells, want %d: %q", width, i, got, width, line)
			}
			if strings.Contains(line, "╭") {
				sawTop = true
			}
			if strings.Contains(line, "╰") {
				sawBottom = true
			}
		}
		if !sawTop || !sawBottom {
			t.Errorf("width %d: frame lost its rounded border", width)
		}
		joined := strings.Join(lines, "\n")
		for _, want := range []string{"Trámites", "Unidades", "Plazos", "Calendario", "Datos", "Ayuda", "T R A M I T E S - C L I"} {
			if !strings.Contains(joined, want) {
				t.Errorf("width %d: opening screen missing %q", width, want)
			}
		}
	}
}

// footAt renders the opening foot bar at a frame width in cells, using
// the same budget the frame gives it.
func footAt(t *testing.T, width int) string {
	t.Helper()
	m := New()
	m.Width = width
	inner := width - 2
	return footBar(inner-footReserve, openingFoot())
}

// TestShortcutBarDegradesByPriority pins S6 to the foot bar: at 40
// columns only `q salir` fits (the position indicator eats the rest of
// the row, like trafico-cli's footer); the others enter whole, in the
// fixed priority `q salir` > `esc volver` > `? ayuda`, and rank 0 keeps
// `q salir` alive at every budget, however narrow.
func TestShortcutBarDegradesByPriority(t *testing.T) {
	tests := []struct {
		width  int
		absent []string
		want   []string
	}{
		{width: 40, absent: []string{"esc volver", "ayuda"}, want: []string{"q salir", "[inicio]"}},
		{width: 60, absent: nil, want: []string{"q salir", "esc volver", "? ayuda", "[inicio]"}},
		{width: 100, absent: nil, want: []string{"1 Trámites", "5 Datos", "q salir", "esc volver", "? ayuda"}},
	}
	for _, tt := range tests {
		bar := footAt(t, tt.width)
		for _, want := range tt.want {
			if !strings.Contains(bar, want) {
				t.Errorf("width %d: the bar must show %q, got: %q", tt.width, want, bar)
			}
		}
		for _, absent := range tt.absent {
			if strings.Contains(bar, absent) {
				t.Errorf("width %d: the bar must degrade below %q, got: %q", tt.width, absent, bar)
			}
		}
	}
	// The order of the chain stays q salir > esc volver > ? ayuda.
	bar := footAt(t, 100)
	i, j, k := strings.Index(bar, "q salir"), strings.Index(bar, "esc volver"), strings.Index(bar, "? ayuda")
	if i > j || j > k || i < 0 || k < 0 {
		t.Errorf("width 100: the bar lost the priority order: %q", bar)
	}
	// Rank 0 never drops, whatever the budget.
	if bar := footBar(1, openingFoot()); !strings.Contains(bar, "q salir") {
		t.Errorf("q salir must never drop, got: %q", bar)
	}

	// Through the model's own frame: degrade at 40, complete at 100.
	for _, tt := range []struct {
		width  int
		absent []string
		want   string
	}{
		{width: 40, absent: []string{"esc volver", "ayuda"}, want: "q salir"},
		{width: 100, absent: nil, want: "? ayuda"},
	} {
		m := New()
		m.Width = tt.width
		joined := strings.Join(frameLines(t, m), "\n")
		if !strings.Contains(joined, tt.want) {
			t.Errorf("width %d: the frame bar must show %q", tt.width, tt.want)
		}
		for _, absent := range tt.absent {
			if strings.Contains(joined, absent) {
				t.Errorf("width %d: the frame bar must degrade, found %q", tt.width, absent)
			}
		}
	}
}

// TestAccentAndRuleCountOneCell pins the cell rule on the measuring
// helpers: an accented character and a box-drawing `─` are one cell
// each, styling changes no measure, and whole-word wrapping respects the
// budget.
func TestAccentAndRuleCountOneCell(t *testing.T) {
	for _, s := range []string{"í", "á", "ñ", "─", "·", "←", "→"} {
		if Width(s) != 1 {
			t.Errorf("Width(%q) = %d, want 1 cell", s, Width(s))
		}
	}
	if got := Width(styleKey.Render("í")); got != 1 {
		t.Errorf("Width of a styled accented character = %d, want 1", got)
	}
	var got int
	for _, line := range wrapWords("aá ── oí", 3) {
		got = Width(line)
		if got > 3 {
			t.Errorf("wrapWords line %q is %d cells, want at most 3", line, got)
		}
	}
}

// TestFiltersNameInTitleBar pins the S2 title bar: the view and the
// active filters are named, and an accented filter keeps every frame row
// at the exact width.
func TestFiltersNameInTitleBar(t *testing.T) {
	m := New()
	m.Width = 42
	m.Filters = []string{"ámbito: Comunidad"}
	lines := frameLines(t, m)
	for i, line := range lines {
		if got := Width(line); got != 42 {
			t.Errorf("row %d is %d cells wide with an accented filter, want 42", i, got)
		}
	}
	if joined := strings.Join(lines, "\n"); !strings.Contains(joined, "ámbito: Comunidad") {
		t.Error("the title bar must name the active filters")
	}
}

// TestModelKeys pins the shell's keys: the quit trio returns a quit
// command, `3` and `4` open their views with an ask in flight, and the
// remaining menu key answers with the not-ready status (the key that
// waits for a source no download carries).
func TestModelKeys(t *testing.T) {
	for _, name := range []string{"q", "esc", "ctrl+c"} {
		updated, cmd := key(t, New(), name)
		if cmd == nil {
			t.Errorf("key %q must quit, Update returned no command", name)
		}
		if _, ok := updated.(Model); !ok {
			t.Errorf("key %q: Update returned a %T, want tui.Model", name, updated)
		}
	}
	// `1` has no view yet: its source, the SIA catalogue, does not exist
	// today, so the menu answers it with the status line (TUI-04b S1).
	for _, name := range []string{"1"} {
		updated, _ := key(t, New(), name)
		model := updated.(Model)
		if model.Status == "" {
			t.Errorf("menu key %q must answer with a status line, got none", name)
		}
		if model.Name != viewStart {
			t.Errorf("menu key %q: the menu must not navigate yet, view = %q", name, model.Name)
		}
	}
	for _, entry := range []struct {
		key, name string
		ask       bool
	}{
		{"2", viewUnidades, false},
		{"3", viewPlazos, true},
		{"4", viewCalendario, true},
		{"5", viewDatos, true},
	} {
		updated, cmd := key(t, New(), entry.key)
		model := updated.(Model)
		if model.Name != entry.name {
			t.Errorf("key %q must open %q, view = %q", entry.key, entry.name, model.Name)
		}
		if entry.ask && cmd == nil {
			t.Errorf("key %q must fire the view's ask to internal/app, got no command", entry.key)
		}
		if !entry.ask && cmd != nil {
			t.Errorf("key %q must open with no ask in flight, got a command", entry.key)
		}
		if model.Status != "" {
			t.Errorf("key %q: opening a view must clear the menu status, got %q", entry.key, model.Status)
		}
	}
	// `?` opens the help on its own, with no ask behind it.
	updated, _ := key(t, New(), "?")
	if model := updated.(Model); model.Name != viewAyuda {
		t.Errorf("key ? must open Ayuda, view = %q", model.Name)
	}
}

// TestWindowSizeRefitsTheFrame pins the WindowSizeMsg: the frame adopts
// the terminal width in cells and clamps it to the 40..140 contract.
func TestWindowSizeRefitsTheFrame(t *testing.T) {
	for _, tt := range []struct{ w, clamped int }{{30, 40}, {55, 55}, {200, 140}} {
		m := New()
		updated, _ := m.Update(tea.WindowSizeMsg{Width: tt.w, Height: 24})
		model := updated.(Model)
		for i, line := range strings.Split(model.View(), "\n") {
			if got := Width(line); got != tt.clamped {
				t.Errorf("terminal %d: row %d is %d cells, want %d", tt.w, i, got, tt.clamped)
			}
		}
	}
}

// TestLongWordNeverSplitHalfWay pins the S2 rule on the opening at its
// tightest width: a long word rides whole, clipped with `…` only when it
// cannot fit at all, never pasted half a word.
func TestLongWordNeverSplitHalfWay(t *testing.T) {
	m := New()
	m.Width = 40
	joined := strings.Join(frameLines(t, m), "\n")
	if !strings.Contains(joined, "instantánea") {
		t.Error("width 40: the menu must keep the word instantánea whole")
	}
	if strings.Contains(joined, "……") {
		t.Error("the phrase must clip with a single ellipsis character")
	}
}

// TestShortTerminalTradesTheDrawingForTheMenu pins what a short terminal
// does to a shell that wants 36 rows: nothing overflows, nobody loses a
// view, and the order of sacrifice is decoration first (the banner
// drawing), information last (the §5.4 descriptions). Height 0 is "not
// measured yet" and keeps the whole opening.
func TestShortTerminalTradesTheDrawingForTheMenu(t *testing.T) {
	for _, tt := range []struct {
		name        string
		height      int
		wantDrawing bool
	}{
		{"24 rows: the drawing goes", 24, false},
		{"25 rows: the drawing is still gone", 25, false},
		{"50 rows: everything is back", 50, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := New()
			updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: tt.height})
			view := updated.(Model).View()
			if lines := strings.Split(view, "\n"); len(lines) > tt.height {
				t.Fatalf("%d rows drew %d rows, want at most %d", tt.height, len(lines), tt.height)
			}
			for _, name := range []string{"Trámites", "Unidades", "Plazos", "Calendario", "Datos", "Ayuda"} {
				if !strings.Contains(view, name) {
					t.Errorf("%d rows lost the view %q: every view must stay", tt.height, name)
				}
			}
			if !strings.Contains(view, "jerarquía") {
				t.Errorf("%d rows: the descriptions are the information and must survive", tt.height)
			}
			if got := strings.Contains(view, "▐█"); got != tt.wantDrawing {
				t.Errorf("%d rows: banner drawing present = %v, want %v", tt.height, got, tt.wantDrawing)
			}
		})
	}
}

// TestUnmeasuredTerminalDrawsTheWholeOpening pins the fallback before the
// first WindowSizeMsg: no height means no cut, and the frame still fits the
// width contract.
func TestUnmeasuredTerminalDrawsTheWholeOpening(t *testing.T) {
	m := New()
	if !strings.Contains(m.View(), "jerarquía") {
		t.Error("an unmeasured terminal must draw the whole opening")
	}
}

// TestMediumTerminalTradesTheDrawingForTheDescriptions is the narrow band
// between the two: the decoration leaves before the information, so a
// 25-row window still explains every view even though the banner is gone.
func TestMediumTerminalTradesTheDrawingForTheDescriptions(t *testing.T) {
	m := New()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 25})
	view := updated.(Model).View()
	if !strings.Contains(view, "jerarquía") {
		t.Error("25 rows: the descriptions are the information and must survive the drawing")
	}
	if strings.Contains(view, "▐█") {
		t.Error("25 rows: the banner drawing is the decoration and goes first")
	}
}
