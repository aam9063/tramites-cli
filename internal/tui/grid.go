package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/output"
)

// The drawn month (T3): the same reading of a month grid the legible
// output draws for a run — Monday first, one fixed three-cell slot per
// day, two cells for the number and one for its symbol, so every
// weekday keeps its column.

// dayMark is one non-working day of the month being viewed, the way
// internal/app listed it (S6): its motive token beside the verbatim
// reason and provenance the row carried.
type dayMark struct {
	motive string
	reason string
	source string
}

// weekdayHeader is the Monday-first weekday header of the §5.2 example,
// the same wording the drawn month blocks of internal/output use.
const weekdayHeader = "lu ma mi ju vi sá do"

// markGlyph maps the motive token of a non-working day to the pair
// (symbol, style) of its cell: the week-rule weekend takes the weekend
// glyph of the legible palette, everything the calendars declare takes
// the non-working one. A token the app did not name is still a
// non-working day and shows the non-working glyph — the line naming the
// day says what the app wrote, and the grid guesses nothing else.
func markGlyph(motive string) (symbol string, style string) {
	switch motive {
	case "weekend":
		return output.GlyphWeekend.Symbol(false), "dim"
	default:
		return output.GlyphInhabil.Symbol(false), "stamp"
	}
}

// monthGrid draws the month the view is looking at: the title, the
// weekday header and one line per week. The marks come whole from
// internal/app (S6): the grid places them and audits nothing.
func monthGrid(year int, month time.Month, marks map[int]dayMark) []string {
	lines := []string{
		styleView.Render(output.FormatMonthYearES(year, month)),
		styleDim.Render(weekdayHeader),
	}
	offset := (int(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).Weekday()) + 6) % 7
	days := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	var cells []string
	for i := 0; i < offset; i++ {
		cells = append(cells, "   ")
	}
	for day := 1; day <= days; day++ {
		cells = append(cells, daySlot(day, marks[day]))
		if len(cells) == 7 {
			lines = append(lines, ind(1)+strings.Join(cells, ""))
			cells = nil
		}
	}
	if len(cells) > 0 {
		lines = append(lines, ind(1)+pad(strings.Join(cells, ""), gridWidth()))
	}
	return lines
}

// daySlot is one day of the grid: the right-aligned number and the mark
// of the non-working verdict internal/app listed, in their own cells.
func daySlot(day int, mark dayMark) string {
	slot := fmt.Sprintf("%2d", day)
	if mark.motive == "" {
		return slot + " "
	}
	symbol, role := markGlyph(mark.motive)
	return slot + renderMark(symbol, role)
}

// renderMark colours a glyph by the role markGlyph named.
func renderMark(symbol, role string) string {
	switch role {
	case "stamp":
		return styleStamp.Render(symbol)
	default:
		return styleDim.Render(symbol)
	}
}

// gridLegend names the marks the grid actually carries, in the slot
// symbol's own glyph and style.
func gridLegend(marks map[int]dayMark, inner int) []string {
	weekend, declared := false, false
	for _, mark := range marks {
		if mark.motive == "weekend" {
			weekend = true
		} else {
			declared = true
		}
	}
	var parts []string
	if weekend {
		symbol, role := markGlyph("weekend")
		parts = append(parts, renderMark(symbol, role)+" fin de semana")
	}
	if declared {
		symbol, role := markGlyph("holiday")
		parts = append(parts, renderMark(symbol, role)+" inhábil declarado")
	}
	if len(parts) == 0 {
		return nil
	}
	return wrapLines(strings.Join(parts, "  "), 1, inner)
}

// gridWidth is the drawn month's width in cells: seven slots of three.
func gridWidth() int { return 7 * 3 }
