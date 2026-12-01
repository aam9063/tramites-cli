package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The golden store of the unit commands (UNIT-01 T4), the calendar
// command's golden store mirrored: `unit show` over the pinned hierarchy and
// `unit tree` over the same unit — its hierarchy names an ancestor this
// snapshot does not hold, and the page states the gap — rendered at 100, 60
// and 52 columns, colour and plain, in UTF-8 and ASCII, plus the --json
// envelopes of both. Golden files live under ../../testdata/render, next to
// the other commands' goldens.
//
// Regenerate deliberately and review the diff:
//
//	go test ./internal/cli -run TestUnitGolden -update -count=1

// unitGoldenEntries are the pinned entries; the snapshot stamp lives in the
// fixture, so nothing here reads the wall clock.
func unitGoldenEntries(t *testing.T) map[string]app.UnitResult {
	t.Helper()
	dir := t.TempDir()
	seedUnitSnapshotAt(t, dir, unitFixtureDocs()...)
	build := func(name string, in app.UnitInput) app.UnitResult {
		res, err := app.Unit(in)
		if err != nil {
			t.Fatalf("Unit (%s): %v", name, err)
		}
		return res
	}
	return map[string]app.UnitResult{
		// The unit itself: identity, the transcribed columns and the related
		// units the record names.
		"cmd-unit-show": build("show", app.UnitInput{Dir3: "E03168302", DataDir: dir}),
		// The same unit with its hierarchy from the root down, the absent
		// ancestor marked as outside the snapshot.
		"cmd-unit-tree": build("tree", app.UnitInput{Dir3: "E03168302", DataDir: dir, WithTree: true}),
	}
}

// TestUnitGolden pins the commands' renders byte for byte in every
// documented mode, and the JSON envelopes of both along the wire.
func TestUnitGolden(t *testing.T) {
	entries := unitGoldenEntries(t)
	for _, sample := range []struct {
		name string
		res  app.UnitResult
	}{
		{"cmd-unit-show", entries["cmd-unit-show"]},
		{"cmd-unit-tree", entries["cmd-unit-tree"]},
	} {
		for _, g := range goldenConfigs {
			golden := sample.name + "-" + g.name + ".txt"
			got := renderUnit(sample.res, g.mode)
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

		// The --json envelope, byte-pinned as the command prints it: one
		// JSON value with the CORE-01 frame and the unit payload at the
		// top level (S4).
		envGolden := sample.name + "-envelope.json"
		var buf bytes.Buffer
		if err := output.Envelope(&buf, sample.res.Envelope()); err != nil {
			t.Fatalf("Envelope (%s): %v", sample.name, err)
		}
		if *updateGolden {
			if err := os.WriteFile(filepath.Join(goldenDir, envGolden), buf.Bytes(), 0o644); err != nil {
				t.Fatalf("writing golden %s: %v", envGolden, err)
			}
			continue
		}
		raw, err := os.ReadFile(filepath.Join(goldenDir, envGolden))
		if err != nil {
			t.Fatalf("read golden %s (generate with -update): %v", envGolden, err)
		}
		if want := string(raw); buf.String() != want {
			t.Errorf("%s envelope differs from golden:\n--- got\n%s\n--- golden\n%s", sample.name, buf.String(), want)
		}
	}
}
