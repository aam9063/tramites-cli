package store_test

// Behavior tests for the SQLite layer (odd/tasks/CORE-03-store.md, T1, T2,
// T5). Every test opens its own temporary database in a t.TempDir() — the
// user's real database under XDG_DATA_HOME is never touched — and checks
// the package only through its exported interface.

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/store"
)

// openStore opens a fresh temporary database for one test. The cleanup
// closes the handle; the temporary directory is removed by the test
// framework.
func openStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tramites.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

func testDoc(kind, externalID, title, body string, keywords ...string) store.Document {
	return store.Document{Kind: kind, ExternalID: externalID, Title: title, Body: body, Keywords: keywords}
}

func requireDocEqual(t *testing.T, got, want store.Document, what string) {
	t.Helper()
	// Document carries a Keywords slice, so the comparison is by field:
	// the verbatim texts must round-trip byte for byte.
	if got.Kind != want.Kind || got.ExternalID != want.ExternalID ||
		got.Title != want.Title || got.Body != want.Body {
		t.Fatalf("%s = %+v, want %+v", what, got, want)
	}
	if len(got.Keywords) != len(want.Keywords) {
		t.Fatalf("%s keywords = %q, want %q", what, got.Keywords, want.Keywords)
	}
	for i := range want.Keywords {
		if got.Keywords[i] != want.Keywords[i] {
			t.Fatalf("%s keywords = %q, want %q", what, got.Keywords, want.Keywords)
		}
	}
}

func countOf(t *testing.T, s *store.Store) int {
	t.Helper()
	n, err := s.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	return n
}

func requireTypedInternal(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("error is not a typed errs.Error: %v (%T)", err, err)
	}
	if typed.Type != errs.TypeInternal {
		t.Fatalf("error type = %q, want %q", typed.Type, errs.TypeInternal)
	}
	if code, ok := errs.ExitCodeFor(typed.Type); !ok || code != errs.ExitInternal {
		t.Fatalf("exit code for type %q = %d (ok=%v), want %d", typed.Type, code, ok, errs.ExitInternal)
	}
}

func TestOpenCreatesReopenableDatabase(t *testing.T) {
	s, _ := openStore(t)
	if n := countOf(t, s); n != 0 {
		t.Fatalf("fresh database has %d documents, want 0", n)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestOpenRejectsEmptyPath(t *testing.T) {
	_, err := store.Open("")
	requireTypedInternal(t, err)
}

func TestOpenRefusesNewerSchemaAndKeepsDataIntact(t *testing.T) {
	s, path := openStore(t)
	doc := testDoc("sia_procedure", "0001", "Reconocimiento del Paro", "prestación", "paro")
	if err := s.Put(doc); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Forge a database written by a NEWER binary: its user_version is past
	// anything this compile knows.
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open (fixture): %v", err)
	}
	if _, err := raw.Exec("PRAGMA user_version = 999999"); err != nil {
		t.Fatalf("set user_version (fixture): %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("raw Close: %v", err)
	}

	_, err = store.Open(path)
	requireTypedInternal(t, err)

	// The refused open must not have written anything to a schema this
	// binary would then half-understand: the forged version and the row
	// survive untouched.
	raw, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open (aftermath): %v", err)
	}
	defer raw.Close()
	var version int
	if err := raw.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read user_version (aftermath): %v", err)
	}
	if version != 999999 {
		t.Fatalf("user_version = %d after refusal, want the untouched 999999", version)
	}
	var kind, externalID string
	if err := raw.QueryRow("SELECT kind, external_id FROM documents").Scan(&kind, &externalID); err != nil {
		t.Fatalf("read document (aftermath): %v", err)
	}
	if kind != "sia_procedure" || externalID != "0001" {
		t.Fatalf("document read back (%q, %q) lost or altered by the refused open", kind, externalID)
	}
}

func TestReopenPreservesDocumentsAndSearch(t *testing.T) {
	s, path := openStore(t)
	docs := []store.Document{
		testDoc("sia_procedure", "0001", "Reconocimiento del Paro", "Solicita la prestación por desempleo.", "paro", "subsidio"),
		testDoc("sia_procedure", "0002", "Empadronamiento municipal", "Solicita el padrón en el ayuntamiento."),
		testDoc("dir3_office", "0003", "Oficina del Registro Civil", "Atiende la inscripción del nacimiento del niño."),
	}
	for _, d := range docs {
		if err := s.Put(d); err != nil {
			t.Fatalf("Put %q: %v", d.ExternalID, err)
		}
	}
	if n := countOf(t, s); n != 3 {
		t.Fatalf("before reopen: %d documents, want 3", n)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}

	reopened, err := store.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()

	// Nothing lost, nothing duplicated.
	if n := countOf(t, reopened); n != 3 {
		t.Fatalf("after reopen: %d documents, want 3", n)
	}
	got, ok, err := reopened.Get("dir3_office", "0003")
	if err != nil || !ok {
		t.Fatalf("Get after reopen: ok=%v err=%v", ok, err)
	}
	requireDocEqual(t, got, docs[2], "Get after reopen")

	// The full-text index survived the reopen too: the accent- and
	// case-insensitive search still answers.
	hits, err := reopened.Search("nino", 10)
	if err != nil || len(hits) != 1 {
		t.Fatalf("Search after reopen: %d hits, err=%v", len(hits), err)
	}
	if hits[0].Document.ExternalID != "0003" {
		t.Fatalf("Search after reopen returned %q, want 0003", hits[0].Document.ExternalID)
	}

	// Reopening an already-current database again must be a no-op: same
	// content, no error, no duplicates.
	again, err := store.Open(path)
	if err != nil {
		t.Fatalf("second reopen: %v", err)
	}
	defer again.Close()
	if n := countOf(t, again); n != 3 {
		t.Fatalf("after second reopen: %d documents, want 3", n)
	}
}

func TestPutAndGetRoundTripsVerbatim(t *testing.T) {
	s, _ := openStore(t)
	doc := testDoc("sia_procedure", "0001", "Subvención para la reconversión",
		"La subvención es para el niño.", "subvención", "niño")
	if err := s.Put(doc); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, ok, err := s.Get("sia_procedure", "0001")
	if err != nil || !ok {
		t.Fatalf("Get: ok=%v err=%v", ok, err)
	}
	requireDocEqual(t, got, doc, "verbatim round trip")
}

func TestGetUnknownDocumentIsNotAnError(t *testing.T) {
	s, _ := openStore(t)
	if _, ok, err := s.Get("sia_procedure", "missing"); err != nil || ok {
		t.Fatalf("Get(missing): ok=%v err=%v, want ok=false err=nil", ok, err)
	}
}

func TestPutUpsertsAndReplacesIndexedText(t *testing.T) {
	s, _ := openStore(t)
	v1 := testDoc("sia_procedure", "0001", "Consulta de gasolina", "La gasolina está en el cuerpo.")
	if err := s.Put(v1); err != nil {
		t.Fatalf("Put v1: %v", err)
	}
	v2 := testDoc("sia_procedure", "0001", "Consulta de diésel", "El diésel sustituye al gasóleo.")
	if err := s.Put(v2); err != nil {
		t.Fatalf("Put v2: %v", err)
	}
	if n := countOf(t, s); n != 1 {
		t.Fatalf("after upsert: %d documents, want 1", n)
	}
	got, ok, err := s.Get("sia_procedure", "0001")
	if err != nil || !ok {
		t.Fatalf("Get: ok=%v err=%v", ok, err)
	}
	requireDocEqual(t, got, v2, "upserted document")

	// The superseded version must stop matching, the new one must match.
	if hits, err := s.Search("gasolina", 10); err != nil || len(hits) != 0 {
		t.Fatalf("Search('gasolina') after upsert: %d hits, err=%v, want none", len(hits), err)
	}
	hits, err := s.Search("diesel", 10)
	if err != nil {
		t.Fatalf("Search('diesel'): %v", err)
	}
	if len(hits) != 1 || hits[0].Document.ExternalID != "0001" {
		t.Fatalf("Search('diesel') = %v, want the upserted document", hits)
	}
}

func TestDeleteRemovesDocumentAndItsMatches(t *testing.T) {
	s, _ := openStore(t)
	doc := testDoc("sia_procedure", "0001", "Prestación del paro", "El paro es una prestación.")
	if err := s.Put(doc); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if err := s.Delete("sia_procedure", "0001"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, ok, err := s.Get("sia_procedure", "0001"); err != nil || ok {
		t.Fatalf("Get after delete: ok=%v err=%v", ok, err)
	}
	if n := countOf(t, s); n != 0 {
		t.Fatalf("after delete: %d documents, want 0", n)
	}
	hits, err := s.Search("paro", 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("Search after delete: %d hits, err=%v, want none", len(hits), err)
	}
	// Deleting an absent document changes nothing but succeeds.
	if err := s.Delete("sia_procedure", "0001"); err != nil {
		t.Fatalf("second Delete: %v", err)
	}
}

// TestOpenTightensTheDatabaseFileTo0600: docs/ARRANQUE.md §7 requires the
// snapshot database to be private. The mode is applied on open; without a test
// a regression that dropped it would reach CI with every gate green.
func TestOpenTightensTheDatabaseFileTo0600(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "tramites.db")

	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Loosen the file behind the store's back, then reopen: Open must tighten
	// it again, not trust whatever it finds.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	s2, err := store.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("database permissions = %o, want 600: the snapshot database must be private", got)
	}
}
