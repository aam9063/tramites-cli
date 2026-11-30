# Fixtures de DIR3

Recortes hechos a mano, el 2026-11-30, de ficheros reales de DIR3 descargados ese
día para SPIKE-02. Son copias estáticas para tests: **nunca se regeneran en tiempo
de build** y ninguna prueba toca la red. La fecha de los datos originales es la del
procedencia de cada fichero, no la de la edición de este directorio.

Cada fichero es un fragmento XML con el espacio de nombres real del XLSX de origen
(`http://schemas.openxmlformats.org/spreadsheetml/2006/main`), la fila de cabecera
(`r="2"`) y una sola fila de datos (`t="inlineStr"` igual que en el original, con el
valor en texto en lugar del índice de `sharedStrings.xml`). Los nombres de campo son
los literales leídos del XLSX; nada se ha renombrado ni normalizado.

## Procedencia

| Fixture | Fichero de origen | URL exacta | Hoja | Fila |
|---|---|---|---|---|
| `unidad-organica.xml`   | `Listado Unidades AGE.xlsx` (1.255.373 bytes, sha256 `33e0970fe04ea3d00aa4e991f05848f989c5f9e200edda8b2ef34e50857a81b3`) descargado el 2026-11-30 08:25 GMT | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741` | `Unidades AGE V+T` | header 2, datos 5 (`E03168302`) |
| `ugep-unidad.xml`       | `Listado UGEP AGE.xlsx` (110.471 bytes, sha256 `afa4c548b59ed6e5cbe933d524a5bbd85d99983b97964ad05836efcd3fdcaa16`) descargado el 2026-11-30 08:32 GMT | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Listado%20UGEP%20AGE.xlsx?idIniciativa=238&idElemento=2888` | `UGEP AGE V` | header 2, datos 3 (`GE0013742`) |
| `oficina-servicios.xml` | `Catalogo-de-Servicios-de-Oficinas.xlsx` (9.459 bytes, sha256 `7419b33aa6724679c409a40c313c6bab31af9031148c459b1c4debe83d3b7176`) descargado el 2026-11-30 08:33 GMT | `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/Catalogo-de-Servicios-de-Oficinas.xlsx?idIniciativa=238&idElemento=2835` | `Catálogo Servicios Oficina` | header 1 fila 3 (`Oficina de Registro`) |

Descargas con HTTP 200, `User-Agent` `tramites-cli/0.0.0-spike
(+https://github.com/aam9063/tramites-cli)`, `Content-Type: application/octet-stream`,
`Content-Disposition: attachment; filename="…"` y **sin** cabecera `Last-Modified`.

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
