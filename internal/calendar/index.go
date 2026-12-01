package calendar

import (
	"fmt"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// calendarKey is what the lookup resolves a request with: territory and
// civil year. One calendar answers exactly one key; for anything else
// the lookup says so (S4: without a calendar there is no deadline).
type calendarKey struct {
	Scope Scope
	Year  int
}

// indexed adds the ready-made answers a lookup needs per call.
type indexed struct {
	calendar Calendar
	days     map[plazos.Date]Day
	weekly   map[time.Weekday]bool
}

// Index holds every loaded calendar keyed by scope and year. It is built
// by NewIndex, which validates each calendar first: an unvalidated
// calendar never answers the engine, because the validation IS the
// origin-side guarantee that no day reaches the engine without a motive.
type Index struct {
	byKey map[calendarKey]indexed
}

// NewIndex validates and indexes calendars. Two calendars for the same
// scope and year are an error: the lookup would have to guess between
// them, and guessing is one thing a calendar must never do.
func NewIndex(calendars ...Calendar) (Index, error) {
	ix := Index{byKey: make(map[calendarKey]indexed, len(calendars))}
	for _, cal := range calendars {
		if err := Validate(cal); err != nil {
			return Index{}, err
		}
		k := calendarKey{cal.Scope, cal.Year}
		if _, dup := ix.byKey[k]; dup {
			return Index{}, errs.Internal(
				fmt.Sprintf("two calendars loaded for scope %s, year %d", cal.Scope, cal.Year),
				errHintTranscribedData)
		}
		entry := indexed{
			calendar: cal,
			days:     make(map[plazos.Date]Day, len(cal.Days)),
			weekly:   make(map[time.Weekday]bool, len(cal.WeeklyNonWorking)),
		}
		for _, d := range cal.Days {
			entry.days[d.Date] = d
		}
		for _, w := range cal.WeeklyNonWorking {
			entry.weekly[w] = true
		}
		ix.byKey[k] = entry
	}
	return ix, nil
}

// NewLookup pins one scope: a caller holds one instance per scope and
// passes it to the engine as its plazos.Calendar (art. 30.6 consults the
// interested party's calendar and the organ seat's calendar as two
// independent lookups). A scope with no calendar at all is valid to
// instantiate: it answers ok=false, and the engine reports
// calendar_missing instead of inventing a deadline.
func (ix Index) NewLookup(scope Scope) Lookup {
	return Lookup{ix: ix, scope: scope}
}

// Lookup answers "is this civil day non-working for this scope, and why?"
// for a fixed territory across all the years the index covers. It is a
// pure value: one struct, one map access per consult, no files, no
// network, no wall clock.
type Lookup struct {
	ix    Index
	scope Scope
}

// Interface compliance: the engine consumes Lookup exactly as declared
// in internal/plazos.
var _ plazos.Calendar = Lookup{}

// NonWorking satisfies plazos.Calendar. ok=false means this calendar
// cannot answer for the year (or the scope was never loaded) and the
// engine must report calendar_missing — never a silent green light.
//
// Non-working verdicts always carry motive and source (PLZ-01 gap 2):
// the motive names the weekend or the holiday, and the source is the
// official URL behind that day — the resolution's URL for the weekly
// rule, the day's own URL for a declared day.
func (l Lookup) NonWorking(day plazos.Date) (plazos.DayVerdict, bool) {
	entry, ok := l.ix.byKey[calendarKey{l.scope, day.Year}]
	if !ok {
		return plazos.DayVerdict{}, false
	}
	// A declared day wins over the weekly rule: 28 February 2026 is Día de
	// Andalucía and also a Saturday, and the citizen deserves the holiday's
	// name and its resolution, not "weekend".
	if d, ok := entry.days[day]; ok {
		return plazos.DayVerdict{
			NonWorking: true,
			Motive:     plazos.MotiveHoliday,
			Source:     d.URL,
		}, true
	}
	if entry.weekly[day.Weekday()] {
		return plazos.DayVerdict{
			NonWorking: true,
			Motive:     plazos.MotiveWeekend,
			Source:     entry.calendar.Source.URL,
		}, true
	}
	return plazos.DayVerdict{}, true
}
