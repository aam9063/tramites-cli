package output

import "strings"

// RenderSection renders a single bold line of section text, as the
// "Inhábiles saltados dentro del plazo:" line of the §5.2 example. The
// text wraps when it does not fit the line.
func RenderSection(text string, m Mode) string {
	var lines []string
	for _, l := range wrapPlain(text, m.cells()) {
		lines = append(lines, appendIndent(styled(m, styleTitle, l), m))
	}
	return strings.Join(lines, "\n")
}

// RenderHeading renders the top line of a reading: the title, bold, and
// when present the status seated on the right, as the show example shows
// ("SIA 000000 · Solicitud de ejemplo     ● Tramitación electrónica").
// The heading never carries an indent: it is the first line of the page.
//
// When the pair does not fit on one line, the title wraps shorter and the
// status seats on the right of the last title line, so nothing is cut
// that a wrap could keep whole.
func RenderHeading(title, status string, m Mode) string {
	w := m.cells()
	var out []string
	for _, l := range wrapPlain(title, w) {
		out = append(out, appendIndent(styled(m, styleTitle, l), m))
	}
	if status == "" {
		return strings.Join(out, "\n")
	}

	statusW := stringCellWidth(status)
	if statusW > w {
		// Status wider than the line: it wraps underneath the title.
		for _, l := range wrapPlain(status, w) {
			out = append(out, appendIndent(styled(m, styleDimmed, l), m))
		}
		return strings.Join(out, "\n")
	}

	// Seat the status on the right of the line: the title wraps shorter
	// only when the pair itself cannot share one line.
	headroom := w - statusW - 2 // two cells minimum between title and status
	titleLines := wrapPlain(title, w)
	if stringCellWidth(title) > headroom {
		titleLines = wrapPlain(title, headroom)
	}
	titleLines[len(titleLines)-1] = padRight(titleLines[len(titleLines)-1], w-statusW)

	out = out[:0]
	for i, l := range titleLines {
		if i < len(titleLines)-1 {
			out = append(out, appendIndent(styled(m, styleTitle, l), m))
			continue
		}
		// The seat line carries both halves, styled apart so no escape
		// spans the padding between them.
		seats := l + status
		if m.Color {
			seats = styled(m, styleTitle, l) + styled(m, styleDimmed, status)
		}
		out = append(out, appendIndent(seats, m))
	}
	return strings.Join(out, "\n")
}
