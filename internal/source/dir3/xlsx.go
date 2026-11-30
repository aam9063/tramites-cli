package dir3

import (
	"bytes"
	"fmt"
	excelize "github.com/xuri/excelize/v2"
)

// Book is an open XLSX container of the DIR3 bulk download. It is a thin
// wrapper over excelize: nothing of the library leaks past the parsers.
type Book struct {
	f *excelize.File
}

// Open opens the XLSX container at path. The caller closes the Book after
// use; the file name on the sheet list is the sheet name of the source file
// (e.g. "Unidades AGE V+T" in the AGE unit listing, "Catálogo Servicios
// Oficina" in the service catalog).
func Open(path string) (*Book, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadableBook, err)
	}
	return &Book{f: f}, nil
}

// OpenBytes opens the XLSX container from the bytes its caller already
// holds — the importer receives the download bytes from its Fetcher, and
// nothing here or there ever names a path the parser owns. Same failure
// sentinel as Open.
func OpenBytes(data []byte) (*Book, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadableBook, err)
	}
	return &Book{f: f}, nil
}

// SheetNames lists the sheets of the container, in workbook order. The
// listings ship one data sheet per level plus documentation sheets
// ("Leyenda de campos", "Catálogos de clasificación "); the data sheet is
// the one the parsers are given.
func (b *Book) SheetNames() []string {
	return b.f.GetSheetList()
}

// Close releases the container.
func (b *Book) Close() error {
	return b.f.Close()
}

// rowVisitor receives every row of a sheet in order, with its 1-based sheet
// row number and the cells of the row. A missing cell is the empty string:
// returning empty strings is the verbatim representation (P-04) of the
// absent cells of the source (see docs/fuentes.md#dir3: frequent empty date
// and EDP cells).
type rowVisitor func(rowIndex int, cols []string) error

// walkRows walks every sheet row through visit in order. Rows are yielded
// for empty sheet rows too: the listings open with an empty row 1 and the
// header on row 2, and both must be observed as such. The row number is the
// 1-based SHEET row: the underlying iterator emits one element per row of the
// sheet, with an empty row for each row number absent from the XML (the
// genuine unit sheets carry no row 1 element), so an absent row yields an
// empty pass rather than shifting the header detection.
func (b *Book) walkRows(sheet string, visit rowVisitor) (err error) {
	rows, err := b.f.Rows(sheet)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := rows.Close(); err == nil {
			err = cerr
		}
	}()
	for i := 1; rows.Next(); i++ {
		cols, err := rows.Columns()
		if err != nil {
			return err
		}
		if err := visit(i, cols); err != nil {
			return err
		}
	}
	return nil
}

// cellAt returns the 1-based cell of a row, or the empty string when the row
// ends before it (absent trailing cells in the source XML).
func cellAt(cols []string, pos int) string {
	if pos < 1 || pos > len(cols) {
		return ""
	}
	return cols[pos-1]
}

// isBlankRow reports whether every cell of the row is empty.
func isBlankRow(cols []string) bool {
	for _, c := range cols {
		if c != "" {
			return false
		}
	}
	return true
}
