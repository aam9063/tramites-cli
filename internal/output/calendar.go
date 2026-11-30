package output

import (
	"fmt"
	"strings"
	"time"
)

// The drawn calendar of §5.2: the months of a computed run, with the
// notification day, the counted run, the skipped non-working days with
// their symbol and the deadline highlighted. The input is explicit —
// months, days and meanings — and stays that way: this package neither
// computes deadlines nor imports a calendar source.

// DayKind is the meaning a marked day carries into the drawing.
type DayKind uint8

// The meanings of the §5.2 example.
const (
	DayPlain    DayKind = iota // no meaning yet: an unmarked day
	DayNotify                  // the day the notification lands (start)
	DayCounted                 // a working day inside the counted run
	DayInhabil                 // a skipped non-working day, with its motivo in the table
	DayWeekend                 // fin de semana
	DayDeadline                // the deadline, resalted
)

// MarkedDay ties one day of month to its meaning.
type MarkedDay struct {
	Day  int
	Kind DayKind
}

// MonthMark is one month of the drawing with its marked days.
type MonthMark struct {
	Year   int
	Month  time.Month
	Marked []MarkedDay
}

// Means returns the meaning of day in the month: DayPlain unless marked.
func (m MonthMark) Means(day int) DayKind {
	for _, d := range m.Marked {
		if d.Day == day {
			return d.Kind
		}
	}
	return DayPlain
}

// glyphOf maps a meaning to the symbol that shows it.
func glyphOf(k DayKind) Glyph {
	switch k {
	case DayNotify:
		return GlyphNotify
	case DayCounted:
		return GlyphCounted
	case DayInhabil:
		return GlyphInhabil
	case DayWeekend:
		return GlyphWeekend
	case DayDeadline:
		return GlyphDeadline
	}
	return 0 // GlyphWeekend's zero value is deliberate: DayPlain has none
}

// Calendar is the explicit input of RenderCalendar: exactly the two
// months the run covers.
type Calendar struct {
	From, To MonthMark
}

// RenderCalendar draws the two months side by side from 60 columns,
// stacked one under the other below that, with the legend of the meanings
// actually marked under the grid — as the §5.2 deadline example shows.
func RenderCalendar(c Calendar, m Mode) string {
	blocks := []MonthMark{c.From, c.To}
	drawn := make([][]string, len(blocks))
	blockW := 0
	for i, mm := range blocks {
		drawn[i] = monthBlock(mm, m)
		for _, l := range drawn[i] {
			blockW = max(blockW, stringCellWidth(l))
		}
	}

	// Trailing space is trimmed at the very end; inside the join the
	// blocks keep a fixed width so the gutter is straight.
	gutter := 4
	var grid []string
	if m.Narrow() {
		for i, b := range drawn {
			if i > 0 {
				grid = append(grid, "")
			}
			grid = append(grid, b...)
		}
	} else {
		height := 0
		for _, b := range drawn {
			height = max(height, len(b))
		}
		for i := 0; i < height; i++ {
			var b strings.Builder
			for j, b2 := range drawn {
				l := ""
				if i < len(b2) {
					l = b2[i]
				}
				b.WriteString(padRight(l, blockW))
				if j < len(drawn)-1 {
					b.WriteString(strings.Repeat(" ", gutter))
				}
			}
			grid = append(grid, b.String())
		}
	}

	legend := legendLines(c, m, m.cells())
	out := append(grid, "")
	out = append(out, legend...)
	lines := make([]string, 0, len(out))
	for _, l := range out {
		lines = append(lines, appendIndent(strings.TrimRight(l, " "), m))
	}
	return strings.Join(lines, "\n")
}

// monthBlock draws one month: the "Diciembre 2026" title, the weekday
// header "lu ma mi ju vi sá do" and one line per week.
func monthBlock(mm MonthMark, m Mode) []string {
	rows := weeks(mm)

	var lines []string
	lines = append(lines, styled(m, styleTitle, monthTitle(mm)))
	lines = append(lines, weekdayHeader())

	for _, week := range rows {
		cells := make([]string, len(week))
		for slot, day := range week {
			if day == 0 {
				cells[slot] = "  "
				continue
			}
			num := fmt.Sprintf("%2d", day)
			var cell string
			switch kind := mm.Means(day); kind {
			case DayPlain:
				// An unmarked day is just its right-aligned number.
				cell = num
			case DayDeadline:
				// The deadline is highlighted: bold number, bold symbol.
				cell = styled(m, styleEnd, num) + styled(m, glyphStyle(glyphOf(kind)), kind.symbol(m))
			default:
				cell = num + styled(m, glyphStyle(glyphOf(kind)), kind.symbol(m))
			}
			cells[slot] = cell
		}
		lines = append(lines, strings.Join(cells, " "))
	}
	return lines
}

// symbol returns the plain symbol of a day meaning; DayPlain carries
// none.
func (k DayKind) symbol(m Mode) string {
	if g := glyphOf(k); g != 0 {
		return g.Symbol(m.ASCII)
	}
	return ""
}

// weeks slices a month into weeks that start on Monday, zero-padded with
// no day before the first and after the last.
func weeks(mm MonthMark) [][]int {
	first := time.Date(mm.Year, mm.Month, 1, 0, 0, 0, 0, time.UTC)
	days := time.Date(mm.Year, mm.Month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	offset := (int(first.Weekday()) + 6) % 7 // Monday first
	var rows [][]int
	var row []int
	for i := 0; i < offset; i++ {
		row = append(row, 0)
	}
	for d := 1; d <= days; d++ {
		row = append(row, d)
		if len(row) == 7 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	return rows
}

// monthTitle is "Diciembre 2026" in Spanish full month names.
func monthTitle(mm MonthMark) string {
	return strings.ToUpper(esMonths[int(mm.Month)-1][:1]) + esMonths[int(mm.Month)-1][1:] +
		fmt.Sprintf(" %d", mm.Year)
}

// weekdayHeader is the Monday-first header of the §5.2 example.
func weekdayHeader() string { return "lu ma mi ju vi sá do" }

// legendLines renders the legend: only the meanings actually marked in
// the two months, in the fixed order of the example, wrapped to the
// width when it does not fit the line.
func legendLines(c Calendar, m Mode, maxWidth int) []string {
	if maxWidth < 1 {
		maxWidth = 1
	}
	used := map[DayKind]bool{}
	for _, mm := range []MonthMark{c.From, c.To} {
		for _, d := range mm.Marked {
			used[d.Kind] = true
		}
	}
	// Entry at a time, in the example's order; each entry is one word of
	// the wrap only when it fits whole.
	var entries []string
	for _, e := range glyphNames {
		if !used[kindOfGlyph(e.g)] {
			continue
		}
		entries = append(entries, styled(m, glyphStyle(e.g), e.g.Symbol(m.ASCII))+" "+e.name)
	}
	var lines []string
	line := ""
	lineW := 0
	for _, e := range entries {
		w := stringCellWidth(e)
		switch {
		case line == "":
			line, lineW = e, w
		case lineW+3+w <= maxWidth:
			line += "   " + e
			lineW += 3 + w
		default:
			lines = append(lines, line)
			line, lineW = e, w
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// kindOfGlyph inverts the glyph table for the legend's canonical order.
func kindOfGlyph(g Glyph) DayKind {
	switch g {
	case GlyphNotify:
		return DayNotify
	case GlyphCounted:
		return DayCounted
	case GlyphInhabil:
		return DayInhabil
	case GlyphWeekend:
		return DayWeekend
	case GlyphDeadline:
		return DayDeadline
	}
	return DayPlain
}
