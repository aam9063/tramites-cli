package dir3

import (
	"errors"
	"strings"
	"testing"
)

// The genuine Catalogo-de-Servicios-de-Oficinas.xlsx shape, measured on the
// file bytes on 2026-12-01 (docs/fuentes.md#dir3; testdata/dir3/
// oficina-servicios.xml): row 1 empty, header "Cod."/"Servicio" on row 2 at
// columns B-C, the column-width row "A(2)"/"A(50)" directly under it, first
// record on row 4. The one polite download of SRC-02a was spent on the units
// listing, so this catalog shape is reproduced in-test from the recorded
// values; the 15 services below are theirs verbatim (docs/fuentes.md#dir3).
var servicesCatalogRows = [][]string{
	{},
	{"", "Cod.", "Servicio"},
	{"", "A(2)", "A(50)"},
	{"", "1", "Oficina de Registro"},
	{"", "2", "Oficina de Información"},
	{"", "3", "Oficina de Tramitación"},
	{"", "4", "Registro Virtual no Presencial"},
	{"", "5", "Oficina Integrada en SIR"},
	{"", "6", "Oficina Integrada en SIR (Envío)"},
	{"", "7", "Oficina Integrada en SIR (Recepción)"},
	{"", "8", "Oficina Integrada 060"},
	{"", "9", "Oficina de Correos"},
	{"", "10", "Oficina de Extranjería"},
	{"", "11", "Oficina de Violencia de Género"},
	{"", "12", "Oficina Accesible"},
	{"", "13", "Cl@ve"},
	{"", "14", "REA"},
	// The genuine name cell of code 15 repeats the code and six spaces before
	// the name ("15      Oficina ORD"); cells stay verbatim, so this reproduces
	// the source defect instead of tidying it up.
	{"", "15", "15      Oficina ORD"},
}

var wantServices = []OfficeService{
	{Code: "1", Name: "Oficina de Registro"},
	{Code: "2", Name: "Oficina de Información"},
	{Code: "3", Name: "Oficina de Tramitación"},
	{Code: "4", Name: "Registro Virtual no Presencial"},
	{Code: "5", Name: "Oficina Integrada en SIR"},
	{Code: "6", Name: "Oficina Integrada en SIR (Envío)"},
	{Code: "7", Name: "Oficina Integrada en SIR (Recepción)"},
	{Code: "8", Name: "Oficina Integrada 060"},
	{Code: "9", Name: "Oficina de Correos"},
	{Code: "10", Name: "Oficina de Extranjería"},
	{Code: "11", Name: "Oficina de Violencia de Género"},
	{Code: "12", Name: "Oficina Accesible"},
	{Code: "13", Name: "Cl@ve"},
	{Code: "14", Name: "REA"},
	{Code: "15", Name: "15      Oficina ORD"},
}

func TestParseServicesAgainstRecordedCatalogShape(t *testing.T) {
	path := writeTempXLSX(t, "Catálogo Servicios Oficina", servicesCatalogRows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	got, err := book.ParseServices("Catálogo Servicios Oficina")
	if err != nil {
		t.Fatalf("ParseServices: %v", err)
	}
	if len(got) != len(wantServices) {
		t.Fatalf("got %d services, want %d", len(got), len(wantServices))
	}
	for i, w := range wantServices {
		if got[i] != w {
			t.Errorf("service %d: got %#v, want %#v", i, got[i], w)
		}
	}
}

func TestParseServicesSkipsTheWidthRow(t *testing.T) {
	// The genuine catalog carries a column-width row (A(2)/A(50)) directly
	// under its header. It is part of the recorded shape, not a record: a
	// parser that took it as data would publish a phantom service "A(2)".
	got, err := parseServicesRows(t, [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "A(2)", "A(50)"},
		{"", "1", "Oficina de Registro"},
	})
	if err != nil {
		t.Fatalf("ParseServices: %v", err)
	}
	want := []OfficeService{{Code: "1", Name: "Oficina de Registro"}}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("got %#v, want exactly %#v with no A(2) service", got, want)
	}
}

func TestParseServicesRejectsHeaderOnAnotherRow(t *testing.T) {
	// The catalog opens with an empty row 1 and the header on row 2, like the
	// level listings. A header on row 1 (the layout this package once
	// misread, corrected 2026-12-01) or row 3 is a shape change and must be
	// refused, never silently read.
	for _, tc := range []struct {
		name string
		rows [][]string
	}{
		{
			name: "header on row 1",
			rows: [][]string{
				{"Cod.", "Servicio"},
				{"", "1", "Oficina de Registro"},
			},
		},
		{
			name: "header on row 3",
			rows: [][]string{
				{},
				{},
				{"", "Cod.", "Servicio"},
				{"", "A(2)", "A(50)"},
				{"", "1", "Oficina de Registro"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseServicesRows(t, tc.rows)
			if !errors.Is(err, ErrUnexpectedLayout) {
				t.Fatalf("ParseServices error = %v, want ErrUnexpectedLayout", err)
			}
			if !strings.Contains(err.Error(), "header on row 2") {
				t.Fatalf("ParseServices error = %v, want the recorded opening (header on row 2)", err)
			}
		})
	}
}

func TestParseServicesRejectsHeaderMismatch(t *testing.T) {
	// Header on the right row (2) and columns (B-C) with one name wrong: the
	// header check pins the names positionally.
	_, err := parseServicesRows(t, [][]string{
		{},
		{"", "Cod.", "ServicioX"},
		{"", "A(2)", "A(50)"},
		{"", "1", "Oficina de Registro"},
	})
	if !errors.Is(err, ErrUnexpectedHeader) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedHeader", err)
	}
}

func TestParseServicesRejectsMissingWidthRow(t *testing.T) {
	// One documented shape: the width row sits directly under the header. A
	// record that follows the header directly is as much a shape change as a
	// moved header.
	_, err := parseServicesRows(t, [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "1", "Oficina de Registro"},
	})
	if !errors.Is(err, ErrUnexpectedLayout) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedLayout", err)
	}
	if !strings.Contains(err.Error(), "column-width") {
		t.Fatalf("ParseServices error = %v, want the width row named", err)
	}
}

func TestParseServicesRejectsRowWithoutCode(t *testing.T) {
	_, err := parseServicesRows(t, [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "A(2)", "A(50)"},
		{"", "", "Oficina de Registro"},
	})
	if !errors.Is(err, ErrUnexpectedLayout) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedLayout", err)
	}
	if !strings.Contains(err.Error(), "row") {
		t.Fatalf("ParseServices error = %v, want a row-specific error", err)
	}
}

// parseServicesRows builds a single-sheet book from rows and parses its
// service catalog; empty cells stay absent in the XML, as in the genuine
// DIR3 files.
func parseServicesRows(t *testing.T, rows [][]string) ([]OfficeService, error) {
	t.Helper()
	path := writeTempXLSX(t, "Catálogo Servicios Oficina", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()
	return book.ParseServices("Catálogo Servicios Oficina")
}

// TestParseServicesRejectsAColumnToTheRight pins REF-07: the recorded catalog
// has two columns of record and nothing beyond them. A third value in a record
// row is a shape change and must be refused, not dropped in silence while its
// header column is ignored.
func TestParseServicesRejectsAColumnToTheRight(t *testing.T) {
	_, err := parseServicesRows(t, [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "A(2)", "A(50)"},
		{"", "1", "Oficina de Registro", "algo más"},
	})
	if !errors.Is(err, ErrUnexpectedLayout) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedLayout", err)
	}
	if !strings.Contains(err.Error(), "columns 2-3") {
		t.Errorf("the error must name the recorded columns, got %v", err)
	}
	// And a trailing blank stays legitimate: the genuine file has three cells
	// per row and no fourth, which is the same thing to the parser — a cell
	// with no content either way (TrimSpace decides). The writer skips empty
	// values, so this row pins the absent case, which is what the source does.
	got, err := parseServicesRows(t, [][]string{
		{},
		{"", "Cod.", "Servicio"},
		{"", "A(2)", "A(50)"},
		{"", "1", "Oficina de Registro", ""},
	})
	if err != nil {
		t.Fatalf("a trailing empty cell must stay valid: %v", err)
	}
	if len(got) != 1 || got[0].Code != "1" {
		t.Fatalf("got %#v, want the one record", got)
	}
}
