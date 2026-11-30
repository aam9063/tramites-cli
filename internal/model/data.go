package model

// DataPayload is the data commands' answer: the state of the local
// snapshot (CMD-02a). update and status serve the same payload family
// because one data file answers both commands' questions: the snapshot
// stamp beside what was downloaded, what it holds now, and the last
// import's run report.

// DataPayload travels at the TOP LEVEL of the success envelope (REF-01,
// the same shape the deadline and calendar payloads use): its field
// names overlap none of theirs, so one envelope serves all commands
// without a discriminator key. `updated_at` is instants; every other
// payload key of this family is a count. Plain data: no logic, and no
// os, no net/http, no time.Now (ARCH-01; the stamps enter as filled
// fields, never computed here).
type DataPayload struct {
	// UpdatedAt is the instant the snapshot was taken, verbatim in
	// RFC 3339 with the Europe/Madrid offset the stamp was written with.
	UpdatedAt string `json:"updated_at"`
	// AgeDays is the snapshot's age in civil days, measured between
	// Madrid dates: 0 the day of the update, 1 yesterday (P-06).
	AgeDays int `json:"age_days"`
	// Files is how many declared distributions the last successful
	// import actually read.
	Files int `json:"files"`
	// Units counts the DIR3 organic-unit records the snapshot holds now
	// (read live at answer time, never carried forward from the run).
	Units int `json:"units"`
	// UGEPs counts the unidades de gestión económico-presupuestaria the
	// snapshot holds now.
	UGEPs int `json:"ugeps"`
	// Services counts the service-code records the snapshot holds now.
	Services int `json:"services"`
	// Deleted is how many records the last import removed because the
	// source no longer carries them.
	Deleted int `json:"deleted"`
	// DeclaredUnparsed counts the catalogue distributions the ficha
	// declares but no reader can parse yet: declared, never guessed.
	DeclaredUnparsed int `json:"declared_unparsed"`
	// Force echoes the update command's --force as entered; status
	// leaves it out entirely (a status has no force to echo).
	Force *bool `json:"force,omitempty"`
}
