package config

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
)

// CalendarDays is one named set of user-added non-working days under
// [calendarios.<name>] (docs/ARRANQUE.md §5.3): fiestas locales or other
// days the deadline engine must report as "added by the user", never as
// official. It is data only — the meanings and the engine live in
// internal/calendar and internal/plazos.
type CalendarDays struct {
	// Days are the days of the named set, each a calendar date in the
	// strict shape 2006-01-02.
	Days []Date `toml:"days"`
}

// Date is a calendar day stored in the config. It marshals to and from
// the config file strictly as "2006-01-02": no datetimes, no loosely
// padded forms and no impossible dates survive a load.
type Date struct {
	Year  int
	Month int
	Day   int
}

// dateLayout is the only accepted shape of a stored day.
const dateLayout = "2006-01-02"

// MustDate builds a Date and panics on an impossible one. It is a test
// and caller convenience for values the compiler cannot check: a panic
// here can never come from loaded data, which goes through UnmarshalText.
func MustDate(year int, month time.Month, day int) Date {
	d := Date{Year: year, Month: int(month), Day: day}
	if !d.valid() {
		panic(fmt.Sprintf("config: %04d-%02d-%02d is not a valid day", year, int(month), day))
	}
	return d
}

// UnmarshalText parses a stored day. It rejects anything but the strict
// shape: "2027-3-9", "19/03/2027", datetimes and impossible dates such as
// 2027-02-30 are all loud errors, never silently normalized.
func (d *Date) UnmarshalText(text []byte) error {
	s := string(text)
	parsed, err := time.Parse(dateLayout, s)
	if err != nil {
		return errs.Usage(
			fmt.Sprintf("config: %q is not a valid day in the shape 2006-01-02: %v", s, err),
			fmt.Sprintf("Use the calendar date exactly, for example 2027-03-19 (got %q).", s))
	}
	*d = Date{Year: parsed.Year(), Month: int(parsed.Month()), Day: parsed.Day()}
	return nil
}

// MarshalText renders the day as 2006-01-02 for the config file.
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// String renders the day as 2006-01-02.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// valid reports whether the fields form a real calendar day; validation
// runs through time.Parse so impossible dates are rejected loudly.
func (d Date) valid() bool {
	parsed, err := time.Parse(dateLayout, d.String())
	if err != nil {
		return false
	}
	return parsed.Year() == d.Year && int(parsed.Month()) == d.Month && parsed.Day() == d.Day
}

// identifierPattern matches a safe identifier for a named day set: a TOML
// bare key that is also safe to echo in messages and can never read as a
// path or shell fragment. It must start with a letter or digit and
// continue with letters, digits, dots, hyphens or underscores, up to 64
// characters.
var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// Config is the whole tramites-cli configuration (docs/ARRANQUE.md §7).
// Other sections (default scopes, sinks) land with their own tasks; the
// file schema grows with them, never silently.
type Config struct {
	// Calendars holds the user-added non-working days under
	// [calendarios.<name>] (§5.3). The on-disk table name is the literal
	// of §5.3; the engine must always mark these days as user-added.
	Calendars map[string]CalendarDays `toml:"calendarios"`
}

// Default returns the compiled configuration: no named day sets yet. It
// is what Load returns when the file does not exist, so the tool works
// out of the box.
func Default() *Config {
	return &Config{Calendars: map[string]CalendarDays{}}
}

// Validate reports every rule violation of the configuration at once:
// unsafe set names, empty sets, impossible or malformed days and a day
// named twice inside one set (the engine would skip it twice). Every
// problem is a usage error, because every fix is the user's.
func (c *Config) Validate() error {
	var problems []string
	for name, set := range c.Calendars {
		if !identifierPattern.MatchString(name) {
			problems = append(problems, fmt.Sprintf(
				"calendarios.%s: %q is not a safe identifier: use 1-64 letters, digits, dots, hyphens or underscores, starting with a letter or digit", name, name))
		}
		if len(set.Days) == 0 {
			problems = append(problems, fmt.Sprintf("calendarios.%s: at least one day is required", name))
			continue
		}
		seen := make(map[Date]bool, len(set.Days))
		for _, d := range set.Days {
			if !d.valid() {
				problems = append(problems, fmt.Sprintf(
					"calendarios.%s: %s is not a valid day (want 2006-01-02, e.g. 2027-03-19)", name, d.String()))
				continue
			}
			if seen[d] {
				problems = append(problems, fmt.Sprintf(
					"calendarios.%s: day %s is named twice in one set", name, d.String()))
				continue
			}
			seen[d] = true
		}
	}

	switch len(problems) {
	case 0:
		return nil
	case 1:
		return errs.Usage(problems[0], "Fix the config file and try again.")
	default:
		return errs.Usage(strings.Join(problems, "; "), "Fix the config file and try again.")
	}
}
