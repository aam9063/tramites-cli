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

// daysInMonth gives the number of days of a civil month (28 to 31, and 29
// on February of a leap year).
func daysInMonth(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 12, 0, 0, 0, time.UTC).Day()
}

// anchoredDeadline applies art. 30.4 with the notification-day anchor
// (docs/plazos.md §2.4 and §3.8): the deadline falls on the same day of
// month as the notification, publication or administrative silence, in the
// target month (unit month, Amount added) or year (unit year) — not on the
// day the count starts on. When that day of month does not exist in the
// target month — 31 February, 29 February of a non-leap year — the fill-in
// rule of art. 30.4 makes the deadline the last day of that month (§3.8:
// the leading sentence governs over the conflicting wording).
func anchoredDeadline(occurredOn Date, amount int, unit Unit) Date {
	year, month, day := occurredOn.Year, occurredOn.Month, occurredOn.Day
	switch unit {
	case UnitMonth:
		idx := (occurredOn.Month - 1) + amount
		year += idx / 12
		month = idx%12 + 1
	case UnitYear:
		year += amount
	default:
		month = 0
	}
	if month == 0 {
		panic("anchoredDeadline: unit must be month or year")
	}
	if length := daysInMonth(year, month); day > length {
		day = length
	}
	return Date{Year: year, Month: month, Day: day}
}
