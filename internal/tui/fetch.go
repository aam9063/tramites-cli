package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
)

// The async boundary of the two data views: every call to internal/app
// goes through a command the model fires and comes back as a message the
// model answers (S5). The calls themselves are fields of the model, so
// the tests substitute them and no test needs a terminal (ARCH-01).

// dataStatusFn and dataUpdateFn are the shapes of the two use cases the
// Datos view consumes, injected so the tests substitute them and the
// download is never the real one in a test (S6). The fetch builders of
// the Plazos and Calendario views name their own types below.
type (
	deadlineFn   func(app.DeadlineInput) (app.DeadlineResult, error)
	calendarFn   func(app.CalendarInput) (app.CalendarResult, error)
	dataStatusFn func(app.DataStatusInput) (app.DataResult, error)
	dataUpdateFn func(app.DataUpdateInput) (app.DataResult, error)
	// The two calls of the Unidades view (TUI-04b): the name search runs
	// app.SearchUnits, the identifier lookup runs app.Unit.
	unitSearchFn func(query string, limit int) ([]app.UnitRef, error)
	unitDetailFn func(app.UnitInput) (app.UnitResult, error)
)

// deadlineMsg carries the answer of a Deadline call: the token of the
// request it answers, beside the result with the engine's whole
// explanation, or the typed failure of internal/app. The token is the
// monthMsg twin: a stale answer for a request the view has already left
// is dropped, never installed.
type deadlineMsg struct {
	token deadlineToken
	res   app.DeadlineResult
	err   error
}

// monthMsg is the year of calendars the Plazos view asked for to draw
// the month it is looking at; the pair names the request, so a stale
// answer for a month or scope the view has already left is dropped.
type monthMsg struct {
	year  int
	scope string
	res   app.CalendarResult
	err   error
}

// yearMsg is the same answer for the Calendario view's whole-year page.
type yearMsg struct {
	year  int
	scope string
	res   app.CalendarResult
	err   error
}

// dataStatusMsg is the snapshot status the Datos view asked for (T1).
// The seq it carries is the request identity: a stale answer for a
// request the model has already left is dropped, never installed.
type dataStatusMsg struct {
	seq int
	res app.DataResult
	err error
}

// dataUpdateMsg is the answer of one download the person confirmed
// (S6). It carries the same request identity as the status, so a
// download left in flight when the view reopened is dropped by the
// same rule.
type dataUpdateMsg struct {
	seq int
	res app.DataResult
	err error
}

// unitSearchMsg is one name search the Unidades view asked for (TUI-04b).
// The seq it carries is the request identity: a stale answer for a view
// the person has already left is dropped, never installed.
type unitSearchMsg struct {
	seq  int
	refs []app.UnitRef
	err  error
}

// unitDetailMsg is one unit answer the Unidades view asked for with the
// hierarchy, tagged with the same request identity.
type unitDetailMsg struct {
	seq int
	res app.UnitResult
	err error
}

// fetchDeadline runs the injected Deadline call and hands the answer
// back as a message tagged with the token of the request it answers.
func fetchDeadline(fn deadlineFn, in app.DeadlineInput, token deadlineToken) tea.Cmd {
	return func() tea.Msg {
		res, err := fn(in)
		return deadlineMsg{token: token, res: res, err: err}
	}
}

// fetchMonth runs the injected Calendar call for one year and territory
// and hands the answer back as a message the Plazos view answers.
func fetchMonth(fn calendarFn, year int, scope string) tea.Cmd {
	return func() tea.Msg {
		res, err := fn(app.CalendarInput{Year: year, Scopes: []string{scope}})
		return monthMsg{year: year, scope: scope, res: res, err: err}
	}
}

// fetchYear is the same call for the Calendario view.
func fetchYear(fn calendarFn, year int, scope string) tea.Cmd {
	return func() tea.Msg {
		res, err := fn(app.CalendarInput{Year: year, Scopes: []string{scope}})
		return yearMsg{year: year, scope: scope, res: res, err: err}
	}
}

// fetchDataStatus asks the snapshot status for the Datos view and hands
// the answer back tagged with the request identity of the ask (T1).
func fetchDataStatus(fn dataStatusFn, seq int) tea.Cmd {
	return func() tea.Msg {
		res, err := fn(app.DataStatusInput{})
		return dataStatusMsg{seq: seq, res: res, err: err}
	}
}

// fetchDataUpdate runs the download the person confirmed and hands the
// answer back tagged with the request identity of the run (S6).
func fetchDataUpdate(fn dataUpdateFn, seq int) tea.Cmd {
	return func() tea.Msg {
		res, err := fn(app.DataUpdateInput{})
		return dataUpdateMsg{seq: seq, res: res, err: err}
	}
}

// fetchUnitSearch runs the injected name search and hands the answer
// back tagged with the request identity of the ask (TUI-04b).
func fetchUnitSearch(fn unitSearchFn, query string, limit, seq int) tea.Cmd {
	return func() tea.Msg {
		refs, err := fn(query, limit)
		return unitSearchMsg{seq: seq, refs: refs, err: err}
	}
}

// fetchUnitDetail opens the unit named by one identifier and hands the
// answer back tagged with the request identity of the ask (TUI-04b).
func fetchUnitDetail(fn unitDetailFn, in app.UnitInput, seq int) tea.Cmd {
	return func() tea.Msg {
		res, err := fn(in)
		return unitDetailMsg{seq: seq, res: res, err: err}
	}
}
