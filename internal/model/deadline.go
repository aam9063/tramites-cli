package model

// The §4.3 deadline payload (docs/ARRANQUE.md): the answer to "when does
// it expire and why", in the field names the manual fixes. The payload
// travels at the TOP LEVEL of the success envelope, beside schema_version,
// meta, sources and warnings — never nested inside a data object (REF-01).
// Plain data: no logic, and no os, no net/http, no time.Now (ARCH-01).

// DeadlinePayload is the deadline answer of §4.3. internal/app composes it
// from the engine result; the success envelope embeds it, and a nil
// payload leaves the envelope with the frame only (no field of this type
// is invented for commands that do not compute a deadline).
type DeadlinePayload struct {
	// Input is the echo of the query as the command received it: same
	// spellings, same date form, nothing normalised behind the user.
	Input DeadlineInput `json:"input"`
	// Rule is the rule the count applied, in the engine's verbatim wording
	// (Ley 39/2015 articles), so the reader never re-derives it.
	Rule string `json:"rule,omitempty"`
	// StartsOn is the ISO date the count starts on (art. 30.2: the day
	// after the trigger, when that day is a business day).
	StartsOn string `json:"starts_on,omitempty"`
	// Deadline is the ISO date the deadline expires on. It is absent when
	// the computation produced no day deadline: a refusal never carries a
	// fabricated date, and a refusal also never reaches the success
	// envelope (§6.3 carries it as a typed error instead).
	Deadline string `json:"deadline,omitempty"`
	// Skipped lists every day the count stepped over, in the engine's
	// chronological order; an empty run emits an empty array, not null.
	Skipped []SkippedDay `json:"skipped"`
	// Status is the engine's status token (computed,
	// computed_with_external_rule); the other statuses surface through the
	// §6.3 error envelope, never as a success payload.
	Status string `json:"status"`
}

// DeadlineInput is the echoed query of §4.3: the CLI's flags exactly as
// the command received them (from, amount, unit, scopes,
// extra_non_working). The unit keeps the CLI's spelling (business_days…),
// never the engine's internal names.
type DeadlineInput struct {
	// From is the civil ISO date (YYYY-MM-DD) of the trigger event.
	From string `json:"from"`
	// Amount of units counted, at least 1.
	Amount int `json:"amount"`
	// Unit in the CLI spellings: business_days, calendar_days, months,
	// years (the command refuses hours today: art. 30.1 needs the hour
	// and minute of the trigger, and this entry carries a date only).
	Unit string `json:"unit"`
	// Scopes are the territories as entered, in order: the first is the
	// interested party's calendar, the second the organ seat's (art. 30.6).
	Scopes []string `json:"scopes"`
	// ExtraNonWorking are the user-added non-working dates
	// (--extra-inhabil), as entered; an array, empty when none were given,
	// never null (§4.3's example shows []).
	ExtraNonWorking []string `json:"extra_non_working"`
}

// SkippedDay is one day the count stepped over, in §4.3's shape: the ISO
// date, the reason in the transcribed Spanish text, and the source as the
// identifier of the official resolution that declares it (the provenance
// the citation needs; a user-added day carries its --extra-inhabil
// marking there).
type SkippedDay struct {
	Date   string `json:"date"`
	Reason string `json:"reason"`
	Source string `json:"source"`
}
