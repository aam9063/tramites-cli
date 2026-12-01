package model

// SchemaVersion is the version the wire contract reports in every
// envelope; schemas/envelope.schema.json pins the same value.
// 2: the success envelope carries the §4.3 deadline payload at the top
// level (REF-01); the §6.3 error envelope keeps its shape.
const SchemaVersion = 2

// Envelope is the single JSON value every command prints with --json
// (docs/ARRANQUE.md §6.1). It carries the contract frame — version,
// provenance and warnings — beside the command payload that it embeds
// when the command computed one. The §4.3 deadline payload and the
// CMD-01b calendar payload are both anonymous, so their fields sit at
// the TOP LEVEL of the object (S1: never inside a data object), in wire
// order after the frame's head, and their fields never overlap, so one
// struct type serves both commands. Plain data: no logic, and no os, no
// net/http, no time.Now (ARCH-01; today's date and snapshot stamps come
// in as filled fields, never computed here).
type Envelope struct {
	SchemaVersion int  `json:"schema_version"`
	Meta          Meta `json:"meta"`
	*DeadlinePayload
	// *CalendarPayload carries the calendar command's payload (CMD-01b)
	// the same way: anonymous, so its fields sit at the TOP LEVEL. Its
	// field names never overlap the deadline payload's (the calendar echo
	// uses year/scopes, not input), so one envelope serves both commands
	// without a discriminator key.
	*CalendarPayload
	// *DataPayload carries the data commands' payload (CMD-02a) the same
	// way: anonymous, so its fields sit at the TOP LEVEL. Its keys
	// (updated_at, age_days, files, units, ugeps, services, deleted,
	// declared_unparsed, force) overlap none of the other payloads', so
	// one envelope still serves every command without a discriminator.
	*DataPayload
	// *UnitPayload carries the unit commands' payload (UNIT-01) the same way.
	// Its keys (dir3, name, level, administration, entity_type, state,
	// official_since, tax_id, parent, root, edp, tree) overlap none of the
	// others', so one envelope still serves every command.
	*UnitPayload
	Sources  []Source  `json:"sources"`
	Warnings []Warning `json:"warnings"`
}

// Meta carries the snapshot provenance of the data behind a result.
//
// DataAsOf is the ISO 8601 date of the local snapshot the data was read
// from; it is omitted while there is no snapshot behind the result.
//
// NotAffiliated records the read-only, unaffiliated disclosure that every
// output must carry (§9); internal/output stamps it rather than trusting
// each caller to remember.
type Meta struct {
	DataAsOf      string `json:"data_as_of,omitempty"`
	NotAffiliated bool   `json:"not_affiliated"`
}

// Source is one provenance entry: the record a fact came from, with the
// citation that source demands. Name is always present; the stamps are
// filled as each source provides them, in ISO 8601 with zone when they
// carry a time of day.
type Source struct {
	Name        string `json:"name"`
	URL         string `json:"url,omitempty"`
	Citation    string `json:"citation,omitempty"`
	RetrievedAt string `json:"retrieved_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

// Warning is a non-fatal observation travelling with a success result:
// code 0 also carries warnings, including a stale snapshot (§6.3). Code
// identifies it for programs (for example stale_snapshot); Hint suggests
// the step that clears it when there is one.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}
