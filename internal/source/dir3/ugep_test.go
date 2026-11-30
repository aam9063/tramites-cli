package dir3

// Tests of the UGEP reader (SRC-02b, T3): the same positional discipline as
// the units reader, plus the known defect of the source — the second name
// column arrives fused with the state code in one cell — split by the
// state vocabulary, never by guessing.

import (
	"errors"
	"testing"

	excelize "github.com/xuri/excelize/v2"
)

// ugepFixtureHeader is the header of the real Listado UGEP AGE sheet, as
// recorded on row 2, columns B..H (testdata/dir3/ugep-unidad.xml):
// seven fields, one of them the fused C_DNM_UD_ORGANICAC_ID_ESTADO.
var ugepFixtureHeader = []string{
	"", "C_ID_UNIDAD", "C_DNM_UNIDAD", "C_ID_NIVEL_ADMINISTRACION",
	"C_ID_UNIDAD_RESPONSABLE", "C_DNM_UD_ORGANICAC_ID_ESTADO",
	"D_VIG_CREACION", "NIF_CIF",
}

func TestParseUGEPAgainstTheRealFixtureRow(t *testing.T) {
	// Row 3 of UGEP AGE V (GE0013742), verbatim values of the real file:
	// the fused cell "Autoridad Portuaria de AlicanteV" carries the state
	// glued to a name; C_DNM_UNIDAD (column C) carries the UGEP's own
	// denomination unchanged.
	rows := [][]string{
		{},
		ugepFixtureHeader,
		{"", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "1", "EA0001296", "Autoridad Portuaria de AlicanteV", "27/07/17", "Q0367005F"},
	}
	path := writeTempXLSX(t, "UGEP AGE V", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	got, err := book.ParseUGEP("UGEP AGE V")
	if err != nil {
		t.Fatalf("ParseUGEP: %v", err)
	}
	want := ManagementUnit{
		ID:                    "GE0013742",
		Denomination:          "U.G.E. Autoridad Portuaria de Alicante",
		AdministrationLevelID: "1",
		ResponsibleUnitID:     "EA0001296",
		StateID:               "V",
		CreationDate:          "27/07/17",
		TaxID:                 "Q0367005F",
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	// Verbatim texts (P-04): the abbreviation dots and the accents of the
	// denomination cell are untouched.
	if got[0].Denomination != "U.G.E. Autoridad Portuaria de Alicante" {
		t.Errorf("Denomination was not kept verbatim: %q", got[0].Denomination)
	}
	// The fused cell split product is exact: the state code is read, not
	// guessed, from the source's own vocabulary.
	if got[0].StateID != "V" {
		t.Errorf("StateID = %q, want %q", got[0].StateID, "V")
	}
}

func TestParseUGEPRejectsHeaderOnRowOne(t *testing.T) {
	// The listings carry the header on row 2 with row 1 empty; a header
	// advanced or content before it is a shape change (source_changed).
	rows := [][]string{
		ugepFixtureHeader,
		{"", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "1", "EA0001296", "Autoridad Portuaria de AlicanteV", "27/07/17", "Q0367005F"},
	}
	path := writeTempXLSX(t, "UGEP AGE V", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	if _, err := book.ParseUGEP("UGEP AGE V"); !errors.Is(err, ErrUnexpectedLayout) {
		t.Fatalf("ParseUGEP error = %v, want ErrUnexpectedLayout", err)
	}
}

func TestParseUGEPRejectsHeaderMismatch(t *testing.T) {
	bad := make([]string, len(ugepFixtureHeader))
	copy(bad, ugepFixtureHeader)
	bad[3] = "C_ID_NIVEL_ADMIN"
	rows := [][]string{{}, bad}
	path := writeTempXLSX(t, "UGEP AGE V", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	if _, err := book.ParseUGEP("UGEP AGE V"); !errors.Is(err, ErrUnexpectedHeader) {
		t.Fatalf("ParseUGEP error = %v, want ErrUnexpectedHeader", err)
	}
}

func TestParseUGEPKeepsRowWithAbsentTrailingCells(t *testing.T) {
	rows := [][]string{
		{},
		ugepFixtureHeader,
		{"", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "1", "EA0001296", "Autoridad Portuaria de AlicanteV"},
	}
	path := writeTempXLSX(t, "UGEP AGE V", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	got, err := book.ParseUGEP("UGEP AGE V")
	if err != nil {
		t.Fatalf("ParseUGEP: %v", err)
	}
	want := ManagementUnit{
		ID:                    "GE0013742",
		Denomination:          "U.G.E. Autoridad Portuaria de Alicante",
		AdministrationLevelID: "1",
		ResponsibleUnitID:     "EA0001296",
		StateID:               "V",
	}
	if len(got) != 1 || want != got[0] {
		t.Fatalf("got %#v, want %#v", got[0], want)
	}
}

func TestSplitFusedDenominationState(t *testing.T) {
	for _, tc := range []struct {
		fused     string
		wantName  string
		wantState string
	}{
		{fused: "Autoridad Portuaria de AlicanteV", wantName: "Autoridad Portuaria de Alicante", wantState: "V"},
		{fused: "Junta de Aguas42", wantName: "Junta de Aguas", wantState: "42"},
		{fused: "Unidad Extinta44", wantName: "Unidad Extinta", wantState: "44"},
		{fused: "Unidad Transitoria14", wantName: "Unidad Transitoria", wantState: "14"},
		{fused: "Unidad Vigente11", wantName: "Unidad Vigente", wantState: "11"},
	} {
		name, state, err := splitFusedDenominationState(tc.fused)
		if err != nil {
			t.Fatalf("splitFusedDenominationState(%q): %v", tc.fused, err)
		}
		if name != tc.wantName || state != tc.wantState {
			t.Errorf("splitFusedDenominationState(%q) = (%q, %q), want (%q, %q)",
				tc.fused, name, state, tc.wantName, tc.wantState)
		}
	}
}

func TestSplitFusedDenominationStateRejectsUnknownSuffix(t *testing.T) {
	for _, fused := range []string{
		"Autoridad Portuaria de AlicanteX", // not a state value
		"",                                 // nothing at all
		"11",                               // only a state value, no name
	} {
		_, _, err := splitFusedDenominationState(fused)
		if !errors.Is(err, ErrUnexpectedState) {
			t.Fatalf("splitFusedDenominationState(%q) error = %v, want ErrUnexpectedState", fused, err)
		}
	}
}

// buildBookBytes produces the bytes of a single-sheet XLSX container, for
// the OpenBytes path the byte-feed of the importer exercises.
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

func TestOpenBytesOpensFromFedBytes(t *testing.T) {
	// The importer receives the download bytes, not a path (SRC-02b, T6:
	// no httptest, no loopback); the container must open from what the
	// fake fetcher hands over.
	rows := [][]string{
		{},
		ugepFixtureHeader,
		{"", "GE0013742", "U.G.E. Autoridad Portuaria de Alicante", "1", "EA0001296", "Autoridad Portuaria de AlicanteV", "27/07/17", "Q0367005F"},
	}
	data := buildBookBytes(t, "UGEP AGE V", rows)
	book, err := OpenBytes(data)
	if err != nil {
		t.Fatalf("OpenBytes: %v", err)
	}
	defer book.Close()
	if len(book.SheetNames()) != 1 || book.SheetNames()[0] != "UGEP AGE V" {
		t.Fatalf("SheetNames = %v, want [UGEP AGE V]", book.SheetNames())
	}
	got, err := book.ParseUGEP("UGEP AGE V")
	if err != nil {
		t.Fatalf("ParseUGEP: %v", err)
	}
	if len(got) != 1 || got[0].ID != "GE0013742" {
		t.Fatalf("ParseUGEP = %#v, want GE0013742", got)
	}
}

func TestOpenBytesRejectsBytesThatAreNotABook(t *testing.T) {
	if _, err := OpenBytes([]byte("this is not a zip")); !errors.Is(err, ErrUnreadableBook) {
		t.Fatalf("OpenBytes error = %v, want ErrUnreadableBook", err)
	}
}
