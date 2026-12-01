package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The golden store of the data commands (CMD-02a T5): the readable page
// of a fresh `data update` and of a `data status` whose snapshot is
// stale, rendered at 100, 60 and 52 columns, colour and plain, in UTF-8
// and ASCII, plus the --json envelope of both. Golden files live under
// ../../testdata/render, next to the other commands' goldens.
//
// Regenerate deliberately and review the diff:
//
//	go test ./internal/cli -run TestDataGolden -update -count=1
//
// The pinned entries are composed as explicit data (the fixed stamps,
// counts and warnings below) rather than through the importer, as the
// CORE-01 samples are: the run itself is exercised with a fake fetcher
// by internal/app/data_test.go, and both commands' env result is what
// the renderer serves. No golden reads the wall clock.
func dataGoldenEntries() map[string]app.DataResult {
	trueVal := true
	return map[string]app.DataResult{
		// The fresh `data update` over the recorded DIR3 catalogue: 11
		// listings read, 6 reference catalogs declared without a reader,
		// nothing stale to delete.
		"cmd-data-update": {
			Kind:      app.KindUpdate,
			Stamp:     time.Date(2026, time.November, 30, 9, 41, 0, 0, output.Madrid()),
			UpdatedAt: "2026-11-30T09:41:00+01:00",
			AgeDays:   0,
			Units:     7, UGEPs: 5, Services: 2,
			Files:            11,
			Deleted:          0,
			DeclaredUnparsed: 6,
			Force:            &trueVal,
			Sources:          dataGoldenSources("2026-11-30T09:41:00+01:00"),
		},
		// The `data status` of a snapshot 45 civil days old: the P-06
		// staleness warning travels with the answer; it never blocks.
		"cmd-data-status": {
			Kind:      app.KindStatus,
			Stamp:     time.Date(2026, time.October, 16, 9, 41, 0, 0, output.Madrid()),
			UpdatedAt: "2026-10-16T09:41:00+02:00",
			AgeDays:   45,
			Units:     7, UGEPs: 5, Services: 2,
			Files:            11,
			Deleted:          0,
			DeclaredUnparsed: 6,
			Warnings: []model.Warning{
				{
					Code:    "stale_snapshot",
					Message: "La instantánea tiene más de 31 días (hace 45). Mira su frescura antes de usarla.",
					Hint:    "tramites data update",
				},
			},
			Sources: dataGoldenSources("2026-10-16T09:41:00+02:00"),
		},
	}
}

// dataGoldenSources is the DIR3 provenance the app result carries, with
// the citation the PAe demands (docs/fuentes.md#dir3).
func dataGoldenSources(retrievedAt string) []model.Source {
	return []model.Source{{
		Name:        "Directorio Común de Unidades Orgánicas y Oficinas (DIR3)",
		URL:         "https://administracionelectronica.gob.es/ctt/dir3",
		Citation:    "Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública",
		RetrievedAt: retrievedAt,
	}}
}

// TestDataGolden pins the commands' renders byte for byte in every
// documented mode, and the JSON envelope of both along the wire.
func TestDataGolden(t *testing.T) {
	entries := dataGoldenEntries()
	for _, sample := range []struct {
		name string
		res  app.DataResult
	}{
		{"cmd-data-update", entries["cmd-data-update"]},
		{"cmd-data-status", entries["cmd-data-status"]},
	} {
		for _, g := range goldenConfigs {
			golden := sample.name + "-" + g.name + ".txt"
			got := renderData(sample.res, g.mode)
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
		// JSON value with the CORE-01 frame and the data payload at the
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

// TestDataRenderFitsEveryWidth pins the hard width rule for the data
// pages: no line, in any render mode alphabet, spills past the terminal
// width, and a colourless render carries no ANSI escapes.
func TestDataRenderFitsEveryWidth(t *testing.T) {
	entries := dataGoldenEntries()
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
				page := renderData(res, m)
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
