package output

import "strings"

// Table is a small tabular reading, as the skipped-days block of the §5.2
// example: one header line and one row of cells per record.
type Table struct {
	Headers []string
	Rows    [][]string
	// MinWidths raises the natural width of a column (in cells) so that a
	// page made of several tables —one per month, for instance— keeps the
	// same column rhythm all the way down instead of jittering from table
	// to table. Shorter or nil means "natural width".
	MinWidths []int
}

// RenderTable renders the table within the mode's width. From 60 columns
// it keeps the aligned columns of the example, wrapping the cells that
// must give way; below that it lays one record out as an aligned
// key/value card, one record per block, so no cell ever chases a
// horizontal line out of the terminal.
func RenderTable(tb Table, m Mode) string {
	if len(tb.Headers) == 0 || len(tb.Rows) == 0 {
		return ""
	}
	tb.Headers = applyText(m, tb.Headers)
	for i, row := range tb.Rows {
		tb.Rows[i] = applyText(m, row)
	}
	if m.Narrow() {
		return tableCards(tb, m)
	}
	return tableColumns(tb, m)
}

// applyText applies the mode's text rule (the ASCII separator) to a row
// of cells, so no cell of the table can reintroduce a non-ASCII symbol.
func applyText(m Mode, cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = m.text(c)
	}
	return out
}

// tableCards renders the vertical (<60 columns) form: each record as an
// aligned key/value block with the headers as its labels, blank line
// between records.
func tableCards(tb Table, m Mode) string {
	w := m.cells()
	p := stylesFor(m)
	keyW := 0
	for _, h := range tb.Headers {
		if k := stringCellWidth(h); k > keyW {
			keyW = k
		}
	}
	valueX := keyW + 2
	valueW := w - valueX

	var out []string
	for r, row := range tb.Rows {
		if r > 0 {
			out = append(out, "")
		}
		for c, h := range tb.Headers {
			var v string
			if c < len(row) {
				v = row[c]
			}
			label := styled(m, p.key, padRight(h, keyW)) + "  "
			wrapped := wrapPlain(v, valueW)
			for i, l := range wrapped {
				if i == 0 {
					out = append(out, appendIndent(label+l, m))
				} else {
					out = append(out, appendIndent(strings.Repeat(" ", valueX)+l, m))
				}
			}
			if len(wrapped) == 0 {
				out = append(out, appendIndent(label, m))
			}
		}
	}
	return strings.Join(out, "\n")
}

// tableColumns renders the wide form: one line per record where the
// cells fit, or a few aligned lines per record when the terminal is
// tighter. The header is bold on colour.
func tableColumns(tb Table, m Mode) string {
	w := m.cells()
	n := len(tb.Headers)
	p := stylesFor(m)

	// Natural column widths, plus the width below which a column cannot
	// go without inverting a word (its widest single word).
	widths := make([]int, n)
	minWidths := make([]int, n)
	for c, h := range tb.Headers {
		widths[c] = max(1, stringCellWidth(h))
		minWidths[c] = max(1, maxTokenWidth(h))
	}
	for _, row := range tb.Rows {
		for c := 0; c < n; c++ {
			var v string
			if c < len(row) {
				v = row[c]
			}
			widths[c] = max(widths[c], stringCellWidth(v))
			minWidths[c] = max(minWidths[c], max(1, maxTokenWidth(v)))
		}
	}
	for c := 0; c < n && c < len(tb.MinWidths); c++ {
		widths[c] = max(widths[c], tb.MinWidths[c])
	}

	// Give the wide columns away one cell at a time, widest first, until
	// the table fits or no column can shrink without hard-broken words.
	total := widthSums(widths)
	for total > w {
		widest := -1
		for c := 0; c < n; c++ {
			if widths[c] == maxInt(widths) && widths[c] > minWidths[c] {
				widest = c
				break
			}
		}
		if widest < 0 {
			break
		}
		widths[widest]--
		total--
	}

	align := func(cells []string) []string {
		height := 1
		wrapped := make([][]string, n)
		for c := 0; c < n; c++ {
			var v string
			if c < len(cells) {
				v = cells[c]
			}
			wrapped[c] = wrapPlain(v, widths[c])
			height = max(height, len(wrapped[c]))
		}
		var out []string
		for i := 0; i < height; i++ {
			var b strings.Builder
			for c := 0; c < n; c++ {
				if i >= len(wrapped[c]) {
					b.WriteString(strings.Repeat(" ", widths[c]))
				} else {
					b.WriteString(padRight(wrapped[c][i], widths[c]))
				}
				if c < n-1 {
					b.WriteString("  ")
				}
			}
			out = append(out, b.String())
		}
		return out
	}

	// A pathological input where every column sits at its minimum word
	// and the total still exceeds the width is cut at the line, aligned:
	// the guarantee under §5.2 outranks the table.
	clip := func(line string) string { return truncateCells(line, w) }

	var out []string
	for _, l := range align(tb.Headers) {
		out = append(out, appendIndent(clip(strings.TrimRight(styled(m, p.title, l), " ")), m))
	}
	for _, row := range tb.Rows {
		for _, l := range align(row) {
			out = append(out, appendIndent(clip(strings.TrimRight(l, " ")), m))
		}
	}
	return strings.Join(out, "\n")
}

// widthSums adds the column widths plus their two-cell gutters.
func widthSums(widths []int) int {
	total := 2 * (len(widths) - 1)
	for _, w := range widths {
		total += w
	}
	return total
}

// maxTokenWidth is the widest space-free chunk of s in cells: the width a
// column can never shrink below without inverting its words.
func maxTokenWidth(s string) int {
	m := 0
	for _, word := range strings.Fields(s) {
		if w := stringCellWidth(word); w > m {
			m = w
		}
	}
	return m
}

func maxInt(a []int) int {
	m := 0
	for _, v := range a {
		m = max(m, v)
	}
	return m
}

// ColumnWidths reports the natural width of each column (in cells) for the
// given headers and rows, which is what a caller needs to keep several
// tables aligned through Table.MinWidths.
func ColumnWidths(headers []string, rows [][]string) []int {
	n := len(headers)
	out := make([]int, n)
	for c, h := range headers {
		out[c] = max(1, stringCellWidth(h))
	}
	for _, row := range rows {
		for c := 0; c < n && c < len(row); c++ {
			out[c] = max(out[c], stringCellWidth(row[c]))
		}
	}
	return out
}
