package dir3

import (
	"errors"
	"strings"
	"testing"
)

// The genuine Catalogo-de-Servicios-de-Oficinas.xlsx shape as read on
// 2026-11-30 (docs/fuentes.md#dir3; testdata/dir3/oficina-servicios.xml): the
// header (Cod. / Servicio) sits on row 1, and the first data row is row 3 —
// a blank row separates header from data. The one polite download of SRC-02a
// was spent on the units listing, so this catalog shape is reproduced
// in-test from the recorded values; the values below are theirs verbatim.
var servicesCatalogRows = [][]string{
	{"Cod.", "Servicio"},
	{},
	{"1", "Oficina de Registro"},
	{"5", "Oficina Integrada en SIR"},
	{"6", "Oficina Integrada en SIR (Envío)"},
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
	want := []OfficeService{
		{Code: "1", Name: "Oficina de Registro"},
		{Code: "5", Name: "Oficina Integrada en SIR"},
		{Code: "6", Name: "Oficina Integrada en SIR (Envío)"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d services, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("service %d: got %#v, want %#v", i, got[i], w)
		}
	}
}

func TestParseServicesRejectsHeaderMismatch(t *testing.T) {
	rows := [][]string{
		{"Cod.", "ServicioX"},
		{},
		{"1", "Oficina de Registro"},
	}
	path := writeTempXLSX(t, "Catálogo Servicios Oficina", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	_, err = book.ParseServices("Catálogo Servicios Oficina")
	if !errors.Is(err, ErrUnexpectedHeader) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedHeader", err)
	}
}

func TestParseServicesRejectsHeaderOnRowTwo(t *testing.T) {
	// The layout trap in reverse of the listings: the service catalog carries
	// its header on row 1, not row 2 (source_changed if the catalog moved to
	// the listing layout).
	rows := [][]string{
		{},
		{"Cod.", "Servicio"},
		{"1", "Oficina de Registro"},
	}
	path := writeTempXLSX(t, "Catálogo Servicios Oficina", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	_, err = book.ParseServices("Catálogo Servicios Oficina")
	if !errors.Is(err, ErrUnexpectedHeader) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedHeader", err)
	}
}

func TestParseServicesRejectsRowWithoutCode(t *testing.T) {
	rows := [][]string{
		{"Cod.", "Servicio"},
		{},
		{"", "Oficina de Registro"},
	}
	path := writeTempXLSX(t, "Catálogo Servicios Oficina", rows)
	book, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer book.Close()

	_, err = book.ParseServices("Catálogo Servicios Oficina")
	if err == nil || !strings.Contains(err.Error(), "row") {
		t.Fatalf("ParseServices error = %v, want a row-specific error", err)
	}
	if !errors.Is(err, ErrUnexpectedHeader) && !errors.Is(err, ErrUnexpectedLayout) {
		t.Fatalf("ParseServices error = %v, want ErrUnexpectedLayout", err)
	}
}
