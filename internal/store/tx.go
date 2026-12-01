package store

// Transactional batch writes (SRC-02b, T5): one callback, one database
// transaction, every write together or none of them. The snapshot import
// wraps up the upserts of all its distributions and the deletions of the
// stale ids in one Update, so a failure can never leave the database with
// half a snapshot. Put and Delete reuse the same per-transaction helpers,
// which keeps ONE write path for the same (documents + search_index)
// invariants instead of two drifting ones.

import (
	"database/sql"
	"errors"
	"fmt"
)

// Writable is the write face the store hands to an Update callback: the
// same upsert and delete semantics as the standalone methods (Replace by
// (kind, external_id), index rows rewritten or cleared together with the
// document row), but bound to the single transaction of the callback.
type Writable interface {
	// Put inserts one document, replacing its earlier version.
	Put(doc Document) error
	// Delete removes one document and its index rows; deleting an absent
	// document succeeds.
	Delete(kind, externalID string) error
	// PutSnapshot replaces the snapshot stamp of the last successful update.
	// It lives here, not on Store, so the stamp commits with the records it
	// describes or not at all (REF-03).
	PutSnapshot(rec Snapshot) error
}

// txStore is the Writable bound to one transaction.
type txStore struct {
	tx *sql.Tx
}

// Put carries the upsert and index-rewrite of the shared helper inside the
// callback's transaction.
func (w *txStore) Put(doc Document) error {
	return putTx(w.tx, doc)
}

// Delete carries the shared delete helper inside the callback's
// transaction.
func (w *txStore) Delete(kind, externalID string) error {
	return deleteTx(w.tx, kind, externalID)
}

// Update applies every write of fn inside one database transaction: they
// all commit, or none of them does and the database stays exactly as it
// was, content already in the store included. The error of the callback is
// returned unchanged, so callers keep errors.Is / errors.As on their own
// failure values. The read methods stay usable outside and alongside
// Update; reads issued through them inside the callback run on their own
// database snapshot and never join the transaction.
func (s *Store) Update(fn func(Writable) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: cannot start the transaction: %w", err)
	}
	defer tx.Rollback()
	w := &txStore{tx: tx}
	if err := fn(w); err != nil {
		// tx.Rollback in the defer discards every write of the callback;
		// the caller's error keeps its identity.
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: cannot commit the transaction: %w", err)
	}
	return nil
}

// ExternalIDs returns the sorted external ids currently stored under one
// kind. An unknown or empty kind yields an empty list and no error:
// absence of records is an ordinary answer, as in Get.
func (s *Store) ExternalIDs(kind string) ([]string, error) {
	rows, err := s.db.Query(`SELECT external_id FROM documents WHERE kind = ? ORDER BY external_id`, kind)
	if err != nil {
		return nil, fmt.Errorf("store: cannot list the external ids of %q: %w", kind, err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: cannot read an external id of %q: %w", kind, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: cannot finish listing the external ids of %q: %w", kind, err)
	}
	return ids, nil
}

// isAbsent reports the two "not there" answers a lookup can receive.
func isAbsent(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
