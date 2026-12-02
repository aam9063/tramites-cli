# SRC-03 · El catálogo de servicios tiene la forma que siempre tuvo

Rama `tm/SRC-03-servicios-fila2`, contra `dev`. Arregla una **lectura equivocada** nuestra, no un
cambio de la fuente.

## Specs

- **S1** — `data update` falla con `source_changed` en `Catalogo-de-Servicios-de-Oficinas.xlsx`:
  «sheet Catálogo Servicios Oficina row 1: got [], want ["Cod." "Servicio"]».
- **S2** — El **sha256 del fichero es idéntico** al registrado el 2026-11-30
  (`7419b33aa6724679c409a40c313c6bab31af9031148c459b1c4debe83d3b7176`, 9.459 bytes): la fuente no
  cambió. Lo que estaba mal era nuestra descripción de su forma y la fixture que la copiaba.
- **S3** — Forma real, medida hoy sobre los bytes del fichero: **fila 1 vacía; cabecera `Cod.`/
  `Servicio` en B2/C2; fila de anchos `A(2)`/`A(50)` en B3/C3; primer servicio en B4/C4**
  (`1` → `Oficina de Registro`), 15 códigos. La columna A está vacía: la tabla empieza en B.
- **S4** — `docs/fuentes.md` y `testdata/dir3/README.md` tienen que decir la forma real con su fecha de
  verificación y el sha256; la fixture `oficina-servicios.xml` hoy declara «header 1, fila 3» y dibuja
  la cabecera en A1, que es falso.

## Restricciones

- **Una sola forma documentada**; lo demás se rechaza con mensaje claro. No ampliar tolerancias.
- La fila de anchos **no es un registro**: si se leyera publicaría un servicio llamado `A(2)`.
- Los ayudantes del paquete son **1-based**: `cellAt(cols,pos)` y `headerMatchesFrom(cols,want,start)`
  (ver `units.go`, que ya lee bien su fichero real con `headerMatchesFrom(..., 2)`).
- Sin red. Si existe `/tmp/dir3probe/servicios.xlsx`, se puede comprobar el lector contra el fichero
  real una vez; si no existe, se declara y se usan los bytes registrados.

## Tasks

| ID | Tarea | Specs | Ruta |
|---|---|---|---|
| T1 | `services.go`: cabecera en fila 2 desde la **columna 2**, código en columna 2 y nombre en 3; la fila de anchos `A(<n>)` bajo la cabecera se salta | S3 | `internal/source/dir3/services.go` |
| T2 | Tests: la forma real da los 15 códigos; la fila de anchos no genera `A(2)`; cabecera en otra fila se rechaza; sin código se rechaza | S3 | `internal/source/dir3/services_test.go` |
| T3 | Fixture real: `oficina-servicios.xml` con las filas 2-4 (cabecera B2/C2, anchos B3/C3, registro B4/C4) y su note al día | S2, S4 | `testdata/dir3/` |
| T4 | La forma real en `docs/fuentes.md` y en el README de `testdata/dir3/`, con fecha y sha256 | S2, S4 | `docs/`, `testdata/dir3/` |

## Log

- **L1** (propietario): «Confirmar la forma y arreglarlo».
- **L2** (medición). Fichero descargado una vez hoy con User-Agent honesto y abierto por dentro:
  `B2=Cod.`, `C2=Servicio`, `B3=A(2)`, `C3=A(50)`, `B4=1`, `C4=Oficina de Registro`, 17 filas, una
  hoja `Catálogo Servicios Oficina`. El sha256 coincide con el registrado: mismo fichero.

- **L3** (verificación y cierre). Medido sobre los bytes reales (`/tmp/dir3probe/servicios.xlsx`,
  sha256 `7419b33a…d3b7176`, 9.459 bytes: el mismo fichero del 2026-11-30, `dimension` `B2:C18`,
  17 `<row>`): el lector nuevo devuelve los **15 códigos** y ningún servicio fantasma; el lector
  anterior sobre ese mismo fichero falla con `dir3: unexpected sheet header (source_changed): sheet
  "Catálogo Servicios Oficina" row 1: got [], want ["Cod." "Servicio"]` — la S1 reproducida y
  corregida. La celda del nombre del código 15 trae el código repetido y seis espacios
  (`15      Oficina ORD`): las celdas se conservan literales, así que se publica tal cual y queda
  dicho en `docs/fuentes.md`, no limpio. `make check` en `==> check: OK`, incluidas las fixtures de
  `internal/source` y `internal/app`, que dibujaban la forma falsa y hubo que corregir con el lector.

- **L4** (revisión y cierre). Work unit único de 417 líneas en dos commits (apertura de la tarea y
  corrección), dentro del corte revisable de ~400 con tests y docs al lado del comportamiento.
  Revisión nativa de RDD acotada a `dev` con tres lentes (linaje `review-0fba942914ee1937`, otro
  modelo): aprobada, autoridad quemada; su único hallazgo es informativo y favorable. Verificador
  independiente (`gentle-ai-verify`, contexto limpio): S1-S4 cumplidas con evidencia sobre el
  fichero real. Dos hallazgos preexistentes declarados en `odd/reviews/SRC-03.md`; el que tiene
  trabajo detrás va al backlog como `REF-07` para no revisar otro candidato después del cierre.
