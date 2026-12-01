package store_test

// Transactional batch writes (SRC-02b, T5): the DIR3 import needs to write
// the upserts of every distribution and the deletions of the stale ids in
// one all-or-nothing block, so a failing write cannot leave the database
// with half a DIR3. Update is the only supported way to such a block; a
// plain Put and Delete keep their single-write semantics from CORE-03.

import (
	"errors"
	"testing"

	"github.com/aam9063/tramites-cli/internal/store"
)

// errCallback is a marker the failing callbacks of the rollback tests
// return; the test asserts it comes back unchanged.
var errCallback = errors.New("store_test: callback marker error")

func TestUpdateCommitsEveryWriteOfTheCallback(t *testing.T) {
	s, _ := openStore(t)

	if err := s.Put(testDoc("dir3_unit", "STALE0001", "Old unit", "")); err != nil {
		t.Fatalf("Put stale: %v", err)
	}
	if err := s.Put(testDoc("dir3_service", "KEEP1", "Oficina de Registro", "")); err != nil {
		t.Fatalf("Put keep: %v", err)
	}

	err := s.Update(func(w store.Writable) error {
		if err := w.Put(testDoc("dir3_unit", "EA0008567", "Presidencia del Gobierno", "")); err != nil {
			return err
		}
		if err := w.Put(testDoc("dir3_ugep", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "")); err != nil {
			return err
		}
		return w.Delete("dir3_unit", "STALE0001")
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	// Unrelated kinds survive, the batched writes exist, and the deleted
	// external id is gone.
	if n := countOf(t, s); n != 3 {
		t.Fatalf("Count = %d, want 3", n)
	}
	if _, ok, err := s.Get("dir3_unit", "EA0008567"); err != nil || !ok {
		t.Fatalf("Get dir3_unit EA0008567: ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.Get("dir3_ugep", "GE0013742"); err != nil || !ok {
		t.Fatalf("Get dir3_ugep GE0013742: ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.Get("dir3_service", "KEEP1"); err != nil || !ok {
		t.Fatalf("Get dir3_service KEEP1: ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.Get("dir3_unit", "STALE0001"); err != nil || ok {
		t.Fatalf("deleted doc is still present: ok=%v err=%v", ok, err)
	}
}

func TestUpdateLeavesNothingBehindWhenTheCallbackFails(t *testing.T) {
	s, _ := openStore(t)

	err := s.Update(func(w store.Writable) error {
		if err := w.Put(testDoc("dir3_unit", "EA0008567", "Presidencia del Gobierno", "")); err != nil {
			return err
		}
		// Writes that happen after the failure must be undone too.
		if err := w.Put(testDoc("dir3_unit", "EA0054947", "Oficina de Asuntos Económicos y G20", "")); err != nil {
			return err
		}
		return errCallback
	})
	if !errors.Is(err, errCallback) {
		t.Fatalf("Update error = %v, want the callback marker", err)
	}

	if n := countOf(t, s); n != 0 {
		t.Fatalf("Count = %d after a failed callback, want 0: the failed write left rows behind", n)
	}
	if _, ok, err := s.Get("dir3_unit", "EA0008567"); err != nil || ok {
		t.Fatalf("first put survived a failed callback: ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.Get("dir3_unit", "EA0054947"); err != nil || ok {
		t.Fatalf("second put survived a failed callback: ok=%v err=%v", ok, err)
	}
}

func TestUpdateRollsBackDataAlreadyInStore(t *testing.T) {
	// The transaction guarantee also has to protect the content that the
	// database already had: nothing of a failed batch may touch it.
	s, _ := openStore(t)
	if err := s.Put(testDoc("dir3_unit", "EA0008567", "Presidencia del Gobierno", "")); err != nil {
		t.Fatalf("Put seed: %v", err)
	}

	err := s.Update(func(w store.Writable) error {
		if err := w.Delete("dir3_unit", "EA0008567"); err != nil {
			return err
		}
		if err := w.Put(testDoc("dir3_unit", "EA0054947", "Oficina de Asuntos Económicos y G20", "")); err != nil {
			return err
		}
		return errCallback
	})
	if !errors.Is(err, errCallback) {
		t.Fatalf("Update error = %v, want the callback marker", err)
	}

	if n := countOf(t, s); n != 1 {
		t.Fatalf("Count = %d after a failed callback, want 1", n)
	}
	doc, ok, err := s.Get("dir3_unit", "EA0008567")
	if err != nil || !ok {
		t.Fatalf("seeded doc lost by a failed batch: ok=%v err=%v", ok, err)
	}
	requireDocEqual(t, doc, testDoc("dir3_unit", "EA0008567", "Presidencia del Gobierno", ""), "seeded doc")
}

func TestExternalIDsListsTheIdsOfOneKind(t *testing.T) {
	s, _ := openStore(t)
	for _, d := range []store.Document{
		testDoc("dir3_unit", "EA0054947", "Oficina de Asuntos Económicos y G20", ""),
		testDoc("dir3_unit", "EA0008567", "Presidencia del Gobierno", ""),
		testDoc("dir3_service", "1", "Oficina de Registro", ""),
	} {
		if err := s.Put(d); err != nil {
			t.Fatalf("Put %s: %v", d.ExternalID, err)
		}
	}

	ids, err := s.ExternalIDs("dir3_unit")
	if err != nil {
		t.Fatalf("ExternalIDs: %v", err)
	}
	// Sorted, only the requested kind, and an empty keyword list stays nil.
	want := []string{"EA0008567", "EA0054947"}
	if len(ids) != len(want) {
		t.Fatalf("ExternalIDs = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ExternalIDs[%d] = %q, want %q", i, ids[i], want[i])
		}
	}

	// An unknown kind is an empty list, the ordinary absence answer of this
	// package, not an error.
	empty, err := s.ExternalIDs("no_such_kind")
	if err != nil {
		t.Fatalf("ExternalIDs unknown kind: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("ExternalIDs unknown kind = %v, want empty", empty)
	}
}
