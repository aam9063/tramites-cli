package tui

import (
	"sort"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/output"
)

// The drawn month (T3) goes through the shared drawing
// output.DrawMonthGrid — the same one the legible output draws for a
// run — and only paints it with the TUI palette: Monday first, one
// fixed slot per day, two cells for the number and one for its symbol,
// so every weekday keeps its column.

// dayMark is one non-working day of the month being viewed, the way
// internal/app listed it (S6): its motive token beside the verbatim
// reason and provenance the row carried.
type dayMark struct {
	motive string
	reason string
	source string
}

// markGlyph maps the motive token of a non-working day to the pair
// (symbol, role) of its legend entry: the week-rule weekend takes the
// weekend glyph of the legible palette, everything the calendars
// declare takes the non-working one. A token the app did not name is
// still a non-working day and shows the non-working glyph — the line
// naming the day says what the app wrote, and the legend guesses
// nothing else.
func markGlyph(motive string) (symbol string, role string) {
	switch motive {
	case "weekend":
		return output.GlyphWeekend.Symbol(false), "dim"
	default:
		return output.GlyphInhabil.Symbol(false), "stamp"
	}
}

// gridKind names the kind a motive token keeps in the shared drawing's
// mark table: the week-rule weekend keeps its weekend glyph, everything
// else declared or unknown is a non-working day and keeps the
// non-working glyph — the same pair markGlyph hands the legend.
func gridKind(motive string) output.DayKind {
	if motive == "weekend" {
		return output.DayWeekend
	}
	return output.DayInhabil
}

// gridMonth folds the non-working days internal/app listed into the
// marked month the shared drawing reads (S6): the same days, converted,
// in day order so the fold stays deterministic. The shared drawing owns
// the geometry and audits nothing.
func gridMonth(year int, month time.Month, marks map[int]dayMark) output.MonthMark {
	days := make([]int, 0, len(marks))
	for day := range marks {
		days = append(days, day)
	}
	sort.Ints(days)
	mm := output.MonthMark{Year: year, Month: month}
	for _, day := range days {
		mm.Marked = append(mm.Marked, output.MarkedDay{Day: day, Kind: gridKind(marks[day].motive)})
	}
	return mm
}

// monthGrid draws the month the view is looking at through the shared
// drawing: the theme on the title and the header, the number plain on
// every marked day, the weekend mark dim and the declared one in stamp.
// The marks come whole from internal/app (S6): the grid places them and
// audits nothing.
func monthGrid(year int, month time.Month, marks map[int]dayMark) []string {
	lines := output.DrawMonthGrid(gridMonth(year, month, marks), output.MonthGridPaint{
		ASCII:  false, // the TUI never renders the ASCII substitutes
		Title:  func(title string) string { return styleView.Render(title) },
		Header: func(header string) string { return styleDim.Render(header) },
		Num:    func(_ output.DayKind, num string) string { return num },
		Mark: func(kind output.DayKind, symbol string) string {
			if kind == output.DayWeekend {
				return styleDim.Render(symbol)
			}
			return styleStamp.Render(symbol)
		},
	})
	// The shared drawing returns the bare block — title, header, week
	// rows —; the view indents its week rows the one cell the frame
	// content carries, each padded to the full grid width.
	for i := 2; i < len(lines); i++ {
		lines[i] = ind(1) + pad(lines[i], output.MonthGridWidth)
	}
	return lines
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
