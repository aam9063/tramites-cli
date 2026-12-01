package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/aam9063/tramites-cli/internal/source"
	"github.com/aam9063/tramites-cli/internal/store"
)

// The unit command tests (UNIT-01 T4). The use case itself is exercised by
// internal/app/unit_test.go over a temporary data directory; these tests pin
// the wiring the binary serves: the tree, the English help, the JSON path
// against the app's own envelope, the §6.3 classification (not_found and
// data_missing, exit 4) and the readable page's honesty rules.

// unitSnapshotStamp is the fixed stamp the test snapshots carry: the
// data_as_of of every answer and golden, so nothing here reads the wall clock.
const unitSnapshotStamp = "2026-11-30T09:41:00+01:00"

// unitDoc builds the document the DIR3 importer writes for one unit: the
// denomination as the title and the source's columns as `key: value` lines.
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

// unitFixtureDocs is the pinned hierarchy of the tests and the goldens: a
// ministry whose own parent is NOT in the snapshot, a direction general and
// the subdirection the queries serve. E00000001 is deliberately absent: the
// tree must state the gap instead of filling it.
func unitFixtureDocs() []store.Document {
	return []store.Document{
		unitDoc("EA0008567", "Ministerio de Hacienda y Ejemplo", [][2]string{
			{"C_ID_DEP_UD_SUPERIOR", "E00000001"},
			{"C_DNM_UD_ORGANICA (superior)", "Unidad desaparecida"},
			{"C_ID_ESTADO", "V"},
		}),
		unitDoc("E03168301", "Dirección General de Ejemplo", [][2]string{
			{"C_ID_DEP_UD_SUPERIOR", "EA0008567"},
			{"C_DNM_UD_ORGANICA (superior)", "Ministerio de Hacienda y Ejemplo"},
			{"C_ID_ESTADO", "V"},
		}),
		unitDoc("E03168302", "Subdirección General de Ejemplo", [][2]string{
			{"N_NIVEL_JERARQUICO", "3"},
			{"C_ID_NIVEL_ADMON", "1"},
			{"C_ID_TIPO_ENT_PUBLICA", "MN"},
			{"C_ID_ESTADO", "V"},
			{"D_VIG_ALTA_OFICIAL", "01/12/24"},
			{"NIF_CIF", "S2830001A"},
			{"C_ID_DEP_UD_SUPERIOR", "E03168301"},
			{"C_DNM_UD_ORGANICA (superior)", "Dirección General de Ejemplo"},
			{"C_ID_DEP_UD_PRINCIPAL", "EA0008567"},
			{"C_DNM_UD_ORGANICA (principal)", "Ministerio de Hacienda y Ejemplo"},
			{"C_ID_DEP_EDP_PRINCIPAL", "EA0008567"},
			{"EDP.C_DNM_UD_ORGANICA", "Ministerio de Hacienda y Ejemplo"},
		}),
	}
}

// seedUnitSnapshotAt writes the snapshot documents and the stamp into dir,
// the way a `data update` would leave it.
func seedUnitSnapshotAt(t *testing.T, dir string, docs ...store.Document) {
	t.Helper()
	st, err := store.Open(app.DatabasePath(dir))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	if err := st.Update(func(w store.Writable) error {
		for _, doc := range docs {
			if err := w.Put(doc); err != nil {
				return err
			}
		}
		return w.PutSnapshot(store.Snapshot{UpdatedAt: unitSnapshotStamp, Files: 11})
	}); err != nil {
		t.Fatalf("seeding the snapshot: %v", err)
	}
}

// seedUnitSnapshot installs the fixture into a fresh XDG data directory the
// command resolves on its own, the way the binary does (§7 paths).
func seedUnitSnapshot(t *testing.T, docs ...store.Document) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	seedUnitSnapshotAt(t, filepath.Join(base, "tramites-cli"), docs...)
}

// runUnit executes the root command with the given arguments and captures
// what the unit path served on stdout.
func runUnit(t *testing.T, args ...string) (string, error) {
	t.Helper()
	restoreStdout := output.Stdout
	buf := &bytes.Buffer{}
	t.Setenv("NO_COLOR", "1")
	output.Stdout = buf
	t.Cleanup(func() { output.Stdout = restoreStdout })
	root := NewRootCommand()
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	err := root.Execute()
	return buf.String(), err
}

// TestUnitTreeListsShowAndTree: the `unit` group carries exactly the two
// subcommands of §5.1, and reset flags stay out of the way.
func TestUnitTreeListsShowAndTree(t *testing.T) {
	unit := NewUnitCommand()
	var names []string
	for _, sub := range unit.Commands() {
		names = append(names, sub.Name())
	}
	if got := strings.Join(names, ","); got != "show,tree" {
		t.Errorf("unit subcommands = %q, want \"show,tree\"", got)
	}
	if unit.Name() != "unit" {
		t.Errorf("group name = %q, want \"unit\"", unit.Name())
	}
}

// TestUnitHelpPinsTheContract: the English help names what the commands
// read, the honesty rule of the tree, the §6.3 failures and the boundary
// notice every page carries.
func TestUnitHelpPinsTheContract(t *testing.T) {
	root := NewRootCommand()
	buf := &strings.Builder{}
	root.SetOut(buf)
	root.SetArgs([]string{"unit", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("unit --help: %v", err)
	}
	help := buf.String()
	for _, needle := range []string{
		"unit show", "unit tree",
		"not in the snapshot",
		"data_missing", "not_found",
		"exit code 4",
		"legal advice",
	} {
		if !strings.Contains(help, needle) {
			t.Errorf("unit help must mention %q, got:\n%s", needle, help)
		}
	}
}

// TestUnitShowJSONServesTheAppPayload pins the --json path: one enveloped
// JSON value whose top-level unit payload is the app's own answer, with the
// provenance frame around it (S4).
func TestUnitShowJSONServesTheAppPayload(t *testing.T) {
	seedUnitSnapshot(t, unitFixtureDocs()...)
	out, err := runUnit(t, "unit", "show", "--json", "E03168302")
	if err != nil {
		t.Fatalf("unit show --json: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(out))
	dec.UseNumber()
	var env map[string]any
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("stdout is not one JSON value: %v (stdout %q)", err, out)
	}
	if next := dec.More(); next {
		t.Error("stdout must hold exactly one JSON value")
	}
	if env["schema_version"] != json.Number("2") {
		t.Errorf("schema_version = %v, want 2", env["schema_version"])
	}
	meta, ok := env["meta"].(map[string]any)
	if !ok || meta["data_as_of"] != "2026-11-30" {
		t.Errorf("meta = %v, want data_as_of 2026-11-30", env["meta"])
	}
	sources, ok := env["sources"].([]any)
	if !ok || len(sources) != 1 {
		t.Fatalf("sources = %v, want the one DIR3 entry", env["sources"])
	}
	first, _ := sources[0].(map[string]any)
	if !strings.Contains(first["citation"].(string), "Agencia Estatal de Administración Digital") {
		t.Errorf("source citation = %v, the PAe requires it", first)
	}
	// The payload is the app's, top level, verbatim.
	if env["dir3"] != "E03168302" || env["name"] != "Subdirección General de Ejemplo" {
		t.Errorf("identity = %v/%v", env["dir3"], env["name"])
	}
	if env["level"] != "3" || env["administration"] != "1" ||
		env["entity_type"] != "MN" || env["state"] != "V" {
		t.Errorf("codes = %v/%v/%v/%v, want them verbatim",
			env["level"], env["administration"], env["entity_type"], env["state"])
	}
	if env["official_since"] != "01/12/24" || env["tax_id"] != "S2830001A" {
		t.Errorf("date/tax = %v/%v, want them verbatim", env["official_since"], env["tax_id"])
	}
	// The tree travels only when the caller asked for it (S1: `show` is not
	// `tree`).
	if _, present := env["tree"]; present {
		t.Error("show --json must not carry the tree")
	}
	parent, ok := env["parent"].(map[string]any)
	if !ok || parent["dir3"] != "E03168301" {
		t.Errorf("parent = %v, want the declared superior", env["parent"])
	}
}

// TestUnitTreeJSONCarriesTheHierarchy pins the tree on the wire: the steps
// from the root down to the unit, and the absent ancestor honest about being
// outside the snapshot, never dropped or filled in.
func TestUnitTreeJSONCarriesTheHierarchy(t *testing.T) {
	seedUnitSnapshot(t, unitFixtureDocs()...)
	out, err := runUnit(t, "unit", "tree", "--json", "E03168302")
	if err != nil {
		t.Fatalf("unit tree --json: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(out))
	dec.UseNumber()
	var env map[string]any
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("stdout is not one JSON value: %v (stdout %q)", err, out)
	}
	tree, ok := env["tree"].([]any)
	if !ok || len(tree) != 4 {
		t.Fatalf("tree = %v, want the four steps from the absent root to the unit", env["tree"])
	}
	first, _ := tree[0].(map[string]any)
	if first["dir3"] != "E00000001" || first["in_snapshot"] != false {
		t.Errorf("tree[0] = %v, want the absent ancestor marked in_snapshot false", first)
	}
	if first["name"] != "Unidad desaparecida" {
		t.Errorf("tree[0].name = %v, want the name the child declared", first["name"])
	}
	last, _ := tree[3].(map[string]any)
	if last["dir3"] != "E03168302" || last["in_snapshot"] != true {
		t.Errorf("tree[3] = %v, want the unit itself, present", last)
	}
}

// TestUnitTreeRowsAppearOnlyWithTree pins the readable rule: `unit show`
// serves the record page and nothing else; `unit tree` adds the hierarchy
// section, naming the step the snapshot does not hold (S1, UNIT-01 honesty).
func TestUnitTreeRowsAppearOnlyWithTree(t *testing.T) {
	seedUnitSnapshot(t, unitFixtureDocs()...)
	show, err := runUnit(t, "unit", "show", "E03168302")
	if err != nil {
		t.Fatalf("unit show: %v", err)
	}
	if strings.Contains(show, "Jerarquía") || strings.Contains(show, "fuera de la instantánea") {
		t.Errorf("show page must not carry the tree:\n%s", show)
	}
	for _, needle := range []string{
		"Subdirección General de Ejemplo",
		"Nivel:", "Administración:", "Tipo de entidad:", "Estado:",
		"Alta oficial:", "NIF/CIF:",
		"Superior:", "Principal:", "EDP:",
		"Agencia Estatal de Administración Digital",
		"Proyecto independiente, sin vinculación con ninguna Administración.",
	} {
		if !strings.Contains(show, needle) {
			t.Errorf("show page must contain %q, got:\n%s", needle, show)
		}
	}
	tree, err := runUnit(t, "unit", "tree", "E03168302")
	if err != nil {
		t.Fatalf("unit tree: %v", err)
	}
	for _, needle := range []string{
		"Jerarquía",
		"E00000001", "fuera de la instantánea",
		"EA0008567", "E03168301", "E03168302",
	} {
		if !strings.Contains(tree, needle) {
			t.Errorf("tree page must contain %q, got:\n%s", needle, tree)
		}
	}
}

// TestUnitShowUnknownIsNotFound pins §6.3: a unit the snapshot does not hold
// is not_found with exit code 4, and the failure names the identifier asked
// for (S5).
func TestUnitShowUnknownIsNotFound(t *testing.T) {
	seedUnitSnapshot(t, unitFixtureDocs()...)
	_, err := runUnit(t, "unit", "show", "NOEXISTE")
	if err == nil {
		t.Fatal("nil error, want not_found")
	}
	var e errs.Error
	if !errIs(err, &e) {
		t.Fatalf("error is %T (%v), want errs.Error", err, err)
	}
	if e.Type != errs.TypeNotFound {
		t.Errorf("type = %s, want not_found", e.Type)
	}
	if e.ExitCode != errs.ExitNotFound {
		t.Errorf("exit code = %d, want 4", e.ExitCode)
	}
	if !strings.Contains(e.Message, "NOEXISTE") {
		t.Errorf("message = %q, want the identifier named", e.Message)
	}
}

// TestUnitWithoutSnapshotIsDataMissing pins §6.3: without a snapshot there is
// no answer at all, data_missing with exit code 4 (S5).
func TestUnitWithoutSnapshotIsDataMissing(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	_, err := runUnit(t, "unit", "show", "E03168302")
	if err == nil {
		t.Fatal("nil error, want data_missing")
	}
	var e errs.Error
	if !errIs(err, &e) {
		t.Fatalf("error is %T (%v), want errs.Error", err, err)
	}
	if e.Type != errs.TypeDataMissing {
		t.Errorf("type = %s, want data_missing", e.Type)
	}
	if e.ExitCode != errs.ExitNotFound {
		t.Errorf("exit code = %d, want 4", e.ExitCode)
	}
	if !strings.Contains(e.Hint, "tramites data update") {
		t.Errorf("hint = %q, want the update command", e.Hint)
	}
}
