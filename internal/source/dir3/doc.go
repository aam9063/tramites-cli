/*
Package dir3 reads the DIR3 bulk spreadsheets — from a path, or from the
bytes a Fetcher of internal/source hands over (SRC-02b). It also carries
the catalogue of the 17 XLSX distributions the ficha declares under
https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/
(docs/fuentes.md#dir3, verified 2026-11-30). The package itself still does
no HTTP and no store: the importer that downloads and installs the records
into the database is internal/source (dir3import.go); a fake Fetcher
returning bytes is enough to test it end to end.

The parsers read by position, never by header name, for three reasons
(docs/fuentes.md#dir3):
  - the level listings carry the header on row 2, not row 1;
  - three of the unit columns share the name C_DNM_UD_ORGANICA, and the
    UGEP listing fuses the state cell into a denomination cell;
  - parsed cell texts are kept verbatim (P-04): no trimming, no accent
    folding.
*/
package dir3
