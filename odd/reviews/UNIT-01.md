# Informe de review: UNIT-01

- **Revisores**: `gentle-ai-verify` (contexto limpio, solo lectura) y la **revisión nativa de RDD**
  acotada al work unit (linaje `review-7d3a01bb09d691bf`, tres lentes, otro modelo). Además, el
  agente orquestador ejecutando el binario.
- **Fecha**: 2026-12-01
- **Alcance revisado**: `dev..` sobre `tm/UNIT-01-unit-show` — 44 ficheros, 2247 líneas (cuatro
  commits: caso de uso + modelo + esquema, comandos + goldens, herramienta MCP, validación del
  sobre). `internal/app` y `internal/mcp` son paquetes de riesgo alto.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | internal/output/jsonschema_test.go | El golden del sobre de `unit` **no se validaba contra `schemas/`**: la restricción dura de `AGENTS.md` §5.1 quedaba a medias para esta carga. | Los dos goldens (`show` y `tree`) pasan por la misma comprobación. Probado rompiéndolo: una clave inventada en el golden da «unknown property» y vuelve a verde al restaurar. |
| minor · corregido | internal/cli/unit.go | **R2-001 (nativa)**: «Highly duplicated wiring logic between `NewUnitShowCommand` and `NewUnitTreeCommand` obscures maintenance and invites drift.» Cierto: los dos comandos solo diferían en nombre, ayuda y `WithTree`. | Un constructor compartido `newUnitCommand(use, short, long, withTree)`; el resto es un solo camino. |
| minor · corregido | internal/app/unit.go `unitHierarchy` | **R2-003 (nativa)**: «Shadowing `fields` parameter inside `unitHierarchy` loop reduces traceability». | Renombrado a `ancestor`: ahora se ve qué mapa se lee. |
| note | internal/cli/render_unit.go | **R2-002 (nativa)**: el filtrado condicional de campos vacíos hace que la página no muestre siempre las mismas filas. | Deliberado y determinista por registro: un campo ausente no se imprime en vez de imprimirse vacío. Se documenta aquí, no se cambia el comportamiento. |
| note · declarado | — | El informe del verificador independiente llegó **degradado al final** (texto roto del modelo). Su sustancia (F1 corregido; F2-F4 notas) se conserva; lo que no pudo leer no se usa. | Se asume la pérdida y se verifica aquí lo que él no podía: gate de arquitectura, `make check` y el binario. |

## Un error de proceso, mío y no del código

El corte A se commiteó **directamente en `dev`** porque no creé la rama antes de la primera
escritura: justo lo que `AGENTS.md` §6.1 prohíbe. Lo detectó el worker al comprobar el árbol. Se
reparó creando `tm/UNIT-01-unit-show` en ese mismo commit y devolviendo `dev` a `origin/dev`
(`8a6bdff`); nada se perdió y `dev` quedó limpio. La regla que faltaba en mi rutina: **la rama se
crea antes de la primera escritura, no después**.

Comprobado y **sin** hallazgo, ejecutando:

- `unit show` sirve los campos **literales** de DIR3 —`Estado: V`, `Administración: 1`, `MN` sin
  interpretar— y un valor ausente viaja ausente, no en cero.
- El árbol marca el ancestro que la instantánea no tiene (`no · fuera de la instantánea`), conserva
  el nombre que declaró su hijo y **detiene** la caminata; la guarda de ciclos termina.
- La página aguanta 40–140 celdas en las dos variantes, y los goldens a 100/60/52 en color y ASCII
  salen del mecanismo del repositorio, no a mano.
- `ver_unidad` responde **los mismos bytes** que `unit show --json` y que `unit tree --json`.
- `docs/cli-spec.md` regenerado (406 líneas) y su gate en verde; listado MCP real:
  `['calcular_plazo', 'dias_inhabiles', 'estado_datos', 'ver_unidad']`.
- `make check` entero en `==> check: OK`.

## Veredicto

**Aprobado** por las dos vías, con la autoridad nativa quemada
(`gentle-ai.review-acknowledged/v1`). El `should-fix` del verificador y dos de los tres avisos de la
nativa están aplicados; el tercero se documenta como decisión.

### No verificado

- `office search` y `office show`: **no existen y no pueden existir** con esta fuente
  (`docs/fuentes.md:17-18`); su herramienta espera a una descarga que traiga oficinas.
- La importación real con red: la cortesía §2.5 prohíbe descargar como verificación.
- El runner de macOS/Windows del CI: lo dirá el PR.
