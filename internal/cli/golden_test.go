package cli

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// The golden store of the deadline command (CMD-01 task T6): two pinned
// entries — the §5.2 walk over the real calendars and the art. 30.6
// dual-scope run that opens and closes inside one month — rendered at 100
// and 60 columns, colour and plain, in UTF-8 and ASCII, plus 52 columns
// for the below-60 vertical design; and the --json envelope of the first
// entry. Golden files live under ../../testdata/render, next to the
// CORE-01 goldens.
//
// Regenerate deliberately and review the diff:
//
//	go test ./internal/cli -run TestDeadlineGolden -update -count=1
var updateGolden = flag.Bool("update", false, "rewrite the deadline golden files")

// goldenDir is the shared readable golden directory of the repository.
const goldenDir = "../../testdata/render"

// goldenEntries are the pinned entries. Their reference dates live inside
// the entries themselves: no golden reads the wall clock, and today's
// date can never wobble one.
func goldenEntries(t *testing.T) map[string]app.DeadlineResult {
	t.Helper()
	build := func(name string, in app.DeadlineInput) app.DeadlineResult {
		res, err := app.Deadline(in)
		if err != nil {
			t.Fatalf("Deadline (%s): %v", name, err)
		}
		return res
	}
	return map[string]app.DeadlineResult{
		// The §5.2 walk: notification on Friday 2026-12-18, ten business
		// days in the AGE, deadline on Tuesday 2027-01-05.
		"cmd-deadline": build("example", app.DeadlineInput{
			From:   "2026-12-18",
			Amount: 10,
			Unit:   "business_days",
			Scopes: []string{"state"},
		}),
		// The art. 30.6 dual scope with the 30.6 conflict day and a run
		// that covers one month only.
		"cmd-deadline-art306": build("art306", app.DeadlineInput{
			From:   "2026-12-03",
			Amount: 3,
			Unit:   "business_days",
			Scopes: []string{"state", "region:AN"},
		}),
		// REF-08: the plz38 emergency exit — the flag off would be a
		// calendar_missing refusal today; with it the count walks the
		// weekends only and the result is provisional, never silent.
		"cmd-deadline-assume-no-holidays": build("assume-no-holidays", app.DeadlineInput{
			From:             "2031-12-10",
			Amount:           17,
			Unit:             "business_days",
			Scopes:           []string{"state"},
			AssumeNoHolidays: true,
		}),
	}
}

// goldenConfigs are the documented modes the contract pins, exactly as
// the CORE-01 readable golden set does.
var goldenConfigs = []struct {
	name string
	mode output.Mode
}{
	{"w100-color-utf8", output.Mode{Width: 100, Color: true}},
	{"w100-plain-utf8", output.Mode{Width: 100}},
	{"w100-color-ascii", output.Mode{Width: 100, Color: true, ASCII: true}},
	{"w100-plain-ascii", output.Mode{Width: 100, ASCII: true}},
	{"w60-color-utf8", output.Mode{Width: 60, Color: true}},
	{"w60-plain-utf8", output.Mode{Width: 60}},
	{"w60-color-ascii", output.Mode{Width: 60, Color: true, ASCII: true}},
	{"w60-plain-ascii", output.Mode{Width: 60, ASCII: true}},
	{"w52-color-utf8", output.Mode{Width: 52, Color: true}},
	{"w52-plain-utf8", output.Mode{Width: 52}},
	{"w52-color-ascii", output.Mode{Width: 52, Color: true, ASCII: true}},
	{"w52-plain-ascii", output.Mode{Width: 52, ASCII: true}},
}

// TestDeadlineGolden pins the command's renders byte for byte in every
// documented mode, and the JSON envelope of the main entry along the wire.
func TestDeadlineGolden(t *testing.T) {
	entries := goldenEntries(t)
	for _, sample := range []struct {
		name string
		res  app.DeadlineResult
	}{
		{"cmd-deadline", entries["cmd-deadline"]},
		{"cmd-deadline-art306", entries["cmd-deadline-art306"]},
		{"cmd-deadline-assume-no-holidays", entries["cmd-deadline-assume-no-holidays"]},
	} {
		for _, g := range goldenConfigs {
			golden := sample.name + "-" + g.name + ".txt"
			got := renderDeadline(sample.res, g.mode)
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

	// The --json envelopes, byte-pinned as the command prints them: one
	// JSON value with the CORE-01 frame, and the provisional case of
	// REF-08 beside the §5.2 walk its golden pins.
	envelopes := []struct {
		golden string
		res    app.DeadlineResult
	}{
		{"cmd-deadline-envelope.json", entries["cmd-deadline"]},
		{"cmd-deadline-assume-no-holidays-envelope.json", entries["cmd-deadline-assume-no-holidays"]},
	}
	for _, sample := range envelopes {
		var buf bytes.Buffer
		if err := output.Envelope(&buf, sample.res.Envelope()); err != nil {
			t.Fatalf("Envelope: %v", err)
		}
		if *updateGolden {
			if err := os.WriteFile(filepath.Join(goldenDir, sample.golden), buf.Bytes(), 0o644); err != nil {
				t.Fatalf("writing golden %s: %v", sample.golden, err)
			}
			continue
		}
		raw, err := os.ReadFile(filepath.Join(goldenDir, sample.golden))
		if err != nil {
			t.Fatalf("read golden %s (generate with -update): %v", sample.golden, err)
		}
		if want := string(raw); buf.String() != want {
			t.Errorf("deadline envelope %s differs from golden:\n--- got\n%s\n--- golden\n%s", sample.golden, buf.String(), want)
		}
	}
}
