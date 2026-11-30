package dir3

// OrganicUnit is one row of a DIR3 level listing of unidades orgánicas
// (C_ID_UD_ORGANICA … NIF_CIF, docs/fuentes.md#dir3). All strings keep the
// exact text of the cell (P-04); an absent or empty cell is the empty string.
type OrganicUnit struct {
	ID                    string // C_ID_UD_ORGANICA (e.g. E03168302)
	Denomination          string // C_DNM_UD_ORGANICA (first occurrence: the unit itself)
	AdministrationLevelID string // C_ID_NIVEL_ADMON (catalog: 1 Estado, 2 Autonómica, 3 Local, 4 Universidades, 5 Otras)
	EntityTypeID          string // C_ID_TIPO_ENT_PUBLICA (meaning of MN not verified)
	HierarchicalLevel     string // N_NIVEL_JERARQUICO
	SuperiorUnitID        string // C_ID_DEP_UD_SUPERIOR
	SuperiorUnitName      string // C_DNM_UD_ORGANICA (second occurrence: of the superior unit)
	PrincipalUnitID       string // C_ID_DEP_UD_PRINCIPAL
	PrincipalUnitName     string // C_DNM_UD_ORGANICA (third occurrence: of the root unit)
	EDPFlag               string // B_SW_DEP_EDP_PRINCIPAL (S/N)
	EDPUnitID             string // C_ID_DEP_EDP_PRINCIPAL (empty in the AGE data)
	EDPUnitName           string // EDP.C_DNM_UD_ORGANICA (empty in the AGE data)
	StateID               string // C_ID_ESTADO, verbatim: the AGE listing carries the literal "V", not the catalog codes (11 Vigente, 42 Extinguido...). Do not normalise it (P-04).
	OfficialCreationDate  string // D_VIG_ALTA_OFICIAL, "%d/%m/%y" with a two-digit year, verbatim
	TaxID                 string // NIF_CIF
}

// ManagementUnit is one row of a DIR3 level listing of UGEP (unidades de
// gestión económico-presupuestaria), read by ParseUGEP. The listing fuses
// the denomination and the state code into one cell (header
// C_DNM_UD_ORGANICAC_ID_ESTADO): the parser splits that cell by the state
// vocabulary of ugep.go and keeps only the resulting state code in
// StateID; the UGEP's own denomination arrives intact in its column
type ManagementUnit struct {
	ID                    string // C_ID_UNIDAD (starts with GE)
	Denomination          string // C_DNM_UNIDAD
	AdministrationLevelID string // C_ID_NIVEL_ADMINISTRACION
	ResponsibleUnitID     string // C_ID_UNIDAD_RESPONSABLE
	StateID               string // C_ID_ESTADO (fused into the denomination cell by the source file)
	CreationDate          string // D_VIG_CREACION, "%d/%m/%y" with a two-digit year, verbatim
	TaxID                 string // NIF_CIF
}

// OfficeService is one row of Catalogo-de-Servicios-de-Oficinas.xlsx, the only
// office-related table the bulk download publishes: a service code a DIR3
// office can declare, not the office itself.
type OfficeService struct {
	Code string // Cod., kept verbatim as it appears in the cell
	Name string // Servicio
}
