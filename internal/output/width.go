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
		out[i] = strings.TrimRight(out[i], " ")
	}
	return out
}

// wrapLineWidth wraps one paragraph without its own newline.
func wrapLineWidth(paragraph string, width int) []string {
	var out []string
	var line strings.Builder
	lineW := 0
	flush := func() {
		out = append(out, strings.TrimRight(line.String(), " "))
		line.Reset()
		lineW = 0
	}
	for _, word := range strings.Fields(paragraph) {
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
