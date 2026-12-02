package tui

import (
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The Plazos view (S1, T2): the interactive deadline calculator of
// §5.4 — four fields in the contract order, the cycle of unidad and
// ámbito, `enter` computing through the injected Deadline call and the
// month the user is looking at drawn from internal/app (T3). The view
// states no deadline it was not handed: every value comes from the
// result, every calendar day from the app's own listing (S3, S6).

// plazosFields are the four fields in §5.4's order; the focus cycle and
// the drawing both walk this table, so the order cannot drift.
var plazosFields = []string{"fecha", "cantidad", "unidad", "ámbito"}

// unitCycle is the space cycle of the unidad field: the CLI spellings
// of docs/ARRANQUE.md §5.1, in the contract order.
var unitCycle = []string{"business_days", "calendar_days", "months", "years"}

// scopeCycle is the space cycle of the ámbito field, exactly the
// territories the contract names (S1).
var scopeCycle = []string{"state", "region:AN", "region:AR", "region:AS"}

// plazosView is the state of the Plazos view: the four fields with
// their focus, the computation in flight or its answer and the month
// the grid is looking at. Each side keeps its own loading and error
// state (S5): a stuck calendar never hides a computed deadline and a
// failed computation never invents a date.
type plazosView struct {
	focus  int       // the focused field, 0..3
	fields [4]string // fecha, cantidad, then the cycle values of unidad and ámbito

	loading bool   // a Deadline call is in flight: cargando…
	formErr string // what the two typed fields are missing, before any call
	err     error  // the typed failure of the last computation
	result  *app.DeadlineResult
	req     deadlineToken // the input of the computation in flight

	// The month the grid is looking at. cal remembers the request it
	// answers, so a stale answer for a month or scope the view has left
	// is dropped.
	monthYear  int
	month      time.Month
	calLoading bool
	calReq     calRequest
	cal        *app.CalendarResult
	calErr     error
}

// calRequest is the pair a month answer answers.
type calRequest struct {
	year  int
	scope string
}

// deadlineToken names the computation in flight: the input captured at
// enter, flattened to comparable scalars because app.DeadlineInput
// carries slices and cannot compare itself. An answer installs only
// when it carries the token the view still waits for; the zero token
// names no request, so nothing matches it.
type deadlineToken struct {
	from   string
	amount int
	unit   string
	scopes string
}

// deadlineTokenOf flattens one input into its token.
func deadlineTokenOf(in app.DeadlineInput) deadlineToken {
	return deadlineToken{
		from:   in.From,
		amount: in.Amount,
		unit:   in.Unit,
		scopes: strings.Join(in.Scopes, ","),
	}
}

// openPlazos enters the Plazos view (S1): fresh fields with the cycle
// values as defaults and the calendar of the current month asked to
// internal/app. The fresh state also drops the token of any computation
// still in flight, so the answer the person left behind finds a request
// the view no longer waits for and is never installed. The view knows
// the current month only to choose which month to look at first; no
// date value it shows is its own.
func (m *Model) openPlazos() tea.Cmd {
	now := time.Now()
	m.Name = viewPlazos
	m.Status = ""
	m.plazos = plazosView{
		fields:    [4]string{"", "", unitCycle[0], scopeCycle[0]},
		monthYear: now.Year(),
		month:     now.Month(),
		calReq:    calRequest{year: -1},
	}
	return plazosMonthFetch(m)
}

// plazosMonthFetch asks internal/app for the calendar of the month and
// scope being viewed, unless that exact pair is already the one on
// screen (or in flight).
func plazosMonthFetch(m *Model) tea.Cmd {
	v := &m.plazos
	want := calRequest{year: v.monthYear, scope: v.fields[3]}
	if v.calReq == want {
		return nil
	}
	v.calReq = want
	v.calLoading, v.cal, v.calErr = true, nil, nil
	return fetchMonth(m.Calendar, want.year, want.scope)
}

// updatePlazos turns the keys into the view's behaviours (S1): focus
// moves with tab and the arrows, space cycles unidad and ámbito,
// `enter` computes, `←`/`→` move the month the grid looks at, `esc`
// returns to the menu and `q`/`ctrl+c` quit.
func (m *Model) updatePlazos(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	v := &m.plazos
	switch msg.String() {
	case "q", "ctrl+c":
		return *m, tea.Quit
	case "esc":
		m.Name = viewStart
		return *m, nil
	case "tab", "down":
		v.focus = (v.focus + 1) % len(plazosFields)
	case "shift+tab", "up":
		v.focus = (v.focus + len(plazosFields) - 1) % len(plazosFields)
	case "left", "right":
		v.plazosMoveMonth(monthStep(msg.String()))
		return *m, plazosMonthFetch(m)
	case "backspace":
		v.plazosBackspace()
	case "enter":
		return m.plazosEnter()
	case " ":
		return *m, m.plazosCycle()
	default:
		if len(msg.Runes) > 0 {
			v.plazosType(string(msg.Runes))
		}
	}
	return *m, nil
}

// monthStep reads a month-navigation key into its direction.
func monthStep(key string) int {
	if key == "left" {
		return -1
	}
	return 1
}

// plazosMoveMonth moves the month the grid looks at. The computation is
// never touched: the deadline it computed stays whatever internal/app
// answered, and only the viewed month changes (T3).
func (v *plazosView) plazosMoveMonth(step int) {
	t := time.Date(v.monthYear, v.month, 1, 0, 0, 0, 0, time.UTC).AddDate(0, step, 0)
	v.monthYear, v.month = t.Year(), t.Month()
}

// plazosCycle applies space to the field it sits on: unidad and ámbito
// cycle their contract values. Cycling the ámbito re-asks the month
// calendar, so the grid shows the territory now chosen.
func (m *Model) plazosCycle() tea.Cmd {
	v := &m.plazos
	switch v.focus {
	case 2:
		v.fields[2] = cycleNext(unitCycle, v.fields[2])
	case 3:
		v.fields[3] = cycleNext(scopeCycle, v.fields[3])
		return plazosMonthFetch(m)
	}
	return nil
}

// cycleNext returns the next value of a cycle, wrapping to the first.
func cycleNext(cycle []string, at string) string {
	for i, v := range cycle {
		if v == at {
			return cycle[(i+1)%len(cycle)]
		}
	}
	return cycle[0]
}

// plazosType feeds the focused typed field: digits and `-` to fecha and
// digits to cantidad, never beyond the field's own length; every other
// character is ignored, as §5.4's alphabets say.
func (v *plazosView) plazosType(s string) {
	var allowed func(rune) bool
	maxLen := 0
	switch v.focus {
	case 0:
		allowed = func(r rune) bool { return r >= '0' && r <= '9' || r == '-' }
		maxLen = 10
	case 1:
		allowed = func(r rune) bool { return r >= '0' && r <= '9' }
		maxLen = 4
	default:
		return
	}
	add := ""
	for _, r := range s {
		if allowed(r) {
			add += string(r)
		}
	}
	if add == "" || Width(v.fields[v.focus])+Width(add) > maxLen {
		return
	}
	v.fields[v.focus] += add
}

// plazosBackspace erases the last character of the focused typed field.
func (v *plazosView) plazosBackspace() {
	if v.focus > 1 || v.fields[v.focus] == "" {
		return
	}
	runes := []rune(v.fields[v.focus])
	v.fields[v.focus] = string(runes[:len(runes)-1])
}

// plazosEnter computes: invalid input names what is missing and calls
// nothing (S5); valid input fires the injected Deadline call and clears
// the stale answer, so no deadline of an older entry survives it. The
// input captured here is the token the answer must carry back.
func (m *Model) plazosEnter() (tea.Model, tea.Cmd) {
	v := &m.plazos
	in, problem := v.deadlineInput()
	if problem != "" {
		v.formErr = problem
		return *m, nil
	}
	v.formErr = ""
	v.loading, v.err, v.result = true, nil, nil
	token := deadlineTokenOf(in)
	v.req = token
	return *m, fetchDeadline(m.Deadline, in, token)
}

// deadlineInput validates the two typed fields against the shape this
// command needs — a fecha with the AAAA-MM-DD civil form and a cantidad
// of at least 1 (§5.4 literal) — and builds the input for internal/app.
// Every other rule stays with the engine: the view duplicates none of
// it (S6).
func (v *plazosView) deadlineInput() (app.DeadlineInput, string) {
	if !validEntryDate(v.fields[0]) {
		return app.DeadlineInput{}, "La fecha no tiene la forma AAAA-MM-DD (se admiten dígitos y -)."
	}
	n, err := strconv.Atoi(v.fields[1])
	if err != nil || n < 1 {
		return app.DeadlineInput{}, "La cantidad debe ser 1 o más."
	}
	return app.DeadlineInput{
		From:   v.fields[0],
		Amount: n,
		Unit:   v.fields[2],
		Scopes: []string{v.fields[3]},
	}, ""
}

// validEntryDate says whether s is a civil date in the YYYY-MM-DD form:
// ten cells, the two hyphens in place, and a date the calendar admits.
func validEntryDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if i == 4 || i == 7 {
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	day, err := time.Parse("2006-01-02", s)
	return err == nil && day.Format("2006-01-02") == s
}

// answerDeadline takes the Deadline call's answer: an answer whose
// token the view no longer waits for is dropped untouched — the state
// it would overwrite is a newer request's, or the fresh state of a
// reopened view. The rest is the typed failure or the result the
// engine computed, never one and the other (S5).
func (m *Model) answerDeadline(msg deadlineMsg) tea.Cmd {
	v := &m.plazos
	if msg.token != v.req {
		return nil // the view has already moved on
	}
	v.loading = false
	if msg.err != nil {
		v.err, v.result = msg.err, nil
		return nil
	}
	v.err, v.result = nil, &msg.res
	// The grid follows the count, not the wall clock: once something is
	// computed, the month on screen is the one the deadline starts in. Moving
	// it afterwards is still the person's business and never recomputes.
	start := msg.res.StartsOn
	if start.IsZero() {
		return nil
	}
	v.monthYear, v.month = start.Year(), start.Month()
	return plazosMonthFetch(m)
}

// answerMonth takes a month answer: a stale one is dropped untouched,
// the rest is the month data the grid draws (S6).
func (m *Model) answerMonth(msg monthMsg) {
	v := &m.plazos
	if msg.year != v.monthYear || msg.scope != v.fields[3] {
		return // the view has already moved on
	}
	v.calLoading = false
	v.calReq = calRequest{year: msg.year, scope: msg.scope}
	if msg.err != nil {
		v.calErr, v.cal = msg.err, nil
		return
	}
	v.calErr, v.cal = nil, &msg.res
}

// plazosBody draws the view inside the frame: the usage line, the four
// fields with their focus, the state line, the computed result and the
// month grid (S1, S5, S6). A terminal too short gives the decoration up
// first — the grid's legend and its declared-day list — then the
// skipped-day detail, and only cuts the rest when nothing else fits.
func plazosBody(v plazosView, inner, height int) []string {
	full := plazosLines(v, inner, true)
	if height <= 0 || len(full) <= height {
		return full
	}
	compact := plazosLines(v, inner, false)
	if len(compact) <= height {
		return compact
	}
	return cutTail(compact, height)
}

// plazosLines is the view's body. With detail it carries the usage
// line, the grid's legend and its declared-day list; without it the
// decoration goes first and the form and the answer lead, so a short
// terminal keeps saying what it can still do.
func plazosLines(v plazosView, inner int, detail bool) []string {
	body := []string{}
	if detail {
		body = append(body, wrapLines("tab ↓↑ mueven el foco · espacio cicla unidad y ámbito · enter calcula · ← → cambian el mes de la rejilla", 1, inner)...)
		body = append(body, "")
	}
	for i, name := range plazosFields {
		focused := i == v.focus
		body = append(body, fieldRow(name, v.fields[i], focused, focused && i < 2))
	}
	body = append(body, plazosStateBlock(v, inner)...)
	body = append(body, plazosResultBlock(v.result, inner)...)
	body = append(body, plazosGridBlock(v, inner, detail)...)
	return body
}

// fieldRow draws one field of the form: the focus marker and the label
// speak for themselves, the two typed fields end in a cursor when
// focused, and the whole row keeps its cells through pad.
func fieldRow(name, value string, focused, cursor bool) string {
	marker, label := "  ", styleDim.Render(pad(name, maxInt(Width("cantidad"), 1)))
	if focused {
		marker, label = "> ", styleView.Render(pad(name, maxInt(Width("cantidad"), 1)))
	}
	if cursor {
		value += "█"
	}
	return ind(1) + marker + label + "  " + value
}

// plazosStateBlock is the line between the form and the answer:
// cargando… while the call is in flight, the missing input when the
// fields do not compute, the typed failure when internal/app refused
// (S5).
func plazosStateBlock(v plazosView, inner int) []string {
	switch {
	case v.loading:
		return []string{ind(1) + styleDim.Render("cargando…")}
	case v.formErr != "":
		return wrapLines(v.formErr, 1, inner)
	case v.err != nil:
		return errorBlock(v.err, inner)
	}
	return nil
}

// errorBlock renders a typed failure of internal/app: the message and
// the hint verbatim, and nothing else — no deadline number, no
// computation of its own (S5).
func errorBlock(err error, inner int) []string {
	typed, ok := err.(errs.Error)
	if !ok {
		return wrapLines(err.Error(), 1, inner)
	}
	body := wrapLines(typed.Message, 1, inner)
	for i := range body {
		body[i] = styleStamp.Render(body[i])
	}
	for _, line := range wrapLines(typed.Hint, 1, inner) {
		body = append(body, styleDim.Render(line))
	}
	return body
}

// plazosResultBlock draws what internal/app answered (S6): the rule it
// applied, the day the count starts on, every skipped day with its
// motive and provenance, the deadline and the whole orientative notice,
// verbatim. Without a result nothing is drawn — no deadline number is
// ever invented (S5).
func plazosResultBlock(res *app.DeadlineResult, inner int) []string {
	if res == nil {
		return nil
	}
	body := []string{""}
	// No status line: "computed" on every calculation is noise the CLI does not
	// show either, and the internal token never reaches the screen. A result
	// without a deadline shows that on its own (no `vence` line, plus whatever
	// warnings the app attached).
	body = append(body, labeled("regla", res.Rule, inner)...)
	body = append(body, articlesLine(res.Rule, res.Articles, inner)...)
	body = append(body, labeled("empieza", output.FormatDateShortES(res.StartsOn), inner)...)
	if res.HasDeadline {
		body = append(body, labeled("vence", output.FormatDateLongES(res.Deadline), inner)...)
	}
	body = append(body, wrapLines("Inhábiles saltados dentro del plazo:", 1, inner)...)
	if len(res.Skipped) == 0 {
		body = append(body, ind(3)+styleDim.Render("Ninguno dentro del plazo."))
	}
	for _, row := range res.Skipped {
		body = append(body, skippedLine(row, inner)...)
	}
	// Every warning the envelope carries, verbatim and in its place: the
	// orientative notice keeps leading as the envelope orders them, and
	// every engine warning arrives beside it — the readable CLI shows
	// them all too (S6: the view adds no wording of its own).
	for _, warning := range res.Envelope().Warnings {
		body = append(body, warningLines(warning, inner)...)
	}
	// The provenance footer AGENTS.md asks of every output: the
	// attribution the consulted sources demand and the transcription
	// stamp, the same ending the Calendario view and the readable CLI
	// carry (S6).
	body = append(body, provenanceLines(res.AttributionLines, res.DataAsOf, inner)...)
	return body
}

// articlesLine is the articles the rule cites, but only when the rule's
// own text does not already name them: some engine rules are the bare
// articles joined ("art. 30.5 + art. 30.2"), and a second line echoing
// the same citations is duplication, not explanation.
func articlesLine(rule string, articles []string, inner int) []string {
	if len(articles) == 0 {
		return nil
	}
	for _, art := range articles {
		if !strings.Contains(rule, art) {
			return labeled("artículos", strings.Join(articles, " + "), inner)
		}
	}
	return nil
}

// warningLines is one warning of the envelope the way the readable CLI
// carries it: its message, its hint when there is one, and never the wire code,
// which is for programs and not for the person reading the screen.
func warningLines(w model.Warning, inner int) []string {
	lines := wrapLines(w.Message, 1, inner)
	if w.Hint != "" {
		lines = append(lines, wrapLines(w.Hint, 1, inner)...)
	}
	return lines
}

// skippedLine is one skipped day as internal/app handed it over: the
// date, the transcribed reason beside the motive token, the territory
// and the provenance the citation needs.
func skippedLine(row app.SkippedRow, inner int) []string {
	parts := []string{output.FormatDayMonthES(row.Date)}
	if row.Reason != "" {
		parts = append(parts, row.Reason)
	} else {
		parts = append(parts, row.Motive)
	}
	parts = append(parts, "("+row.Motive+")")
	if row.Scope != "" {
		parts = append(parts, row.Scope)
	}
	if row.Source != "" {
		parts = append(parts, row.Source)
	}
	return wrapLines(strings.Join(parts, " · "), 3, inner)
}

// plazosGridBlock is the month the view looks at (T3): the drawn month
// of the chosen calendar, its legend and the declared days with the
// reason and provenance internal/app listed, each line the app's own
// words. Its own loading and error state goes here too (S5).
func plazosGridBlock(v plazosView, inner int, detail bool) []string {
	body := []string{""}
	switch {
	case v.calLoading:
		return append(body, ind(1)+styleDim.Render("cargando…"))
	case v.calErr != nil:
		return append(body, errorBlock(v.calErr, inner)...)
	case v.cal == nil || v.calReq != (calRequest{year: v.monthYear, scope: v.fields[3]}):
		return append(body, wrapLines("sin calendario: calcula o cambia el mes", 1, inner)...)
	}
	marks := monthMarks(v.cal, v.monthYear, v.month)
	body = append(body, monthGrid(v.monthYear, v.month, marks)...)
	if !detail {
		return body
	}
	body = append(body, gridLegend(marks, inner)...)
	for _, row := range monthDeclared(v.cal, v.monthYear, v.month) {
		parts := []string{output.FormatDayMonthES(row.Date)}
		if row.Reason != "" {
			parts = append(parts, row.Reason)
		} else {
			parts = append(parts, row.Motive)
		}
		if row.Source != "" {
			parts = append(parts, row.Source)
		}
		body = append(body, wrapLines(strings.Join(parts, " · "), 3, inner)...)
	}
	return body
}

// monthMarks collects the non-working days of the viewed month from the
// year internal/app listed: the grid marks what the app named (S6).
func monthMarks(res *app.CalendarResult, year int, month time.Month) map[int]dayMark {
	marks := make(map[int]dayMark)
	for _, row := range res.Rows {
		if row.Date.Year() == year && row.Date.Month() == month {
			marks[row.Date.Day()] = dayMark{motive: row.Motive, reason: row.Reason, source: row.Source}
		}
	}
	return marks
}

// monthDeclared returns the viewed month's declared non-working days,
// in the order the app listed them: the ones the calendar week rule
// does not already explain.
func monthDeclared(res *app.CalendarResult, year int, month time.Month) []app.SkippedRow {
	var out []app.SkippedRow
	for _, row := range res.Rows {
		if row.Date.Year() == year && row.Date.Month() == month && row.Motive != "weekend" {
			out = append(out, row)
		}
	}
	return out
}

// labeled renders one labelled line "label  value", wrapped with the
// continuation lines kept in line. The label column is as wide as the
// widest label of the result block (`artículos`, nine cells).
func labeled(label, value string, inner int) []string {
	return wrapLines(pad(label, 9)+"  "+value, 1, inner)
}
