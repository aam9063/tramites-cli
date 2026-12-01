package output

import "strings"

// Footer is the provenance ending of §5.2. Source is the source or data
// line the caller composes ("Fuente: ...", "Basado en datos de ..."); the
// notices are the fixed literals the project owes on every output.
//
// Both example shapes of §5.2 are expressible: the deadline example ends
// with its orientative note and the based-on line; the show example ends
// with the source line and the unaffiliation notice.
type Footer struct {
	Note   string // optional notice, e.g. "Orientativo. Manda lo que diga la notificación y el órgano."
	Source string // source or data-stamp line, verbatim
	Notice string // optional fixed notice, e.g. "Proyecto independiente, sin vinculación con ninguna Administración."
}

// RenderFooter renders the provenance lines: note, source, notice, in
// that order, each wrapped to the width and kept within it. The footer
// closes the page with no blank line of its own: the caller separates it.
func RenderFooter(f Footer, m Mode) string {
	p := stylesFor(m)
	var lines []string
	for _, text := range []string{f.Note, f.Source, f.Notice} {
		if strings.TrimSpace(text) == "" {
			continue
		}
		for _, l := range wrapPlain(m.text(text), m.cells()) {
			lines = append(lines, appendIndent(styled(m, p.dimmed, l), m))
		}
	}
	return strings.Join(lines, "\n")
}
