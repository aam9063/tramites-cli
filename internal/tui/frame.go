package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Shortcut is one key of the foot bar: the pressed key and the short
// hint next to it ("q salir").
type Shortcut struct {
	Key   string
	Label string
}

// Hint is one shortcut with the rank at which it drops from the foot
// bar (S6): the higher the rank, the sooner it leaves when the row does
// not fit; rank 0 never drops, so `q salir` always survives. The hints
// enter the bar whole or not at all — never half in.
type Hint struct {
	Shortcut
	Rank int
}

// footSep is the join between the members of the foot bar (the separator
// trafico-cli uses), with its width in cells.
const footSep = "  ·  "

// Foot is the input of the shortcut row: the shell's views named the way
// the menu names them, the view shown now (empty for the start menu,
// which names no number) and the ranked hints.
type Foot struct {
	Views   []string
	Current string
	Hints   []Hint
}

// footLefts returns the two left members the bar tries, in order, like
// trafico-cli does: every view named with the current one bracketed, and
// only the current one bracketed (the start menu names itself `[inicio]`).
func footLefts(f Foot) []string {
	var full string
	for i, v := range f.Views {
		if i > 0 {
			full += " "
		}
		if v == f.Current {
			full += "[" + v + "]"
			continue
		}
		full += v
	}
	current := f.Current
	if current == "" {
		current = "inicio"
	}
	return []string{full, "[" + current + "]"}
}

// footBar assembles the shortcut row to a budget in cells the way
// trafico-cli does it: try the named-views bar first, then only the
// current view, dropping whole hints — the highest rank first, rank 0
// never — while the row does not fit. It returns the styled row the
// frame places at the foot.
func footBar(budget int, f Foot) string {
	lefts := footLefts(f)
	for _, left := range lefts {
		hints := make([]Hint, 0, len(f.Hints))
		hints = append(hints, f.Hints...)
		row := footJoin(left, hints)
		for len(hints) > 0 && Width(row) > budget {
			worst := 0
			for i, h := range hints {
				if h.Rank > hints[worst].Rank {
					worst = i
				}
			}
			if hints[worst].Rank == 0 {
				break
			}
			hints = append(hints[:worst], hints[worst+1:]...)
			row = footJoin(left, hints)
		}
		if Width(row) <= budget {
			return row
		}
	}
	// Absurdly narrow window: keep the position indicator and the hints
	// that cannot drop, and let the frame truncate rather than break open.
	queue := make([]Hint, 0, len(f.Hints))
	for _, h := range f.Hints {
		if h.Rank == 0 {
			queue = append(queue, h)
		}
	}
	return footJoin(lefts[len(lefts)-1], queue)
}

// footJoin styles the left member and the ranked hints with the
// separator between every member.
func footJoin(left string, hints []Hint) string {
	parts := make([]string, 0, len(hints)+1)
	if left != "" {
		parts = append(parts, styleDim.Render(left))
	}
	for _, h := range hints {
		parts = append(parts, styleKey.Render(h.Key)+" "+styleDim.Render(h.Label))
	}
	return strings.Join(parts, styleDim.Render(footSep))
}

// Frame assembles the common frame to exactly outer cells wide (S2):
// rounded border, a title bar naming the view and the active filters,
// the body and the shortcut bar at the foot. Every line it returns is
// exactly outer wide — nothing overflows and no right edge is ragged.
func Frame(width int, title string, filters []string, body []string, foot Foot) string {
	outer := clampedOuter(width)
	inner := outer - 2 // the two border rails

	rows := []string{
		rail(styleBorder, "╭", repeat("─", inner), "╮"),
		bordered(titleRow(title, filters, inner), inner),
		rail(styleBorder, "├", repeat("─", inner), "┤"),
	}
	for _, line := range body {
		rows = append(rows, bordered(line, inner))
	}
	rows = append(rows,
		rail(styleBorder, "├", repeat("─", inner), "┤"),
		// The reserve keeps breathing room either side of the bar, on top
		// of the one cell each content row already spends on padding.
		bordered(footBar(inner-footReserve, foot), inner),
		rail(styleBorder, "╰", repeat("─", inner), "╯"),
	)
	return strings.Join(rows, "\n")
}

// footReserve is the breathing room the foot bar keeps inside the inner
// width, like trafico-cli keeps six cells in its footer of old.
const footReserve = 4

// titleRow styles the title bar content: view in orange, then the active
// filters (none is silent). The padding is `bordered`'s job, like every
// other content row, so the air is the same on both sides.
func titleRow(title string, filters []string, inner int) string {
	content := styleView.Render(title)
	if len(filters) > 0 {
		content += styleDim.Render(" · " + strings.Join(filters, ", ") + " (filtro)")
	}
	return content
}

// contentRow places one line of content between the inner side padding:
// one cell of air either side of the text, so nothing ever touches a rail
// (the title bar read `│inicio` before TUI-01 was reviewed).
func contentRow(content string, inner int) string {
	return " " + pad(content, maxInt(inner-2, 1)) + " "
}

// bordered places one content line between the side rails, padded to inner.
func bordered(content string, inner int) string {
	return rail(styleBorder, "│", contentRow(content, inner), "│")
}

// rail wraps a middle piece with its two corner strokes, all styled.
func rail(style lipgloss.Style, left, mid, right string) string {
	return style.Render(left + mid + right)
}

// cutTail trims lines to height rows the way the start menu ends a cut:
// the body keeps its first rows and the last one marks the cut with an
// ellipsis, so a list continues below instead of overflowing.
func cutTail(lines []string, height int) []string {
	if height < 1 {
		return nil
	}
	if len(lines) <= height {
		return lines
	}
	cut := append([]string{}, lines[:height]...)
	cut[height-1] = styleDim.Render("…") // the list continues below
	return cut
}

// clampedOuter applies the §5.2 width contract to a terminal width: 40 to
// 140 cells, with an 80 fallback for a model that has not seen a
// WindowSizeMsg yet.
func clampedOuter(width int) int {
	switch {
	case width <= 0:
		return defaultOuter
	case width < minOuter:
		return minOuter
	case width > maxOuter:
		return maxOuter
	default:
		return width
	}
}

// bodyRows is the room the body has inside the frame: the terminal rows
// minus the rails and separators and the title and foot rows. Zero means
// "not measured yet" (no WindowSizeMsg), and the body then draws whole.
func bodyRows(height int) int {
	if height <= 0 {
		return 0
	}
	return maxInt(height-frameChrome, 0)
}

// frameChrome is the number of frame rows the body never gets: top rail,
// title, separator, separator, foot and bottom rail.
const frameChrome = 6

// contentWidth is the room a content row has inside the frame: the
// clamped outer width minus the two rails and the one cell of padding
// either side.
func contentWidth(width int) int {
	return maxInt(clampedOuter(width)-4, 1)
}

// minOuter, maxOuter and defaultOuter are the §5.2 width contract the
// frame keeps: measured in cells from 40 up to 140, with an 80 fallback
// for a model that has not seen a WindowSizeMsg yet.
const (
	minOuter     = 40
	maxOuter     = 140
	defaultOuter = 80
)
