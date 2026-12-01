package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The golden store of the calendar command (CMD-01b T5), the deadline
// command's T6 mirrored: the whole AGE year 2026 and the art. 30.6 dual
// entry over the same year, rendered at 100, 60 and 52 columns, colour
// and plain, in UTF-8 and ASCII, plus the --json envelope of the single
// entry. Golden files live under ../../testdata/render, next to the
// other commands' goldens.
//
// Regenerate deliberately and review the diff:
//
//	go test ./internal/cli -run TestCalendarGolden -update -count=1

// calendarGoldenEntries are the pinned entries; the year lives in the
// entry, so nothing here reads the wall clock.
func calendarGoldenEntries(t *testing.T) map[string]app.CalendarResult {
	t.Helper()
	build := func(name string, in app.CalendarInput) app.CalendarResult {
		res, err := app.Calendar(in)
		if err != nil {
			t.Fatalf("Calendar (%s): %v", name, err)
		}
		return res
	}
	return map[string]app.CalendarResult{
		// The whole AGE civil year 2026: seven declared holidays, every
		// Saturday and Sunday under the weekly rule.
		"cmd-calendar": build("state", app.CalendarInput{
			Year:   2026,
			Scopes: []string{"state"},
		}),
		// The art. 30.6 dual entry: Ándalucía declares days the AGE works
		// (Jueves Santo, Todos los Santos desplazado, the displaced
		// Constitución), which the page names as conflicts.
		"cmd-calendar-art306": build("art306", app.CalendarInput{
			Year:   2026,
			Scopes: []string{"state", "region:AN"},
		}),
	}
}

// TestCalendarGolden pins the command's renders byte for byte in every
// documented mode, and the JSON envelope of the main entry along the
// wire.
func TestCalendarGolden(t *testing.T) {
	entries := calendarGoldenEntries(t)
	for _, sample := range []struct {
		name string
		res  app.CalendarResult
	}{
		{"cmd-calendar", entries["cmd-calendar"]},
		{"cmd-calendar-art306", entries["cmd-calendar-art306"]},
	} {
		for _, g := range goldenConfigs {
			golden := sample.name + "-" + g.name + ".txt"
			got := renderCalendar(sample.res, g.mode)
			if *updateGolden {
				if err := os.WriteFile(filepath.Join(goldenDir, golden), []byte(got), 0o644); err != nil {
					t.Fatalf("writing golden %s: %v", golden, err)
				}
				continue
			}
			raw, err := os.ReadFile(filepath.Join(goldenDir, golden))
			if err != nil {
				t.Fatalf("read golden %s (generate with -update): %v", golden, err)
			}
			if want := string(raw); got != want {
				t.Errorf("rendering %s (%s) differs from golden:\n--- got\n%s\n--- golden\n%s",
					sample.name, g.name, got, want)
			}
		}
	}

	// The --json envelope of the exemplary entry, byte-pinned as the
	// command prints it: one JSON value with the CORE-01 frame.
	envGolden := "cmd-calendar-envelope.json"
	var buf bytes.Buffer
	if err := output.Envelope(&buf, entries["cmd-calendar"].Envelope()); err != nil {
		t.Fatalf("Envelope: %v", err)
	}
	if *updateGolden {
		if err := os.WriteFile(filepath.Join(goldenDir, envGolden), buf.Bytes(), 0o644); err != nil {
			t.Fatalf("writing golden %s: %v", envGolden, err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.Join(goldenDir, envGolden))
	if err != nil {
		t.Fatalf("read golden %s (generate with -update): %v", envGolden, err)
	}
	if want := string(raw); buf.String() != want {
		t.Errorf("calendar envelope differs from golden:\n--- got\n%s\n--- golden\n%s", buf.String(), want)
	}
}

// TestCalendarRenderFitsEveryWidth pins the hard width rule for the
// calendar page: no line, in any render mode alphabet, spills past the
// terminal width, and a colourless render carries no ANSI escapes. The
// asserted entry is the pinned golden example; its year is fixed, so
// nothing here reads the wall clock.
func TestCalendarRenderFitsEveryWidth(t *testing.T) {
	res := calendarGoldenEntries(t)["cmd-calendar"]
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
			page := renderCalendar(res, m)
			for i, line := range strings.Split(page, "\n") {
				if c := ansi.StringWidth(line); c > w {
					t.Errorf("%s w=%d line %d takes %d cells, over the %d limit: %q",
						conf.name, w, i, c, w, line)
				}
			}
			if strings.ContainsRune(page, '\x1b') {
				t.Errorf("%s w=%d: ANSI escapes leaked into a colourless render", conf.name, w)
			}
		}
	}
}
