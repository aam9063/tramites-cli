package calendar

import (
	"time"

	"github.com/aam9063/tramites-cli/internal/plazos"
)

// Scope names the territory a calendar answers for (docs/ARRANQUE.md §14,
// CAL-01). The values are the YAML `scope:` tokens of data/calendarios/.
// The set is open on purpose: new territory scopes (autonomic, local)
// arrive as new YAML files and must not be refused until a validation
// rule exists for them.
type Scope string

// ScopeState is the Administración General del Estado (AGE): today's
// transcription scope.
const ScopeState Scope = "state"

// Source is the provenance block of a calendar file: the resolution that
// declares the non-working days and the transcription metadata. The date
// fields hold the canonical YYYY-MM-DD form as strings, so callers can
// render them without importing YAML types (AGENTS.md §9: out with
// `sources[]` provenance).
type Source struct {
	Resolution        string
	Identifier        string
	PublicationDate   string
	URL               string
	Attribution       string
	TranscriptionDate string
	DocumentUpdatedAt string
}

// Day is one declared non-working day of a calendar: its civil date, its
// motive (the YAML `reason`) and the official URL that justifies it.
// Both motive and URL are non-empty: Validate refuses anything else, and
// every skipped day the engine carries must show why and from where.
type Day struct {
	Date   plazos.Date
	Reason string
	URL    string
}

// Calendar is one transcribed calendar file: the domain type behind a
// data/calendarios/<year>/state.yaml (CAL-01 S5). The weekly rule is
// mandatory (art. 30 declares Saturdays and Sundays non-working as a
// rule, not day by day); the engine delegates that rule entirely to the
// calendar, so a calendar without it would silently convert a Sunday
// into a deadline.
type Calendar struct {
	Scope            Scope
	Year             int
	Source           Source
	WeeklyNonWorking []time.Weekday
	Days             []Day
}
