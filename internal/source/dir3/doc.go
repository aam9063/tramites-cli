/*
Package dir3 reads the DIR3 bulk spreadsheets that are already on disk.

The bulk download publishes 17 XLSX distributions under
https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/
(docs/fuentes.md#dir3, verified 2026-11-30). This package only parses those
containers: no HTTP, no store, no output (ARCH-01); the download and the import
into the store are SRC-02b.

The parsers read by position, never by header name, for three reasons
(docs/fuentes.md#dir3):
  - the level listings carry the header on row 2, not row 1;
  - three of the unit columns share the name C_DNM_UD_ORGANICA;
  - parsed cell texts are kept verbatim (P-04): no trimming, no accent folding.
*/
package dir3
