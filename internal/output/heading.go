package output

import "strings"

// RenderSection renders a single bold line of section text, as the
// "Inhábiles saltados dentro del plazo:" line of the §5.2 example. The
// text wraps when it does not fit the line.
func RenderSection(text string, m Mode) string {
	p := stylesFor(m)
	var lines []string
	for _, l := range wrapPlain(m.text(text), m.cells()) {
		lines = append(lines, appendIndent(styled(m, p.title, l), m))
	}
	return strings.Join(lines, "\n")
}

// minHeadroom is the seat width a status needs to leave for the title:
// below it the title would wrap into one letter per line, so the status
// stacks below the title instead (as the wider-than-line status already
// does).
const minHeadroom = 10

// RenderHeading renders the top line of a reading: the title, bold, and
// when present the status seated on the right, as the show example shows
// ("SIA 000000 · Solicitud de ejemplo     ● Tramitación electrónica").
// The heading never carries an indent: it is the first line of the page.
//
// When the pair does not fit on one line, the title wraps shorter and the
// status seats on the right of the last title line, so nothing is cut
// that a wrap could keep whole. When the status leaves no headroom —
// nearly as wide as the line itself — it stacks below the title rather
// than squeezing the title into letter-per-line reflow.
func RenderHeading(title, status string, m Mode) string {
	title, status = m.text(title), m.text(status)
	w := m.cells()
	p := stylesFor(m)
	var out []string
	for _, l := range wrapPlain(title, w) {
		out = append(out, appendIndent(styled(m, p.title, l), m))
	}
	if status == "" {
		return strings.Join(out, "\n")
	}

	statusW := stringCellWidth(status)
	if statusW > w {
		// Status wider than the line: it wraps underneath the title.
		for _, l := range wrapPlain(status, w) {
			out = append(out, appendIndent(styled(m, p.dimmed, l), m))
		}
		return strings.Join(out, "\n")
	}

	headroom := w - statusW - 2 // two cells minimum between title and status
	if headroom < minHeadroom {
		// No seat to offer: stack the status below the title, as the
		// wider-than-line status already does.
		for _, l := range wrapPlain(status, w) {
			out = append(out, appendIndent(styled(m, p.dimmed, l), m))
		}
		return strings.Join(out, "\n")
	}

	// Seat the status on the right of the line: the title wraps shorter
	// only when the pair itself cannot share one line.
	titleLines := wrapPlain(title, w)
	if stringCellWidth(title) > headroom {
		titleLines = wrapPlain(title, headroom)
	}
	titleLines[len(titleLines)-1] = padRight(titleLines[len(titleLines)-1], w-statusW)

	out = out[:0]
	for i, l := range titleLines {
		if i < len(titleLines)-1 {
			out = append(out, appendIndent(styled(m, p.title, l), m))
			continue
		}
		// The seat line carries both halves, styled apart so no escape
		// spans the padding between them.
		seats := l + status
		if m.Color {
			seats = styled(m, p.title, l) + styled(m, p.dimmed, status)
		}
		out = append(out, appendIndent(seats, m))
	}
	return strings.Join(out, "\n")
}
