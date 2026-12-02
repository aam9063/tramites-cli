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

// MonthSlotWidth is the width in cells of one day slot of the drawn
// month: two for the right-aligned number, one for its mark or a space.
const MonthSlotWidth = 3

// MonthGridWidth is the width in cells of any week of the drawn month:
// the seven weekday slots, fixed whatever the month or its marks are —
// that is what keeps every weekday in its column.
const MonthGridWidth = 7 * MonthSlotWidth

// MonthGridPaint dresses the lines DrawMonthGrid draws; the geometry is
// shared, the palette is the presentation's. Every field takes finished
// text and returns it as the presentation writes it: the readable page
// dresses title and marks with its call-local palette and bolds the
// deadline's number on top of its mark, the TUI dresses title and
// header with its theme and gives the weekend and the declared
// non-working day the styles of its own palette. Which glyph a mark
// shows is not paint: the kind decides it, and both presentations read
// the same glyph table.
type MonthGridPaint struct {
	// ASCII asks for the ASCII substitutes (· becomes -) of the glyphs
	// the kind picks: the readable page follows its Mode.ASCII, and the
	// TUI, which never renders ASCII, says false.
	ASCII bool
	// Title dresses the month title ("Diciembre 2026").
	Title func(title string) string
	// Header dresses the Monday-first weekday header line.
	Header func(header string) string
	// Num dresses the right-aligned two-cell number of a marked day. It
	// never touches an unmarked day: that keeps its plain number.
	Num func(kind DayKind, num string) string
	// Mark dresses the one-cell mark of a marked day; it receives the
	// glyph's symbol the kind picked.
	Mark func(kind DayKind, symbol string) string
}

// DrawMonthGrid draws one month of §5.2 — the month title, the weekday
// header and one line per week — for both presentations that draw it, the
// readable page of a run and the TUI. The geometry has its one definition
// here: Monday-first weeks zero-padded with no day before the first and
// after the last, one fixed MonthSlotWidth slot per day — two for the
// right-aligned number, one for its symbol or a space — so the same
// weekday starts at the same column in every row of the month, as §5.2
// shows ("18○19·20·": the symbol lives in its cell and the separator
// collapses into the slot), and no separator between slots, so the join
// keeps every weekday column fixed.
func DrawMonthGrid(mm MonthMark, paint MonthGridPaint) []string {
	lines := []string{
		paint.Title(monthTitle(mm)),
		paint.Header(weekdayHeader()),
	}
	for _, week := range weeks(mm) {
		cells := make([]string, len(week))
		for slot, day := range week {
			if day == 0 {
				cells[slot] = emptyCell
				continue
			}
			kind := mm.Means(day)
			num := fmt.Sprintf("%2d", day)
			if kind == DayPlain {
				// An unmarked day leaves its symbol slot empty.
				cells[slot] = num + " "
				continue
			}
			cells[slot] = paint.Num(kind, num) + paint.Mark(kind, glyphOf(kind).Symbol(paint.ASCII))
		}
		lines = append(lines, strings.Join(cells, ""))
	}
	return lines
}

// RenderCalendar draws the two months side by side from 60 columns,
// stacked one under the other below that, with the legend of the meanings
// actually marked under the grid — as the §5.2 deadline example shows.
func RenderCalendar(c Calendar, m Mode) string {
	p := stylesFor(m)
	// A run that opens and closes inside one month draws that month
	// once: the run covers exactly one month, and showing it twice
	// twice would just say the reader is looking at a wall.
	blocks := []MonthMark{c.From, c.To}
	if c.From.Year == c.To.Year && c.From.Month == c.To.Month {
		blocks = blocks[:1]
	}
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

	legend := legendLines(p, c, m, m.cells())
	out := append(grid, "")
	out = append(out, legend...)
	lines := make([]string, 0, len(out))
	for _, l := range out {
		lines = append(lines, appendIndent(strings.TrimRight(l, " "), m))
	}
	return strings.Join(lines, "\n")
}

// monthBlock draws one month through DrawMonthGrid, painting it with
// the palette of the mode: the palette's title, the palette's glyphs,
// and the deadline's number inside the highlight's style. The header
// stays plain — the readable page, unlike the TUI, does not dress it.
func monthBlock(mm MonthMark, m Mode) []string {
	p := stylesFor(m)
	return DrawMonthGrid(mm, MonthGridPaint{
		ASCII:  m.ASCII,
		Title:  func(title string) string { return styled(m, p.title, title) },
		Header: func(header string) string { return header },
		Num: func(kind DayKind, num string) string {
			if kind == DayDeadline {
				return styled(m, p.end, num)
			}
			return num
		},
		Mark: func(kind DayKind, symbol string) string {
			return styled(m, p.glyph(glyphOf(kind)), symbol)
		},
	})
}

// emptyCell is one unoccupied day slot: exactly MonthSlotWidth cells,
// like a filled one, so the weekdays after it keep their column. It is
// derived, not written out, so the two cannot drift apart.
var emptyCell = strings.Repeat(" ", MonthSlotWidth)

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

// monthTitle is "Diciembre 2026": the same wording FormatMonthYearES
// renders, so the drawn month blocks and the monthly sections of the
// calendar page cannot drift apart.
func monthTitle(mm MonthMark) string {
	return FormatMonthYearES(mm.Year, mm.Month)
}

// weekdayHeader is the Monday-first header of the §5.2 example.
func weekdayHeader() string { return "lu ma mi ju vi sá do" }

// legendLines renders the legend: only the meanings actually marked in
// the two months, in the fixed order of the example, wrapped to the
// width when it does not fit the line.
func legendLines(p styleSet, c Calendar, m Mode, maxWidth int) []string {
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
		entries = append(entries, styled(m, p.glyph(e.g), e.g.Symbol(m.ASCII))+" "+e.name)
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
