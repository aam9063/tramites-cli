# UNIT-01 · `unit show` / `unit tree` y la herramienta `ver_unidad`

Rama `tm/UNIT-01-unit-show`, contra `dev`. Cierra la parte de la Ola 5 que **tiene datos**:
`docs/ARRANQUE.md` §6.6 nombra ocho herramientas y cinco no existen; de esas, solo `ver_unidad`
puede construirse hoy.

## Specs

- **S1** — «`office search [--province] [--municipality] [--kind registro] [--unit <dir3>]` ·
  `office show <dir3>` · `unit show <dir3>` · `unit tree <dir3>`» (`docs/ARRANQUE.md` §5.1).
- **S2** — «`ver_unidad` ↔ `unit show --json` (con tree opcional)» (`docs/ARRANQUE.md` §6.6).
- **S3** — Campo de unidad: «`dir3, name, level, parent_dir3, root_dir3, administration,
  status`» (`docs/ARRANQUE.md` §4.2).
- **S4** — «Los textos del SIA y DIR3 se conservan literales; lo ausente es `null`» y «toda salida
  lleva `sources[]` con la cita que exige cada fuente, `meta.data_as_of`» (`AGENTS.md` §9).
- **S5** — `data_missing` (código 4) sin instantánea y `not_found` (código 4) para una unidad que no
  está (`docs/ARRANQUE.md` §6.3).
- **S6** — Decisión del propietario (L1): **`office search` y `office show` no entran**, porque
  `docs/fuentes.md:17-18` dice que la descarga en bloque no trae oficinas: construirlas sería
  inventar direcciones. Su herramienta espera a una fuente que las traiga.
- **S7** — Verificación ejecutando el binario y `make check` en verde (L1).

## Restricciones

- **Nada inventado en el árbol**: si un padre no está en la instantánea, el nodo viaja con su nombre
  y `in_snapshot: false`; el árbol no rellena huecos.
- El motor de búsqueda no se toca: `unit show` lee por identificador, no busca.
- La carga nueva no puede pisar claves existentes del sobre (`status` ya es del plazo; el estado de
  la unidad viaja como `state`).
- `internal/app` es la única puerta: `unit` no importa `store` ni `source` desde `cli`/`mcp`.

## Tasks

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | `model.UnitPayload` + `UnitRef` + `UnitNode`, colgado del sobre como los otros (claves disjuntas) y añadido a `schemas/envelope.schema.json` | S3, S4 | `internal/model/`, `schemas/` | A |
| T2 | `app.Unit(UnitInput)`: instantánea y sello, `store.Get` de la unidad, campos literales del `Body`, `not_found`/`data_missing` | S3, S4, S5 | `internal/app/unit.go` | A |
| T3 | Árbol: cadena de padres hasta la raíz, con `in_snapshot` honesto, tope de profundidad y guarda de ciclos | S3, S4 | `internal/app/unit.go` | A |
| T4 | `unit show <dir3>` y `unit tree <dir3>` (legible + `--json`), goldens, ancho y regeneración de `docs/cli-spec.md` | S1, S7 | `internal/cli/` | B |
| T5 | Herramienta `ver_unidad` con `tree` opcional y paridad de bytes con `--json` | S2, S7 | `internal/mcp/` | C |
| T6 | Mapa de funcionalidades, `docs/mcp.md`, informe `odd/reviews/UNIT-01.md` | S6 | `docs/`, `odd/` | C |

## Log

- **L1** (petición del propietario, verbatim):

  > continua y termina el mcp si

  y su elección ante el hueco de datos: «Hacer `unit show`/`unit tree` + `ver_unidad`».

- **L2** (mapa, explorador `mx4t2dws-a-vd9v`). El store solo escribe tres familias
  (`dir3_unit`, `dir3_ugep`, `dir3_service`, `internal/source/dir3import.go:29-31`) y **ninguna
  oficina**: `docs/fuentes.md:17-18` («La descarga en bloque actual no incluye oficinas con su
  ficha») y `:176-177` (el catálogo de servicios es «la única tabla de oficinas que existe en la
  descarga: códigos de servicio, no oficinas»). El cuerpo de una unidad son 13 líneas `clave: valor`
  (`internal/source/dir3docs.go:70-83`), con `C_ID_DEP_UD_SUPERIOR`/`C_ID_DEP_UD_PRINCIPAL` y sus
  nombres, y la jerarquía viaja «to be reconstructed by its readers, never filled in here». No hay
  carga JSON escrita para `office`/`unit`: se define aquí con claves disjuntas.

- **L3** (decisiones de diseño). `unit show` y `unit tree` son dos comandos y un solo caso de uso
  (`WithTree`), que es lo que la herramienta necesita para su `tree` opcional. El estado viaja como
  `state` porque `status` ya lo ocupa el plazo. El árbol va de la raíz a la unidad, y cada nodo dice
  si está en la instantánea.
- **L4** (cortes B y C, revisión y cierre). Comandos `unit show`/`unit tree` con la página legible
  y 26 goldens del mecanismo del repo; `ver_unidad` con paridad de bytes en las dos variantes;
  `docs/cli-spec.md` regenerado (406 líneas) y el sobre de `unit` validado contra el esquema.
  Revisión nativa acotada a `dev` (linaje `review-7d3a01bb09d691bf`, 44 ficheros, 2247 líneas,
  medio, otro modelo): aprobada, con R2-001 y R2-003 aplicados y R2-002 documentado. Verificador
  independiente: un `should-fix` (la validación del esquema) aplicado; su informe llegó degradado al
  final y se declara. **Error de proceso**: el corte A se commiteó en `dev` por no crear la rama
  antes; reparado en el mismo commit y `dev` devuelto a `origin/dev`.
