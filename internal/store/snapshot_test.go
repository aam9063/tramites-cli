package store_test

// Behavior tests for the snapshot stamp, which REF-03 moved into the database
// and into the same transaction as the data it describes. Like the rest of the
// package's tests, every one opens its own temporary database.

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/aam9063/tramites-cli/internal/store"
)

func stamp() store.Snapshot {
	return store.Snapshot{
		UpdatedAt:        "2026-12-01T09:30:00+01:00",
		Files:            11,
		Deleted:          3,
		DeclaredUnparsed: 6,
	}
}

// TestSnapshotRoundTripsInsideOneTransaction pins the write path REF-03 needs:
// the stamp is written through the same Writable as the documents.
func TestSnapshotRoundTripsInsideOneTransaction(t *testing.T) {
	s, _ := openStore(t)

	if err := s.Update(func(w store.Writable) error {
		return w.PutSnapshot(stamp())
	}); err != nil {
		t.Fatalf("writing the stamp inside a transaction: %v", err)
	}

	got, ok, err := s.Snapshot()
	if err != nil {
		t.Fatalf("reading the stamp: %v", err)
	}
	if !ok {
		t.Fatal("the stamp is absent after it was written")
	}
	if got != stamp() {
		t.Errorf("stamp = %+v, want %+v", got, stamp())
	}
}

// TestSnapshotIsAbsentOnAFreshDatabase keeps the read honest: no stamp is an
// ordinary answer, not an error, and not a zero stamp that looks like one.
func TestSnapshotIsAbsentOnAFreshDatabase(t *testing.T) {
	s, _ := openStore(t)

	got, ok, err := s.Snapshot()
	if err != nil {
		t.Fatalf("reading a stamp that was never written: %v", err)
	}
	if ok {
		t.Errorf("ok = true on a fresh database, stamp %+v", got)
	}
}

// TestFailedTransactionLeavesNoSnapshot is the whole point of REF-03 stated as a
// test: a callback that fails takes the stamp with it. Before this, the stamp was
// written after the commit, so data and stamp could disagree.
func TestFailedTransactionLeavesNoSnapshot(t *testing.T) {
	s, _ := openStore(t)

	boom := errors.New("stub: the run died before it finished")
	err := s.Update(func(w store.Writable) error {
		if err := w.Put(store.Document{Kind: "dir3_unit", ExternalID: "U1", Title: "one"}); err != nil {
			return err
		}
		if err := w.PutSnapshot(stamp()); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Update error = %v, want the callback's own error", err)
	}

	if _, ok, err := s.Snapshot(); err != nil || ok {
		t.Errorf("stamp survived a failed transaction: ok=%v, err=%v", ok, err)
	}
	ids, err := s.ExternalIDs("dir3_unit")
	if err != nil {
		t.Fatalf("listing the documents: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("documents survived a failed transaction: %v", ids)
	}
}

// TestSnapshotWithoutADateIsRefused keeps the stamp meaningful: a row with an
// empty instant would make data status claim a date that never happened.
func TestSnapshotWithoutADateIsRefused(t *testing.T) {
	s, _ := openStore(t)

	err := s.Update(func(w store.Writable) error {
		return w.PutSnapshot(store.Snapshot{Files: 1})
	})
	if err == nil {
		t.Fatal("a stamp without updated_at was accepted")
	}
}

// TestOpenMigratesAVersionOneDatabase is the upgrade path: a database written by
// the previous binary gains the snapshot table and the new version, and its
// existing rows are untouched.
func TestOpenMigratesAVersionOneDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tramites.db")
	raw, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatalf("sql.Open (fixture): %v", err)
	}
	if _, err := raw.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatalf("stamping the fixture as version 1: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("closing the fixture: %v", err)
	}

	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("opening a version-1 database: %v", err)
	}
	defer func() { _ = s.Close() }()

	if err := s.Update(func(w store.Writable) error { return w.PutSnapshot(stamp()) }); err != nil {
		t.Fatalf("writing a stamp after the migration: %v", err)
	}
	if _, ok, err := s.Snapshot(); err != nil || !ok {
		t.Fatalf("the migrated database cannot hold a stamp: ok=%v, err=%v", ok, err)
	}

	var version int
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatalf("sql.Open (migrated): %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("reading the migrated version: %v", err)
	}
	if version != 2 {
		t.Errorf("schema version = %d, want 2", version)
	}
}
