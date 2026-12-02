package dir3

import (
	"fmt"
	"regexp"
	"strings"
)

// servicesHeader is the header of Catalogo-de-Servicios-de-Oficinas.xlsx,
// verified on the file bytes on 2026-12-01 (docs/fuentes.md#dir3;
// testdata/dir3/oficina-servicios.xml): row 1 is empty and the header opens
// row 2 at columns B and C — the same opening as the level listings, whose
// header also sits on row 2 with column A empty.
var servicesHeader = []string{"Cod.", "Servicio"}

// servicesHeaderRow is the sheet row of the header in the service catalog:
// row 1 is empty in the genuine file.
const servicesHeaderRow = 2

// Services column positions, 1-based by sheet column: the table starts at
// column B (column A stays empty), the code in B and the name in C.
const (
	serviceColCode = 2
	serviceColName = 3
)

// widthCell matches one cell of the column-width row the genuine catalog
// carries directly under its header ("A(2)" in B3, "A(50)" in C3).
var widthCell = regexp.MustCompile(`^A\(\d+\)$`)

// isWidthRow reports whether a row is the column-width row of the service
// catalog: it starts at column B and every non-empty cell from there on is a
// width declaration "A(<digits>)".
func isWidthRow(cols []string) bool {
	if strings.TrimSpace(cellAt(cols, 1)) != "" || cellAt(cols, serviceColCode) == "" {
		return false
	}
	for _, c := range cols[1:] {
		if c == "" {
			continue
		}
		if !widthCell.MatchString(c) {
			return false
		}
	}
	return true
}

// ParseServices reads the catalog of service codes a DIR3 office can declare
// (the only office-related table in the bulk download). Cells stay verbatim.
// The recorded shape (docs/fuentes.md#dir3, verified 2026-12-01): row 1
// empty, header "Cod."/"Servicio" on row 2 at columns B-C, the column-width
// row "A(2)"/"A(50)" directly under it, then one record per row. The width
// row is part of that shape, not a record: skipping it is what keeps a
// phantom service named "A(2)" out of the catalog. Anything else — a header
// on another row, a missing width row, a record without code — is refused,
// never guessed around.
func (b *Book) ParseServices(sheet string) ([]OfficeService, error) {
	var services []OfficeService
	headerSeen := false
	widthSeen := false
	err := b.walkRows(sheet, func(rowIndex int, cols []string) error {
		if isBlankRow(cols) {
			return nil // the empty row 1 of the catalog, and blank separators
		}
		if !headerSeen {
			if rowIndex != servicesHeaderRow {
				return fmt.Errorf("%w: sheet %q row %d is not empty; the service catalog opens with an empty row and its header on row %d at columns %d-%d",
					ErrUnexpectedLayout, sheet, rowIndex, servicesHeaderRow, serviceColCode, serviceColName)
			}
			if !headerMatchesFrom(cols, servicesHeader, serviceColCode) {
				return fmt.Errorf("%w: sheet %q row %d: got %q, want %q at columns %d-%d",
					ErrUnexpectedHeader, sheet, rowIndex, cols, servicesHeader, serviceColCode, serviceColName)
			}
			headerSeen = true
			return nil
		}
		if !widthSeen {
			if !isWidthRow(cols) {
				return fmt.Errorf("%w: sheet %q row %d: the row under the header is the column-width row (A(<digits>) in every non-empty cell, e.g. A(2)/A(50)), got %q",
					ErrUnexpectedLayout, sheet, rowIndex, cols)
			}
			widthSeen = true
			return nil
		}
		code := cellAt(cols, serviceColCode)
		if code == "" {
			return fmt.Errorf("%w: sheet %q row %d: a service without code is not a record (got %q)",
				ErrUnexpectedLayout, sheet, rowIndex, cols)
		}
		// The recorded shape has two columns of record and nothing to their
		// right (REF-07): a third value is a shape change, not a detail to drop
		// silently. cellAt is 1-based, so the slice index of column D is the
		// 1-based number of the last recorded column, serviceColName.
		for i := serviceColName; i < len(cols); i++ {
			if strings.TrimSpace(cols[i]) != "" {
				return fmt.Errorf("%w: sheet %q row %d: a service record carries only columns %d-%d, got %q in column %d",
					ErrUnexpectedLayout, sheet, rowIndex, serviceColCode, serviceColName, cols[i], i+1)
			}
		}
		services = append(services, OfficeService{Code: code, Name: cellAt(cols, serviceColName)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !headerSeen {
		return nil, fmt.Errorf("%w: sheet %q never presents its %q header on row %d",
			ErrUnexpectedHeader, sheet, servicesHeader, servicesHeaderRow)
	}
	if !widthSeen {
		return nil, fmt.Errorf("%w: sheet %q has no column-width row under its header on row %d",
			ErrUnexpectedLayout, sheet, servicesHeaderRow)
	}
	return services, nil
}
