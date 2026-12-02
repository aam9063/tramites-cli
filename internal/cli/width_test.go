package cli

import (
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/charmbracelet/x/ansi"

	"github.com/aam9063/tramites-cli/internal/output"
)

// Width rule (AGENTS.md §5.1, REGLA dura): 40 to 140 columns in cells.
const (
	clampWidthMin = 40
	clampWidthMax = 140
)

// TestUnitRenderFitsEveryWidth pins the hard width rule for the unit
// pages (UNIT-01 T4): no line of the show or tree page, in any render mode
// alphabet, may spill past the terminal width, and a colourless render
// carries no ANSI escapes. The asserted entries are the pinned golden
// examples; their stamp is fixed, so nothing here reads the wall clock.
func TestUnitRenderFitsEveryWidth(t *testing.T) {
	entries := unitGoldenEntries(t)
	for name, res := range entries {
		for w := clampWidthMin; w <= clampWidthMax; w++ {
			for _, conf := range []struct {
				label string
				ascii bool
			}{
				{"utf8", false},
				{"ascii", true},
			} {
				var m output.Mode
				m.Width = w
				m.ASCII = conf.ascii
				page := renderUnit(res, m)
				for i, line := range strings.Split(page, "\n") {
					if c := ansi.StringWidth(line); c > w {
						t.Errorf("%s (%s) w=%d line %d takes %d cells, over the %d limit: %q",
							name, conf.label, w, i, c, w, line)
					}
				}
				if strings.ContainsRune(page, '\x1b') {
					t.Errorf("%s (%s) w=%d: ANSI escapes leaked into a colourless render", name, conf.label, w)
				}
			}
		}
	}
}

// TestDeadlineRenderFitsEveryWidth pins the hard width rule: no line of
// the deadline page, in any render mode alphabet, may spill past the
// terminal width, and a colourless or ASCII render carries no ANSI
// escapes. The asserted entries are the pinned golden examples; their
// reference dates are fixed, so nothing here reads the wall clock.
func TestDeadlineRenderFitsEveryWidth(t *testing.T) {
	for name, res := range goldenEntries(t) {
		deadlineWidthSweep(t, name, res)
	}
}

func deadlineWidthSweep(t *testing.T, name string, res app.DeadlineResult) {
	t.Helper()
	for w := clampWidthMin; w <= clampWidthMax; w++ {
		for _, conf := range []struct {
			name  string
			ascii bool
		}{
			{"utf8", false},
			{"ascii", true},
		} {
			var m output.Mode
			m.Width = w
			m.ASCII = conf.ascii
			page := renderDeadline(res, m)
			for i, line := range strings.Split(page, "\n") {
				if c := ansi.StringWidth(line); c > w {
					t.Errorf("%s (%s) w=%d line %d takes %d cells, over the %d limit: %q",
						name, conf.name, w, i, c, w, line)
				}
			}
			if strings.ContainsRune(page, '\x1b') {
				t.Errorf("%s w=%d: ANSI escapes leaked into a colourless render", name, w)
			}
		}
	}
}
