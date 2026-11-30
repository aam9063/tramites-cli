package output

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// The readable golden store (§5.2): both samples at 100 and 60 columns,
// with and without colour, in UTF-8 and in ASCII. Golden files live under
// ../../testdata/render next to the JSON envelope goldens.
//
// Regenerate deliberately and review the diff:
//
//	go test ./internal/output -run Gold -update -count=1
var updateGolden = flag.Bool("update", false, "rewrite the readable golden files")

// goldenConfigs are the documented modes the contract pins: 100 and 60
// columns, colour on and off, UTF-8 and ASCII — plus 52 columns, so the
// below-60 vertical design has a pinned artefact to look at.
var goldenConfigs = []struct {
	name string
	mode Mode
}{
	{"w100-color-utf8", Mode{Width: 100, Color: true}},
	{"w100-plain-utf8", Mode{Width: 100}},
	{"w100-color-ascii", Mode{Width: 100, Color: true, ASCII: true}},
	{"w100-plain-ascii", Mode{Width: 100, ASCII: true}},
	{"w60-color-utf8", Mode{Width: 60, Color: true}},
	{"w60-plain-utf8", Mode{Width: 60}},
	{"w60-color-ascii", Mode{Width: 60, Color: true, ASCII: true}},
	{"w60-plain-ascii", Mode{Width: 60, ASCII: true}},
	{"w52-color-utf8", Mode{Width: 52, Color: true}},
	{"w52-plain-utf8", Mode{Width: 52}},
	{"w52-color-ascii", Mode{Width: 52, Color: true, ASCII: true}},
	{"w52-plain-ascii", Mode{Width: 52, ASCII: true}},
}

// TestReadableGolden pins the readable §5.2 samples byte for byte against
// testdata/render: layout, calendar grid, legend, dates and the provenance
// footer, in every documented mode.
func TestReadableGolden(t *testing.T) {
	for _, sample := range []struct {
		name   string
		render func(Mode) string
	}{
		{"deadline", deadlineSample},
		{"show", showSample},
	} {
		for _, g := range goldenConfigs {
			golden := sample.name + "-" + g.name + ".txt"
			got := sample.render(g.mode)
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
				t.Errorf("readable rendering %s of %s differs from golden:\n--- got\n%s\n--- golden\n%s",
					sample.name, g.name, got, want)
			}
		}
	}
}
