package tui

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
)

// The two views without a terminal (S4): the keys and the focus order,
// the cycles of unidad and ámbito, a computation through the injected
// app calls — result, calendar_missing and invalid input — the month
// and year navigation, and the width of every screen in cells.

// press sends one named key to the model, the special ones included.
func press(t *testing.T, mtea tea.Model, name string) (tea.Model, tea.Cmd) {
	t.Helper()
	var msg tea.Msg
	switch name {
	case "space":
		msg = tea.KeyMsg{Type: tea.KeySpace}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "backspace":
		msg = tea.KeyMsg{Type: tea.KeyBackspace}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
	}
	return mtea.Update(msg)
}

// runCmd executes a command the model returned and feeds its message
// back in, the way bubbletea runs it.
func runCmd(t *testing.T, mtea tea.Model, cmd tea.Cmd) tea.Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command to run, got none")
	}
	updated, _ := mtea.Update(cmd())
	return updated
}

// countDeadline counts the Deadline calls its stub receives and answers
// with the result built from fn.
type countDeadline struct {
	calls int
	fn    func(app.DeadlineInput) app.DeadlineResult
	err   error
}

func (c *countDeadline) stub(in app.DeadlineInput) (app.DeadlineResult, error) {
	c.calls++
	if c.err != nil {
		return app.DeadlineResult{}, c.err
	}
	return c.fn(in), nil
}

// twoSkippedDays is a computed run with the shape the view has to show:
// a rule, a start, two skipped days with their motive and provenance,
// and the deadline.
func twoSkippedDays(in app.DeadlineInput) app.DeadlineResult {
	return app.DeadlineResult{
		Status:      "computed",
		Rule:        "Diez días hábiles.",
		Articles:    []string{"30.2", "30.3"},
		Input:       in,
		From:        time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		StartsOn:    time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		Deadline:    time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC),
		HasDeadline: true,
		Skipped: []app.SkippedRow{
			{
				Date:   time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
				Motive: "weekend",
				Reason: "Fin de semana",
				Scope:  "Estado",
				Source: "Resolución de 4 de noviembre de 2025",
			},
			{
				Date:   time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC),
				Motive: "holiday",
				Reason: "Reyes",
				Scope:  "Comunidad",
				Source: "BOE-A-2025-9999",
			},
		},
		DataAsOf:         "2026-11-04",
		AttributionLines: []string{"Fuente oficial de los calendarios."},
	}
}

// countCalendar counts the Calendar calls its stub receives and answers
// with fn or err.
type countCalendar struct {
	calls int
	fn    func(app.CalendarInput) app.CalendarResult
	err   error
}

func (c *countCalendar) stub(in app.CalendarInput) (app.CalendarResult, error) {
	c.calls++
	if c.err != nil {
		return app.CalendarResult{}, c.err
	}
	return c.fn(in), nil
}

// stubYear is a year listing with a weekend day and a declared one in
// the asked month's neighbourhood.
func stubYear(year int, scope string) app.CalendarResult {
	res := app.CalendarResult{
		Year:             year,
		Scopes:           []string{scope},
		DataAsOf:         "2026-11-04",
		AttributionLines: []string{"Fuente oficial de los calendarios."},
		WeeklyTokens:     []string{"saturday", "sunday"},
	}
	for _, d := range []struct {
		day    int
		motive string
		reason string
	}{
		{6, "holiday", "Reyes"},
		{3, "weekend", "Fin de semana"},
	} {
		res.Rows = append(res.Rows, app.SkippedRow{
			Date:   time.Date(year, time.February, d.day, 0, 0, 0, 0, time.UTC),
			Motive: d.motive,
			Reason: d.reason,
			Scope:  "Estado",
			Source: "Resolución de 4 de noviembre de 2025",
		})
	}
	return res
}

// yearStub adapts stubYear to the shape the injected Calendar call
// carries.
func yearStub(in app.CalendarInput) app.CalendarResult {
	return stubYear(in.Year, in.Scopes[0])
}

// openPlazosWithStub opens the Plazos view on a model whose app calls
// are the stubs, and runs the view's month ask the way bubbletea would.
func openPlazosWithStub(t *testing.T, d *countDeadline, c *countCalendar) (tea.Model, Model) {
	t.Helper()
	m := New()
	if d != nil {
		m.Deadline = d.stub
	}
	if c != nil {
		m.Calendar = c.stub
	}
	updated, cmd := press(t, m, "3")
	updated = runCmd(t, updated, cmd)
	return updated, updated.(Model)
}

// startPlazosOn points the Plazos view's grid at the month named, as a
// user reaches one walking with the arrows.
func startPlazosOn(model Model, year int, month time.Month) Model {
	model.plazos.monthYear = year
	model.plazos.month = month
	return model
}

// openCalendarioWithStub is the same for the Calendario view.
func openCalendarioWithStub(t *testing.T, c *countCalendar) (tea.Model, Model) {
	t.Helper()
	m := New()
	m.year = 2026
	if c != nil {
		m.Calendar = c.stub
	}
	updated, cmd := press(t, m, "4")
	updated = runCmd(t, updated, cmd)
	return updated, updated.(Model)
}

// ansiStrip removes the colour escapes of a rendered frame, so the
// text the tests look for is the words and not the styling between
// them.
var ansiStrip = regexp.MustCompile("\x1b\\[[0-9;]*m")

// viewJoined renders the model's frame as one plain string, for the
// text the tests look inside.
func viewJoined(t *testing.T, mtea tea.Model) string {
	t.Helper()
	return ansiStrip.ReplaceAllString(mtea.(Model).View(), "")
}

func TestOpenViewsAndBack(t *testing.T) {
	d := &countDeadline{fn: twoSkippedDays}
	c := &countCalendar{fn: yearStub}
	mtea, _ := openPlazosWithStub(t, d, c)
	model := mtea.(Model)
	if model.Name != viewPlazos {
		t.Fatalf("`3 must open Plazos, view = %q", model.Name)
	}
	if c.calls != 1 {
		t.Errorf("opening Plazos must ask the month calendar once, got %d", c.calls)
	}
	if model.plazos.fields[2] != "business_days" || model.plazos.fields[3] != "state" {
		t.Errorf("the cycle fields must open at their first values, got %q and %q",
			model.plazos.fields[2], model.plazos.fields[3])
	}
	// esc returns to the menu without a new ask.
	updated, cmd := press(t, model, "esc")
	if cmd != nil {
		t.Error("esc back to the menu must ask nothing")
	}
	if back := updated.(Model); back.Name != viewStart {
		t.Errorf("esc must return to the start menu, view = %q", back.Name)
	}
	// And `4` opens the Calendario view with its own ask in flight.
	updated, cmd = press(t, updated, "4")
	if cmd == nil {
		t.Fatal("`4 must fire the Calendario ask")
	}
	updated = runCmd(t, updated, cmd)
	if view := updated.(Model); view.Name != viewCalendario {
		t.Errorf("`4 must open Calendario, view = %q", view.Name)
	}
}

func TestNotReadyKeysStillAnswer(t *testing.T) {
	for _, name := range []string{"1", "2", "5", "?"} {
		updated, _ := key(t, New(), name)
		model := updated.(Model)
		if model.Status != statusNotReady {
			t.Errorf("key %q must answer %q, got %q", name, statusNotReady, model.Status)
		}
	}
}

func TestFocusOrderAndVisibility(t *testing.T) {
	_, model := openPlazosWithStub(t, &countDeadline{fn: twoSkippedDays}, &countCalendar{fn: yearStub})
	if model.plazos.focus != 0 {
		t.Fatalf("the form opens on the first field, got %d", model.plazos.focus)
	}
	for _, w := range []int{1, 2, 3, 0, 1} {
		updated, _ := press(t, model, "tab")
		model = updated.(Model)
		if model.plazos.focus != w {
			t.Errorf("tab moved the focus to %d, want %d", model.plazos.focus, w)
		}
	}
	// shift+tab walks back.
	updated, _ := press(t, model, "shift+tab")
	model = updated.(Model)
	if model.plazos.focus != 0 {
		t.Errorf("shift+tab must walk back, got %d", model.plazos.focus)
	}
	// The focused field is visible in the drawing: the cursor sits on the
	// typed fields and the marker on every focused row.
	updated, _ = press(t, model, "tab") // cantidad
	if got := viewJoined(t, updated); !strings.Contains(got, "> ") {
		t.Error("the focused field must be visible in the drawing")
	}
}

func TestCyclesOfUnitAndScope(t *testing.T) {
	mtea, _ := openPlazosWithStub(t, &countDeadline{fn: twoSkippedDays}, &countCalendar{fn: yearStub})
	model := mtea.(Model)
	// Focus unidad (two tabs from fecha).
	for i := 0; i < 2; i++ {
		updated, _ := press(t, model, "tab")
		model = updated.(Model)
	}
	want := []string{"calendar_days", "months", "years", "business_days"}
	for _, w := range want {
		updated, _ := press(t, model, "space")
		model = updated.(Model)
		if got := model.plazos.fields[2]; got != w {
			t.Errorf("unidad cycled to %q, want %q", got, w)
		}
	}
	// Focus ámbito.
	updated, _ := press(t, model, "tab")
	model = updated.(Model)
	scopes := &countCalendar{fn: yearStub}
	model.Calendar = scopes.stub
	wantScopes := []string{"region:AN", "region:AR", "region:AS", "state"}
	for _, w := range wantScopes {
		updated, cmd := press(t, model, "space")
		model = updated.(Model)
		if got := model.plazos.fields[3]; got != w {
			t.Errorf("ámbito cycled to %q, want %q", got, w)
		}
		// A cycled ámbito re-asks the month calendar for the new territory.
		if cmd == nil {
			t.Errorf("cycling the ámbito must re-ask the month calendar")
		}
		updated = runCmd(t, model, cmd)
		model = updated.(Model)
	}
}

func TestInvalidInputNeverCallsTheApp(t *testing.T) {
	d := &countDeadline{fn: twoSkippedDays}
	_, model := openPlazosWithStub(t, d, &countCalendar{fn: yearStub})
	// A fecha without its shape.
	model.plazos.fields[0] = "2026-2"
	updated, cmd := press(t, model, "enter")
	if cmd != nil {
		t.Error("an invalid fecha must not call the app")
	}
	if d.calls != 0 {
		t.Errorf("an invalid fecha must call the app 0 times, got %d", d.calls)
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "AAAA-MM-DD") {
		t.Error("the view must say what the fecha is missing")
	}
	// A cantidad under 1.
	model = updated.(Model)
	model.plazos.fields[0] = "2026-01-05"
	updated, cmd = press(t, model, "enter")
	if cmd != nil || d.calls != 0 {
		t.Error("a cantidad under 1 must not call the app")
	}
	if view := viewJoined(t, updated); !strings.Contains(view, "1 o más") {
		t.Error("the view must say what the cantidad is missing")
	}
}

func TestComputationShowsTheAppAnswer(t *testing.T) {
	d := &countDeadline{fn: twoSkippedDays}
	mtea, _ := openPlazosWithStub(t, d, &countCalendar{fn: yearStub})
	model := mtea.(Model)
	model.plazos.fields[0] = "2026-01-02"
	model.plazos.fields[1] = "10"
	updated, cmd := press(t, model, "enter")
	view := viewJoined(t, updated)
	if !strings.Contains(view, "cargando…") {
		t.Error("while the call is in flight the view must show cargando…")
	}
	updated = runCmd(t, updated, cmd)
	view = viewJoined(t, updated)
	if d.calls != 1 {
		t.Errorf("enter must compute once, got %d calls", d.calls)
	}
	for _, want := range []string{
		"Diez días hábiles.",
		"5 ene 2026", // the counted start, from the result
		"lunes 12 de enero de 2026",
		"Fin de semana",
		"weekend",
		"Resolución de 4 de noviembre", // the provenance the row carried
		"Reyes",
		"holiday",
		"BOE-A-2025-9999",
		"Orientativo. Manda lo que diga la notificación y el órgano.",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the view lost the app's own %q", want)
		}
	}
}

func TestCalendarMissingNeverInventsADate(t *testing.T) {
	d := &countDeadline{err: errs.CalendarMissing(
		"no non-working-day calendar is transcribed for 2031 in state",
		"The result is never guessed: no deadline is computed without the official calendar.")}
	mtea, _ := openPlazosWithStub(t, d, &countCalendar{fn: yearStub})
	model := mtea.(Model)
	model.plazos.fields[0] = "2031-01-05"
	model.plazos.fields[1] = "10"
	updated, cmd := press(t, model, "enter")
	updated = runCmd(t, updated, cmd)
	// At 140 columns the hint fits one line, so the verbatim text of the
	// typed failure can be asserted as written.
	missing := updated.(Model)
	missing.Width = 140
	view := viewJoined(t, missing)
	for _, want := range []string{
		"no non-working-day calendar is transcribed for 2031 in state",
		"The result is never guessed: no deadline is computed without the official calendar.",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the calendar_missing state lost its own text %q", want)
		}
	}
	for _, day := range []string{"lunes 12 de enero", "vence"} {
		if strings.Contains(view, day) {
			t.Errorf("the failure state must not show a deadline, found %q", day)
		}
	}
}

func TestMonthNavigationDoesNotRecompute(t *testing.T) {
	d := &countDeadline{fn: twoSkippedDays}
	c := &countCalendar{fn: yearStub}
	mtea, _ := openPlazosWithStub(t, d, c)
	model := startPlazosOn(mtea.(Model), 2026, time.November)
	if d.calls != 0 {
		t.Fatalf("no deadline may be computed on opening, got %d calls", d.calls)
	}
	// left moves within the loaded year: no new ask, no recompute.
	updated, cmd := press(t, model, "left")
	if cmd != nil {
		t.Error("moving within the loaded year must ask nothing")
	}
	model = updated.(Model)
	if model.plazos.month != time.October || model.plazos.monthYear != 2026 {
		t.Errorf("left must move to October 2026, got %s %d", model.plazos.month, model.plazos.monthYear)
	}
	if d.calls != 0 {
		t.Error("moving the month must not recompute the deadline")
	}
	// right twice brings December back, still without an ask; a third
	// right crosses into January 2027, and the grid asks for the year
	// it does not have yet.
	updated, cmd = press(t, model, "right")
	if cmd != nil {
		t.Error("moving within the loaded year must ask nothing")
	}
	updated, cmd = press(t, updated, "right")
	if cmd != nil {
		t.Error("moving within the loaded year must ask nothing")
	}
	updated, cmd = press(t, updated, "right")
	if cmd == nil {
		t.Fatal("crossing a year must ask the calendar for the new one")
	}
	updated = runCmd(t, updated, cmd)
	model = updated.(Model)
	if model.plazos.month != time.January || model.plazos.monthYear != 2027 {
		t.Errorf("right must land on January 2027, got %s %d", model.plazos.month, model.plazos.monthYear)
	}
	if d.calls != 0 {
		t.Error("moving the month must never touch the computed deadline")
	}
}

func TestStaleMonthAnswerIsDropped(t *testing.T) {
	c := &countCalendar{fn: yearStub}
	_, model := openCalendarioWithStub(t, c)
	if c.calls != 1 {
		t.Fatalf("the Calendario view must ask once on opening, got %d", c.calls)
	}
	updated, cmd := press(t, model, "right")
	if cmd == nil {
		t.Fatal("a year change must ask for the new year")
	}
	// The stale answer (2026) arrives after the view moved to 2027.
	updated, _ = updated.Update(yearMsg{year: 2026, scope: "state",
		res: stubYear(2026, "state")})
	if view := viewJoined(t, updated); !strings.Contains(view, "cargando…") {
		t.Error("a stale year answer must be dropped: the view is still cargando…")
	}
	updated = runCmd(t, updated, cmd)
	if view := viewJoined(t, updated); strings.Contains(view, "cargando…") || !strings.Contains(view, "año 2027") {
		t.Error("the fresh answer for 2027 must be the one the view shows")
	}
}

func TestCalendarioKeys(t *testing.T) {
	c := &countCalendar{fn: yearStub}
	mtea, _ := openCalendarioWithStub(t, c)
	model := mtea.(Model)
	// Year navigation with the arrows, each one re-asking.
	updated, cmd := press(t, model, "right")
	updated = runCmd(t, updated, cmd)
	if view := updated.(Model); view.year != 2027 {
		t.Errorf("`right must move to 2027, got %d", view.year)
	}
	// The digits name a year and enter reloads.
	updated, _ = press(t, updated, "2")
	updated, _ = press(t, updated, "0")
	updated, _ = press(t, updated, "2")
	updated, _ = press(t, updated, "7")
	model = updated.(Model)
	if model.calendario.buffer != "2027" {
		t.Fatalf("the digits must build a year, buffer = %q", model.calendario.buffer)
	}
	updated, cmd = press(t, model, "enter")
	if cmd == nil {
		t.Fatal("enter must reload")
	}
	updated = runCmd(t, updated, cmd)
	// The listing shows the months grouped with their days and motives,
	// and the provenance line the app returned.
	view := viewJoined(t, updated)
	for _, want := range []string{
		"Febrero 2027",
		"Reyes",
		"holiday",
		"Fin de semana: 3",
		"Fuente oficial de los calendarios.",
		"datos al 2026-11-04",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("the year listing lost %q", want)
		}
	}
	// space cycles the ámbito and re-asks.
	updated, cmd = press(t, updated, "space")
	if cmd == nil {
		t.Fatal("cycling the ámbito must re-ask the year")
	}
	updated = runCmd(t, updated, cmd)
	if view := updated.(Model).View(); !strings.Contains(view, "ámbito region:AN") {
		t.Error("space must cycle the ámbito")
	}
}

func TestEveryScreenWidthInCells(t *testing.T) {
	type state struct {
		name string
		as   func(t *testing.T) tea.Model
	}
	d := &countDeadline{fn: twoSkippedDays}
	c := &countCalendar{fn: yearStub}

	plazosComputed := func(t *testing.T) tea.Model {
		mtea, _ := openPlazosWithStub(t, d, c)
		model := mtea.(Model)
		model.plazos.fields[0] = "2026-01-02"
		model.plazos.fields[1] = "10"
		updated, cmd := press(t, model, "enter")
		updated = runCmd(t, updated, cmd)
		return updated
	}
	plazosFailure := func(t *testing.T) tea.Model {
		missing := &countDeadline{err: errs.CalendarMissing(
			"no non-working-day calendar is transcribed for 2031 in state",
			"The result is never guessed: no deadline is computed without the official calendar.")}
		mtea, _ := openPlazosWithStub(t, missing, c)
		model := mtea.(Model)
		model.plazos.fields[0] = "2031-01-05"
		model.plazos.fields[1] = "10"
		updated, cmd := press(t, model, "enter")
		return runCmd(t, updated, cmd)
	}
	calendarioResult := func(t *testing.T) tea.Model {
		mtea, _ := openCalendarioWithStub(t, c)
		return mtea
	}
	calendarioFailure := func(t *testing.T) tea.Model {
		missing := &countCalendar{err: errs.CalendarMissing(
			"no non-working-day calendar is transcribed for 1999 in state",
			"Days are listed only where a calendar is transcribed.")}
		m := New()
		m.Calendar = missing.stub
		m.year = 1999
		updated, cmd := press(t, m, "4")
		return runCmd(t, updated, cmd)
	}

	states := []state{
		{"inicio", func(t *testing.T) tea.Model { return New() }},
		{"plazos vacía", func(t *testing.T) tea.Model {
			mtea, _ := openPlazosWithStub(t, d, c)
			return mtea
		}},
		{"plazos cargando", func(t *testing.T) tea.Model {
			m := New()
			m.Deadline = d.stub
			m.Calendar = c.stub
			updated, _ := press(t, m, "3")
			return updated
		}},
		{"plazos resultado", plazosComputed},
		{"plazos calendar_missing", plazosFailure},
		{"calendario resultado", calendarioResult},
		{"calendario calendar_missing", calendarioFailure},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			for _, width := range []int{40, 60, 100, 140} {
				m := st.as(t).(Model)
				m.Height = 60 // a tall terminal: the body draws whole
				m.Width = width
				for i, line := range strings.Split(m.View(), "\n") {
					if got := Width(line); got != width {
						t.Errorf("width %d: row %d is %d cells, want %d: %q",
							width, i, got, width, line)
					}
				}
			}
			// And the same screens keep the width at 60, the narrow
			// threshold of the legible layout.
			m := st.as(t).(Model)
			m.Height = 60
			m.Width = 60
			for i, line := range strings.Split(m.View(), "\n") {
				if got := Width(line); got != 60 {
					t.Errorf("width 60: row %d is %d cells, want 60: %q", i, got, line)
				}
			}
		})
	}
}

func TestShortTerminalDropsTheDetailFirst(t *testing.T) {
	// The two views keep the form and the answer on a short terminal,
	// giving the grid's decoration up before the information, and never
	// overflowing the frame. The heights below 7 rows cannot hold even
	// the frame's chrome, and the shell keeps its unmeasured behaviour
	// there.
	d := &countDeadline{fn: twoSkippedDays}
	c := &countCalendar{fn: yearStub}
	plazosFull, _ := openPlazosWithStub(t, d, c)
	cutSeen := false
	for height := 60; height >= 7; height-- {
		model := plazosFull.(Model)
		model.Height = height
		view := viewJoined(t, model)
		lines := strings.Split(view, "\n")
		if len(lines) > height {
			t.Fatalf("height %d: the view drew %d rows", height, len(lines))
		}
		if !strings.Contains(view, "fecha") && height >= 9 {
			t.Errorf("height %d: the form is the information and must survive", height)
		}
		if strings.Contains(view, "…") && len(lines) == height {
			cutSeen = true
		}
	}
	if !cutSeen {
		t.Error("the height walk never reached the cut drawing")
	}
}

func TestCyclesValuesAreTheContract(t *testing.T) {
	// The cycle values are exactly the ones §5.4 names, in order.
	if got := strings.Join(unitCycle, " "); got != "business_days calendar_days months years" {
		t.Errorf("the unidad cycle changed: %q", got)
	}
	if got := strings.Join(scopeCycle, " "); got != "state region:AN region:AR region:AS" {
		t.Errorf("the ámbito cycle changed: %q", got)
	}
}

func TestTypedErrorFallsBackToItsOwnText(t *testing.T) {
	// A failure that is not the app's typed error still renders its own
	// message, never a deadline.
	m := New()
	m.year = 2026
	boom := errors.New("boom")
	m.Deadline = func(app.DeadlineInput) (app.DeadlineResult, error) { return app.DeadlineResult{}, boom }
	m.Calendar = (&countCalendar{err: boom}).stub
	updated, cmd := press(t, m, "4")
	updated = runCmd(t, updated, cmd)
	if view := ansiStrip.ReplaceAllString(updated.(Model).View(), ""); !strings.Contains(view, "boom") {
		t.Error("a non-typed failure must still state itself")
	}
}

// TestResultHidesTheStatusToken pins that the internal status never reaches
// the screen: the readable CLI does not print "computed" either, and a wire
// token is not a sentence for a person.
func TestResultHidesTheStatusToken(t *testing.T) {
	d := &countDeadline{fn: twoSkippedDays}
	mtea, _ := openPlazosWithStub(t, d, &countCalendar{fn: yearStub})
	model := mtea.(Model)
	model.plazos.fields[0] = "2026-01-02"
	model.plazos.fields[1] = "10"
	updated, cmd := press(t, model, "enter")
	updated = runCmd(t, updated, cmd)
	if view := viewJoined(t, updated); strings.Contains(view, "computed") {
		t.Error("the view leaked the internal status token as a line of its own")
	}
}

// TestGridFollowsTheComputation pins that after a calculation the month on
// screen is the one the count starts in, not the month of the wall clock: the
// calendar of a deadline is the deadline's, and computing must not leave the
// person looking at December while the answer says January.
func TestGridFollowsTheComputation(t *testing.T) {
	d := &countDeadline{fn: twoSkippedDays}
	c := &countCalendar{fn: yearStub}
	mtea, _ := openPlazosWithStub(t, d, c)
	model := mtea.(Model)
	model.plazos.fields[0] = "2026-01-02"
	model.plazos.fields[1] = "10"
	model.plazos.month, model.plazos.monthYear = time.December, 2026

	updated, cmd := press(t, model, "enter")
	if cmd == nil {
		t.Fatal("enter must ask internal/app for the deadline")
	}
	// The year's data already covers every month of it, so following the count
	// asks for nothing new; what must move is the month the grid is looking at.
	updated, _ = updated.Update(cmd())

	view := viewJoined(t, updated)
	if !strings.Contains(view, "Enero 2026") {
		t.Errorf("the grid did not follow the count into enero 2026:\n%s", view)
	}
	if d.calls != 1 {
		t.Errorf("deadline calls = %d, want 1", d.calls)
	}
}
