package tui

import (
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The Calendario view (S1, T3): the year's declared and week-rule
// non-working days, month by month, for the territory the space cycle
// carries, with the provenance and data_as_of line the app returns. The
// view lists what internal/app lists and computes nothing (S3, S6).

// calendarView is the state of the Calendario view: the year shown, the
// scope cycled to, the year's listing in flight or its answer, and the
// year the digits have typed but not yet reloaded.
type calendarView struct {
	scope   int // index into scopeCycle
	loading bool
	err     error
	res     *app.CalendarResult
	buffer  string
}

// openCalendario enters the Calendario view (S1): it opens on the
// current year and the first territory of the cycle, and asks
// internal/app for the year right away (S5: the answer travels as its
// own loading, error or listing).
func (m *Model) openCalendario() tea.Cmd {
	m.Name = viewCalendario
	m.Status = ""
	m.calendario = calendarView{}
	return m.calendarioReload()
}

// calendarioShow points the view at a year and re-asks internal/app.
// Navigation beyond the civil years the command accepts stays where it
// was; the answer never needs a guessed year (S5).
func (m *Model) calendarioShow(year int) tea.Cmd {
	if year < 1 || year > 9999 {
		return nil
	}
	m.year = year
	m.calendario.buffer = ""
	return m.calendarioReload()
}

// calendarioReload fires the year's listing for the year and scope on
// screen (S5).
func (m *Model) calendarioReload() tea.Cmd {
	v := &m.calendario
	v.loading, v.err, v.res = true, nil, nil
	return fetchYear(m.Calendar, m.year, scopeCycle[v.scope])
}

// updateCalendario turns the keys into the view's behaviours (S1): the
// digits and `←`/`→` change the year, space cycles the ámbito, `enter`
// reloads, `esc` returns to the menu and `q`/`ctrl+c` quit.
func (m *Model) updateCalendario(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	v := &m.calendario
	switch msg.String() {
	case "q", "ctrl+c":
		return *m, tea.Quit
	case "esc":
		m.Name = viewStart
		return *m, nil
	case "left":
		return *m, m.calendarioShow(m.year - 1)
	case "right":
		return *m, m.calendarioShow(m.year + 1)
	case " ":
		v.scope = (v.scope + 1) % len(scopeCycle)
		return *m, m.calendarioReload()
	case "enter":
		return *m, m.calendarioEnter()
	case "backspace":
		if v.buffer != "" {
			runes := []rune(v.buffer)
			v.buffer = string(runes[:len(runes)-1])
		}
	default:
		if r := msg.Runes; len(r) > 0 {
			digits := ""
			for _, c := range string(r) {
				if c >= '0' && c <= '9' {
					digits += string(c)
				}
			}
			if digits != "" && len(v.buffer)+len(digits) <= 4 {
				v.buffer += digits
			}
		}
	}
	return *m, nil
}

// calendarioEnter reloads: the digits typed so far name the year when
// they form one, and the current year otherwise (§5.4 literal: cifras
// cambian el año, enter recarga).
func (m *Model) calendarioEnter() tea.Cmd {
	v := &m.calendario
	if year, err := strconv.Atoi(v.buffer); err == nil && year >= 1 && year <= 9999 {
		return m.calendarioShow(year)
	}
	v.buffer = ""
	return m.calendarioReload()
}

// answerYear takes a year answer: a stale one for a year or scope the
// view has left is dropped untouched, the rest is the year's listing
// (S6).
func (m *Model) answerYear(msg yearMsg) {
	v := &m.calendario
	if msg.year != m.year || msg.scope != scopeCycle[v.scope] {
		return // the view has already moved on
	}
	v.loading = false
	if msg.err != nil {
		v.err, v.res = msg.err, nil
		return
	}
	v.err, v.res = nil, &msg.res
}

// calendarioBody draws the view inside the frame: the year and the
// scope with their keys, the state line, the twelve monthly sections
// with the year's non-working days and the provenance line (S1, S5,
// S6). A terminal too short gives the weekend listings up first, then
// the provenance, and only cuts the rest when nothing else fits.
func calendarioBody(v calendarView, year, inner, height int) []string {
	full := calendarioLines(v, year, inner, true)
	if height <= 0 || len(full) <= height {
		return full
	}
	compact := calendarioLines(v, year, inner, false)
	if len(compact) <= height {
		return compact
	}
	return cutTail(compact, height)
}

// calendarioLines is the view's body. With detail it carries the usage
// line and the weekend listings; without it the decoration goes first
// and the year, the scope and the declared days lead.
func calendarioLines(v calendarView, year, inner int, weekends bool) []string {
	body := wrapLines("← → y las cifras cambian el año · espacio cicla el ámbito · enter recarga", 1, inner)
	if !weekends {
		body = nil
	}
	scope := scopeCycle[v.scope]
	head := styleView.Render("año "+strconv.Itoa(year)) +
		styleDim.Render("  ·  ámbito "+scope)
	// The digits typed but not committed yet stay on the line, so the
	// person sees what they type before `enter` applies it.
	if v.buffer != "" {
		head += styleDim.Render("  ·  tecleado " + v.buffer)
	}
	body = append(append(body, ""), wrapLines(head, 1, inner)...)
	switch {
	case v.loading:
		return append(body, ind(1)+styleDim.Render("cargando…"))
	case v.err != nil:
		return append(body, errorBlock(v.err, inner)...)
	case v.res == nil:
		return append(body, wrapLines("sin calendario: pulsa enter", 1, inner)...)
	}
	if len(v.res.Rows) == 0 {
		body = append(body, wrapLines(
			"El calendario transcrito no declara ningún día inhábil para "+strconv.Itoa(year)+".", 1, inner)...)
		return body
	}
	byMonth := monthGroups(v.res)
	for i, rows := range byMonth {
		// A month that has nothing to show for the drawing on screen
		// states nothing: without the weekend listings its heading alone
		// would be an empty section.
		if len(rows) == 0 || (!weekends && len(declaredOnly(rows)) == 0) {
			continue
		}
		body = append(body, "",
			ind(1)+styleKey.Render(output.FormatMonthYearES(year, monthOfIndex(i))))
		if weekends {
			if days := weekendDays(rows); days != "" {
				body = append(body, ind(3)+styleDim.Render("Fin de semana: "+days))
			}
		}
		for _, row := range declaredOnly(rows) {
			body = append(body, declaredLine(row, inner, weekends)...)
		}
	}
	body = append(body, "")
	body = append(body, provenanceLine(v.res, inner)...)
	return body
}

// monthOfIndex is the month a slot of the grouping holds.
func monthOfIndex(i int) time.Month { return time.Month(i + 1) }

// monthGroups splits the year's rows by their month, twelve slots in
// the calendar order, so the sections and the drawn year cannot drift.
func monthGroups(res *app.CalendarResult) [][]app.SkippedRow {
	groups := make([][]app.SkippedRow, 12)
	for _, row := range res.Rows {
		i := int(row.Date.Month()) - 1
		groups[i] = append(groups[i], row)
	}
	return groups
}

// weekendDays joins the rule days of one month's group, each name the
// day number the app listed.
func weekendDays(rows []app.SkippedRow) string {
	var days []string
	for _, row := range rows {
		if row.Motive == "weekend" {
			days = append(days, strconv.Itoa(row.Date.Day()))
		}
	}
	return strings.Join(days, " ")
}

// declaredOnly returns the rows of one month's group that the week
// rule does not already explain, in the app's own order.
func declaredOnly(rows []app.SkippedRow) []app.SkippedRow {
	var out []app.SkippedRow
	for _, row := range rows {
		if row.Motive != "weekend" {
			out = append(out, row)
		}
	}
	return out
}

// declaredLine is one declared day as the app handed it over: the date,
// the transcribed reason beside the motive token, and — when the body
// carries the detail — the provenance the citation needs.
func declaredLine(row app.SkippedRow, inner int, withSource bool) []string {
	parts := []string{output.FormatDayMonthES(row.Date)}
	if row.Reason != "" {
		parts = append(parts, row.Reason)
	} else {
		parts = append(parts, row.Motive)
	}
	parts = append(parts, "("+row.Motive+")")
	if withSource && row.Source != "" {
		parts = append(parts, row.Source)
	}
	return wrapLines(strings.Join(parts, " · "), 3, inner)
}

// provenanceLines is the ending the app returns: the attribution the
// sources demand, verbatim, and the transcription stamp it names (S6).
// Both the Calendario view and the Plazos result end in this same line;
// the view adds no wording of its own.
func provenanceLines(attribution []string, dataAsOf string, inner int) []string {
	parts := append([]string{}, attribution...)
	if dataAsOf != "" {
		parts = append(parts, "datos al "+dataAsOf)
	}
	return wrapLines(strings.Join(parts, " · "), 1, inner)
}

// provenanceLine is the Calendario view's ending, from the year listing
// the app handed over.
func provenanceLine(res *app.CalendarResult, inner int) []string {
	return provenanceLines(res.AttributionLines, res.DataAsOf, inner)
}
