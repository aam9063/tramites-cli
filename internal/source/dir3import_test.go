package source

// Tests of the DIR3 import (SRC-02b, T3–T6), all on bytes: the fetcher is
// a fake that hands the fixtures over, so no test touches the network,
// there is no httptest and no loopback. The store of every test is its own
// throwaway SQLite file.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/source/dir3"
	"github.com/aam9063/tramites-cli/internal/store"
	excelize "github.com/xuri/excelize/v2"
)

// The three URLs of the test catalogue, verbatim from the recorded
// distribution list.
var (
	testUnitsURL    = dir3.BaseURL + "Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741"
	testUGEPURL     = dir3.BaseURL + "Listado%20UGEP%20AGE.xlsx?idIniciativa=238&idElemento=2888"
	testServicesURL = dir3.BaseURL + "Catalogo-de-Servicios-de-Oficinas.xlsx?idIniciativa=238&idElemento=2835"
	testCatalogURL  = dir3.BaseURL + "Catalogo%20de%20Paises.xlsx?idIniciativa=238&idElemento=425"
)

// fetchStub is the fake fetcher: canned files by URL, an instant failure
// for one URL, and the record of everything it was asked for.
type fetchStub struct {
	files   map[string][]byte
	failOn  map[string]error
	fetches []string
}

func newFetchStub() *fetchStub {
	return &fetchStub{files: map[string][]byte{}, failOn: map[string]error{}}
}

func (f *fetchStub) Fetch(url string) ([]byte, error) {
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

// buildBookBytes produces the bytes of a single-sheet XLSX container the
// same way the trimmed real fixture is built: absent cells stay absent,
// exactly like the genuine DIR3 sheets.
func buildBookBytes(t *testing.T, sheet string, rows [][]string) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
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

func ugepBytes(t *testing.T) []byte {
	t.Helper()
	return buildBookBytes(t, "UGEP AGE V", [][]string{
		{},
		{"", "C_ID_UNIDAD", "C_DNM_UNIDAD", "C_ID_NIVEL_ADMINISTRACION", "C_ID_UNIDAD_RESPONSABLE", "C_DNM_UD_ORGANICAC_ID_ESTADO", "D_VIG_CREACION", "NIF_CIF"},
		{"", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "1", "EA0001296", "Autoridad Portuaria de AlicanteV", "27/07/17", "Q0367005F"},
	})
}

func servicesBytes(t *testing.T) []byte {
	t.Helper()
	// The genuine sheet shape (docs/fuentes.md#dir3, verified 2026-12-01):
	// row 1 empty, header at B2/C2, column widths at B3/C3, records from row 4.
	return buildBookBytes(t, "Catálogo Servicios Oficina", [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "A(2)", "A(50)"},
		{"", "1", "Oficina de Registro"},
		{"", "2", "Oficina de Información"},
	})
}

// testCatalogue is a three-file slice of the real catalogue (units, UGEP,
// services) plus one readerless catalog ahead of them, to prove the
// importer never fetches what it cannot parse.
func testCatalogue() []dir3.Distribution {
	return []dir3.Distribution{
		{URL: testCatalogURL, Holds: "reference catalog: countries", Reader: dir3.ReaderNone},
		{URL: testUnitsURL, Holds: "organic units of AGE", Reader: dir3.ReaderUnits},
		{URL: testServicesURL, Holds: "service codes", Reader: dir3.ReaderServices},
		{URL: testUGEPURL, Holds: "UGEP of AGE", Reader: dir3.ReaderUGEP},
	}
}

func fullFiles(t *testing.T) *fetchStub {
	t.Helper()
	f := newFetchStub()
	f.files[testCatalogURL] = []byte("(never fetched)")
	f.files[testUnitsURL] = unitsBytes(t)
	f.files[testServicesURL] = servicesBytes(t)
	f.files[testUGEPURL] = ugepBytes(t)
	return f
}

func countOf(t *testing.T, s *store.Store) int {
	t.Helper()
	n, err := s.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	return n
}

func mustGet(t *testing.T, s *store.Store, kind, id string) store.Document {
	t.Helper()
	doc, ok, err := s.Get(kind, id)
	if err != nil || !ok {
		t.Fatalf("Get(%s, %s): ok=%v err=%v", kind, id, ok, err)
	}
	return doc
}

func isSourceChanged(t *testing.T, err error) errs.Error {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("error %v (%T) is not a typed errs.Error", err, err)
	}
	if typed.Type != errs.TypeSourceChanged {
		t.Fatalf("error type = %q, want %q", typed.Type, errs.TypeSourceChanged)
	}
	if code, ok := errs.ExitCodeFor(typed.Type); !ok || code != errs.ExitSourceChanged {
		t.Fatalf("exit code for %q = %d (ok=%v), want %d", typed.Type, code, ok, errs.ExitSourceChanged)
	}
	return typed
}

func TestImportDir3EndToEnd(t *testing.T) {
	s := openStore(t)
	stub := fullFiles(t)

	// Content that predates the run: one stale DIR3 unit no listing
	// carries anymore, and one record of a foreign kind that must
	// survive untouched.
	if err := s.Put(store.Document{Kind: KindDir3Unit, ExternalID: "STALE0001", Title: "Unidad extinta"}); err != nil {
		t.Fatalf("seed stale: %v", err)
	}
	if err := s.Put(store.Document{Kind: "sia_procedure", ExternalID: "SP-1", Title: "Trámite"}); err != nil {
		t.Fatalf("seed sia: %v", err)
	}

	stats, err := importDir3(s, stub, testCatalogue())
	if err != nil {
		t.Fatalf("importDir3: %v", err)
	}

	if stats.Files != 3 {
		t.Errorf("Files = %d, want 3 (the readerless catalog is not fetched, not counted)", stats.Files)
	}
	if stats.Units != 3 {
		t.Errorf("Units = %d, want 3 (rows 3–5 of the trimmed fixture)", stats.Units)
	}
	if stats.UGEPCount != 1 {
		t.Errorf("UGEPCount = %d, want 1 (row 3 of the real UGEP row)", stats.UGEPCount)
	}
	if stats.Services != 2 {
		t.Errorf("Services = %d, want 2", stats.Services)
	}
	if stats.Deleted != 1 {
		t.Errorf("Deleted = %d, want 1 (the stale unit)", stats.Deleted)
	}

	// Every distribution was fetched once, in catalogue order, and the
	// readerless one never.
	want := []string{testUnitsURL, testServicesURL, testUGEPURL}
	if len(stub.fetches) != len(want) {
		t.Fatalf("fetched %v, want %v", stub.fetches, want)
	}
	for i := range want {
		if stub.fetches[i] != want[i] {
			t.Fatalf("fetched[%d] = %q, want %q", i, stub.fetches[i], want[i])
		}
	}

	// Units: verbatim texts and the verbatim empty cells.
	doc := mustGet(t, s, KindDir3Unit, "EA0008567")
	if doc.Title != "Presidencia del Gobierno" {
		t.Errorf("unit title = %q, want the verbatim denomination", doc.Title)
	}
	wantBody := strings.Join([]string{
		"C_ID_NIVEL_ADMON: 1",
		"C_ID_TIPO_ENT_PUBLICA: MN",
		"N_NIVEL_JERARQUICO: 1",
		"C_ID_DEP_UD_SUPERIOR: EA9999999",
		"C_DNM_UD_ORGANICA (superior): Administracion del Estado",
		"C_ID_DEP_UD_PRINCIPAL: EA0008567",
		"C_DNM_UD_ORGANICA (principal): Presidencia del Gobierno",
		"B_SW_DEP_EDP_PRINCIPAL: N",
		"C_ID_DEP_EDP_PRINCIPAL: ",
		"EDP.C_DNM_UD_ORGANICA: ",
		"C_ID_ESTADO: V",
		"D_VIG_ALTA_OFICIAL: ",
		"NIF_CIF: S2811001C",
	}, "\n")
	if doc.Body != wantBody {
		t.Errorf("unit body:\n%s\nwant:\n%s", doc.Body, wantBody)
	}
	// The accented verbatim denomination of row 4.
	if got := mustGet(t, s, KindDir3Unit, "EA0054947").Title; got != "Oficina de Asuntos Económicos y G20" {
		t.Errorf("verbatim denomination lost: %q", got)
	}

	// Services: code as the external id, name verbatim, no body.
	svc := mustGet(t, s, KindDir3Service, "1")
	if svc.Title != "Oficina de Registro" || svc.Body != "" {
		t.Errorf("service 1 = (%q, %q)", svc.Title, svc.Body)
	}

	// UGEP: denomination intact, state from the split fused cell.
	ugep := mustGet(t, s, KindDir3UGEP, "GE0013742")
	if ugep.Title != "U.G.E. Autoridad Portuaria de Alicante" {
		t.Errorf("ugep title = %q", ugep.Title)
	}
	if !strings.Contains(ugep.Body, "C_ID_ESTADO: V") {
		t.Errorf("ugep body lost the split state code:\n%s", ugep.Body)
	}
	if !strings.Contains(ugep.Body, "C_ID_UNIDAD_RESPONSABLE: EA0001296") {
		t.Errorf("ugep body lost the responsible unit:\n%s", ugep.Body)
	}

	// The stale id is gone; the foreign kind survives.
	if _, ok, _ := s.Get(KindDir3Unit, "STALE0001"); ok {
		t.Error("stale DIR3 unit survived the import")
	}
	if _, ok, _ := s.Get("sia_procedure", "SP-1"); !ok {
		t.Error("the import touched a kind it does not own")
	}
}

func TestImportDir3TwiceLandsOnTheSameContent(t *testing.T) {
	s := openStore(t)
	stub := fullFiles(t)

	if _, err := importDir3(s, stub, testCatalogue()); err != nil {
		t.Fatalf("first import: %v", err)
	}
	before := countOf(t, s)
	stats, err := importDir3(s, stub, testCatalogue())
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if stats.Deleted != 0 {
		t.Errorf("second run deleted %d documents, want 0", stats.Deleted)
	}
	if countOf(t, s) != before {
		t.Errorf("second run changed the count %d → %d", before, countOf(t, s))
	}
}

func seedCompleteRun(t *testing.T, s *store.Store, stub *fetchStub) Dir3ImportStats {
	t.Helper()
	stats, err := importDir3(s, stub, testCatalogue())
	if err != nil {
		t.Fatalf("seed import: %v", err)
	}
	return stats
}

// requireNothingChanged compares the whole DIR3 content of the store
// against the summary the successful seed run left.
func requireContentUnchanged(t *testing.T, s *store.Store, stats Dir3ImportStats) {
	t.Helper()
	before := stats.Units + stats.UGEPCount + stats.Services
	if n := countOf(t, s); n != before {
		t.Fatalf("Count = %d after the failed run, want the %d documents the successful run left", n, before)
	}
	for _, id := range []string{"EA0008567", "EA0054947", "E03168302"} {
		if _, ok, _ := s.Get(KindDir3Unit, id); !ok {
			t.Errorf("unit %s lost by the failed run", id)
		}
	}
	if _, ok, _ := s.Get(KindDir3UGEP, "GE0013742"); !ok {
		t.Error("ugep lost by the failed run")
	}
	for _, id := range []string{"1", "2"} {
		if _, ok, _ := s.Get(KindDir3Service, id); !ok {
			t.Errorf("service %s lost by the failed run", id)
		}
	}
}

func TestImportDir3BrokenFileLeavesNothingHalfWritten(t *testing.T) {
	// T6: a file that fails leaves the database with no half of a DIR3:
	// the run writes only after every file is parsed, in one
	// transaction, so the run before the failure and the state of the
	// store stay exactly what the last good run left.
	s := openStore(t)
	stub := fullFiles(t)
	seed := seedCompleteRun(t, s, stub)

	// Second run, same files except one download that fails.
	failOn := newFetchStub()
	failOn.files = stub.files
	failOn.failOn[testServicesURL] = errors.New("stub: connection dropped")
	_, err := importDir3(s, failOn, testCatalogue())
	if err == nil {
		t.Fatal("second run with a failing download must fail")
	}
	requireContentUnchanged(t, s, seed)

	// Same with a parse failure: the byte source that no longer matches
	// the recorded shape.
	broken := newFetchStub()
	broken.files = stub.files
	broken.files[testUGEPURL] = ugepBytes(t)[:20]
	_, err = importDir3(s, broken, testCatalogue())
	isSourceChanged(t, err)
	requireContentUnchanged(t, s, seed)
}

func TestImportDir3MapsEveryShapeSentinelToSourceChanged(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bytes func(*testing.T) []byte
	}{
		{"unreadable container", func(t *testing.T) []byte { return []byte("not a zip at all") }},
		{"unexpected header", func(t *testing.T) []byte {
			return buildBookBytes(t, "Unidades AGE V+T", [][]string{
				{},
				{"", "C_ID_UD_ORGANICA", "RENAMED"},
				{"", "EA0008567", "Presidencia del Gobierno"},
			})
		}},
		{"unexpected layout", func(t *testing.T) []byte {
			return buildBookBytes(t, "UGEP AGE V", [][]string{
				{"", "C_ID_UNIDAD", "C_DNM_UNIDAD", "C_ID_NIVEL_ADMINISTRACION", "C_ID_UNIDAD_RESPONSABLE", "C_DNM_UD_ORGANICAC_ID_ESTADO", "D_VIG_CREACION", "NIF_CIF"},
			})
		}},
		{"unknown state code", func(t *testing.T) []byte {
			return buildBookBytes(t, "UGEP AGE V", [][]string{
				{},
				{"", "C_ID_UNIDAD", "C_DNM_UNIDAD", "C_ID_NIVEL_ADMINISTRACION", "C_ID_UNIDAD_RESPONSABLE", "C_DNM_UD_ORGANICAC_ID_ESTADO", "D_VIG_CREACION", "NIF_CIF"},
				{"", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "1", "EA0001296", "Autoridad Portuaria de AlicanteX", "27/07/17", "Q0367005F"},
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openStore(t)
			stub := newFetchStub()
			stub.files[testUnitsURL] = tc.bytes(t)
			_, err := importDir3(s, stub, []dir3.Distribution{
				{URL: testUnitsURL, Holds: "organic units of AGE", Reader: dir3.ReaderUnits},
			})
			typed := isSourceChanged(t, err)
			if !strings.Contains(typed.Message, testUnitsURL) {
				t.Errorf("error message names neither the distribution URL: %q", typed.Message)
			}
			if n := countOf(t, s); n != 0 {
				t.Errorf("a refused file %d, want 0: the failed run wrote nothing", n)
			}
		})
	}
}

func TestImportDir3RefusesARecordWithoutAnExternalID(t *testing.T) {
	// A row without its identifying column must not be stored under an
	// invented id: the run fails and writes nothing.
	s := openStore(t)
	stub := newFetchStub()
	stub.files[testUnitsURL] = buildBookBytes(t, "Unidades AGE V+T", [][]string{
		{},
		{"", "C_ID_UD_ORGANICA", "C_DNM_UD_ORGANICA", "C_ID_NIVEL_ADMON", "C_ID_TIPO_ENT_PUBLICA", "N_NIVEL_JERARQUICO", "C_ID_DEP_UD_SUPERIOR", "C_DNM_UD_ORGANICA", "C_ID_DEP_UD_PRINCIPAL", "C_DNM_UD_ORGANICA", "B_SW_DEP_EDP_PRINCIPAL", "C_ID_DEP_EDP_PRINCIPAL", "EDP.C_DNM_UD_ORGANICA", "C_ID_ESTADO", "D_VIG_ALTA_OFICIAL", "NIF_CIF"},
		{"", "", "Presidencia del Gobierno", "1", "MN", "1", "EA9999999", "Administracion del Estado", "EA0008567", "Presidencia del Gobierno", "N", "", "", "V", "", "S2811001C"},
	})
	_, err := importDir3(s, stub, []dir3.Distribution{
		{URL: testUnitsURL, Holds: "organic units of AGE", Reader: dir3.ReaderUnits},
	})
	isSourceChanged(t, err)
	if n := countOf(t, s); n != 0 {
		t.Errorf("wrote %d documents from a recordless row, want 0", n)
	}
}

// openStore opens a throwaway SQLite database for one import test.
func openStore(t *testing.T) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tramites.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// TestImportRefusesAListingWithNoRecords: a sheet that matches the recorded
// header but carries zero rows is not a shape the source publishes. Accepting
// it would keep the previous data of that kind in the store — nothing produced
// this run, so nothing is deleted — and the run would report success while
// serving stale records.
func TestImportRefusesAListingWithNoRecords(t *testing.T) {
	st := openStore(t)
	stub := fullFiles(t)
	seed := seedCompleteRun(t, st, stub)

	empty := buildBookBytes(t, "Unidades AGE V+T", [][]string{
		{},
		{"", "C_ID_UD_ORGANICA", "C_DNM_UD_ORGANICA", "C_ID_NIVEL_ADMON", "C_ID_TIPO_ENT_PUBLICA", "N_NIVEL_JERARQUICO", "C_ID_DEP_UD_SUPERIOR", "C_DNM_UD_ORGANICA", "C_ID_DEP_UD_PRINCIPAL", "C_DNM_UD_ORGANICA", "B_SW_DEP_EDP_PRINCIPAL", "C_ID_DEP_EDP_PRINCIPAL", "EDP.C_DNM_UD_ORGANICA", "C_ID_ESTADO", "D_VIG_ALTA_OFICIAL", "NIF_CIF"},
	})
	broken := fullFiles(t)
	broken.files[testUnitsURL] = empty

	if _, err := importDir3(st, broken, testCatalogue()); err == nil {
		t.Fatal("an empty listing must be refused, not imported as a successful empty run")
	} else if typed := isSourceChanged(t, err); typed.Type != errs.TypeSourceChanged {
		t.Fatalf("error type = %q, want %q", typed.Type, errs.TypeSourceChanged)
	}
	requireContentUnchanged(t, st, seed)
}
