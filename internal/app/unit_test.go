package app

// Behavior tests for the unit query (UNIT-01). Each one seeds its own temporary
// snapshot — never the user's — with the documents the DIR3 importer would write,
// so the tests check the use case through its public face.

import (
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/source"
	"github.com/aam9063/tramites-cli/internal/store"
)

// unitDoc builds the document the importer writes for one unit: the denomination
// as the title and the source's columns as `key: value` lines.
func unitDoc(id, name string, fields [][2]string) store.Document {
	var b strings.Builder
	for i, f := range fields {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(f[0] + ": " + f[1])
	}
	return store.Document{Kind: source.KindDir3Unit, ExternalID: id, Title: name, Body: b.String()}
}

// seedUnits installs the documents and the stamp of a snapshot in dir.
func seedUnits(t *testing.T, dir string, docs ...store.Document) {
	t.Helper()
	st := storeAt(t, dir)
	if err := st.Update(func(w store.Writable) error {
		for _, doc := range docs {
			if err := w.Put(doc); err != nil {
				return err
			}
		}
		return w.PutSnapshot(store.Snapshot{
			UpdatedAt: snapshotNow().In(testMadrid).Format(time.RFC3339),
			Files:     11,
		})
	}); err != nil {
		t.Fatalf("seeding the snapshot: %v", err)
	}
}

func TestUnitShowReadsTheTranscribedFields(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir, unitDoc("E03168302", "Subdirección General de algo", [][2]string{
		{"N_NIVEL_JERARQUICO", "3"},
		{"C_ID_NIVEL_ADMON", "1"},
		{"C_ID_TIPO_ENT_PUBLICA", "MN"},
		{"C_ID_DEP_UD_SUPERIOR", "EA0008567"},
		{"C_DNM_UD_ORGANICA (superior)", "Ministerio de Hacienda"},
		{"C_ID_DEP_UD_PRINCIPAL", "EA0008567"},
		{"C_DNM_UD_ORGANICA (principal)", "Ministerio de Hacienda"},
		{"C_ID_ESTADO", "V"},
		{"D_VIG_ALTA_OFICIAL", "01/12/24"},
		{"NIF_CIF", "S1234567A"},
	}))

	res, err := Unit(UnitInput{Dir3: "E03168302", DataDir: dir})
	if err != nil {
		t.Fatalf("unit show: %v", err)
	}

	p := res.Payload
	if p.Dir3 != "E03168302" || p.Name != "Subdirección General de algo" {
		t.Errorf("identity = %q/%q", p.Dir3, p.Name)
	}
	if p.Level != "3" || p.Administration != "1" || p.EntityType != "MN" || p.State != "V" {
		t.Errorf("codes = level %q adm %q type %q state %q, want them verbatim", p.Level, p.Administration, p.EntityType, p.State)
	}
	if p.OfficialSince != "01/12/24" || p.TaxID != "S1234567A" {
		t.Errorf("dates/tax = %q/%q, want them verbatim", p.OfficialSince, p.TaxID)
	}
	if p.Parent == nil || p.Parent.Dir3 != "EA0008567" || p.Parent.Name != "Ministerio de Hacienda" {
		t.Errorf("parent = %+v, want the declared superior", p.Parent)
	}
	if p.Tree != nil {
		t.Errorf("tree = %+v, want none unless asked", p.Tree)
	}
	if res.DataAsOf != "2026-11-30" {
		t.Errorf("data_as_of = %q, want the stamp's day", res.DataAsOf)
	}
	if len(res.Sources) != 1 || !strings.Contains(res.Sources[0].Citation, "Agencia Estatal de Administración Digital") {
		t.Errorf("sources = %+v, want the DIR3 citation", res.Sources)
	}
}

func TestUnitShowWithoutSnapshotIsDataMissing(t *testing.T) {
	dir := t.TempDir()
	_, err := Unit(UnitInput{Dir3: "E03168302", DataDir: dir})
	typed := assertTyped(t, err, errs.TypeDataMissing, errs.ExitNotFound)
	if !strings.Contains(typed.Hint, "tramites data update") {
		t.Errorf("hint = %q, want the update command", typed.Hint)
	}
}

func TestUnitShowUnknownIsNotFound(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir, unitDoc("E03168302", "Una unidad", nil))

	_, err := Unit(UnitInput{Dir3: "NOEXISTE", DataDir: dir})
	typed := assertTyped(t, err, errs.TypeNotFound, errs.ExitNotFound)
	if !strings.Contains(typed.Message, "NOEXISTE") {
		t.Errorf("message = %q, want the identifier named", typed.Message)
	}
}

func TestUnitTreeClimbsToTheRoot(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir,
		unitDoc("EA0008567", "Ministerio", nil),
		unitDoc("E03168301", "Dirección General", [][2]string{
			{"C_ID_DEP_UD_SUPERIOR", "EA0008567"},
			{"C_DNM_UD_ORGANICA (superior)", "Ministerio"},
		}),
		unitDoc("E03168302", "Subdirección", [][2]string{
			{"C_ID_DEP_UD_SUPERIOR", "E03168301"},
			{"C_DNM_UD_ORGANICA (superior)", "Dirección General"},
		}),
	)

	res, err := Unit(UnitInput{Dir3: "E03168302", DataDir: dir, WithTree: true})
	if err != nil {
		t.Fatalf("unit tree: %v", err)
	}
	tree := res.Payload.Tree
	if len(tree) != 3 {
		t.Fatalf("tree = %+v, want three steps from the root to the unit", tree)
	}
	for i, want := range []string{"EA0008567", "E03168301", "E03168302"} {
		if tree[i].Dir3 != want {
			t.Errorf("step %d = %q, want %q (root first)", i, tree[i].Dir3, want)
		}
		if !tree[i].InSnapshot {
			t.Errorf("step %d (%q) is not marked as present", i, tree[i].Dir3)
		}
	}
}

// TestUnitTreeStopsWhenAnAncestorIsOutsideTheSnapshot is the honesty rule: the
// child declares a parent this snapshot does not hold, so the node keeps the
// declared name, says it is not there, and the walk stops instead of guessing.
func TestUnitTreeStopsWhenAnAncestorIsOutsideTheSnapshot(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir, unitDoc("E03168302", "Subdirección", [][2]string{
		{"C_ID_DEP_UD_SUPERIOR", "DESAPARECIDA"},
		{"C_DNM_UD_ORGANICA (superior)", "Unidad que ya no está"},
	}))

	res, err := Unit(UnitInput{Dir3: "E03168302", DataDir: dir, WithTree: true})
	if err != nil {
		t.Fatalf("unit tree: %v", err)
	}
	tree := res.Payload.Tree
	if len(tree) != 2 {
		t.Fatalf("tree = %+v, want the unit and the ancestor it declares", tree)
	}
	if tree[0].Dir3 != "DESAPARECIDA" || tree[0].InSnapshot {
		t.Errorf("first step = %+v, want the declared ancestor marked as absent", tree[0])
	}
	if tree[0].Name != "Unidad que ya no está" {
		t.Errorf("name = %q, want the name the child declared", tree[0].Name)
	}
	if tree[1].Dir3 != "E03168302" || !tree[1].InSnapshot {
		t.Errorf("last step = %+v, want the unit itself", tree[1])
	}
}

// TestUnitTreeSurvivesACycle keeps a bad snapshot from hanging the command.
func TestUnitTreeSurvivesACycle(t *testing.T) {
	dir := t.TempDir()
	seedUnits(t, dir,
		unitDoc("A", "A", [][2]string{{"C_ID_DEP_UD_SUPERIOR", "B"}}),
		unitDoc("B", "B", [][2]string{{"C_ID_DEP_UD_SUPERIOR", "A"}}),
	)

	res, err := Unit(UnitInput{Dir3: "A", DataDir: dir, WithTree: true})
	if err != nil {
		t.Fatalf("unit tree over a cycle: %v", err)
	}
	if len(res.Payload.Tree) > maxTreeDepth {
		t.Errorf("tree grew to %d steps: the cycle guard did not stop it", len(res.Payload.Tree))
	}
}
