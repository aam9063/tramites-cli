# CMD-01b · El comando `calendar`

- **Estado**: abierta (segunda mitad de CMD-01)
- **Depende de**: CMD-01a (cerrada: `deadline` en `dev`), CAL-01 (cerrada)
- **Criterio de aceptación**: golden; verificación en el binario

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila CMD-01, literal:

> | CMD-01 | `deadline` y `calendar` con calendario dibujado y explicación | PLZ-01 | Golden; verificación en el binario con los casos de referencia |

`deadline` está hecho. Falta `calendar`.

### S2 — El comando

De `docs/ARRANQUE.md` §5.1, literal:

> `calendar --year 2027 --scope state[,region:XX]` — Días inhábiles de un año y ámbito, con su fuente

### S3 — Procedencia

De `AGENTS.md` §9: toda salida lleva `sources[]` con la cita que exige cada fuente, y `meta.data_as_of`.
Cada día inhábil con su motivo y su fuente, como en `deadline`.

### S4 — Mismo contrato JSON

De `docs/ARRANQUE.md` §6.1 y P-10: con `--json`, un único valor con `schema_version: 2` y la carga del
comando en el nivel superior, igual que `deadline`. El MCP devolverá lo mismo.

### S5 — Lo que no hay, se dice

De `AGENTS.md` §9 y del comportamiento ya probado en `deadline`: un año o un ámbito sin calendario
transcrito es `calendar_missing` con salida 4, nunca una lista vacía que parezca «no hay inhábiles».

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | `internal/app`: caso de uso que devuelve los días inhábiles de un año y ámbito, con motivo y fuente | S2, S3 | `internal/app/` | — |
| T2 | `internal/cli`: comando `calendar`, ayuda en inglés, errores tipados | S2 | `internal/cli/` | — |
| T3 | Salida legible: los días del año agrupados por mes, con motivo y fuente, y el pie de procedencia; el año entero, no doce calendarios dibujados | S2, S3 | `internal/cli/` | — |
| T4 | `--json` con la carga del comando y `schema_version: 2`; `schemas/` actualizado si hace falta | S4 | `schemas/` | — |
| T5 | Goldens a 100 y 60 columnas, color y ASCII, y el JSON; mapa de funcionalidades | S2, S4 | `testdata/render/`, `docs/` | — |

## Reglas para quien lo ejecute

- **No dupliques el renderizador**: usa las piezas de `internal/output` y, si hace falta una tabla nueva,
  que sea una pieza reutilizable, no una copia.
- Un año sin calendario para ese ámbito es `calendar_missing` (4). Un año con calendario devuelve sus
  días, y si no tiene ninguno lo dice con una lista vacía **y** el marco de procedencia, no con silencio.
- Nada de red, `CGO_ENABLED=0`, `make check` verde, `docs/feature-map.md` al día en el mismo PR.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> ok a todo
