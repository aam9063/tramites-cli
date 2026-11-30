package model

// SchemaVersion is the version the wire contract reports in every
// envelope; schemas/envelope.schema.json pins the same value.
const SchemaVersion = 1

// Envelope is the single JSON value every command prints with --json
// (docs/ARRANQUE.md §6.1). It carries the contract frame — version,
// provenance and warnings — beside the command payload that arrives with
// the first business command. Plain data: no logic, and no os, no
// net/http, no time.Now (ARCH-01; today's date and snapshot stamps come
// in as filled fields, never computed here).
type Envelope struct {
	SchemaVersion int       `json:"schema_version"`
	Meta          Meta      `json:"meta"`
	Sources       []Source  `json:"sources"`
	Warnings      []Warning `json:"warnings"`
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
