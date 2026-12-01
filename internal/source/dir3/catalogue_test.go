package dir3

// Tests of the catalogue of the 17 declared distributions (SRC-02b, T2):
// every URL must be the one docs/fuentes.md records — never invented,
// never re-spelled, never reordered by any sorting — and the reader
// each one is fed to must be the one the recorded shapes support.

import (
	"strings"
	"testing"
)

// declaredURLs is the inventory of docs/fuentes.md#dir3, 2026-11-30: the
// exact file names and query strings of the 17 distributions under the
// base download path. A name that differs in a space, a hyphen or a typo
// (Institucionles is the source's own spelling) is a different file.
var declaredURLs = []string{
	BaseURL + "Catalogo-de-Comunidades-Autonomas.xlsx",
	BaseURL + "Catalogo%20de%20Localidades.xlsx",
	BaseURL + "Catalogo%20de%20Paises.xlsx?idIniciativa=238&idElemento=425",
	BaseURL + "Catalogo%20de%20Provincias.xlsx?idIniciativa=238&idElemento=427",
	BaseURL + "Catalogo%20de%20Tipos%20de%20Entidad%20Publica.xlsx?idIniciativa=238&idElemento=423",
	BaseURL + "Catalogo%20de%20Tipos%20de%20Unidad%20Organica.xlsx?idIniciativa=238&idElemento=424",
	BaseURL + "Catalogo-de-Servicios-de-Oficinas.xlsx?idIniciativa=238&idElemento=2835",
	BaseURL + "Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741",
	BaseURL + "Listado%20Unidades%20CCAA.xlsx?idIniciativa=238&idElemento=2742",
	BaseURL + "Listado%20Unidades%20EELL.xlsx?idIniciativa=238&idElemento=2744",
	BaseURL + "Listado%20Unidades%20Institucionales.xlsx?idIniciativa=238&idElemento=2810",
	BaseURL + "Listado%20Unidades%20Universidades.xlsx?idIniciativa=238&idElemento=2808",
	BaseURL + "Listado%20UGEP%20AGE.xlsx?idIniciativa=238&idElemento=2888",
	BaseURL + "Listado%20UGEP%20CCAA.xlsx?idIniciativa=238&idElemento=2870",
	BaseURL + "Listado-UGEP-EELL.xlsx?idIniciativa=238&idElemento=2916",
	BaseURL + "Listado%20UGEP%20Institucionles.xlsx?idIniciativa=238&idElemento=3688",
	BaseURL + "Listado%20UGEP%20Universidades.xlsx?idIniciativa=238&idElemento=3326",
}

// declaredBaseURL is the CTT download path the ficha attaches the files to
// (docs/fuentes.md#dir3). Anything else is not the recorded URL.
const declaredBaseURL = "https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/"

func TestCatalogueListsExactlyTheDeclaredDistributions(t *testing.T) {
	dists := Catalogue()
	if len(dists) != len(declaredURLs) {
		t.Fatalf("Catalogue has %d distributions, want %d", len(dists), len(declaredURLs))
	}
	if BaseURL != declaredBaseURL {
		t.Fatalf("BaseURL = %q, want the recorded %q", BaseURL, declaredBaseURL)
	}
	seen := make(map[string]bool, len(dists))
	for _, d := range dists {
		if d.URL == "" {
			t.Fatalf("a distribution has an empty URL")
		}
		if !strings.HasPrefix(d.URL, declaredBaseURL) {
			t.Errorf("URL outside the recorded base: %q", d.URL)
		}
		if seen[d.URL] {
			t.Errorf("duplicated distribution URL: %q", d.URL)
		}
		seen[d.URL] = true
	}
	for _, want := range declaredURLs {
		if !seen[want] {
			t.Errorf("declared distribution missing from the catalogue: %q", want)
		}
	}
}

func TestCatalogueEveryEntryStatesWhatItHolds(t *testing.T) {
	for _, d := range Catalogue() {
		if d.Holds == "" {
			t.Errorf("%q declares no content: the caller could not tell what it downloads", d.URL)
		}
	}
}

func TestCatalogueReaderCoverage(t *testing.T) {
	// The five level listings of unidades orgánicas, the five UGEP
	// listings and the service catalog have a SRC-02a reader; the six
	// reference catalogs have no reader — their shape was never observed
	// on a download, and parsing them would invent a layout.
	counts := map[Reader]int{
		ReaderUnits:    0,
		ReaderUGEP:     0,
		ReaderServices: 0,
		ReaderNone:     0,
	}
	for _, d := range Catalogue() {
		if _, ok := counts[d.Reader]; !ok {
			t.Fatalf("%q carries an unknown reader kind %v", d.URL, d.Reader)
		}
		counts[d.Reader]++
	}
	if counts[ReaderUnits] != 5 {
		t.Errorf("ReaderUnits = %d distributions, want 5", counts[ReaderUnits])
	}
	if counts[ReaderUGEP] != 5 {
		t.Errorf("ReaderUGEP = %d distributions, want 5", counts[ReaderUGEP])
	}
	if counts[ReaderServices] != 1 {
		t.Errorf("ReaderServices = %d distributions, want 1", counts[ReaderServices])
	}
	if counts[ReaderNone] != 6 {
		t.Errorf("ReaderNone = %d distributions, want 6", counts[ReaderNone])
	}
	// The BULK download has no office listing: the service catalog is the
	// only office-related table, as docs/fuentes.md#dir3 records.
	for _, d := range Catalogue() {
		if d.Reader == ReaderNone && !strings.Contains(d.Holds, "catalog") {
			t.Errorf("readerless distribution %q should say it is a catalog: %q", d.URL, d.Holds)
		}
	}
}
