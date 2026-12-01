package store

// The snapshot stamp (REF-03): when the last successful update ran and what it
// reported. It lives in the database, in one row, and it travels in the SAME
// transaction as the records it describes, so a database can never hold data
// newer than its stamp — there is no window between the two writes to die in.
//
// Before REF-03 the stamp was a sidecar JSON written after the commit: a death
// in between left new data with the old date and data status reported a snapshot
// older than the rows it was reading.

import (
	"database/sql"
	"fmt"
)

// Snapshot is the stamp of the last successful update of the local data.
// UpdatedAt keeps the instant verbatim as RFC 3339 in Madrid time; the three
// counts are what that run reported, never live counts of the database.
type Snapshot struct {
	// UpdatedAt is the instant of the run, RFC 3339. It must not be empty.
	UpdatedAt string
	// Files is how many distributions the run downloaded.
	Files int
	// Deleted is how many records the run removed because the source no longer
	// carried them.
	Deleted int
	// DeclaredUnparsed is how many distributions the source declares and no
	// reader parses yet.
	DeclaredUnparsed int
}

// Snapshot returns the stamp of the last successful update. ok is false when
// the database holds none: one that was never filled, or one migrated from the
// schema whose stamp lived in a file (the app layer reads that legacy file once
// and never writes it).
func (s *Store) Snapshot() (Snapshot, bool, error) {
	var rec Snapshot
	err := s.db.QueryRow(`SELECT updated_at, files, deleted, declared_unparsed FROM snapshot WHERE id = 1`).
		Scan(&rec.UpdatedAt, &rec.Files, &rec.Deleted, &rec.DeclaredUnparsed)
	if isAbsent(err) {
		return Snapshot{}, false, nil
	}
	if err != nil {
		return Snapshot{}, false, fmt.Errorf("store: cannot read the snapshot stamp: %w", err)
	}
	return rec, true, nil
}

// PutSnapshot replaces the stamp inside the transaction of the callback. It is
// on Writable, not on Store, so the stamp is written exactly where the records
// are: the same commit or neither.
func (w *txStore) PutSnapshot(rec Snapshot) error {
	return putSnapshotTx(w.tx, rec)
}

func putSnapshotTx(tx *sql.Tx, rec Snapshot) error {
	if rec.UpdatedAt == "" {
		return fmt.Errorf("store: refusing a snapshot stamp without updated_at")
	}
	_, err := tx.Exec(`INSERT INTO snapshot (id, updated_at, files, deleted, declared_unparsed)
		VALUES (1, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			updated_at = excluded.updated_at,
			files = excluded.files,
			deleted = excluded.deleted,
			declared_unparsed = excluded.declared_unparsed`,
		rec.UpdatedAt, rec.Files, rec.Deleted, rec.DeclaredUnparsed)
	if err != nil {
		return fmt.Errorf("store: cannot write the snapshot stamp: %w", err)
	}
	return nil
}
