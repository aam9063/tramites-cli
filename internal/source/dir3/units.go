package dir3

import (
	"errors"
	"fmt"
	"strings"
)

// Errors surfaced when a sheet no longer looks like what
// docs/fuentes.md#dir3 recorded on 2026-11-30. They are wrapped with the
// sheet, the row and the observed cells, and callers can map them to
// source_changed instead of swallowing a silent shape drift.
var (
	// ErrUnexpectedHeader: the header row of a sheet did not match, by
	// position, the field names recorded for the DIR3 distribution.
	ErrUnexpectedHeader = errors.New("dir3: unexpected sheet header (source_changed)")
	// ErrUnexpectedLayout: the sheet does not open as the recorded layout
	// (e.g. a unit listing whose header is not on row 2 of the sheet).
	ErrUnexpectedLayout = errors.New("dir3: unexpected sheet layout (source_changed)")
	// ErrUnreadableBook: the file is not a readable spreadsheet, or the sheet
	// is not there. Without this sentinel the caller would have to match on a
	// third-party error string to tell "the source changed" from "this is not
	// an xlsx".
	ErrUnreadableBook = errors.New("dir3: the file is not a readable DIR3 spreadsheet")
	// ErrUnexpectedState: the fused denomination+state cell of a UGEP listing
	// does not end with any value of the recorded state vocabulary, so the
	// state code cannot be read without guessing (source_changed).
	ErrUnexpectedState = errors.New("dir3: the fused denomination+state cell does not end with a known state code (source_changed)")
)

// unitsHeaderRow is the sheet row of the header in the level listings of
// unidades orgánicas: row 1 is empty in the genuine files (verified
// 2026-11-30, docs/fuentes.md#dir3).
const unitsHeaderRow = 2

// Unit columns occupy sheet columns B to P, in this order. Column A stays
// empty. Three cells in the genuine header share the name C_DNM_UD_ORGANICA
// (the unit, its superior and its root): the field is identified by POSITION,
// and the header check pins the names positionally.
var unitsHeader = []string{
	"C_ID_UD_ORGANICA",
	"C_DNM_UD_ORGANICA",
	"C_ID_NIVEL_ADMON",
	"C_ID_TIPO_ENT_PUBLICA",
	"N_NIVEL_JERARQUICO",
	"C_ID_DEP_UD_SUPERIOR",
	"C_DNM_UD_ORGANICA",
	"C_ID_DEP_UD_PRINCIPAL",
	"C_DNM_UD_ORGANICA",
	"B_SW_DEP_EDP_PRINCIPAL",
	"C_ID_DEP_EDP_PRINCIPAL",
	"EDP.C_DNM_UD_ORGANICA",
	"C_ID_ESTADO",
	"D_VIG_ALTA_OFICIAL",
	"NIF_CIF",
}

// Position of each unit column inside a row of sheet cells, 1-based by
// sheet column: column A is position 1 (it stays empty in the genuine
// sheets), the unit fields occupy the columns B to P, positions 2 to 16.
const (
	unitColID          = 2
	unitColDenom       = 3
	unitColAdminLvl    = 4
	unitColEntityType  = 5
	unitColHierLevel   = 6
	unitColSuperiorID  = 7
	unitColSuperiorDNS = 8
	unitColPrincipalID = 9
	unitColPrincipalDN = 10
	unitColEDPFlag     = 11
	unitColEDPID       = 12
	unitColEDPName     = 13
	unitColState       = 14
	unitColCreation    = 15
	unitColTaxID       = 16
)

// ParseUnits reads one level listing of unidades orgánicas ("Listado
// Unidades AGE.xlsx" and its peers) and returns its records in sheet order.
// Cells are kept verbatim (P-04); absent or empty cells are the empty
// string. Blank rows between records are separators, not records.
func (b *Book) ParseUnits(sheet string) ([]OrganicUnit, error) {
	var units []OrganicUnit
	headerSeen := false
	err := b.walkRows(sheet, func(rowIndex int, cols []string) error {
		if rowIndex == unitsHeaderRow {
			if !headerMatchesFrom(cols, unitsHeader, 2) {
				return fmt.Errorf("%w: sheet %q row %d: got %q, want the 15 DIR3 unit fields",
					ErrUnexpectedHeader, sheet, rowIndex, cols)
			}
			headerSeen = true
			return nil
		}
		if !headerSeen {
			if isBlankRow(cols) {
				return nil // the empty row 1 of the listings
			}
			return fmt.Errorf("%w: sheet %q row %d is not empty; the unit listings open with an empty row and the header on row %d",
				ErrUnexpectedLayout, sheet, rowIndex, unitsHeaderRow)
		}
		if isBlankRow(cols) {
			return nil // blank separator or trailing row
		}
		units = append(units, organicUnitFromRow(cols))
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

// organicUnitFromRow maps one data row by position. Missing trailing cells
// (absent in the sheet XML) read as empty, which is the verbatim
// representation of the absent cell.
func organicUnitFromRow(cols []string) OrganicUnit {
	return OrganicUnit{
		ID:                    cellAt(cols, unitColID),
		Denomination:          cellAt(cols, unitColDenom),
		AdministrationLevelID: cellAt(cols, unitColAdminLvl),
		EntityTypeID:          cellAt(cols, unitColEntityType),
		HierarchicalLevel:     cellAt(cols, unitColHierLevel),
		SuperiorUnitID:        cellAt(cols, unitColSuperiorID),
		SuperiorUnitName:      cellAt(cols, unitColSuperiorDNS),
		PrincipalUnitID:       cellAt(cols, unitColPrincipalID),
		PrincipalUnitName:     cellAt(cols, unitColPrincipalDN),
		EDPFlag:               cellAt(cols, unitColEDPFlag),
		EDPUnitID:             cellAt(cols, unitColEDPID),
		EDPUnitName:           cellAt(cols, unitColEDPName),
		StateID:               cellAt(cols, unitColState),
		OfficialCreationDate:  cellAt(cols, unitColCreation),
		TaxID:                 cellAt(cols, unitColTaxID),
	}
}

// headerMatchesFrom compares the header positions of a row with want. The
// first columns of the row (positions before start) are not part of the
// header contract (the leading empty column of the sheets) and stay
// unchanged; positions from start on must equal want, one field per
// position, never resolved by name.
func headerMatchesFrom(cols []string, want []string, start int) bool {
	if start < 1 {
		start = 1
	}
	end := start - 1 + len(want)
	if len(cols) < end {
		return false
	}
	// A file that GAINS a field is as much a shape change as one that loses
	// or renames it: the extra column would be read by nobody and its data
	// dropped without a word. The header must match the recorded shape
	// exactly, so anything beyond it has to be empty.
	for _, extra := range cols[end:] {
		if strings.TrimSpace(extra) != "" {
			return false
		}
	}
	// The sheet's leading empty column is part of that shape too: content in
	// column A means the fields moved, and reading positionally would then be
	// reading the wrong cells.
	for _, leading := range cols[:start-1] {
		if strings.TrimSpace(leading) != "" {
			return false
		}
	}
	for i, w := range want {
		if cols[start-1+i] != w {
			return false
		}
	}
	return true
}
