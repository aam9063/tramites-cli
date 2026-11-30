package plazos

import (
	"fmt"
	"time"
)

// Date is a civil calendar date: year, month and day. There is no time of
// day and no zone, so no timezone conversion ever happens in this package
// (slice A of PLZ-01 works with civil dates only; hour computations are a
// later slice).
type Date struct {
	Year  int
	Month int
	Day   int
}

// ParseDate parses the civil form used across the project ("YYYY-MM-DD").
func ParseDate(s string) (Date, error) {
	const layout = "2006-01-02"
	t, err := time.Parse(layout, s)
	if err != nil {
		return Date{}, fmt.Errorf("invalid date %q: %w", s, err)
	}
	return Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}, nil
}

// String renders the canonical "YYYY-MM-DD" form.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// AddDays returns the civil date n days after d (n may be negative). It is
// built on time.Date over UTC at noon, so the arithmetic stays a pure
// calendar shift.
func (d Date) AddDays(n int) Date {
	t := time.Date(d.Year, time.Month(d.Month), d.Day, 12, 0, 0, 0, time.UTC)
	t = t.AddDate(0, 0, n)
	return Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
}

// Weekday returns the civil weekday of d.
func (d Date) Weekday() time.Weekday {
	return time.Date(d.Year, time.Month(d.Month), d.Day, 12, 0, 0, 0, time.UTC).Weekday()
}
