package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
)

// configWithDays is a minimal well-formed config file: one named set with
// the §5.3 example days.
const configWithDays = `[calendarios.alicante]
days = ['2027-03-19', '2027-06-24']
`

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "no-such-config.toml"))
	if err != nil {
		t.Fatalf("Load() of a missing file error = %v, want the defaults", err)
	}
	if len(cfg.Calendars) != 0 {
		t.Errorf("Load() of a missing file = %v, want empty defaults", cfg.Calendars)
	}
}

func TestLoadReadsUserAddedDaySets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(configWithDays), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	set, ok := cfg.Calendars["alicante"]
	if !ok {
		t.Fatalf("Calendars = %v, want a named set alicante", cfg.Calendars)
	}
	want := []Date{MustDate(2027, time.March, 19), MustDate(2027, time.June, 24)}
	if len(set.Days) != len(want) {
		t.Fatalf("alicante days = %v, want %v", set.Days, want)
	}
	for i, d := range want {
		if set.Days[i] != d {
			t.Errorf("alicante days[%d] = %v, want %v", i, set.Days[i], d)
		}
	}
}

func TestLoadUnknownKeyIsAUsageError(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "typo in a key inside a set",
			content: "[calendarios.alicante]\ndya = '2027-03-19'\n",
		},
		{
			name:    "unknown top-level table",
			content: "[weather]\nsunny = true\n",
		},
		{
			name:    "English table guessed instead of the documented one",
			content: "[calendars.alicante]\ndays = ['2027-03-19']\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}

			cfg, err := Load(path)
			if err == nil {
				t.Fatalf("Load() = %v, want a loud unknown-key error", cfg)
			}
			var e errs.Error
			if !errors.As(err, &e) {
				t.Fatalf("Load() error = %T (%v), want an internal/errs error", err, err)
			}
			if e.Type != errs.TypeUsage {
				t.Errorf("error type = %q, want %q: a typo is a usage error", e.Type, errs.TypeUsage)
			}
			if e.ExitCode != errs.ExitUsage {
				t.Errorf("exit code = %d, want %d", e.ExitCode, errs.ExitUsage)
			}
		})
	}
}

func TestLoadRejectsInvalidDates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	content := "[calendarios.alicante]\ndays = ['2027-02-30']\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() of an impossible day = nil error, want a loud rejection")
	}
	if !isUsage(err) {
		t.Errorf("Load() error = %v, want it typed usage (exit 2)", err)
	}
}

func TestLoadRejectsPermissionsWiderThan0600(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(configWithDays), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() of a 0644 config = nil error, want a loud permission error")
	}
	var e errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Errorf("Load() error = %v, want a user-fixable usage error", err)
	}
	if !strings.Contains(err.Error(), "0600") {
		t.Errorf("Load() error = %q, want it to name the wanted mode", err)
	}
}

func TestLoadRejectsADirectory(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir) // the temp dir itself exists: Load must not panic or slide past it
	if err == nil {
		t.Fatal("Load() of a directory = nil error, want a loud rejection")
	}
	if !isUsage(err) {
		t.Errorf("Load() error = %v, want it typed usage", err)
	}
}

func TestValidateIsAlsoAppliedOnLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	content := "[calendarios.alicante]\ndays = []\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load() of an empty set = nil error, want the Validate rejection")
	}
}
