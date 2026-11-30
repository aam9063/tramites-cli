# CAL-01 · Carga y validación de `data/calendarios/`

- **Estado**: abierta (documento preparado; no se empieza hasta que PLZ-01 entrega A)
- **Depende de**: SPIKE-03 (cerrada: AGE 2026 y 2027 transcritos)
- **Criterio de aceptación**: validación en CI; cada día con fuente
- **Riesgo**: alto (`internal/calendar` está en `AGENTS.md` §5.4)

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila CAL-01, literal:

> | CAL-01 | Carga y validación de `data/calendarios` (riesgo alto) | SPIKE-03, CORE-01 | Validación en CI; cada día con fuente |

### S2 — Qué valida

De `AGENTS.md` §5.1, literal:

> Cada día de `data/calendarios/` tiene fecha válida, motivo y URL oficial, sin duplicados

### S3 — Pureza

De `docs/ARRANQUE.md` §8.2: `internal/calendar` es puro: no `net/http`, no `os`, no `time.Now`. Leer
los ficheros del repositorio y compilarlos en el binario es trabajo de otro sitio (el `go:embed` y la
carga de ficheros viven en la capa que los sirve); el paquete recibe datos, no rutas.

### S4 — Sin calendario no hay vencimiento

De `AGENTS.md` §9: «Nunca inventes un día inhábil ni un calendario. Sin calendario, `calendar_missing`
o `assumed`.»

### S5 — El YAML que existe

Los ficheros de `data/calendarios/<año>/state.yaml` llevan: `scope`, `year`, `source` (resolution,
identifier, publication_date, url, attribution, transcription_date, document_updated_at),
`weekly_non_working` y `days[]` con `date`, `reason`, `url` por día.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Tipo del calendario en el dominio y su índice por año y ámbito | S3, S5 | `internal/calendar/` | — |
| T2 | Validación: fecha válida, motivo y URL por día, sin duplicados, sin días en fin de semana | S2, S5 | `internal/calendar/` | — |
| T3 | Carga de YAML a ese tipo, con los errores tipados que espera el motor | S1, S5 | `internal/calendar/` | — |
| T4 | Consulta que responde «¿es inhábil este día para este ámbito, y por qué?» para el motor | S3, S4 | `internal/calendar/` | — |
| T5 | Conectar la validación a `scripts/check.sh`, sustituyendo el `PENDIENTE` de calendarios | S1 | `scripts/check.sh` | — |

## Reglas para quien lo ejecute

- Un día sin motivo o sin URL es un error de validación, no un aviso.
- **La regla semanal es obligatoria**: el motor delega la condición de sábado y domingo enteramente en
  el calendario, así que uno que no la declare convertiría un domingo en vencimiento sin quejarse
  (el verificador de PLZ-01 lo reprodujo). El validador debe rechazar un calendario sin
  `weekly_non_working`.
- **Ningún día puede llegar al motor sin motivo**: la consulta devuelve siempre un motivo no vacío, y
  el validador lo garantiza en origen.
- Si un fichero declara una fecha que no existe (31 de febrero), es error.
- La consulta no adivina: si no hay calendario para ese año o ámbito, lo dice, y el motor devolverá
  `calendar_missing`.
- Sin red, `CGO_ENABLED=0`.

## Log

### L1 — Preparado a partir de la instrucción del propietario (2026-11-30)

> ok a todas tus recomendaciones

### L2 — Dos requisitos que llegan desde PLZ-01 (2026-11-30)

La verificación independiente de la entrega A del motor encontró dos huecos que solo duelen con
calendarios reales, y este es el paquete que los va a servir:

1. El motor acepta hoy un día inhábil **sin motivo** si el calendario lo declara así, y eso rompe la
   restricción dura de que todo día saltado lleve motivo. Se cierra en origen: el validador rechaza el
   día sin motivo y la consulta nunca devuelve uno vacío.
2. La condición de sábado y domingo se delega **entera** al calendario. Uno que no la declare convierte
   un domingo en vencimiento en silencio. Por eso `weekly_non_working` pasa a ser obligatorio y el
   validador lo exige.

