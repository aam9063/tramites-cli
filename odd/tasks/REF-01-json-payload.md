# REF-01 · La carga del plazo en el sobre JSON

- **Estado**: abierta
- **Origen**: `odd/backlog.md` REF-01, hallazgo 1 del review de CMD-01
- **Criterio de aceptación**: `tramites deadline --json` responde «cuándo vence» y por qué, validado contra `schemas/`

## Specs

### S1 — La forma que manda el arranque

De `docs/ARRANQUE.md` §4.3, literal:

> ```json
> {
>   "schema_version": 1,
>   "input": {"from": "2026-12-18", "amount": 10, "unit": "business_days", "scopes": ["state", "region:CV"], "extra_non_working": []},
>   "rule": "Ley 39/2015, art. 30.2 y 30.4",
>   "starts_on": "2026-12-21",
>   "deadline": "2027-01-05",
>   "skipped": [
>     {"date": "2026-12-25", "reason": "Natividad del Señor", "source": "BOE-A-2025-23702"},
>     {"date": "2027-01-01", "reason": "Año Nuevo", "source": "BOE-A-2026-23826"}
>   ],
>   "status": "computed",
>   "warnings": ["Orientativo. Manda lo que diga la notificación y el órgano."],
>   "sources": [ ... ]
> }
> ```

Los campos de la carga van **en el nivel superior**, junto a `schema_version`, `sources` y `warnings`;
no dentro de un objeto `data`.

### S2 — El marco del sobre

De `docs/ARRANQUE.md` §6.1: `schema_version`, `meta.data_as_of`, `sources[]` y `warnings[]`. El marco y
la carga se funden en un solo objeto.

### S3 — Contrato estable

De `docs/ARRANQUE.md` §3, P-10, literal:

> | P-10 | **Contrato estable.** JSON con `schema_version`; cambios en PR aparte. El MCP devuelve el mismo JSON que `--json`. |

Es decir: este cambio mueve `schema_version` a **2**, y el MCP heredará exactamente esta forma.

### S4 — Los códigos no cambian

De `docs/ARRANQUE.md` §6.3: el sobre de **error** no cambia de forma. Solo el de éxito gana la carga.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Tipos del plazo en `internal/model` (entrada, regla, inicio, vencimiento, días saltados, estado) | S1 | `internal/model/` | — |
| T2 | `internal/app` compone el objeto único: marco del sobre + carga | S1, S2 | `internal/app/` | — |
| T3 | `schema_version` a 2 y `schemas/` con la forma nueva, validando la salida real | S3 | `schemas/` | — |
| T4 | Golden del `--json` completo y test que lo valida contra el esquema | S1, S3 | `testdata/render/` | — |
| T5 | Actualizar el mapa de funcionalidades y la nota de «trampas» que decía que la carga no viajaba | S3 | `docs/feature-map.md` | — |

## Reglas para quien lo ejecute

- **El motor no se toca.** Si `internal/app` no tiene el dato, se saca de `app.DeadlineResult`, que ya lo
  lleva.
- Un `null` nunca sustituye a un dato que existe; lo que no exista se omite o va a `null` **como diga el
  arranque**, y se dice cuál se eligió.
- Los avisos y las fuentes siguen siendo los del marco; no se duplican dentro de la carga.
- Las fechas en ISO 8601; la hora, con zona, si alguna vez viaja.
- Sin red, `CGO_ENABLED=0`, `make check` verde.

## Log

### L1 — Decisión del propietario (2026-11-30)

> ok a todo

Sobre la lista que incluía cerrar el hueco del JSON como tarea rastreada.
