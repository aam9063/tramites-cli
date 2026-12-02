package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/aam9063/tramites-cli/internal/output"
)

// The drawn month of the TUI has no golden file of its own, so this test pins
// its exact lines: the readable page's goldens cover the other presentation of
// the same shared drawing, and without this a regression in the grid's own
// painting would pass the whole suite (REF-09 review, JD-A-001). Colour is not
// pinned here — the readable goldens pin the palette of their page — but every
// cell, in every row, is.
func TestMonthGridDrawsExactLines(t *testing.T) {
	stripped := func(lines []string) []string {
		out := make([]string, len(lines))
		for i, line := range lines {
			out[i] = ansi.Strip(line)
		}
		return out
	}

	got := stripped(monthGrid(2026, time.December, nil))
	want := []string{
		"Diciembre 2026",
		"lu ma mi ju vi sá do",
		"     1  2  3  4  5  6 ",
		"  7  8  9 10 11 12 13 ",
		" 14 15 16 17 18 19 20 ",
		" 21 22 23 24 25 26 27 ",
		" 28 29 30 31          ",
	}
	if len(got) != len(want) {
		t.Fatalf("drew %d lines, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
	// Every week is one fixed grid wide, plus the view's one-cell indent: that
	// is what keeps the weekdays in their column, and it is the geometry REF-09
	// moved into the shared piece.
	for i := 2; i < len(got); i++ {
		if w := Width(got[i]); w != 1+output.MonthGridWidth {
			t.Errorf("line %d is %d cells, want %d: %q", i, w, 1+output.MonthGridWidth, got[i])
		}
	}

	// A marked day keeps its number and puts the glyph in the slot after it: the
	// weekend takes the dim dot, a declared day the stamp cross, and no mark
	// shifts a weekday column.
	marked := stripped(monthGrid(2026, time.December, map[int]dayMark{
		5:  {motive: "weekend"},
		6:  {motive: "weekend"},
		8:  {motive: "holiday"},
		25: {motive: "holiday"},
	}))
	for i, want := range map[int]string{
		2: "     1  2  3  4  5· 6·",
		3: "  7  8✕ 9 10 11 12 13 ",
		5: " 21 22 23 24 25✕26 27 ",
	} {
		if marked[i] != want {
			t.Errorf("line %d = %q, want %q", i, marked[i], want)
		}
	}
}
