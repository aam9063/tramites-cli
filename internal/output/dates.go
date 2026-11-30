package output

import (
	"fmt"
	"strings"
	"sync"
	"time"

	// The Madrid calendar must be identical on every platform the binary
	// ships for (docs/ARRANQUE.md §5.2: hora de Madrid; CGO_ENABLED=0
	// cannot rely on the system zoneinfo database), so the tz database of
	// the standard library is embedded at build time.
	_ "time/tzdata"
)

// Madrid returns the Europe/Madrid location. The zone is a fact of the
// contract, not a configuration knob: every readable time belongs to the
// official hour of the headquarters. The embedded tz database makes the
// lookup deterministic everywhere; a failure means the binary itself is
// broken, not a user error.
func Madrid() *time.Location {
	madridOnce.Do(func() {
		loc, err := time.LoadLocation("Europe/Madrid")
		if err != nil {
			panic("output: cannot load Europe/Madrid: " + err.Error())
		}
		madrid = loc
	})
	return madrid
}

var (
	madrid     *time.Location
	madridOnce sync.Once
)

// AsMadrid converts an instant to the Europe/Madrid location.
func AsMadrid(t time.Time) time.Time { return t.In(Madrid()) }

// esNames are the Spanish weekday and month names of §5.2. They are
// fixed data: neither Go's time nor the OS locale decides the rendering.
var (
	esWeekday      []string // time.Sunday .. time.Saturday
	esWeekdayShort []string // three-letter, with accents
	esMonths       []string // enero .. diciembre
	esMonthsShort  []string
)

func init() {
	esWeekday = []string{
		"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado",
	}
	esWeekdayShort = []string{
		"dom", "lun", "mar", "mié", "jue", "vie", "sáb",
	}
	esMonths = []string{
		"enero", "febrero", "marzo", "abril", "mayo", "junio",
		"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
	}
	esMonthsShort = []string{
		"ene", "feb", "mar", "abr", "may", "jun",
		"jul", "ago", "sep", "oct", "nov", "dic",
	}
}

// FormatMonthYearES renders a month-and-year title: "Enero 2026". The
// drawn calendar's month blocks and the calendar command's monthly
// sections use the same wording, so two renderers cannot show one month
// under two names.
func FormatMonthYearES(year int, month time.Month) string {
	name := esMonths[int(month)-1]
	return strings.ToUpper(name[:1]) + name[1:] + fmt.Sprintf(" %d", year)
}

// FormatWeekdayShortES renders the three-letter Spanish weekday:
// "sáb", "dom" (the weekly-rule labels of the calendar page).
func FormatWeekdayShortES(w time.Weekday) string {
	return esWeekdayShort[int(w)]
}

// FormatDateLongES renders a full weekday date: "martes 5 de enero de
// 2027" (§5.2, the "Vence" line).
func FormatDateLongES(t time.Time) string {
	return fmt.Sprintf("%s %d de %s de %d",
		esWeekday[int(t.Weekday())], t.Day(), esMonths[int(t.Month())-1], t.Year())
}

// FormatDateShortES renders the compact date of the example heading:
// "vie 18 dic 2026".
func FormatDateShortES(t time.Time) string {
	return fmt.Sprintf("%s %d %s %d",
		esWeekdayShort[int(t.Weekday())], t.Day(), esMonthsShort[int(t.Month())-1], t.Year())
}

// FormatStampES renders a snapshot stamp: "27 nov 2026" (the "datos del"
// line of the show example).
func FormatStampES(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), esMonthsShort[int(t.Month())-1], t.Year())
}

// FormatDayMonthES renders day and month without the year: "25 dic",
// "1 ene" (the skipped-days table of the example).
func FormatDayMonthES(t time.Time) string {
	return fmt.Sprintf("%d %s", t.Day(), esMonthsShort[int(t.Month())-1])
}

// FormatClockES renders the clock hh:mm of a Madrid time: "23:59" ("hasta
// las 23:59 en presentación electrónica").
func FormatClockES(t time.Time) string {
	return fmt.Sprintf("%02d:%02d", t.Hour(), t.Minute())
}
