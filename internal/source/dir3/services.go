package dir3

import "fmt"

// servicesHeader is the header of Catalogo-de-Servicios-de-Oficinas.xlsx,
// verified on 2026-11-30 (docs/fuentes.md#dir3; testdata/dir3/oficina-servicios.xml):
// two cells, "Cod." and "Servicio", opening the data sheet on row 1 — the
// level listings, by contrast, open with an empty row and the header on row 2.
var servicesHeader = []string{"Cod.", "Servicio"}

// Services column positions, 1-based by sheet column (A = 1).
const (
	serviceColCode = 1
	serviceColName = 2
)

// ParseServices reads the catalog of service codes a DIR3 office can declare
// (the only office-related table in the bulk download). Cells stay verbatim.
// Blank rows between the header and the records are separators — the genuine
// sheet separates header (row 1) and first record (row 3) with one.
func (b *Book) ParseServices(sheet string) ([]OfficeService, error) {
	var services []OfficeService
	headerSeen := false
	err := b.walkRows(sheet, func(rowIndex int, cols []string) error {
		if !headerSeen {
			if rowIndex != 1 {
				return fmt.Errorf("%w: sheet %q row %d: the service catalog opens with its header on row 1, not row %d",
					ErrUnexpectedHeader, sheet, rowIndex, rowIndex)
			}
			if !headerMatchesFrom(cols, servicesHeader, 1) {
				return fmt.Errorf("%w: sheet %q row %d: got %q, want %q",
					ErrUnexpectedHeader, sheet, rowIndex, cols, servicesHeader)
			}
			headerSeen = true
			return nil
		}
		if isBlankRow(cols) {
			return nil
		}
		code := cellAt(cols, serviceColCode)
		if code == "" {
			return fmt.Errorf("%w: sheet %q row %d: a service without code is not a record (got %q)",
				ErrUnexpectedLayout, sheet, rowIndex, cols)
		}
		services = append(services, OfficeService{Code: code, Name: cellAt(cols, serviceColName)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !headerSeen {
		return nil, fmt.Errorf("%w: sheet %q never presents its %q header", ErrUnexpectedHeader, sheet, servicesHeader)
	}
	return services, nil
}
