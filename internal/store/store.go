package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"

	// Pure-Go SQLite driver: no CGO (docs/ARRANQUE.md §9, CGO_ENABLED=0 must
	// build). FTS5 is included in this driver build (ENABLE_FTS5, verified
	// empirically in CORE-03); the import belongs here because no other
	// package may reach the driver.
	_ "modernc.org/sqlite"
)

// schemaVersion is the current version of the database schema, recorded in
// PRAGMA user_version. Bump it and add a migration step in migrationSteps
// whenever the schema changes; a database written by a NEWER binary is
// refused rather than silently misread.
const schemaVersion = 2

// baseSchemaSQL creates the version-1 schema. documents holds the snapshot
// records with their verbatim texts; its rows are unique by (kind,
// external_id) so upserting a record replaces it and reopening never
// duplicates anything. search_index is the FTS5 mirror the search reads:
// one row per document field, with the normalized text (Normalize) and the
// owners kind/field as data columns marked UNINDEXED. The `doc_id` values
// are documents.id; `field` uses the Field* constants defined in search.go.
const baseSchemaSQL = `
CREATE TABLE IF NOT EXISTS documents (
	id          INTEGER PRIMARY KEY,
	kind        TEXT NOT NULL,
	external_id TEXT NOT NULL,
	title       TEXT NOT NULL,
	body        TEXT NOT NULL DEFAULT '',
	keywords    TEXT NOT NULL DEFAULT '', -- JSON array of strings, verbatim
	UNIQUE (kind, external_id)
);

CREATE INDEX IF NOT EXISTS idx_documents_kind ON documents (kind);

CREATE VIRTUAL TABLE IF NOT EXISTS search_index USING fts5 (
	doc_id UNINDEXED,
	field  UNINDEXED,
	text,
	tokenize = 'unicode61 remove_diacritics 2'
);
`

// snapshotSchemaSQL creates the version-2 table: the stamp of the last
// successful update, exactly one row, written in the same transaction as the
// records it describes (REF-03). The CHECK keeps it one row: a stamp is a fact
// about the snapshot, not a history.
const snapshotSchemaSQL = `
CREATE TABLE snapshot (
	id                INTEGER PRIMARY KEY CHECK (id = 1),
	updated_at        TEXT    NOT NULL,
	files             INTEGER NOT NULL,
	deleted           INTEGER NOT NULL,
	declared_unparsed INTEGER NOT NULL
);
`

// migrationSteps, indexed by the version they migrate FROM, bring a
// database one version forward. Step 0 creates the base (version-1)
// schema; every later version adds an ALTER-style step here.
var migrationSteps = map[int]func(*sql.Tx) error{
	0: func(tx *sql.Tx) error {
		if _, err := tx.Exec(baseSchemaSQL); err != nil {
			return fmt.Errorf("cannot apply the base schema: %w", err)
		}
		return nil
	},
	1: func(tx *sql.Tx) error {
		// A version-1 database has no business holding this table. If one does, it
		// was tampered with: creating over it with IF NOT EXISTS would keep a
		// schema nobody wrote, and the first update would fail later with a bare
		// SQL error. The table is cleared and rebuilt, inside the migration's own
		// transaction: whatever it held is a stamp the next update rewrites.
		if _, err := tx.Exec("DROP TABLE IF EXISTS snapshot"); err != nil {
			return fmt.Errorf("cannot clear a stray snapshot table: %w", err)
		}
		if _, err := tx.Exec(snapshotSchemaSQL); err != nil {
			return fmt.Errorf("cannot create the snapshot table: %w", err)
		}
		return nil
	},
}

// Document is one searchable record of a local snapshot. Kind selects the
// family of records ("sia_procedure", "dir3_office", ...); ExternalID is
// the identifier inside that family, and the pair is the upsert key, so
// re-putting a snapshot record replaces its earlier version. Title, Body
// and Keywords keep the source text verbatim — the store never alters what
// it was given (docs/ARRANQUE.md §7 rule: texts stay literal); the
// normalized fold exists only inside the index.
type Document struct {
	// Kind is the record family. It must not be empty.
	Kind string
	// ExternalID is the identifier inside Kind. It must not be empty.
	ExternalID string
	// Title is the short heading of the record.
	Title string
	// Body is the long text of the record; empty when it has none.
	Body string
	// Keywords is the keyword list of the record; nil when it has none.
	Keywords []string
}

// Store is a handle to the local SQLite database. It is safe for
// concurrent use (database/sql serialises access), and a busy timeout lets
// a second handle on the same file wait for a writer instead of failing.
type Store struct {
	db *sql.DB
}

// migrationRetries is how many times a migration attempt that lost the
// write lock to another process is repeated. Each attempt re-reads the
// schema version, so once the other process commits, the next attempt
// skips instead of failing.
const migrationRetries = 10

// Open opens (and creates when missing) the SQLite database at path. The
// file is created with mode 0600 and its directory with 0700, because the
// database holds personal locations (docs/ARRANQUE.md §7). Open applies the
// schema when the database is empty and refuses a database written by a
// newer schema version. The path comes from internal/config (XDG data
// directory); Open never invents a fallback path and refuses an empty one.
//
// Every failure — a refused or failed open — is a typed internal error
// through internal/errs, never a panic and never a silent success.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errs.Internal(
			"store: database path is empty",
			"open the database only through internal/config paths ($XDG_DATA_HOME/tramites-cli/tramites.db)")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, errs.Internal(
			fmt.Sprintf("store: cannot create directory %s: %v", dir, err),
			"check that the XDG data directory is writable")
	}
	// The driver would create the file with its default mode; create it
	// ourselves first so it is born 0600 (docs/ARRANQUE.md §7).
	if err := touchPrivateFile(path); err != nil {
		return nil, errs.Internal(err.Error(), "check that the data directory is writable")
	}
	// touchPrivateFile and MkdirAll only apply the modes at creation, so a
	// database restored from a backup or created by another tool could keep
	// a wider mode; §7 requires owner-only permissions on every open.
	if err := tightenPermissions(path, dir); err != nil {
		return nil, errs.Internal(err.Error(), "check the file permissions of the data directory")
	}

	// busy_timeout lets two overlapping handles (`tramites docs` while an
	// import runs) wait for each other's write lock instead of failing.
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, errs.Internal(
			fmt.Sprintf("store: cannot open %s: %v", path, err),
			"check that the database file is readable")
	}
	s := &Store{db: db}
	if err := s.applyMigrations(); err != nil {
		db.Close()
		return nil, errs.Internal(err.Error(), "the database may need manual recovery; no snapshot data was written")
	}
	return s, nil
}

// Close releases the database handle.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// applyMigrations brings the database up to schemaVersion. Version 0 means
// an empty database: apply the base schema and then every step. A version
// greater than the compiled-in one means an older binary is reading a
// newer database, which must not be silently misread — that is the
// refusal of Open. All steps and the version bump run inside one
// transaction, so a database is never left half-migrated, and reopening an
// already-current database runs no step at all: idempotent by design.
//
// Bounded retries absorb the window where another process still holds the
// write lock while both open the same old database.
func (s *Store) applyMigrations() error {
	for attempt := 0; ; attempt++ {
		err := s.migrateOnce()
		if err == nil {
			return nil
		}
		if attempt >= migrationRetries || !isBusyError(err) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// migrateOnce performs one migration attempt: refuse a newer database,
// skip when it is already current, and otherwise run every step up to
// schemaVersion inside one transaction together with the version bump.
func (s *Store) migrateOnce() error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("store: cannot read the schema version: %w", err)
	}
	switch {
	case version > schemaVersion:
		return fmt.Errorf("store: database uses schema %d, newer than the supported version %d", version, schemaVersion)
	case version == schemaVersion:
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: cannot start a migration: %w", err)
	}
	defer tx.Rollback()
	// Re-read the version INSIDE the transaction: two processes opening the
	// same old database can both read the old version outside, and the
	// loser would otherwise apply its step twice and fail with an
	// already-exists error. This is the first read of the deferred
	// transaction, so it sees whatever another process already committed.
	var current int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("store: cannot read the schema version: %w", err)
	}
	if current > schemaVersion {
		return fmt.Errorf("store: database uses schema %d, newer than the supported version %d", current, schemaVersion)
	}
	if current == schemaVersion {
		// Another process migrated while we were opening: nothing to do.
		return nil
	}
	for v := current; v < schemaVersion; v++ {
		step, ok := migrationSteps[v]
		if !ok {
			return fmt.Errorf("store: no migration from schema %d to %d", v, v+1)
		}
		if err := step(tx); err != nil {
			return fmt.Errorf("store: migration from schema %d to %d failed: %w", v, v+1, err)
		}
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return fmt.Errorf("store: cannot record the schema version: %w", err)
	}
	return tx.Commit()
}

// isBusyError reports whether the error is SQLite refusing a read or write
// because another connection holds the database (SQLITE_BUSY or
// SQLITE_LOCKED): the expected outcome when two processes race to migrate
// the same database, and the one case a migration attempt is retried.
func isBusyError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "SQLITE_BUSY") ||
		strings.Contains(msg, "SQLITE_LOCKED") ||
		strings.Contains(msg, "database is locked")
}

// touchPrivateFile creates path with mode 0600 when it does not exist; an
// existing file is left untouched, mode included.
func touchPrivateFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("store: cannot create %s: %w", path, err)
	}
	return file.Close()
}

// tightenPermissions enforces the §7 modes on an existing database file and
// its directory, because touchPrivateFile and MkdirAll only apply the modes
// at creation: a file restored from a backup, or created by another tool,
// must not keep a wider mode. Windows has no POSIX permission bits, so
// there this is a no-op.
func tightenPermissions(path, dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	if info, err := os.Stat(path); err != nil {
		return fmt.Errorf("store: cannot examine %s: %w", path, err)
	} else if info.Mode().Perm() != 0o600 {
		if err := os.Chmod(path, 0o600); err != nil {
			return fmt.Errorf("store: cannot tighten the permission of %s to 0600: %w", path, err)
		}
	}
	if info, err := os.Stat(dir); err != nil {
		return fmt.Errorf("store: cannot examine %s: %w", dir, err)
	} else if info.Mode().Perm() != 0o700 {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("store: cannot tighten the permission of %s to 0700: %w", dir, err)
		}
	}
	return nil
}

// Put inserts one document, replacing by (kind, external_id) when it
// already exists. The replacement also rewrites the three index rows of
// the document, so the superseded text stops matching and the new one
// matches. Both writes run inside one transaction: a reader never sees the
// new document without its new index rows. The caller (the snapshot
// import) validates the fields; the store enforces only its storage
// invariants — a known kind-free shape here means kind and external_id
// must not be empty.
func (s *Store) Put(doc Document) error {
	if doc.Kind == "" {
		return errs.Internal(
			fmt.Sprintf("store: document %q has no kind", doc.ExternalID),
			"every document needs a record family such as sia_procedure")
	}
	if doc.ExternalID == "" {
		return errs.Internal(
			fmt.Sprintf("store: document kind %q has no external id", doc.Kind),
			"every document needs the identifier of its source record")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: cannot start the write of %q: %w", doc.ExternalID, err)
	}
	defer tx.Rollback()
	if err := putTx(tx, doc); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: cannot commit the write of %q: %w", doc.ExternalID, err)
	}
	return nil
}

// putTx is the single write path of one document: the upsert by (kind,
// external_id) together with the rewrite of its three index rows. It runs
// whichever transaction it is given — its own (Put) or the batch's
// (Update) — so both paths enforce the same invariant: a reader never sees
// the new document without its new index rows.
func putTx(tx *sql.Tx, doc Document) error {
	keywords, err := json.Marshal(nonNilStrings(doc.Keywords))
	if err != nil {
		return fmt.Errorf("store: cannot serialise the keywords of %q: %w", doc.ExternalID, err)
	}
	if _, err := tx.Exec(`INSERT INTO documents (kind, external_id, title, body, keywords)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(kind, external_id) DO UPDATE
		SET title = excluded.title,
			body = excluded.body,
			keywords = excluded.keywords`,
		doc.Kind, doc.ExternalID, doc.Title, doc.Body, string(keywords)); err != nil {
		return fmt.Errorf("store: cannot save the document %q: %w", doc.ExternalID, err)
	}
	var docID int
	if err := tx.QueryRow(`SELECT id FROM documents WHERE kind = ? AND external_id = ?`,
		doc.Kind, doc.ExternalID).Scan(&docID); err != nil {
		return fmt.Errorf("store: cannot locate the saved document %q: %w", doc.ExternalID, err)
	}
	// The old index rows of this document carry its previous text; delete
	// them so they stop matching, then write the folded rows of the new
	// version.
	if _, err := tx.Exec(`DELETE FROM search_index WHERE doc_id = ?`, docID); err != nil {
		return fmt.Errorf("store: cannot clear the index rows of %q: %w", doc.ExternalID, err)
	}
	for _, f := range indexableFields(doc) {
		if _, err := tx.Exec(`INSERT INTO search_index (doc_id, field, text) VALUES (?, ?, ?)`,
			docID, f.field, f.text); err != nil {
			return fmt.Errorf("store: cannot index the %s of %q: %w", f.field, doc.ExternalID, err)
		}
	}
	return nil
}

// fieldRow is one (field, folded text) pair to index.
type fieldRow struct {
	field string
	text  string
}

// indexableFields renders the folded text of every field of the document
// that is not empty. An empty field gets no index row: there is nothing it
// could match.
func indexableFields(doc Document) []fieldRow {
	rows := []fieldRow{
		{FieldTitle, Normalize(doc.Title)},
		{FieldBody, Normalize(doc.Body)},
		{FieldKeywords, Normalize(strings.Join(doc.Keywords, " "))},
	}
	kept := rows[:0]
	for _, r := range rows {
		if r.text != "" {
			kept = append(kept, r)
		}
	}
	return kept
}

// Get returns the stored original of one document. An unknown pair is a
// false flag, not an error: absence of a record is an ordinary answer.
func (s *Store) Get(kind, externalID string) (Document, bool, error) {
	var (
		title, body, keywords string
	)
	err := s.db.QueryRow(`SELECT title, body, keywords FROM documents WHERE kind = ? AND external_id = ?`,
		kind, externalID).Scan(&title, &body, &keywords)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, false, nil
	}
	if err != nil {
		return Document{}, false, fmt.Errorf("store: cannot read the document %q: %w", externalID, err)
	}
	return Document{
		Kind:       kind,
		ExternalID: externalID,
		Title:      title,
		Body:       body,
		Keywords:   decodeKeywords(keywords),
	}, true, nil
}

// Delete removes one document and its index rows, inside one transaction,
// so search never answers from an index whose document is gone. Deleting
// an absent document succeeds: the outcome the caller asked for already
// holds.
func (s *Store) Delete(kind, externalID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: cannot start the delete of %q: %w", externalID, err)
	}
	defer tx.Rollback()
	if err := deleteTx(tx, kind, externalID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: cannot commit the delete of %q: %w", externalID, err)
	}
	return nil
}

// deleteTx is the single delete path of one document and its index rows,
// shared by the standalone Delete and the Update callback. Deleting an
// absent document succeeds: the outcome the caller asked for already
// holds.
func deleteTx(tx *sql.Tx, kind, externalID string) error {
	var docID int
	err := tx.QueryRow(`SELECT id FROM documents WHERE kind = ? AND external_id = ?`, kind, externalID).Scan(&docID)
	if isAbsent(err) {
		// Already absent: nothing to clean, nothing to report.
		return nil
	}
	if err != nil {
		return fmt.Errorf("store: cannot locate the document %q: %w", externalID, err)
	}
	if _, err := tx.Exec(`DELETE FROM documents WHERE id = ?`, docID); err != nil {
		return fmt.Errorf("store: cannot delete the document %q: %w", externalID, err)
	}
	if _, err := tx.Exec(`DELETE FROM search_index WHERE doc_id = ?`, docID); err != nil {
		return fmt.Errorf("store: cannot clear the index rows of %q: %w", externalID, err)
	}
	return nil
}

// Count returns the number of stored documents, whatever their kind. The
// reopen tests use it as the "nothing lost, nothing duplicated" probe.
func (s *Store) Count() (int, error) {
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM documents").Scan(&n); err != nil {
		return 0, fmt.Errorf("store: cannot count documents: %w", err)
	}
	return n, nil
}

// nonNilStrings replaces a nil keyword list with an empty one, so the
// stored JSON array is always valid JSON.
func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// decodeKeywords reads back what Put stored; an empty stored array becomes
// a nil list, the zero value of Keywords.
func decodeKeywords(value string) []string {
	var list []string
	if err := json.Unmarshal([]byte(value), &list); err != nil {
		// The column is written by this package only; an unreadable array
		// is a data-corruption signal, but the document body is intact,
		// so degrade to no keywords instead of failing the read.
		return nil
	}
	return list
}
