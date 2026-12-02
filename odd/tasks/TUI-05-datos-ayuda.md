# TUI-05 · Datos, ayuda y la cinta de la demo

Rama `tm/TUI-05-datos-ayuda`, contra `dev` (TUI-01 y TUI-03 dentro). Cierra la Ola 6 por lo que se
puede cerrar: la vista `5` Datos, la vista `?` Ayuda y la grabación de la demo. **TUI-04** (Trámites
y Oficinas) no entra: la fuente no trae esas fichas, y la tarea no se inventa.

## Specs

- **S1** — §5.4, literal: «`5` Datos (fecha de cada instantánea y `u` para actualizar)».
- **S2** — §5.4, literal: «`?` Ayuda».
- **S3** — §5.4, literal: «**Misma fuente de verdad.** Todo por `internal/app`; ninguna búsqueda ni
  cálculo propio.»
- **S4** — §5.4, literal: «**Verificación.** Tests del modelo de Bubbletea sin terminal y grabación
  VHS revisada a ojo. `CGO_ENABLED=0`.»
- **S5** — `AGENTS.md` §9: toda salida lleva `sources[]`, `meta.data_as_of` y `not_affiliated`; el
  aviso de orientativo y la falta de vinculación van también en la vista de ayuda.
- **S6** — La descarga se pide **dos veces**: `u` no descarga, abre la confirmación; `enter` en ella
  llama a `internal/app`, `esc` la cancela. Nunca se descarga por un roce de tecla, y mientras
  descarga la vista lo dice (`descargando…`). `data update` es una descarga con cortesía
  (`docs/ARRANQUE.md` §2.5) y la decide la persona.

## Qué se ve

**`5` Datos.** La instantánea tal como la cuenta `internal/app.DataStatus`: fecha (`data_as_of`),
antigüedad, aviso `stale_snapshot` cuando toca, los recuentos por familia, y la procedencia. Sin
instantánea, el error tipado `data_missing` con su pista, sin inventar fecha. `u` abre la
confirmación; `enter` ejecuta `internal/app.DataUpdate` y al volver se recarga el estado.

**`?` Ayuda.** Las teclas de la TUI, las cuatro presentaciones (texto, `--json`, MCP y ella misma),
el aviso de que el proyecto es independiente y sin vinculación con ninguna Administración, que no es
asesoramiento jurídico y que los plazos son orientativos porque manda la notificación y el órgano.
Cada línea copiada de donde ya vive: `docs/ARRANQUE.md` §1.1 y `AGENTS.md` §9.

**La cinta.** `assets/demo.tape` (nuevo, `vhs`) graba un recorrido corto: abrir, entrar en Plazos,
calcular el caso de `docs/ARRANQUE.md` §5.2, volver, entrar en Calendario y salir. Produce
`assets/demo.gif` y el README lo enlaza donde toque.

## Restricciones

- `internal/tui` solo habla con `internal/app`; no importa `internal/cli` ni `internal/plazos`
  (ARCH-01, test de arquitectura).
- Las llamadas a la app se inyectan como en TUI-03; ningún test necesita terminal ni red.
- Ningún test toca la red: `DataUpdate` se prueba con la función inyectada, nunca de verdad.
- Anchura exacta en celdas (40 a 140) y la misma cesión por altura que TUI-01 y TUI-03.
- La cinta no puede depender de un HOME real: usa `TRAMITES_DATA` con una instantánea de prueba o
  la vista que no necesita datos.
- Sin dependencias nuevas.

## Tasks

| ID | Tarea | Specs | Ruta |
|---|---|---|---|
| T1 | Vista `5` Datos: estado de la instantánea por `internal/app`, error tipado sin inventar fecha, `u` con confirmación y descarga por `internal/app`, recarga al volver | S1, S3, S6 | `internal/tui/` |
| T2 | Vista `?` Ayuda con teclas, presentaciones y los avisos de independencia, no asesoramiento y orientativo | S2, S5 | `internal/tui/` |
| T3 | Tests del modelo: carga y error de Datos, confirmación que no descarga, `enter` que descarga una vez, ayuda con sus tres avisos, anchuras a 40/60/100/140 | S4, S6 | `internal/tui/` |
| T4 | `assets/demo.tape`, ejecución de `vhs` y GIF resultante; enlace en el README | S4 | `assets/`, `README.md` |

## Lo que no entra

- TUI-04 (Trámites y Oficinas): sin fuente, no se inventa nada.
- Cualquier escritura o ampliación de datos más allá de `data update` ya existente.

## Log

- **L1** (propietario): «mergeá #42 y seguí con TUI-05».
- **L2** (estado). `dev` @ `8c37ffd`: armazón (TUI-01) y las vistas Plazos y Calendario (TUI-03).
  `internal/app` ya expone `DataStatus(DataStatusInput)` y `DataUpdate(DataUpdateInput)`;
  `vhs` está instalado en esta máquina y `assets/demo.tape` **no existe todavía**.
- **L3** (la cinta, y el límite de esta máquina). `assets/demo.tape` escrito y **validado** con
  `vhs validate`. La grabación **no se pudo hacer acá**: el shell que `vhs` levanta en este contenedor
  no puede ejecutar `./bin/tramites` («No such file or directory»), y las pocas ejecuciones que
  terminaron produjeron un GIF **en negro** con el error del shell dentro. Ese GIF se borró: un
  artefacto engañoso es peor que ninguno. Queda la cinta con su comando y la nota de cómo grabarla
  donde haya terminal de verdad; el enlace en el README espera a ese GIF. El código de las dos
  vistas (T1-T3) está completo y verde.
