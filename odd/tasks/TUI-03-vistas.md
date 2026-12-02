# TUI-03 · Las dos vistas que ya tienen datos: Plazos y Calendario

Rama `tm/TUI-03-vistas`, contra `dev` (con TUI-01 dentro). Entrega **TUI-03** de `docs/ARRANQUE.md`
§12. Las vistas de Trámites y Oficinas (TUI-04) esperan datos que la fuente todavía no trae; estas
dos se pueden hacer hoy con `internal/app`.

## Specs

- **S1** — §5.4, literal: «`3` Plazos (calculadora interactiva: fecha, cantidad, unidad y ámbito; el
  calendario del mes se redibuja con `←`/`→`), `4` Calendario (inhábiles por año y ámbito)».
- **S2** — §5.4, literal: «`?` Ayuda. `esc` vuelve al menú.»
- **S3** — §5.4, literal: «**Misma fuente de verdad.** Todo por `internal/app`; ninguna búsqueda ni
  cálculo propio.»
- **S4** — §5.4, literal: «**Verificación.** Tests del modelo de Bubbletea sin terminal y grabación
  VHS revisada a ojo. `CGO_ENABLED=0`.»
- **S5** — Carga asíncrona con su estado: cada vista muestra `cargando…` mientras espera, el error
  tipado de `internal/app` cuando falla (`calendar_missing` con su mensaje y su pista) y **nunca** un
  número inventado: sin resultado, la vista no dibuja vencimiento.
- **S6** — Todo lo que la vista dibuja sale de `internal/app`: el sobre del plazo (regla, inicio,
  días saltados con motivo y fuente, vencimiento, estado), el calendario (`days`,
  `weekly_non_working`, procedencia y `data_as_of`). La vista no calcula fechas ni audita festivos.

## Teclas y campos (el contrato que fijan los tests)

Menú → vista: `3` abre Plazos, `4` abre Calendario. En cualquier vista, `esc` vuelve al menú y
`q`/`ctrl+c` salen.

**Plazos.** Cuatro campos, en este orden: `fecha` (`AAAA-MM-DD`, dígitos y `-`), `cantidad`
(dígitos), `unidad` y `ámbito`.

- `tab` y `shift+tab` (o `↓`/`↑`) mueven el foco entre los cuatro campos; el foco se ve.
- En `unidad`, `space` cicla `business_days` → `calendar_days` → `months` → `years`.
- En `ámbito`, `space` cicla `state` → `region:AN` → `region:AR` → `region:AS`.
- `enter` en cualquier campo calcula; mientras espera, `cargando…`.
- `←`/`→` mueven el mes del calendario dibujado (sin recalcular el plazo: el calendario es del mes
  que se está mirando).
- Un campo inválido no calcula: dice qué falta (`fecha` con forma inválida, `cantidad_profile` < 1).
  El motor ya rechaza lo demás; la vista no duplica reglas.

**Calendario.** Cifras y `←`/`→` cambian el año; `space` cicla el ámbito; `enter` recarga.

## Restricciones

- `internal/tui` **puede** importar `internal/app` y **no** puede importar `internal/cli` (ARCH-01).
- Las llamadas a `internal/app` se **inyectan** en el modelo (`Deadline func(...)`, `Calendar
  func(...)`): los tests las sustituyen y ningún test necesita terminal.
- Dibujo: el marco de TUI-01, sin medidas nuevas; toda anchura por `Width` (celdas). El calendario
  se dibuja como la salida legible de `calendar`/`deadline` ya lo hace: la rejilla de un mes, con
  sábados y domingos marcados y los festivos declarados con su motivo.
- Ningún texto nuevo de asesoramiento: el aviso de orientativo y la procedencia viajan desde
  `internal/app`; la vista no los reescribe ni los resume.
- Sin dependencias nuevas.

## Tasks

| ID | Tarea | Specs | Ruta |
|---|---|---|---|
| T1 | Cableado de las vistas: `3` y `4` abren su vista, `esc` vuelve al menú, estado de carga y de error por vista | S1, S2, S5 | `internal/tui/` |
| T2 | Vista Plazos: cuatro campos editables con foco, ciclos de unidad y ámbito, `enter` calcula por `internal/app`, resultado con regla, inicio, días saltados y vencimiento | S1, S3, S5, S6 | `internal/tui/` |
| T3 | Calendario del mes en Plazos con `←`/`→` y los inhábiles marcados; vista Calendario con año, ámbito, meses agrupados y procedencia | S1, S3, S6 | `internal/tui/` |
| T4 | Tests del modelo sin terminal: teclas y foco, ciclo de unidad y ámbito, cálculo con la app inyectada (resultado, `calendar_missing` y campo inválido), cambio de mes y de año, anchura de cada pantalla a 40/60/100/140 | S4, S5, S6 | `internal/tui/` |
| T5 | Mapa de funcionalidades y documentación de la TUI al día | — | `docs/feature-map.md` |

## Lo que no entra

- Trámites y Oficinas (TUI-04): no hay fuente con esas fichas todavía.
- Datos y ayuda (TUI-05) y la grabación VHS.
- Escribir o ampliar calculadoras: si falta una regla, se para y se pregunta (`AGENTS.md` §4).

## Log

- **L1** (propietario): «mergeá #41 y seguí con TUI-03».
- **L2** (estado). TUI-01 dentro de `dev` @ `2b81faf`: marco, tema, banner, menú, puerta del TTY y
  adaptación a la altura. `internal/app` ya expone los dos casos de uso que estas vistas consumen:
  `Deadline(DeadlineInput)` con `Status`, `StartsOn`, `Skipped[]` y `Deadline`, y `Calendar(...)`.

- **L3** (implementación, T1-T4 en `tm/TUI-03-vistas`): las dos vistas viven sobre `internal/app`
  inyectado (`Model.Deadline`, `Model.Calendar`; `New` cablea los reales). Plazos: cuatro campos con
  foco (`tab`/`shift+tab`/`↓`/`↑`), ciclos de unidad y ámbito con `space` (exactamente los valores
  del contrato), `enter` calcula, entrada inválida no llama a la app y dice qué falta; el resultado
  dibuja regla, artículos, inicio, cada día saltado con motivo y fuente, vencimiento y el aviso
  orientativo que el sobre de `internal/app` ya trae. La rejilla del mes se mueve con `←`/`→` sin
  recalcular el plazo: el calendario se pide por año y ámbito, y una respuesta de un mes o ámbito que
  la vista ya dejó se descarta. Calendario: año con cifras y `←`/`→`, ámbito con `space`, `enter`
  recarga, meses agrupados con sus inhábiles (los de regla semanal en una línea, los declarados con
  motivo y fuente) y la línea de procedencia y `data_as_of` del resultado. Cada vista trae su propio
  estado de carga y de error (S5): `cargando…` en vuelo, mensaje y pista del error tipado verbatim,
  y sin resultado no se dibuja vencimiento. Anchura de cada pantalla comprobada en celdas a
  40/60/100/140 y altura con el mismo orden de renuncia (decoración antes que información). Falta
  por outside T5 y la grabación VHS, que no entran en esta entrega.
- **L3** (revisión y cierre). Ronda de corrección de la revisión independiente: el fallo mayor era
  la respuesta del plazo **sin identidad de petición** (dos `enter`, o `enter`+`esc`+`3`, podían
  pintar un cálculo viejo bajo campos nuevos); ahora la vista captura la entrada, la lleva en el
  mensaje y descarta la que no coincide. Además: gemelo del test del mes, todos los avisos en
  pantalla y **sin el código de máquina** (`orientative:` no lo imprime la salida legible), la línea
  de `artículos` cuando la regla no los nombra, el pie de procedencia con `datos al`, el año tecleado
  visible y el comentario del corte a altura 7 corregido. La rejilla duplicada con `internal/output`
  va al backlog como `REF-09`. Informe en `odd/reviews/TUI-03.md`.
