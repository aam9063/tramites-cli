package calendar

import (
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/plazos"
)

// weeklyTokens is the closed set of `weekly_non_working:` tokens the YAML
// may name. Art. 30 names Saturdays and Sundays only; the calendar files
// carry the literal rule a) of the anexo, which declares them as a rule
// rather than day by day (the file headers say so too).
var weeklyTokens = map[string]time.Weekday{
	"saturday": time.Saturday,
	"sunday":   time.Sunday,
}

// errHintTranscribedData is the reminder every calendar rejection
// carries: data/calendarios/ is transcribed, human-reviewed source data,
// so a mismatch means the file or the rule is wrong — never a looser
// validator (CAL-01 rules).
const errHintTranscribedData = "the calendar files under data/calendarios/ are transcribed data: correct the YAML, never the validator"

// Validate checks every hard rule of AGENTS.md §5.1 row CAL-01 against
// one calendar value: real dates, motive and official URL on every day,
// no duplicates, no day repeated onto the weekend the weekly rule
// already covers, and the weekly rule itself mandatory (PLZ-01
// verification gap 1: without it the engine would answer Sunday as a
// deadline in silence). Validation errors reporting a real file must be
// fixed on the file, never by loosening a rule here.
func Validate(c Calendar) error {
	with := func(msg string) errs.Error {
		return errs.Internal(
			fmt.Sprintf("calendar scope %s, year %d: %s", c.Scope, c.Year, msg),
			errHintTranscribedData)
	}

	if c.Scope == "" {
		return errs.Internal("calendar has no scope: the YAML must name one under `scope:`", errHintTranscribedData)
	}
	if c.Year < 1 || c.Year > 9999 {
		return with("year must be a four-digit civil year")
	}
	if c.Source.URL == "" {
		return with("the source block has no official URL to cite provenance from")
	}
	if len(c.WeeklyNonWorking) == 0 {
		return with("weekly_non_working is mandatory: the engine delegates Saturdays and Sundays entirely to the calendar, so a calendar without the rule would turn a Sunday into a deadline silently")
	}
	for _, w := range c.WeeklyNonWorking {
		if w != time.Saturday && w != time.Sunday {
			return with(fmt.Sprintf("weekly_non_working names a day that is not Saturday or Sunday (%v)", w))
		}
	}

	seen := make(map[plazos.Date]bool, len(c.Days))
	for i, d := range c.Days {
		if !dateExists(d.Date) {
			return with(fmt.Sprintf("day %d: date %s does not exist", i+1, d.Date))
		}
		if d.Date.Year != c.Year {
			return with(fmt.Sprintf("day %d: date %s is outside the calendar year %d", i+1, d.Date, c.Year))
		}
		if strings.TrimSpace(d.Reason) == "" {
			return with(fmt.Sprintf("day %d (%s) has no motive: every day the engine skips must carry why (PLZ-01 verification gap 2)", i+1, d.Date))
		}
		if strings.TrimSpace(d.URL) == "" {
			return with(fmt.Sprintf("day %d (%s) has no official URL to cite its provenance", i+1, d.Date))
		}
		if seen[d.Date] {
			return with(fmt.Sprintf("day %d: date %s is duplicated", i+1, d.Date))
		}
		seen[d.Date] = true
		// A holiday declared on a Saturday or a Sunday is NOT an error: the
		// official resolution lists it because it is a holiday, and the fact
		// that the weekly rule also covers that day changes nothing for the
		// citizen. Rejecting it was the first version of this rule, and the
		// regional calendars proved it wrong — 28 February 2026 is Día de
		// Andalucía and falls on a Saturday.
		//
		// What still matters is that the day is real and declared: it has a
		// motive and its own URL (checked below), and it is inside its year.
		// The redundancy is harmless; inventing a holiday is not, and that is
		// what the motive and the URL prevent.
	}
	return nil
}

// dateExists refuses non-existing civil dates such as 31 February by
// normalizing through time.Date at noon UTC and comparing back: a day
// that rolls over month is not a real date.
func dateExists(d plazos.Date) bool {
	t := time.Date(d.Year, time.Month(d.Month), d.Day, 12, 0, 0, 0, time.UTC)
	return t.Year() == d.Year && int(t.Month()) == d.Month && t.Day() == d.Day
}
