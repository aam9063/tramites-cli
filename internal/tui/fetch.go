package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
)

// The async boundary of the two data views: every call to internal/app
// goes through a command the model fires and comes back as a message the
// model answers (S5). The calls themselves are fields of the model, so
// the tests substitute them and no test needs a terminal (ARCH-01).

// deadlineFn and calendarFn are the shapes of the two use cases the
// views consume. They live here so the injected fields and the command
// builders name one type.
type (
	deadlineFn func(app.DeadlineInput) (app.DeadlineResult, error)
	calendarFn func(app.CalendarInput) (app.CalendarResult, error)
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
