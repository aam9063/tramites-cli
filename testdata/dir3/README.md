# Fixtures de DIR3

Recortes hechos a mano, el 2026-11-30, de ficheros reales de DIR3 descargados ese
día para SPIKE-02. Son copias estáticas para tests: **nunca se regeneran en tiempo
de build** y ninguna prueba toca la red. La fecha de los datos originales es la del
procedencia de cada fichero, no la de la edición de este directorio.

Cada fichero es un fragmento XML con el espacio de nombres real del XLSX de origen
(`http://schemas.openxmlformats.org/spreadsheetml/2006/main`), la fila de cabecera
(`r="2"`) y una sola fila de datos (`t="inlineStr"` igual que en el original, con el
valor en texto en lugar del índice de `sharedStrings.xml`). En
`oficina-servicios.xml`, entre la cabecera (fila 2) y el único registro
(fila 4) va además la fila de anchos `A(2)`/`A(50)` (fila 3). Los nombres de
campo son
los literales leídos del XLSX; nada se ha renombrado ni normalizado.

## Procedencia

| Fixture | Fichero de origen | URL exacta | Hoja | Fila |
|---|---|---|---|---|
| `unidades-age.xlsx`     | `Listado Unidades AGE.xlsx` (downloaded 2026-11-30 19:06 GMT) | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741` | `Unidades AGE V+T` | header 2, datos 3-5 |
| `unidad-organica.xml`   | `Listado Unidades AGE.xlsx` (1.255.373 bytes, sha256 `33e0970fe04ea3d00aa4e991f05848f989c5f9e200edda8b2ef34e50857a81b3`) descargado el 2026-11-30 08:25 GMT | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741` | `Unidades AGE V+T` | header 2, datos 5 (`E03168302`) |
| `ugep-unidad.xml`       | `Listado UGEP AGE.xlsx` (110.471 bytes, sha256 `afa4c548b59ed6e5cbe933d524a5bbd85d99983b97964ad05836efcd3fdcaa16`) descargado el 2026-11-30 08:32 GMT | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Listado%20UGEP%20AGE.xlsx?idIniciativa=238&idElemento=2888` | `UGEP AGE V` | header 2, datos 3 (`GE0013742`) |
| `oficina-servicios.xml` | `Catalogo-de-Servicios-de-Oficinas.xlsx` (9.459 bytes, sha256 `7419b33aa6724679c409a40c313c6bab31af9031148c459b1c4debe83d3b7176`) descargado el 2026-11-30 08:33 GMT | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Catalogo-de-Servicios-de-Oficinas.xlsx?idIniciativa=238&idElemento=2835` | `Catálogo Servicios Oficina` | fila 1 vacía; cabecera 2 en B/C (`Cod.`/`Servicio`), anchos 3 en B/C (`A(2)`/`A(50)`), registro 4 en B/C (`Oficina de Registro`) |

Descargas con HTTP 200, `User-Agent` `tramites-cli/0.0.0-spike
(+https://github.com/aam9063/tramites-cli)`, `Content-Type: application/octet-stream`,
`Content-Disposition: attachment; filename="…"` y **sin** cabecera `Last-Modified`.

## `unidades-age.xlsx`, el contenedor recortado de verdad (SRC-02a)

- **Origen**: `Listado Unidades AGE.xlsx`, descargado **una sola vez** el
  2026-11-30 19:06 GMT con el mismo User-Agent de cortesía y una única petición
  (SRC-02a). Comprobado contra lo que SPIKE-02 midió el mismo día: mismo
  tamaño (**1.255.373 bytes**) y mismo sha256
  (**`33e0970fe04ea3d00aa4e991f05848f989c5f9e200edda8b2ef34e50857a81b3`**),
  `Content-Type: application/octet-stream` y sin `Last-Modified`.
- **Recorte**: las filas 1 a 5 de la hoja `Unidades AGE V+T` (fila 1 vacía,
  fila 2 la cabecera con los quince campos, filas 3 a 5: `EA0008567`,
  `EA0054947` y `E03168302`, que traen celdas vacías — fecha de alta oficial
  vacía en la 3 y unidad EDP vacía — y las tres columnas con el mismo nombre
  `C_DNM_UD_ORGANICA`). El resto de la hoja (19.916 filas más) y las hojas de
  documentación se dejan fuera.
- **Cómo está hecho**: la copia se extrae por posición con las mismas rutinas
  de `github.com/xuri/excelize/v2` (v2.11.1) que usa el lector de
  `internal/source/dir3`, y el contenedor (zip, `workbook.xml`,
  `sharedStrings.xml`) se regenera a su forma mínima: es un contenedor OOXML
  completo, no un recorte de XML crudo. Los valores son los del fichero
  original, sin renombrar ni normalizar.
- **sha256 del recorte**: `b4ed721108695532bb56f145bdf05e8531d1f6a397499f53f9aaea03d426c440`
  (6.873 bytes). El sha256 canónico de referencia es el del fichero original,
  no este.
- El catálogo de servicios **no tiene contenedor recortado**: la única
  descarga de cortesía de SRC-02a se gastó en el listado de unidades, que es
  el que trae las trampas (cabecera en fila 2, tres campos con el mismo
  nombre, celdas vacías). Su forma exacta, verificada sobre los bytes del
  fichero el **2026-12-01** (mismo sha256
  `7419b33aa6724679c409a40c313c6bab31af9031148c459b1c4debe83d3b7176` que en
  la descarga del 2026-11-30: la fuente no cambió), está registrada en
  `oficina-servicios.xml` y en los tests de `internal/source/dir3`, que
  reproducen esa hoja en memoria con los valores literales de
  `docs/fuentes.md#dir3`: fila 1 vacía, cabecera `Cod.`/`Servicio` en
  **B2/C2**, fila de anchos `A(2)`/`A(50)` en **B3/C3** (no es un registro:
  leerla daría un servicio fantasma «A(2)») y primer registro `1` →
  `Oficina de Registro` en **B4/C4**, 15 códigos en total. La lectura
  anterior (cabecera en fila 1, primer registro en la fila 3) era errónea:
  fue un error nuestro sobre el mismo fichero sin cambiar, corregido el
  2026-12-01 (SRC-03).

## Qué no está aquí y por qué

- No hay una oficina de verdad (una fila de oficina con dirección, teléfono o
  horario): la descarga en bloque de DIR3 **no publica oficinas**. Lo único relacionado en los ficheros
  descargados es el catálogo de códigos de servicio (15 valores, de
  `Oficina de Registro` a `Oficina ORD`), del que va `oficina-servicios.xml`.
- No hay fichero RDF/XML: la ficha de datos.gob.es lista 17 distribuciones, todas
  XLSX, y la página de descargas del PAe no sirve ninguna otra entrada observable.
  Detalle completo en `docs/fuentes.md`, sección `#dir3`.

Estos ficheros son datos de una fuente pública con atribución del PAe
(`docs/legal.md` §4) y solo sirven para verificar parsers offline.

## Límite conocido de estas fixtures

**No son contenedores `.xlsx`**: son fragmentos de la hoja de cálculo de dentro (en los dos listados
AGE la hoja observada vive en `xl/worksheets/sheet5.xml`, no en `sheet1.xml`; en el catálogo de
servicios, de hoja única, sí es `sheet1.xml`). Sirven como referencia exacta de nombres de columna,
orden y valores, y no pueden entregarse tal cual a una librería de lectura de XLSX, que espera un zip
con `workbook.xml`, `sharedStrings.xml` y sus relaciones.

Cuando exista el lector de DIR3 (**SRC-02**) hace falta, además, **un `.xlsx` recortado de verdad** —un
zip con una hoja y dos o tres filas sacadas del fichero original— para que el test ejercite la
librería real. Fabricarlo a mano antes de tener el parser sería un fichero que nadie ha abierto
nunca: se hace con el parser delante, que es lo que lo valida.
