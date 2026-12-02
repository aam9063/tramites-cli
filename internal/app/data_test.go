package app

// The data use case tests (CMD-02a, T1). All of them run on a temporary
// data directory and a fake fetcher handing the fixture bytes over, in
// the shape internal/source's own importer tests use: no test touches
// the network, and no test ever opens the user's HOME database.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/source"
	dir3 "github.com/aam9063/tramites-cli/internal/source/dir3"
	"github.com/aam9063/tramites-cli/internal/store"
	excelize "github.com/xuri/excelize/v2"
)

// testMadrid is the Europe/Madrid location of the readable contract; the
// once-a-day gate and the ages are civil days of this zone. The embedded
// tz database of the binary (imported by internal/app) makes it
// deterministic on every platform.
var testMadrid = madridLoc()

// snapshotNow returns the fixed run instant of the tests: Monday
// 30 nov 2026, 09:41 in Madrid.
func snapshotNow() time.Time {
	return time.Date(2026, time.November, 30, 9, 41, 0, 0, testMadrid)
}

// fedFetcher is the fake fetcher: canned bytes per URL, an instant typed
// failure for one URL, and the record of everything it was asked for.
type fedFetcher struct {
	files   map[string][]byte
	failOn  map[string]error
	fetches []string
}

func (f *fedFetcher) Fetch(url string) ([]byte, error) {
	f.fetches = append(f.fetches, url)
	if err, ok := f.failOn[url]; ok {
		return nil, err
	}
	data, ok := f.files[url]
	if !ok {
		return nil, fmt.Errorf("stub: no fixture was prepared for %s", url)
	}
	return data, nil
}

// buildBookBytes is the single-sheet XLSX builder: absent cells stay
// absent, exactly like the genuine DIR3 sheets.
func buildBookBytes(t *testing.T, sheet string, rows [][]string) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	idx, err := f.NewSheet(sheet)
	if err != nil {
		t.Fatalf("NewSheet: %v", err)
	}
	f.SetActiveSheet(idx)
	if err := f.DeleteSheet("Sheet1"); err != nil {
		t.Fatalf("DeleteSheet: %v", err)
	}
	for r, cells := range rows {
		for c, v := range cells {
			if v != "" {
				name, _ := excelize.CoordinatesToCellName(c+1, r+1)
				if err := f.SetCellValue(sheet, name, v); err != nil {
					t.Fatalf("SetCellValue %s: %v", name, err)
				}
			}
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("WriteToBuffer: %v", err)
	}
	return buf.Bytes()
}

// unitsHeader is the recorded header of the unit listings, verbatim from
// the trimmed real fixture (testdata/dir3/unidades-age.xlsx); the two
// repeated C_DNM_UD_ORGANICA columns are part of the recorded shape.
var unitsHeader = []string{
	"", "C_ID_UD_ORGANICA", "C_DNM_UD_ORGANICA", "C_ID_NIVEL_ADMON",
	"C_ID_TIPO_ENT_PUBLICA", "N_NIVEL_JERARQUICO", "C_ID_DEP_UD_SUPERIOR",
	"C_DNM_UD_ORGANICA", "C_ID_DEP_UD_PRINCIPAL", "C_DNM_UD_ORGANICA",
	"B_SW_DEP_EDP_PRINCIPAL", "C_ID_DEP_EDP_PRINCIPAL", "EDP.C_DNM_UD_ORGANICA",
	"C_ID_ESTADO", "D_VIG_ALTA_OFICIAL", "NIF_CIF",
}

// unitsBytes reads the static trimmed container of a real Listado
// Unidades AGE download (testdata/dir3/README.md).
func unitsBytes(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dir3", "unidades-age.xlsx"))
	if err != nil {
		t.Fatalf("read units fixture: %v", err)
	}
	return data
}

// synthUnitsBook builds one unit listing with a single fresh unit, so
// every listing of the catalogue carries its own ids and the store
// totals equal the run report.
func synthUnitsBook(t *testing.T, id string) []byte {
	t.Helper()
	row := make([]string, len(unitsHeader))
	row[0] = ""
	row[1] = id
	row[2] = "Unidad sintetica " + id
	row[3], row[4], row[5], row[6], row[7] = "1", "MN", "1", "EA0008567", "Administracion del Estado"
	row[8], row[9], row[10], row[11], row[12] = id, "Unidad sintetica "+id, "N", "", ""
	row[13], row[14], row[15] = "V", "01/12/24", "S1234567A"
	return buildBookBytes(t, "Unidades SINTETICA", [][]string{{}, unitsHeader, row})
}

// synthUGEPBook builds one UGEP listing with a single fresh UGEP, in the
// recorded layout with the fused denomination+state cell.
func synthUGEPBook(t *testing.T, id string) []byte {
	t.Helper()
	return buildBookBytes(t, "UGEP SINTETICA", [][]string{
		{},
		{"", "C_ID_UNIDAD", "C_DNM_UNIDAD", "C_ID_NIVEL_ADMINISTRACION", "C_ID_UNIDAD_RESPONSABLE", "C_DNM_UD_ORGANICAC_ID_ESTADO", "D_VIG_CREACION", "NIF_CIF"},
		{"", id, "U.G.E. Sintetica " + id, "1", "EA0008567", "Administracion del EstadoV", "01/12/24", "Q0000000A"},
	})
}

// servicesBook builds the service-code catalog with its recorded shape
// (docs/fuentes.md#dir3, verified 2026-12-01; the same shape the importer's
// own tests serve): row 1 empty, header at B2/C2, column widths at B3/C3,
// records from row 4.
func servicesBook(t *testing.T) []byte {
	t.Helper()
	return buildBookBytes(t, "Catálogo Servicios Oficina", [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "A(2)", "A(50)"},
		{"", "1", "Oficina de Registro"},
		{"", "2", "Oficina de Información"},
	})
}

// dir3Feed builds the bytes of the full recorded catalogue: the real
// trimmed units fixture for the AGE listing, and one fresh synthetic
// record for every other listing, so the importer's report and the
// store's totals agree. The six readerless reference catalogs get no
// fixture: the importer never fetches what it cannot parse.
func dir3Feed(t *testing.T) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	units, ugeps := 0, 0
	for _, d := range dir3.Catalogue() {
		switch {
		case d.Reader == dir3.ReaderUnits && units == 0:
			files[d.URL] = unitsBytes(t)
			units++
		case d.Reader == dir3.ReaderUnits:
			files[d.URL] = synthUnitsBook(t, fmt.Sprintf("EA9SYNT%03d", units))
			units++
		case d.Reader == dir3.ReaderUGEP && ugeps == 0:
			files[d.URL] = synthUGEPBook(t, "GE0000001")
			ugeps++
		case d.Reader == dir3.ReaderUGEP:
			files[d.URL] = synthUGEPBook(t, fmt.Sprintf("GE9SYNT%03d", ugeps))
			ugeps++
		case d.Reader == dir3.ReaderServices:
			files[d.URL] = servicesBook(t)
		}
	}
	return files
}

func fedOK(t *testing.T) *fedFetcher {
	t.Helper()
	return &fedFetcher{files: dir3Feed(t)}
}

func fedFailing(t *testing.T) *fedFetcher {
	t.Helper()
	f := &fedFetcher{files: dir3Feed(t), failOn: map[string]error{}}
	// One readable listing refuses: the §2.5 rate limit.
	for _, d := range dir3.Catalogue() {
		if d.Reader == dir3.ReaderUGEP {
			f.failOn[d.URL] = errs.RateLimited("too many requests", "come back later")
			break
		}
	}
	return f
}

// stampOf reads the snapshot stamp the way the use case does: from the row the
// import transaction wrote (REF-03).
func stampOf(t *testing.T, dir string) (store.Snapshot, bool) {
	t.Helper()
	st := storeAt(t, dir)
	rec, ok, err := st.Snapshot()
	if err != nil {
		t.Fatalf("read stamp: %v", err)
	}
	return rec, ok
}

// writeStampRow stamps a snapshot directly (the few tests that build one
// without the importer).
func writeStampRow(t *testing.T, dir string, at time.Time, files, deleted, declared int) {
	t.Helper()
	st := storeAt(t, dir)
	if err := st.Update(func(w store.Writable) error {
		return w.PutSnapshot(store.Snapshot{
			UpdatedAt:        at.In(testMadrid).Format(time.RFC3339),
			Files:            files,
			Deleted:          deleted,
			DeclaredUnparsed: declared,
		})
	}); err != nil {
		t.Fatalf("write stamp: %v", err)
	}
}

// writeLegacySidecar writes the stamp file the binary used before REF-03, so the
// upgrade path can be exercised: it is read once and never written again.
func writeLegacySidecar(t *testing.T, dir string, at time.Time, files, deleted, declared int) {
	t.Helper()
	raw, err := json.Marshal(snapshotRecord{
		UpdatedAt:        at.In(testMadrid).Format(time.RFC3339),
		Files:            files,
		Deleted:          deleted,
		DeclaredUnparsed: declared,
	})
	if err != nil {
		t.Fatalf("marshal legacy sidecar: %v", err)
	}
	if err := os.WriteFile(SnapshotSidecarPath(dir), raw, 0o600); err != nil {
		t.Fatalf("write legacy sidecar: %v", err)
	}
}

func storeAt(t *testing.T, dir string) *store.Store {
	t.Helper()
	s, err := store.Open(filepath.Join(dir, "tramites.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

var heldKinds = []string{source.KindDir3Unit, source.KindDir3UGEP, source.KindDir3Service}

// storeHeldCounts returns the live per-kind record totals of the store.
func storeHeldCounts(t *testing.T, s *store.Store) (units, ugeps, services int) {
	t.Helper()
	for _, kind := range heldKinds {
		ids, err := s.ExternalIDs(kind)
		if err != nil {
			t.Fatalf("ExternalIDs(%s): %v", kind, err)
		}
		switch kind {
		case source.KindDir3Unit:
			units = len(ids)
		case source.KindDir3UGEP:
			ugeps = len(ids)
		case source.KindDir3Service:
			services = len(ids)
		}
	}
	return units, ugeps, services
}

func assertTyped(t *testing.T, err error, errType string, exit int) errs.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %s failure, got nil", errType)
	}
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("error %v is not a typed errs.Error", err)
	}
	if typed.Type != errType {
		t.Fatalf("error type = %q, want %q", typed.Type, errType)
	}
	if code, ok := errs.ExitCodeFor(typed.Type); !ok || code != exit {
		t.Fatalf("exit code for %q = %d (ok=%v), want %d", typed.Type, code, ok, exit)
	}
	return typed
}

func findWarning(res DataResult, code string) (model.Warning, bool) {
	for _, w := range res.Warnings {
		if w.Code == code {
			return w, true
		}
	}
	return model.Warning{}, false
}

// TestUpdateImportsAndReportsTheRun: one real run over the recorded
// catalogue through the fake fetcher — the report, the sidecar stamp,
// the live counts and the provenance source.
func TestUpdateImportsAndReportsTheRun(t *testing.T) {
	dir := t.TempDir()
	backend := storeAt(t, dir)
	defer func() { _ = backend.Close() }()

	res, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)})
	if err != nil {
		t.Fatalf("DataUpdate: %v", err)
	}

	// The run report: 11 listings read, 6 declared without a reader,
	// nothing stale, the counts of every record family.
	if res.Files != 11 || res.DeclaredUnparsed != 6 || res.Deleted != 0 {
		t.Errorf("run report files=%d declared=%d deleted=%d", res.Files, res.DeclaredUnparsed, res.DeclaredUnparsed)
	}
	if units, ugeps, services := storeHeldCounts(t, backend); units != 7 || ugeps != 5 || services != 2 {
		t.Errorf("store holds %d units, %d UGEP, %d services, want 7/5/2", units, ugeps, services)
	}
	if res.Units != 7 || res.UGEPs != 5 || res.Services != 2 {
		t.Errorf("result live counts = %d/%d/%d, want 7/5/2", res.Units, res.UGEPs, res.Services)
	}
	if res.AgeDays != 0 {
		t.Errorf("AgeDays = %d, want 0 the same day", res.AgeDays)
	}
	if want := snapshotNow(); !res.Stamp.Equal(want) {
		t.Errorf("Stamp = %v, want the run instant %v", res.Stamp, want)
	}

	// The stamp lives in the database, in the same transaction as the records it
	// describes, and the legacy file is not written at all (REF-03).
	rec, ok := stampOf(t, dir)
	if !ok {
		t.Fatal("the run left no stamp row in the database")
	}
	if !strings.Contains(rec.UpdatedAt, "2026-11-30T09:41:00") {
		t.Errorf("stamp row carries %q, want the run instant", rec.UpdatedAt)
	}
	if rec.Files != 11 || rec.DeclaredUnparsed != 6 || rec.Deleted != 0 {
		t.Errorf("stamp row files=%d declared=%d deleted=%d, want 11/6/0", rec.Files, rec.DeclaredUnparsed, rec.Deleted)
	}
	if _, statErr := os.Stat(SnapshotSidecarPath(dir)); statErr == nil {
		t.Error("the update still wrote the legacy sidecar file")
	}

	// The provenance: one source, the DIR3 record with the citation the
	// PAe demands (docs/fuentes.md#dir3).
	if len(res.Sources) != 1 {
		t.Fatalf("Sources = %d entries, want the DIR3 record", len(res.Sources))
	}
	src := res.Sources[0]
	if !strings.Contains(src.Name, "DIR3") {
		t.Errorf("source name = %q, want the DIR3 record name", src.Name)
	}
	if src.URL == "" || !strings.Contains(src.Citation, "Agencia Estatal de Administración Digital") {
		t.Errorf("source URL=%q citation=%q miss the URL and the PAe citation", src.URL, src.Citation)
	}
	if src.RetrievedAt == "" {
		t.Errorf("source must carry the snapshot instant as retrieved_at")
	}

	// The envelope: the payload sits at the top level, and meta carries
	// the snapshot day.
	env := res.Envelope()
	if env.DataPayload == nil {
		t.Fatalf("envelope carries no data payload")
	}
	if env.Meta.DataAsOf != "2026-11-30" {
		t.Errorf("meta.data_as_of = %q, want the snapshot day", env.Meta.DataAsOf)
	}
}

// TestUpdateGuardsOnceADay: a second update on the same civil day is a
// no-op until --force, measured in Madrid civil dates.
func TestUpdateGuardsOnceADay(t *testing.T) {
	dir := t.TempDir()
	backend := storeAt(t, dir)
	defer func() { _ = backend.Close() }()

	first, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)})
	if err != nil {
		t.Fatalf("first update: %v", err)
	}

	// Same civil day, no --force: nothing is fetched.
	second := &fedFetcher{files: dir3Feed(t)}
	got, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: second})
	if err != nil {
		t.Fatalf("same-day update: %v", err)
	}
	if len(second.fetches) != 0 {
		t.Errorf("same-day update fetched %d files; the once-a-day guard must fetch nothing", len(second.fetches))
	}
	if w, ok := findWarning(got, "updated_today"); !ok {
		t.Errorf("same-day update must warn updated_today, got warnings %v", got.Warnings)
	} else if w.Hint == "" {
		t.Error("the updated_today warning must hint --force")
	}
	if got.Stamp != first.Stamp {
		t.Errorf("same day: Stamp = %v, want the original snapshot stamp %v", got.Stamp, first.Stamp)
	}

	// Still --force on the same day: the download happens again.
	forced := &fedFetcher{files: dir3Feed(t)}
	got, err = DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: forced, Force: true})
	if err != nil {
		t.Fatalf("--force update: %v", err)
	}
	if len(forced.fetches) != 11 {
		t.Errorf("--force fetched %d files, want the 11 recorded listings", len(forced.fetches))
	}
	if _, ok := findWarning(got, "updated_today"); ok {
		t.Error("--force must not warn updated_today")
	}
	if got.Force == nil || !*got.Force {
		t.Errorf("--force must echo force=true in the result")
	}

	// A later civil day is allowed again without --force.
	nextDay := &fedFetcher{files: dir3Feed(t)}
	if _, err = DataUpdate(DataUpdateInput{
		Now:     snapshotNow().AddDate(0, 0, 1).Add(2 * time.Hour), // 01 dic 2026
		DataDir: dir, Fetch: nextDay,
	}); err != nil {
		t.Fatalf("next-day update: %v", err)
	}
	if len(nextDay.fetches) == 0 {
		t.Error("an update on a later civil day must not be stopped by the once-a-day guard")
	}
}

// TestUpdateFailureLeavesTheSnapshotUntouched: a source refusal cancels
// the run; the previous snapshot and its stamp survive whole.
func TestUpdateFailureLeavesTheSnapshotUntouched(t *testing.T) {
	dir := t.TempDir()
	backend := storeAt(t, dir)
	defer func() { _ = backend.Close() }()

	if _, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)}); err != nil {
		t.Fatalf("first update: %v", err)
	}
	before, ok := stampOf(t, dir)
	if !ok {
		t.Fatal("the first run left no stamp row")
	}

	_, err := DataUpdate(DataUpdateInput{Now: snapshotNow().Add(time.Hour), DataDir: dir, Fetch: fedFailing(t), Force: true})
	typed := assertTyped(t, err, errs.TypeRateLimited, errs.ExitUpstream)

	if !strings.Contains(typed.Message, "too many requests") {
		t.Errorf("failure message lost the cause: %q", typed.Message)
	}
	if after, ok := stampOf(t, dir); !ok || after != before {
		t.Errorf("stamp changed after a failed run: %+v (was %+v)", after, before)
	}
	if n, err2 := backend.Count(); err2 != nil || n != 14 {
		if err2 != nil {
			t.Fatalf("Count: %v", err2)
		}
		t.Errorf("store holds %d records after the failed run, want the untouched 14", n)
	}
}

// TestStatusWithoutSnapshotIsDataMissing: with no database and no stamp
// — or with only one of them — the status is a data_missing failure,
// whose hint names the update command (§6.3).
func TestStatusWithoutSnapshotIsDataMissing(t *testing.T) {
	dir := t.TempDir()
	_, err := DataStatus(DataStatusInput{Now: snapshotNow(), DataDir: dir})
	typed := assertTyped(t, err, errs.TypeDataMissing, errs.ExitNotFound)
	if typed.Hint == "" || !strings.Contains(typed.Hint, "tramites data update") {
		t.Errorf("data_missing hint must name the update command: %q", typed.Hint)
	}

	// A legacy stamp file without its database is still no snapshot: no half
	// snapshot is ever reported.
	if err := os.WriteFile(SnapshotSidecarPath(dir), []byte(
		`{"updated_at":"2026-11-30T09:41:00+01:00","files":11,"deleted":0,"declared_unparsed":6}`),
		0o600); err != nil {
		t.Fatalf("write sidecar: %v", err)
	}
	_, err = DataStatus(DataStatusInput{Now: snapshotNow(), DataDir: dir})
	assertTyped(t, err, errs.TypeDataMissing, errs.ExitNotFound)
}

// TestStatusReportsAgeAndStaleWarning: the status reads the snapshot
// stamp and the live counts, and warns (P-06) once the snapshot is
// older than 31 civil days — warned, never blocked.
func TestStatusReportsAgeAndStaleWarning(t *testing.T) {
	dir := t.TempDir()
	if _, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)}); err != nil {
		t.Fatalf("update: %v", err)
	}

	// 31 days old: inside the window, no warning.
	res, err := DataStatus(DataStatusInput{
		Now:     snapshotNow().AddDate(0, 0, 31),
		DataDir: dir,
	})
	if err != nil {
		t.Fatalf("status at 31 days: %v", err)
	}
	if res.AgeDays != 31 {
		t.Errorf("AgeDays = %d, want 31", res.AgeDays)
	}
	if _, ok := findWarning(res, "stale_snapshot"); ok {
		t.Error("a 31-day-old snapshot must not yet warn stale_snapshot")
	}
	if res.Units != 7 || res.UGEPs != 5 || res.Services != 2 {
		t.Errorf("status live counts = %d/%d/%d, want the snapshot's 7/5/2", res.Units, res.UGEPs, res.Services)
	}
	if res.Files != 11 || res.DeclaredUnparsed != 6 {
		t.Errorf("status run report = files %d declared %d, want 11/6", res.Files, res.DeclaredUnparsed)
	}

	// 32 days old: the warning appears, and the answer still succeeds.
	res, err = DataStatus(DataStatusInput{
		Now:     snapshotNow().AddDate(0, 0, 32),
		DataDir: dir,
	})
	if err != nil {
		t.Fatalf("status at 32 days: %v", err)
	}
	w, ok := findWarning(res, "stale_snapshot")
	if !ok {
		t.Fatalf("a 32-day-old snapshot must warn stale_snapshot, got %v", res.Warnings)
	}
	if !strings.Contains(w.Message, "31") {
		t.Errorf("stale message must name the 31-day rule: %q", w.Message)
	}
	if w.Hint == "" || !strings.Contains(w.Hint, "tramites data update") {
		t.Errorf("stale hint must name the update command: %q", w.Hint)
	}
	if (res.Envelope()).DataPayload == nil || (res.Envelope()).DataPayload.AgeDays != 32 {
		t.Errorf("the envelope payload must carry age_days 32")
	}
}

// TestStatusReadsAnEmptySnapshot: an empty snapshot is still a
// snapshot: its stamp travels and its counts are zero.
func TestStatusReadsAnEmptySnapshot(t *testing.T) {
	dir := t.TempDir()

	// The real world never writes one this way (the importer writes with
	// the import); the test pins that an empty database + stamp reads as
	// counts 0, never as a data_missing lie.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	backend := storeAt(t, dir)
	defer func() { _ = backend.Close() }()
	writeStampRow(t, dir, snapshotNow(), 11, 0, 6)

	res, err := DataStatus(DataStatusInput{Now: snapshotNow(), DataDir: dir})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if res.Units != 0 || res.UGEPs != 0 || res.Services != 0 {
		t.Errorf("empty database counts = %d/%d/%d, want 0/0/0", res.Units, res.UGEPs, res.Services)
	}
	if res.AgeDays != 0 {
		t.Errorf("AgeDays = %d, want 0", res.AgeDays)
	}
}

// TestUpdateRefetchesWhenTheDatabaseIsGone: a stamp without a database is not
// a snapshot. Trusting it would create an empty database and report it as
// today's download — eleven files, zero units — with no way back until
// tomorrow. The gate must only count when the record's other half is there.
func TestUpdateRefetchesWhenTheDatabaseIsGone(t *testing.T) {
	dir := t.TempDir()
	first, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)})
	if err != nil {
		t.Fatalf("first update: %v", err)
	}
	if err := os.Remove(DatabasePath(dir)); err != nil {
		t.Fatalf("remove db: %v", err)
	}

	fetcher := &fedFetcher{files: dir3Feed(t)}
	got, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fetcher})
	if err != nil {
		t.Fatalf("update after the database vanished: %v", err)
	}
	if len(fetcher.fetches) == 0 {
		t.Error("a stamp without a database must not satisfy the once-a-day gate: nothing was fetched")
	}
	if got.Units == 0 {
		t.Error("the run reported zero units: it served an empty snapshot as today's download")
	}
	if got.Stamp.Equal(first.Stamp) && got.Units == 0 {
		t.Error("the stale stamp was kept next to an empty database")
	}
}

// TestStatusWithAnUnreadableStampSaysSo: the database is there and the stamp is
// not readable; saying "nothing has been downloaded" would be a lie.
func TestStatusWithAnUnreadableStampSaysSo(t *testing.T) {
	dir := t.TempDir()
	if _, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)}); err != nil {
		t.Fatalf("seed update: %v", err)
	}
	// A row whose instant cannot be parsed is the unreadable stamp of this
	// schema: the date is unknown and the command says so instead of guessing.
	st := storeAt(t, dir)
	if err := st.Update(func(w store.Writable) error {
		return w.PutSnapshot(store.Snapshot{UpdatedAt: "not-a-date", Files: 11})
	}); err != nil {
		t.Fatalf("corrupt stamp: %v", err)
	}
	_, err := DataStatus(DataStatusInput{Now: snapshotNow(), DataDir: dir})
	var typed errs.Error
	if !errors.As(err, &typed) || typed.Type != errs.TypeDataMissing {
		t.Fatalf("error = %v, want data_missing", err)
	}
	if strings.Contains(typed.Message, "nothing has been downloaded") {
		t.Errorf("the message claims nothing was downloaded while a database exists: %q", typed.Message)
	}
}

// TestStatusClampsAFutureStamp: a stamp later than now means the clock moved.
// The age is zero and the user is told, instead of a negative age the schema
// forbids and a sentence nobody can read.
func TestStatusClampsAFutureStamp(t *testing.T) {
	dir := t.TempDir()
	if _, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)}); err != nil {
		t.Fatalf("seed update: %v", err)
	}
	got, err := DataStatus(DataStatusInput{
		Now:     snapshotNow().AddDate(0, 0, -5), // five days BEFORE the stamp
		DataDir: dir,
	})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if got.AgeDays != 0 {
		t.Errorf("AgeDays = %d, want 0 for a future stamp", got.AgeDays)
	}
	if _, ok := findWarning(got, "future_stamp"); !ok {
		t.Errorf("a future stamp must warn, got %v", got.Warnings)
	}
}

// TestStatusReadsTheStampOfAnUpgradedDatabase is the upgrade path REF-03 must
// not break: a database written by the previous binary keeps its stamp in the
// legacy file and has no row, so data status still answers with that date; the
// first update moves the stamp into the database and retires the file.
func TestStatusReadsTheStampOfAnUpgradedDatabase(t *testing.T) {
	dir := t.TempDir()
	backend := storeAt(t, dir)
	defer func() { _ = backend.Close() }()
	writeLegacySidecar(t, dir, snapshotNow(), 11, 0, 6)

	res, err := DataStatus(DataStatusInput{Now: snapshotNow(), DataDir: dir})
	if err != nil {
		t.Fatalf("status on an upgraded database: %v", err)
	}
	if res.Files != 11 || res.DeclaredUnparsed != 6 {
		t.Errorf("legacy stamp files=%d declared=%d, want 11/6", res.Files, res.DeclaredUnparsed)
	}

	if _, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t), Force: true}); err != nil {
		t.Fatalf("update after the upgrade: %v", err)
	}
	if _, ok := stampOf(t, dir); !ok {
		t.Error("the update left no stamp row in the database")
	}
	if _, err := os.Stat(SnapshotSidecarPath(dir)); err == nil {
		t.Error("the legacy sidecar survived the update")
	}
}

// TestStatusDoesNotWriteTheDatabase pins the rule that made the legacy stamp
// read-only: the status command answers, it never leaves anything behind. A
// database already at the current schema is not touched at all.
func TestStatusDoesNotWriteTheDatabase(t *testing.T) {
	dir := t.TempDir()
	if _, err := DataUpdate(DataUpdateInput{Now: snapshotNow(), DataDir: dir, Fetch: fedOK(t)}); err != nil {
		t.Fatalf("seed update: %v", err)
	}

	path := DatabasePath(dir)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read database before: %v", err)
	}
	if _, err := DataStatus(DataStatusInput{Now: snapshotNow(), DataDir: dir}); err != nil {
		t.Fatalf("status: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read database after: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("data status changed the database: %d bytes before, %d after", len(before), len(after))
	}
}
