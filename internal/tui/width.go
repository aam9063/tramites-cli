package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Width measures a string the only way the frame may measure it: in
// terminal cells (ANSI styling excluded). An accented character, a `─`,
// a `·` or an arrow each count exactly one cell.
func Width(s string) int {
	return ansi.StringWidth(s)
}

// clip cuts s to w cells, whole glyphs only, marking the cut with `…`.
// It cuts at a cell boundary and can therefore land inside a word: the
// word-preserving path is wrapWords, and clip is the last resort for a
// string with no spaces to break on. Strings that already fit come back
// untouched.
func clip(s string, w int) string {
	if Width(s) <= w {
		return s
	}
	return ansi.Truncate(s, maxInt(w-1, 0), "…")
}

// pad widens s with trailing plain spaces to exactly w cells; an s wider
// than w is clipped, so the frame keeps its exact right edge under every
// width (S2). The padding goes outside the styling: fills carry no colour.
func pad(s string, w int) string {
	got := Width(s)
	switch {
	case got > w:
		return clip(s, w)
	case got == w:
		return s
	default:
		return s + strings.Repeat(" ", w-got)
	}
}

// wrapWords breaks s on spaces only, to lines of at most w cells; a word
// is never split in two, and a single word wider than w is clipped with
// `…` (the banner rule of S2). Always returns at least one line.
func wrapWords(s string, w int) []string {
	if w <= 0 {
		return []string{clip(s, 1)}
	}
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		joined := word
		if cur != "" {
			joined = cur + " " + word
		}
		if Width(joined) <= w {
			cur = joined
			continue
		}
		if cur != "" {
			lines = append(lines, cur)
			cur = ""
		}
		if Width(word) > w {
			lines = append(lines, clip(word, w))
			continue
		}
		cur = word
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

// repeat returns n copies of s with always at least one, so a border
// never loses its rail.
func repeat(s string, n int) string {
	if n < 1 {
		n = 1
	}
	return strings.Repeat(s, n)
}

// ind returns an indent of n spaces, clamped at a negative count to zero.
func ind(n int) string {
	if n < 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}

// wrapLines breaks s (plain or already styled) whole-word to lines of
// at most w cells, prefixed with the indent, so a styled body line is
// laid out with the same Width rule as everything else. Always returns
// at least one line.
func wrapLines(s string, indent, w int) []string {
	lines := wrapWords(s, w-indent)
	for i, line := range lines {
		lines[i] = ind(indent) + line
	}
	return lines
}

// maxInt is the cell arithmetic helper that keeps clipping sane.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
