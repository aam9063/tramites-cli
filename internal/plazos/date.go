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

// After reports whether d falls later in the civil calendar than o.
func (d Date) After(o Date) bool {
	if d.Year != o.Year {
		return d.Year > o.Year
	}
	if d.Month != o.Month {
		return d.Month > o.Month
	}
	return d.Day > o.Day
}

// isZero reports whether d is the zero value, i.e. no date at all.
func (d Date) isZero() bool {
	return d == Date{}
}

// TimeOfDay is the civil hour and minute of an instant (art. 30.1 counts
// "from the hour and minute" of the notification, docs/plazos.md §2.1).
// The package works at minute precision at most: seconds, when an input
// carries them, are truncated, never rounded.
type TimeOfDay struct {
	Hour   int // 0 to 23
	Minute int // 0 to 59
}

// ParseTimeOfDay parses the "HH:MM" form the reference cases use for the
// trigger time of an hour deadline.
func ParseTimeOfDay(s string) (TimeOfDay, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return TimeOfDay{}, fmt.Errorf("invalid time of day %q: %w", s, err)
	}
	out := TimeOfDay{Hour: t.Hour(), Minute: t.Minute()}
	if !out.valid() {
		return TimeOfDay{}, fmt.Errorf("invalid time of day %q", s)
	}
	return out, nil
}

// String renders the canonical "HH:MM" form.
func (t TimeOfDay) String() string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

// valid reports whether t is a civil time of day (00:00 to 23:59).
func (t TimeOfDay) valid() bool {
	return t.Hour >= 0 && t.Hour < 24 && t.Minute >= 0 && t.Minute < 60
}

// DateTime is one civil instant at minute precision: a Date plus a
// TimeOfDay, with no timezone attached — the same purity rule as Date, so
// no zone conversion ever happens (art. 31.2 fixes the official date and
// time of the electronic register; the caller supplies it as given).
type DateTime struct {
	On   Date
	Time TimeOfDay
}

// ParseDateTime parses the "YYYY-MM-DDTHH:MM:SS" form the reference cases
// use for the instant of an electronic filing. Seconds are truncated to
// the minute (docs/plazos.md §2.1: at most minute precision).
func ParseDateTime(s string) (DateTime, error) {
	t, err := time.Parse("2006-01-02T15:04:05", s)
	if err != nil {
		return DateTime{}, fmt.Errorf("invalid date-time %q: %w", s, err)
	}
	out := DateTime{
		On:   Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()},
		Time: TimeOfDay{Hour: t.Hour(), Minute: t.Minute()},
	}
	if !out.Time.valid() {
		return DateTime{}, fmt.Errorf("invalid date-time %q", s)
	}
	return out, nil
}

// String renders the canonical "YYYY-MM-DDTHH:MM:SS" form (the minute kept,
// seconds at zero).
func (dt DateTime) String() string {
	return dt.On.String() + "T" + dt.Time.String() + ":00"
}

// after reports whether dt is later than o, first by civil date, then by
// hour and minute (minute precision is the most the package works at,
// docs/plazos.md §2.1; the filing comparison of docs/plazos.md §3.2
// row 2 needs it).
func (dt DateTime) after(o DateTime) bool {
	if dt.On != o.On {
		return dt.On.After(o.On)
	}
	return dt.Time.Hour*60+dt.Time.Minute > o.Time.Hour*60+o.Time.Minute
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
