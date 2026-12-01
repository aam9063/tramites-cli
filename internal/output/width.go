package output

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Width is the rule of §5.2: every width decision counts terminal cells,
// never bytes. Everything here leans on charmbracelet/x/ansi so accented
// text, symbols and escape sequences measure the way a terminal shows
// them.

// stringCellWidth returns the width of s in terminal cells, escape
// sequences included at zero cells.
func stringCellWidth(s string) int { return ansi.StringWidth(s) }

// Wrap wraps s to at most width terminal cells per line: whole words where it
// can, a hard break where a single word would not fit. It is the same rule the
// readable pages obey, exposed for the document renderer, which has to hold one
// line width that no terminal decides.
func Wrap(s string, width int) []string { return wrapPlain(s, width) }

// stripANSI returns s without its ANSI escape sequences.
func stripANSI(s string) string { return ansi.Strip(s) }

// truncateCells cuts s at the largest whole printed edge that fits max
// cells.
func truncateCells(s string, max int) string {
	if max < 1 {
		return ""
	}
	return ansi.Truncate(s, max, "")
}

// padRight returns s padded with spaces up to w cells.
func padRight(s string, w int) string {
	if pad := w - stringCellWidth(s); pad > 0 {
		return s + strings.Repeat(" ", pad)
	}
	return s
}

// wrapPlain wraps s to at most width cells per line. It prefers the
// spaces between words; a single word wider than a whole line is
// hard-broken, so an official URL longer than the terminal still stays
// inside the width. Empty input yields one empty line.
//
// A non-breaking space (U+00A0) is a wrap glue, not a symbol: words are
// split on plain spaces only, so a short date written with glue —
// "28\u00a0nov\u00a02026" — stays one unit across the wrap, and the glue
// is printed back as an ordinary space, never reaching the output as a
// non-ASCII byte.
func wrapPlain(s string, width int) []string {
	if width < 1 {
		width = 1
	}
	var out []string
	for _, paragraph := range strings.Split(s, "\n") {
		out = append(out, wrapLineWidth(paragraph, width)...)
	}
	if len(out) == 0 {
		out = []string{""}
	}
	for i := range out {
		out[i] = strings.ReplaceAll(strings.TrimRight(out[i], " "), nbsp, " ")
	}
	return out
}

// nbsp is the wrap glue see wrapPlain.
const nbsp = "\u00a0"

// wrapLineWidth wraps one paragraph without its own newline. Words are
// split on plain spaces only, so the non-breaking-space glue of wrapPlain
// stays inside a word.
func wrapLineWidth(paragraph string, width int) []string {
	var out []string
	var line strings.Builder
	lineW := 0
	flush := func() {
		out = append(out, strings.TrimRight(line.String(), " "))
		line.Reset()
		lineW = 0
	}
	for _, word := range strings.FieldsFunc(paragraph, func(r rune) bool { return r == ' ' }) {
		for {
			w := stringCellWidth(word)
			switch {
			case w > width:
				// A word that alone exceeds the line is hard-broken.
				if lineW > 0 {
					flush()
				}
				chunk := truncateCells(word, width)
				out = append(out, chunk)
				word = strings.TrimPrefix(word, chunk)
				if word == "" || chunk == "" {
					// Nothing further to place, or the tail carries zero
					// printable cells: unwrap it from zero-width leftovers.
					out = append(out, strings.TrimRight(word, " "))
					break
				}
				continue
			case lineW == 0:
				line.WriteString(word)
				lineW = w
			case lineW+1+w <= width:
				line.WriteString(" " + word)
				lineW += 1 + w
			default:
				flush()
				line.WriteString(word)
				lineW = w
			}
			break
		}
	}
	flush()
	return out
}
