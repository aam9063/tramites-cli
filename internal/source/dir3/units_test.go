package dir3

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	excelize "github.com/xuri/excelize/v2"
)

// fixturePath locates the static fixtures from the package directory; tests
// never touch the network and never regenerate the fixtures.
func fixturePath(name string) string {
	return filepath.Join("..", "..", "..", "testdata", "dir3", name)
}

// Header as read on row 2 of the real Listado Unidades AGE sheet: 15 field
// name cells at columns B..P, the empty A column in front, and three cells
// named C_DNM_UD_ORGANICA (positions embracing the superior and root units).
var unitsFixtureHeader = []string{
	"", "C_ID_UD_ORGANICA", "C_DNM_UD_ORGANICA", "C_ID_NIVEL_ADMON",
	"C_ID_TIPO_ENT_PUBLICA", "N_NIVEL_JERARQUICO", "C_ID_DEP_UD_SUPERIOR",
	"C_DNM_UD_ORGANICA", "C_ID_DEP_UD_PRINCIPAL", "C_DNM_UD_ORGANICA",
	"B_SW_DEP_EDP_PRINCIPAL", "C_ID_DEP_EDP_PRINCIPAL", "EDP.C_DNM_UD_ORGANICA",
	"C_ID_ESTADO", "D_VIG_ALTA_OFICIAL", "NIF_CIF",
}

func TestParseUnitsAgainstRealTrimmedFixture(t *testing.T) {
	book, err := Open(fixturePath("unidades-age.xlsx"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	rows, err := book.ParseUnits("Unidades AGE V+T")
	if err != nil {
		t.Fatalf("ParseUnits: %v", err)
	}

	// The genuine rows trimmed in the fixture (rows 3 to 5 of the sheet).
	want := []OrganicUnit{
		{
			ID:                    "EA0008567",
			Denomination:          "Presidencia del Gobierno",
			AdministrationLevelID: "1",
			EntityTypeID:          "MN",
			HierarchicalLevel:     "1",
			SuperiorUnitID:        "EA9999999",
			SuperiorUnitName:      "Administracion del Estado",
			PrincipalUnitID:       "EA0008567",
			PrincipalUnitName:     "Presidencia del Gobierno",
			EDPFlag:               "N",
			EDPUnitID:             "",
			EDPUnitName:           "",
			StateID:               "V",
			OfficialCreationDate:  "",
			TaxID:                 "S2811001C",
		},
		{
			ID:                    "EA0054947",
			Denomination:          "Oficina de Asuntos Económicos y G20",
			AdministrationLevelID: "1",
			EntityTypeID:          "MN",
			HierarchicalLevel:     "2",
			SuperiorUnitID:        "EA0008567",
			SuperiorUnitName:      "Presidencia del Gobierno",
			PrincipalUnitID:       "EA0008567",
			PrincipalUnitName:     "Presidencia del Gobierno",
			EDPFlag:               "N",
			StateID:               "V",
			OfficialCreationDate:  "27/11/23",
			TaxID:                 "S2811001C",
		},
		{
			ID:                    "E03168302",
			Denomination:          "Gabinete del Presidente del Gobierno",
			AdministrationLevelID: "1",
			EntityTypeID:          "MN",
			HierarchicalLevel:     "2",
			SuperiorUnitID:        "EA0008567",
			SuperiorUnitName:      "Presidencia del Gobierno",
			PrincipalUnitID:       "EA0008567",
			PrincipalUnitName:     "Presidencia del Gobierno",
			EDPFlag:               "N",
			StateID:               "V",
			OfficialCreationDate:  "15/01/12",
			TaxID:                 "S2811001C",
		},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d units, want %d", len(rows), len(want))
	}
	for i, w := range want {
		if rows[i] != w {
			t.Errorf("row %d:\n got %v\nwant %v", i+3, rows[i], w)
		}
	}

	// The repeated column name: three C_DNM_UD_ORGANICA columns are distinct
	// fields and must be read by position. Row 3 makes it observable: the
	// superior unit (column H) differs from the unit itself (column C).
	if rows[0].Denomination == rows[0].SuperiorUnitName {
		t.Errorf("repeated column collapsed by name: Denomination = SuperiorUnitName = %q", rows[0].Denomination)
	}
	if rows[0].SuperiorUnitName != "Administracion del Estado" {
		t.Errorf("SuperiorUnitName = %q, want the column-H text %q", rows[0].SuperiorUnitName, "Administracion del Estado")
	}
	// Empty cells stay empty: row 3 has no official creation date and no EDP
	// unit, while the last column (NIF_CIF) is present.
	if rows[0].OfficialCreationDate != "" || rows[0].EDPUnitID != "" || rows[0].EDPUnitName != "" {
		t.Errorf("empty cells were not empty: %#v", rows[0])
	}
	if rows[0].StateID != "V" {
		t.Errorf("StateID = %q, want %q", rows[0].StateID, "V")
	}
	// Verbatim text (P-04): accents, spacing and date wording untouched.
	if rows[1].Denomination != "Oficina de Asuntos Económicos y G20" {
		t.Errorf("Denomination was not kept verbatim: %q", rows[1].Denomination)
	}
}

func TestParseUnitsRejectsHeaderOnRowOne(t *testing.T) {
	// The same shape with the header advanced one row: the space of level
	// listings carries the header on row 2 and row 1 empty (source_changed if
	// that ever moves).
	rows := [][]string{
		unitsFixtureHeader,
		{"", "EA0008567", "Presidencia del Gobierno", "1", "MN", "1", "EA9999999", "Administracion del Estado", "EA0008567", "Presidencia del Gobierno", "N", "", "", "V", "", "S2811001C"},
	}
	path := writeTempXLSX(t, "Unidades AGE V+T", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	_, err = book.ParseUnits("Unidades AGE V+T")
	if !errors.Is(err, ErrUnexpectedLayout) {
		t.Fatalf("ParseUnits error = %v, want ErrUnexpectedLayout", err)
	}
}

func TestParseUnitsRejectsHeaderMismatch(t *testing.T) {
	// Header on the right row (2) with one positional name wrong: a header
	// check by position catches it; a parser reading by name could not.
	bad := make([]string, len(unitsFixtureHeader))
	copy(bad, unitsFixtureHeader)
	bad[7] = "C_DNM_UD_ORGANICA_DEL_SUPERIOR"
	rows := [][]string{{}, bad}
	path := writeTempXLSX(t, "Unidades AGE V+T", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	_, err = book.ParseUnits("Unidades AGE V+T")
	if !errors.Is(err, ErrUnexpectedHeader) {
		t.Fatalf("ParseUnits error = %v, want ErrUnexpectedHeader", err)
	}
}

func TestParseUnitsMissingHeaderRow(t *testing.T) {
	// Truncated sheet: no row 2 at all.
	rows := [][]string{{}}
	path := writeTempXLSX(t, "Unidades AGE V+T", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	_, err = book.ParseUnits("Unidades AGE V+T")
	if !errors.Is(err, ErrUnexpectedHeader) {
		t.Fatalf("ParseUnits error = %v, want ErrUnexpectedHeader", err)
	}
}

func TestParseUnitsIgnoresBlankSeparatorRows(t *testing.T) {
	// A data listing may carry blank separator rows between records; a blank
	// row is not a unit and must not produce one.
	rows := [][]string{
		{},
		unitsFixtureHeader,
		{"", "EA0008567", "Presidencia del Gobierno", "1", "MN", "1", "EA9999999", "Administracion del Estado", "EA0008567", "Presidencia del Gobierno", "N", "", "", "V", "", "S2811001C"},
		{},
		{"", "E03170702", "Secretaria y Oficina del Presidente del Gobierno", "1", "MN", "2", "EA0008567", "Presidencia del Gobierno", "EA0008567", "Presidencia del Gobierno", "N", "", "", "V", "15/01/12", "S2811001C"},
	}
	path := writeTempXLSX(t, "Unidades AGE V+T", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	got, err := book.ParseUnits("Unidades AGE V+T")
	if err != nil {
		t.Fatalf("ParseUnits: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d units, want 2", len(got))
	}
	if got[0].ID != "EA0008567" || got[1].ID != "E03170702" {
		t.Errorf("units: %v", got)
	}
}

func TestParseUnitsKeepsRowWithAbsentTrailingCells(t *testing.T) {
	// A data row whose trailing cells are absent in XML: absent cells are the
	// empty string, and the remaining positional fields stay correct.
	rows := [][]string{
		{},
		unitsFixtureHeader,
		{"", "EA0008567", "Presidencia del Gobierno"},
	}
	path := writeTempXLSX(t, "Unidades AGE V+T", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	got, err := book.ParseUnits("Unidades AGE V+T")
	if err != nil {
		t.Fatalf("ParseUnits: %v", err)
	}
	want := OrganicUnit{ID: "EA0008567", Denomination: "Presidencia del Gobierno"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

// writeTempXLSX builds a single-sheet XLSX container in a temporary directory;
// empty cells are left absent in the XML, exactly as they appear in the
// genuine DIR3 files. Used for negative and shape cases the one static
// trimmed fixture cannot carry.
func writeTempXLSX(t *testing.T, sheet string, rows [][]string) string {
	t.Helper()
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	if err := f.DeleteSheet("Sheet1"); err != nil {
		t.Fatalf("DeleteSheet: %v", err)
	}
	idx, err := f.NewSheet(sheet)
	if err != nil {
		t.Fatalf("NewSheet: %v", err)
	}
	f.SetActiveSheet(idx)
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
	path := filepath.Join(t.TempDir(), "book.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
	return path
}

// TestParseUnitsRejectsAGainedColumn: a file that gains a field is as much a
// shape change as one that loses or renames it. Reading positionally would
// take the 15 known fields and drop the new one without a word, which is the
// silent drift this package exists to refuse.
func TestParseUnitsRejectsAGainedColumn(t *testing.T) {
	for _, tc := range []struct {
		name   string
		header []string
		row    []string
	}{
		{
			name:   "extra column on the right",
			header: append(append([]string{}, unitsFixtureHeader...), "EXTRA_Q"),
			row:    []string{"", "EA0008567", "Presidencia del Gobierno", "1", "MN", "1", "EA9999999", "Administracion del Estado", "EA0008567", "Presidencia del Gobierno", "N", "", "", "V", "", "S2811001C", "LEAKED"},
		},
		{
			name:   "content in the leading column",
			header: []string{"SHIFTED", "C_ID_UD_ORGANICA", "C_DNM_UD_ORGANICA", "C_ID_NIVEL_ADMON", "C_ID_TIPO_ENT_PUBLICA", "N_NIVEL_JERARQUICO", "C_ID_DEP_UD_SUPERIOR", "C_DNM_UD_ORGANICA", "C_ID_DEP_UD_PRINCIPAL", "C_DNM_UD_ORGANICA", "B_SW_DEP_EDP_PRINCIPAL", "C_ID_DEP_EDP_PRINCIPAL", "EDP.C_DNM_UD_ORGANICA", "C_ID_ESTADO", "D_VIG_ALTA_OFICIAL", "NIF_CIF"},
			row:    []string{"LEAKED", "EA0008567", "Presidencia del Gobierno", "1", "MN", "1", "EA9999999", "Administracion del Estado", "EA0008567", "Presidencia del Gobierno", "N", "", "", "V", "", "S2811001C"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := [][]string{{}, tc.header, tc.row}
			path := writeTempXLSX(t, "Unidades AGE V+T", rows)
			book, err := Open(path)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			defer book.Close()

			if _, err := book.ParseUnits("Unidades AGE V+T"); !errors.Is(err, ErrUnexpectedHeader) {
				t.Fatalf("ParseUnits error = %v, want ErrUnexpectedHeader", err)
			}
		})
	}
}

// TestOpenWrapsUnreadableFiles: a file that is not a spreadsheet must be
// classifiable without string-matching a third-party error.
func TestOpenWrapsUnreadableFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a-book.xlsx")
	if err := os.WriteFile(path, []byte("this is not a zip"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := Open(path); !errors.Is(err, ErrUnreadableBook) {
		t.Fatalf("Open error = %v, want ErrUnreadableBook", err)
	}
}
