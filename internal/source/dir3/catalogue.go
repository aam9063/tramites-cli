package dir3

// The catalogue of the DIR3 bulk download (SRC-02b, T2): the 17 XLSX
// distributions the ficha of catalogo on datos.gob.es declares, with the
// exact URLs recorded in docs/fuentes.md#dir3 on 2026-11-30. No URL is
// invented here and none is recomputed by hand-crafted string building:
// the download page of the CTT is JavaScript shell that cannot be
// discovered live, so the recorded list is the source of truth.

// RepoURL is the repository URL the honest User-Agent of §2.5 carries.
const RepoURL = "https://github.com/aam9063/tramites-cli"

// BaseURL is the CTT download path every declared distribution lives
// under (docs/fuentes.md#dir3).
const BaseURL = "https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/"

// Reader names the SRC-02a reader able to parse one distribution.
type Reader int

//nolint:revive // ReaderNone reads as the zero value on purpose.
const (
	// ReaderNone marks a distribution with no reader: one of the six
	// reference catalogs, whose shape was never observed on an actual
	// download. Parsing it would be inventing a layout, so the importer
	// records it as declared-but-unreadable instead of guessing.
	ReaderNone Reader = iota
	// ReaderUnits: a level listing of unidades orgánicas (ParseUnits).
	ReaderUnits
	// ReaderUGEP: a level listing of UGEP (ParseUGEP).
	ReaderUGEP
	// ReaderServices: the service-code catalog (ParseServices).
	ReaderServices
)

// Distribution is one declared bulk distribution of the ficha.
type Distribution struct {
	// URL is the exact download URL as the ficha declares it: file name
	// and query string verbatim from
	// docs/fuentes.md#dir3 (the escapes and the source's own spellings —
	// including "Institucionles" — are part of the file's address).
	URL string
	// Holds is what the distribution contains, as the ficha records it.
	Holds string
	// Reader is the parser that can read it (ReaderNone for the six
	// reference catalogs without a recorded layout).
	Reader Reader
}

// Catalogue returns the 17 declared distributions in the order of the
// ficha. A fresh slice every call: callers may not re-order or trim the
// recorded inventory.
func Catalogue() []Distribution {
	return []Distribution{
		{
			URL:    BaseURL + "Catalogo-de-Comunidades-Autonomas.xlsx",
			Holds:  "reference catalog: autonomous communities",
			Reader: ReaderNone,
		},
		{
			URL:    BaseURL + "Catalogo%20de%20Localidades.xlsx",
			Holds:  "reference catalog: localities",
			Reader: ReaderNone,
		},
		{
			URL:    BaseURL + "Catalogo%20de%20Paises.xlsx?idIniciativa=238&idElemento=425",
			Holds:  "reference catalog: countries",
			Reader: ReaderNone,
		},
		{
			URL:    BaseURL + "Catalogo%20de%20Provincias.xlsx?idIniciativa=238&idElemento=427",
			Holds:  "reference catalog: provinces",
			Reader: ReaderNone,
		},
		{
			URL:    BaseURL + "Catalogo%20de%20Tipos%20de%20Entidad%20Publica.xlsx?idIniciativa=238&idElemento=423",
			Holds:  "reference catalog: public entity types",
			Reader: ReaderNone,
		},
		{
			URL:    BaseURL + "Catalogo%20de%20Tipos%20de%20Unidad%20Organica.xlsx?idIniciativa=238&idElemento=424",
			Holds:  "reference catalog: organic unit types",
			Reader: ReaderNone,
		},
		{
			URL:    BaseURL + "Catalogo-de-Servicios-de-Oficinas.xlsx?idIniciativa=238&idElemento=2835",
			Holds:  "service codes a DIR3 office can declare (15 codes; the only office-related table of the download)",
			Reader: ReaderServices,
		},
		{
			URL:    BaseURL + "Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741",
			Holds:  "organic units of AGE and its organisms (~19.9k data rows; the observed layout of the unit listings)",
			Reader: ReaderUnits,
		},
		{
			URL:    BaseURL + "Listado%20Unidades%20CCAA.xlsx?idIniciativa=238&idElemento=2742",
			Holds:  "organic units of the autonomic level",
			Reader: ReaderUnits,
		},
		{
			URL:    BaseURL + "Listado%20Unidades%20EELL.xlsx?idIniciativa=238&idElemento=2744",
			Holds:  "organic units of the local level (entidades locales)",
			Reader: ReaderUnits,
		},
		{
			URL:    BaseURL + "Listado%20Unidades%20Institucionales.xlsx?idIniciativa=238&idElemento=2810",
			Holds:  "organic units of the institutional level",
			Reader: ReaderUnits,
		},
		{
			URL:    BaseURL + "Listado%20Unidades%20Universidades.xlsx?idIniciativa=238&idElemento=2808",
			Holds:  "organic units of universities",
			Reader: ReaderUnits,
		},
		{
			URL:    BaseURL + "Listado%20UGEP%20AGE.xlsx?idIniciativa=238&idElemento=2888",
			Holds:  "UGEP of AGE (~2.4k data rows; the observed UGEP layout, with the fused denomination+state cell)",
			Reader: ReaderUGEP,
		},
		{
			URL:    BaseURL + "Listado%20UGEP%20CCAA.xlsx?idIniciativa=238&idElemento=2870",
			Holds:  "UGEP of the autonomic level",
			Reader: ReaderUGEP,
		},
		{
			URL:    BaseURL + "Listado-UGEP-EELL.xlsx?idIniciativa=238&idElemento=2916",
			Holds:  "UGEP of the local level (the ficha spells this file with a hyphen)",
			Reader: ReaderUGEP,
		},
		{
			URL:    BaseURL + "Listado%20UGEP%20Institucionles.xlsx?idIniciativa=238&idElemento=3688",
			Holds:  "UGEP of the institutional level (the ficha spells Institucionles)",
			Reader: ReaderUGEP,
		},
		{
			URL:    BaseURL + "Listado%20UGEP%20Universidades.xlsx?idIniciativa=238&idElemento=3326",
			Holds:  "UGEP of universities",
			Reader: ReaderUGEP,
		},
	}
}

// ReaderNames is the canonical name of each reader, for diagnostics.
func (r Reader) String() string {
	switch r {
	case ReaderNone:
		return "none"
	case ReaderUnits:
		return "units"
	case ReaderUGEP:
		return "ugep"
	case ReaderServices:
		return "services"
	default:
		return "unknown"
	}
}
