package app

// Behavior tests for the unit search (TUI-04b T1): the store's text search
// filtered down to the organic units, with the identifier and the name each
// unit declares. Like the unit query, it reads the local snapshot and never
// fills a gap: without one it is the typed data_missing failure.

import (
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/source"
	"github.com/aam9063/tramites-cli/internal/store"
)

func TestSearchUnitsReturnsOnlyOrganicUnits(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir,
		unitDoc("E03168302", "Dirección General de Hacienda", nil),
		// The same text under another kind: a hit of the store's search that
		// is not a unit never reaches the answer.
		store.Document{Kind: source.KindDir3UGEP, ExternalID: "EA0054947", Title: "Oficina de Hacienda en Barcelona"},
	)

	res, err := searchUnits(dir, "hacienda", 10)
	if err != nil {
		t.Fatalf("search units: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("search = %+v, want only the organic unit (the UGEP is another kind)", res)
	}
	if res[0].Dir3 != "E03168302" || res[0].Name != "Dirección General de Hacienda" {
		t.Errorf("identity = %+v, want the identifier and the name the unit declares", res[0])
	}
}

func TestSearchUnitsWithoutSnapshotIsDataMissing(t *testing.T) {
	_, err := searchUnits(t.TempDir(), "hacienda", 10)
	typed := assertTyped(t, err, errs.TypeDataMissing, errs.ExitNotFound)
	if !strings.Contains(typed.Hint, "tramites data update") {
		t.Errorf("hint = %q, want the update command", typed.Hint)
	}
}

func TestSearchUnitsWithoutHitsIsAnEmptyList(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir, unitDoc("E03168302", "Dirección General de Hacienda", nil))

	res, err := searchUnits(dir, "hospital", 10)
	if err != nil {
		t.Fatalf("search without hits: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("search = %+v, want an empty list and no invented unit", res)
	}
}

func TestSearchUnitsEmptyQueryMatchesNothing(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir, unitDoc("E03168302", "Dirección General de Hacienda", nil))

	res, err := searchUnits(dir, "  ·· -  ", 10)
	if err != nil {
		t.Fatalf("a query with no terms cannot fail: %v", err)
	}
	if len(res) != 0 {
		t.Errorf("a query with no terms matched %+v, want nothing", res)
	}
}

func TestSearchUnitsCapsAQueryThatMatchesMany(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir,
		unitDoc("E03168301", "Secretaría General de Hacienda", nil),
		unitDoc("E03168302", "Dirección General de Hacienda", nil),
		unitDoc("E03168303", "Subdirección General de Hacienda", nil),
	)

	res, err := searchUnits(dir, "hacienda", 2)
	if err != nil {
		t.Fatalf("search units: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("search = %+v, want the list capped at 2 units", res)
	}
	// Without a limit the list is not capped.
	res, err = searchUnits(dir, "hacienda", 0)
	if err != nil {
		t.Fatalf("search units: %v", err)
	}
	if len(res) != 3 {
		t.Errorf("search without a limit = %+v, want the 3 units", res)
	}
}
