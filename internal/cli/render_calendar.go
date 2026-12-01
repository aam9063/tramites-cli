package cli

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// renderCalendar assembles the readable page of the calendar command
// (CMD-01b T3): the heading, the year's counts, the twelve monthly
// sections — every declared holiday and, per month, the weekly-rule
// days in one row — each with its motive and source, and the provenance
// footer. The whole year, not twelve drawn calendars: a drawn month
// carries the calendar of a walk, a listing carries the days; the rows
// reuse the same table pieces the deadline page renders its skipped
// days with, so the two commands show one verdict the same way.
func renderCalendar(res app.CalendarResult, m output.Mode) string {
	heading := output.RenderHeading(
		"Calendario · "+strconv.Itoa(res.Year)+" · "+scopesTitle(res.Scopes), "", m)

	body := m
	body.Indent = 2

	var blocks []string
	blocks = append(blocks, heading)
	if len(res.Rows) == 0 {
		// The empty year, stated as a fact: the transcribed calendar
		// exists and declares nothing. Not produced by today's calendars
		// (the weekly rule is mandatory), but the shape the wire keeps
		// and the page must keep with it.
		blocks = append(blocks, output.RenderFields([]output.Field{{
			Key: "",
			Value: "The transcribed calendars of " + scopesTitle(res.Scopes) +
				" declare no non-working day for " + strconv.Itoa(res.Year) + ".",
		}}, body))
	} else {
		blocks = append(blocks, output.RenderFields(
			[]output.Field{{Key: "", Value: summarySentence(res)}}, body))
		blocks = append(blocks, monthBlocks(res, body)...)
	}
	blocks = append(blocks, output.RenderFooter(calendarFooter(res), m))
	return joinBlocks(blocks...)
}

// summarySentence is the year at a glance: total, declared holidays,
// weekly-rule days and scope conflicts.
func summarySentence(res app.CalendarResult) string {
	declared, weekend, conflict := 0, 0, 0
	for _, row := range res.Rows {
		switch row.Motive {
		case "holiday":
			declared++
		case "weekend":
			weekend++
		case "scope_conflict":
			conflict++
		}
	}
	parts := []string{strconv.Itoa(len(res.Rows)) + " inhábiles en el año"}
	if declared > 0 {
		parts = append(parts, strconv.Itoa(declared)+" con festivo declarado oficialmente")
	}
	if weekend > 0 {
		parts = append(parts, strconv.Itoa(weekend)+" por regla semanal ("+weeklyLabel(res.WeeklyTokens)+")")
	}
	if conflict > 0 {
		parts = append(parts, strconv.Itoa(conflict)+" por conflicto de ámbitos (art. 30.6)")
	}
	return strings.Join(parts, " · ")
}

// weeklyLabel renders the transcribed weekly rule into the Spanish
// reading of the page: "sáb y dom". The tokens are the calendar's own
// data (model.CalendarPayload.WeeklyNonWorking); a token with no
// weekday shows as itself, never as a guess.
func weeklyLabel(tokens []string) string {
	shorts := make([]string, 0, len(tokens))
	ordered := displayOrderedWeekdayTokens(tokens)
	for _, w := range ordered {
		shorts = append(shorts, output.FormatWeekdayShortES(w))
	}
	return esJoin(shorts)
}

// esJoin joins Spanish words: "sáb y dom" for two, "a, b y c" for more.
func esJoin(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	default:
		return strings.Join(items[:len(items)-1], ", ") + " y " + items[len(items)-1]
	}
}

// displayOrderedWeekdayTokens sorts the weekly-rule tokens in the
// Spanish reading order (Monday first, Sunday last) and keeps an
// unknown token at its place, translated only when it is a weekday.
func displayOrderedWeekdayTokens(tokens []string) []time.Weekday {
	unknown := weekTokenWeekday()
	days := make([]time.Weekday, 0, len(tokens))
	for _, t := range tokens {
		if w, ok := unknown[t]; ok {
			days = append(days, w)
		}
	}
	sort.Slice(days, func(i, j int) bool {
		oi, oj := weekdayOrder(days[i]), weekdayOrder(days[j])
		return oi < oj
	})
	return days
}

// weekTokenWeekday reads the transcribed weekly tokens back into
// weekdays. The closed set mirrors internal/calendar's own
// weekly_non_working parser: `saturday` and `sunday`.
func weekTokenWeekday() map[string]time.Weekday {
	return map[string]time.Weekday{
		"saturday": time.Saturday,
		"sunday":   time.Sunday,
	}
}

// weekdayOrder is the Spanish display index of a weekday: Sunday last.
func weekdayOrder(w time.Weekday) int {
	if w == time.Sunday {
		return 7
	}
	return int(w)
}

// monthBlocks renders the twelve monthly sections: the month's title and
// its table, the weekend rule collapsed into one row (the rule is one
// transcribed fact, and listing 104 identical rows would be a wall of
// repeated motives), then the declared days in their order.
func monthBlocks(res app.CalendarResult, body output.Mode) []string {
	byMonth := make([][]app.SkippedRow, 12)
	for _, row := range res.Rows {
		byMonth[int(row.Date.Month())-1] = append(byMonth[int(row.Date.Month())-1], row)
	}
	// One column rhythm for the whole year: each month is its own table, so
	// without a shared floor the Motivo column would jump from wide to narrow
	// as you scroll, and the page would look like a different page every month.
	headers := []string{"Fecha", "Motivo", "Ámbito", "Fuente"}
	var allRows [][]string
	for i := 0; i < 12; i++ {
		if len(byMonth[i]) == 0 {
			continue
		}
		allRows = append(allRows, monthTable(byMonth[i], res).Rows...)
	}
	minWidths := output.ColumnWidths(headers, allRows)

	var blocks []string
	for i := 0; i < 12; i++ {
		rows := byMonth[i]
		if len(rows) == 0 {
			continue
		}
		month := time.Month(i + 1)
		table := monthTable(rows, res)
		table.MinWidths = minWidths
		blocks = append(blocks,
			output.RenderSection(output.FormatMonthYearES(res.Year, month), body),
			output.RenderTable(table, narrowIndent(body, 2)))
	}
	return blocks
}

// monthTable builds one month's rows: the weekend row when the month
// has rule days (the dates named in the Fecha column, the motive and the
// resolutions of the collapse in their own columns), then the declared
// days in their order.
func monthTable(rows []app.SkippedRow, res app.CalendarResult) output.Table {
	tb := output.Table{Headers: []string{"Fecha", "Motivo", "Ámbito", "Fuente"}}
	var dates, scopes, sources []string
	var declared []app.SkippedRow
	for _, row := range rows {
		if row.Motive == "weekend" {
			dates = append(dates, strconv.Itoa(row.Date.Day()))
			if !containsString(scopes, row.Scope) {
				scopes = append(scopes, row.Scope)
			}
			if !containsString(sources, row.Source) {
				sources = append(sources, row.Source)
			}
			continue
		}
		declared = append(declared, row)
	}
	if len(dates) > 0 {
		tb.Rows = append(tb.Rows, []string{
			weeklyLabel(res.WeeklyTokens) + ": " + strings.Join(dates, ", "),
			"Fin de semana",
			strings.Join(scopes, " · "),
			strings.Join(sources, " · "),
		})
	}
	for _, row := range declared {
		tb.Rows = append(tb.Rows, []string{
			output.FormatDayMonthES(row.Date),
			row.Reason,
			row.Scope,
			row.Source,
		})
	}
	return tb
}

// calendarFooter is the provenance ending: the attribution the sources
// demand, verbatim, the transcription stamp, and the unaffiliation
// notice every data page carries.
func calendarFooter(res app.CalendarResult) output.Footer {
	source := strings.Join(res.AttributionLines, " · ")
	if !res.DataAsOfTime.IsZero() {
		source += " · calendarios revisados el " + output.FormatStampES(res.DataAsOfTime)
	}
	return output.Footer{
		Source: source,
		Notice: "Proyecto independiente, sin vinculación con ninguna Administración.",
	}
}

// containsString reports whether item is already in the list, keeping
// the collapse's distinct order stable.
func containsString(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}
