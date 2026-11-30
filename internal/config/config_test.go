package config

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
)

// isUsage reports whether err is (or wraps) an errs.Error typed usage, the
// exit-2 shape the config contract demands for a user-fixable config file.
func isUsage(err error) bool {
	var e errs.Error
	return errors.As(err, &e) && e.Type == errs.TypeUsage
}

func TestDefaultIsEmptyUserConfiguration(t *testing.T) {
	cfg := Default()
	if cfg == nil {
		t.Fatal("Default() = nil, want a usable configuration")
	}
	if len(cfg.Calendars) != 0 {
		t.Errorf("Default().Calendars = %v, want no named sets yet", cfg.Calendars)
	}
}

func daySet(days ...Date) CalendarDays { return CalendarDays{Days: days} }

func TestValidateAcceptsNamedDaySets(t *testing.T) {
	cfg := &Config{
		Calendars: map[string]CalendarDays{
			"alicante": daySet(MustDate(2027, time.March, 19), MustDate(2027, time.June, 24)),
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestValidateRejectsBadSets(t *testing.T) {
	tests := []struct {
		name string
		cfg  *Config
		bad  string // substring of the wanted error
	}{
		{
			name: "empty set name",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"": daySet(MustDate(2027, time.March, 19)),
			}},
			bad: "safe identifier", // the name is empty: calendarios.""
		},
		{
			name: "name that reads as a path",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"../others": daySet(MustDate(2027, time.March, 19)),
			}},
			bad: "safe identifier",
		},
		{
			name: "name with a comma",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"alicante,region:mu": daySet(MustDate(2027, time.March, 19)),
			}},
			bad: "safe identifier",
		},
		{
			name: "set with no days",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"alicante": {},
			}},
			bad: "at least one day",
		},
		{
			name: "impossible date",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"alicante": daySet(Date{Year: 2027, Month: 2, Day: 30}),
			}},
			bad: "not a valid day",
		},
		{
			name: "month out of range",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"alicante": daySet(Date{Year: 2027, Month: 19, Day: 19}),
			}},
			bad: "not a valid day",
		},
		{
			name: "duplicate day inside one set",
			cfg: &Config{Calendars: map[string]CalendarDays{
				"alicante": daySet(MustDate(2027, time.March, 19), MustDate(2027, time.March, 19)),
			}},
			bad: "twice",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if err == nil {
				t.Fatalf("Validate() = nil, want an error containing %q", tt.bad)
			}
			if !isUsage(err) {
				t.Errorf("Validate() error = %v, want it typed as a usage error (exit 2)", err)
			}
			if !strings.Contains(err.Error(), tt.bad) {
				t.Errorf("Validate() error = %q, want it to mention %q", err, tt.bad)
			}
		})
	}
}

func TestDateMarshalsAndParsesStrictly(t *testing.T) {
	d := MustDate(2027, time.March, 19)
	if got := d.String(); got != "2027-03-19" {
		t.Errorf("Date.String() = %q, want %q", got, "2027-03-19")
	}

	var parsed Date
	if err := parsed.UnmarshalText([]byte("2027-03-19")); err != nil {
		t.Fatalf("UnmarshalText() error = %v", err)
	}
	if parsed != d {
		t.Errorf("round trip = %v, want %v", parsed, d)
	}

	for _, bad := range []string{"2027-3-9", "19/03/2027", "2027-03-19T00:00:00Z", "2027-02-30", ""} {
		var d2 Date
		if err := d2.UnmarshalText([]byte(bad)); err == nil {
			t.Errorf("UnmarshalText(%q) = nil error, want a rejection", bad)
		}
	}
	text, err := d.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText() error = %v", err)
	}
	if string(text) != "2027-03-19" {
		t.Errorf("MarshalText() = %q, want %q", text, "2027-03-19")
	}
}
