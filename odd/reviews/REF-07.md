# Informe de review: REF-07

- **Revisor**: `gentle-ai-verify` (contexto limpio, solo lectura). Además el agente orquestador
  ejecutó el lector contra el fichero real y probó el test rompiéndolo.
- **Fecha**: 2026-12-02
- **Alcance**: `dev..f194d33` sobre `fix/REF-07-colas` — 20 líneas en `internal/source/dir3`
  (`services.go`, `services_test.go`). `internal/source` es paquete de riesgo alto (`AGENTS.md`
  §5.4), así que va con verificador independiente; `assess` de RDD no lo abrió por debajo del
  presupuesto y así se declara.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| note · corregido | `internal/source/dir3/services_test.go` | El subtest de la celda de cola vacía fijaba en realidad una celda **ausente**: el escritor de fixtures omite los valores vacíos. La conducta es la misma (`TrimSpace`), pero el comentario prometía más de lo que el test hace. | Comentario corregido: fija el caso que la fuente tiene de verdad —tres celdas y ninguna cuarta— y dice por qué es lo mismo para el lector. |
| note · aceptado | — | El verificador encontró el commit ya subido a mitad de su revisión. Comprobó que es **byte a byte** el diff que estaba revisando (`cd90a47..13e66be`), así que su evidencia aplica al commit entregado. | Se registra aquí; no hay nada que arreglar. |

## Lo verificado, con evidencia

- **La aritmética**: el bucle empieza en el índice de slice de la columna **D** (no C) y nombra la
  columna en 1-based; una celda de cola vacía sigue siendo válida.
- **El fichero real** (`/tmp/dir3probe/servicios.xlsx`, sha256 `7419b33a…d3b7176`): el lector devuelve
  los **15 códigos** de siempre y todas las filas miden tres celdas — no hay nada más allá de la C,
  que es exactamente la forma registrada.
- **La convención**: el chequeo nuevo hace lo mismo que `headerMatchesFrom` con las columnas de cola
  de la cabecera; es la misma regla, no una segunda inventada.
- **El test muerde**: mover el bucle una columna a la izquierda rechaza todos los registros y rompe
  la suite entera; quitarlo hace fallar el test nuevo.
- `make check` entero en `==> check: OK`.

## Veredicto

**Aprobado**, sin blockers. El cambio cierra el hueco que el backlog describía —una columna nueva se
leía en silencio— sin apretar más de lo que la forma registrada permite, y el fichero real sigue
leyéndose igual.

### No verificado

- El caso de una celda de cola **presente y vacía** en el XLSX: exigiría una fixture a nivel de XML;
  el lector la trata igual (`TrimSpace`), y la fuente no la usa.
- La descarga real por red: la cortesía de §2.5 lo prohíbe para verificar.
