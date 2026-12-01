package dir3

// The UGEP reader (SRC-02b, T3): level listings of unidades de gestión
// económico-presupuestaria. Same positional discipline as the units
// reader, plus the source's own defect — the header C_DNM_UD_ORGANICAC_
// ID_ESTADO announces that the organic-unit name cell and the state cell
// arrive FUSED in one cell (docs/fuentes.md#dir3: "the header F2 and the
// data cell F3 traen pegados... la denominación y el código de estado").
//
// The split is by the recorded state vocabulary, never guessed: the
// catalogue-hoja «Catálogos de clasificación» lists the state codes
// (11 Vigente, 42 Extinguido, 44 Anulado, 14 Transitorio) and the AGE
// listings carry the plain letter "V" for vigente; a cell without any of
// those suffixes is refused with ErrUnexpectedState instead of turned
// into a state value nobody verified.

import "fmt"

// ugepHeader is the header of the level listings of UGEP, verified on
// row 2 of Listado UGEP AGE.xlsx (testdata/dir3/ugep-unidad.xml,
// docs/fuentes.md#dir3). The fifth field is the source's own fused name —
// kept as recorded, because a renamed field would fail to match.
var ugepHeader = []string{
	"C_ID_UNIDAD",
	"C_DNM_UNIDAD",
	"C_ID_NIVEL_ADMINISTRACION",
	"C_ID_UNIDAD_RESPONSABLE",
	"C_DNM_UD_ORGANICAC_ID_ESTADO",
	"D_VIG_CREACION",
	"NIF_CIF",
}

// UGEP columns: header and data both start at column B (the fixture's
// rows carry span 2:8), one position beyond the leading empty column of
// the level listings. One 1-based sheet column per field, in order.
const (
	ugepColID           = 2
	ugepColDenom        = 3
	ugepColAdminLvl     = 4
	ugepColResponsible  = 5
	ugepColFusedDenomSt = 6
	ugepColCreation     = 7
	ugepColTaxID        = 8
)

// ParseUGEP reads one level listing of UGEP ("Listado UGEP AGE.xlsx" and
// its peers) and returns its records in sheet order. The empty row 1 /
// header row 2 layout of the listings is the same as the units reader
// (row 2 is where the fixture pinned the header). Cells stay verbatim
// (P-04); blank rows are separators, not records.
func (b *Book) ParseUGEP(sheet string) ([]ManagementUnit, error) {
	var units []ManagementUnit
	headerSeen := false
	err := b.walkRows(sheet, func(rowIndex int, cols []string) error {
		if rowIndex == unitsHeaderRow {
			if !headerMatchesFrom(cols, ugepHeader, 2) {
				return fmt.Errorf("%w: sheet %q row %d: got %q, want the 7 DIR3 UGEP fields",
					ErrUnexpectedHeader, sheet, rowIndex, cols)
			}
			headerSeen = true
			return nil
		}
		if !headerSeen {
			if isBlankRow(cols) {
				return nil // the empty row 1 of the listings
			}
			return fmt.Errorf("%w: sheet %q row %d is not empty; the UGEP listings open with an empty row and the header on row %d",
				ErrUnexpectedLayout, sheet, rowIndex, unitsHeaderRow)
		}
		if isBlankRow(cols) {
			return nil // blank separator or trailing row
		}
		fused := cellAt(cols, ugepColFusedDenomSt)
		_, state, err := splitFusedDenominationState(fused)
		if err != nil {
			return fmt.Errorf("sheet %q row %d: %w", sheet, rowIndex, err)
		}
		units = append(units, ManagementUnit{
			ID:                    cellAt(cols, ugepColID),
			Denomination:          cellAt(cols, ugepColDenom),
			AdministrationLevelID: cellAt(cols, ugepColAdminLvl),
			ResponsibleUnitID:     cellAt(cols, ugepColResponsible),
			StateID:               state,
			CreationDate:          cellAt(cols, ugepColCreation),
			TaxID:                 cellAt(cols, ugepColTaxID),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !headerSeen {
		return nil, fmt.Errorf("%w: sheet %q has no header on row %d", ErrUnexpectedHeader, sheet, unitsHeaderRow)
	}
	return units, nil
}

// stateTokens is the fused-cell vocabulary: the state codes of the
// listings' own «Catálogos de clasificación» sheet (11 Vigente, 42
// Extinguido, 44 Anulado, 14 Transitorio) and the plain "V" the AGE
// cells carry for vigente. Longest match first, so a name ending in the
// digits of a shorter token loses nothing.
var stateTokens = []string{"42", "44", "14", "11", "V"}

// splitFusedDenominationState breaks one fused cell of the UGEP listing
// into the raw name and the state code the source glued together. The
// name part is validated (it must exist besides the state code) but not
// returned: the UGEP model of SRC-02a has no field for the fused column
// prefix (the header prefixes C_DNM_UD_ORGANICA onto C_ID_ESTADO, a
// field of the organic-unit listing, not of the UGEP record), and the
// UGEP's own denomination arrives intact in C_DNM_UNIDAD.
// splitFusedDenominationState separates the denomination and the state of a
// UGEP row from the fused cell the AGE file carries.
//
// Known limitation, recorded in docs/fuentes.md#dir3: the split looks for the
// recorded state vocabulary ({42,44,14,11,V}) at the END of the cell, so a
// legitimate denomination that happens to end in one of those tokens — or in a
// lone "V" — would be split there and its state read wrong. The source fuses
// the two values itself, so this cannot be avoided by parsing harder; when a
// false positive becomes real, the fix is to cross-check the split against the
// denomination column of the same row, not to widen the vocabulary.
func splitFusedDenominationState(fused string) (name, state string, err error) {
	for _, tok := range stateTokens {
		if len(tok) >= len(fused) || !endsWithToken(fused, tok) {
			continue
		}
		return fused[:len(fused)-len(tok)], tok, nil
	}
	return "", "", ErrUnexpectedState
}

// endsWithToken reports whether s ends exactly with tok. The state
// tokens are ASCII, so the byte comparison of the suffix IS the
// character comparison; a shorter or equal-length cell handled above
// stays with no suffix match.
func endsWithToken(s, tok string) bool {
	return len(s) > len(tok) && s[len(s)-len(tok):] == tok
}
