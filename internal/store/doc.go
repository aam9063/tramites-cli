// Package store owns the local SQLite database of snapshots
// (docs/ARRANQUE.md §7: $XDG_DATA_HOME/tramites-cli/tramites.db, owner-only
// permissions). It is the only package that opens the database, and it owns
// the SQLite driver import that backs it, as the architecture test
// (ARCH-01) demands: the door layers (cli, mcp, tui, watch) must reach the
// store only through internal/app.
//
// The store keeps documents — the small searchable records a snapshot
// turns into — in a documents table mirrored into an FTS5 full-text index
// (the D-03 decision of docs/ARRANQUE.md §11, which this task, CORE-03,
// settles for FTS5 after probing the driver). Text is normalized —
// lowercased, accents folded, see Normalize — before it is indexed, and
// queries go through the same normalization, so `paro` finds `Paro`,
// `empadronamiento` finds `Empadronamiento` and `nino` finds `niño`. The
// original text of a Document is kept verbatim; the folded form exists
// only inside the index.
package store
