# TUI-01 · El marco, el tema y la puerta del TTY (con la puerta de salida)

Rama `tm/TUI-01-marco`, contra `dev`. Entrega **TUI-01** de `docs/ARRANQUE.md` §12 y la parte de
**TUI-02** sin la cual lo primero no es entregable: un marco que se dibuja en una terminal y no se
puede cerrar no es un entregable, es una trampa.

## Specs

- **S1** — `docs/ARRANQUE.md` §5.4, literal: «**Cuándo se abre.** `tramites` sin argumentos con stdin
  y stdout en terminal; en tubería, CI o agente, la ayuda. Nunca dibuja sin TTY.»
- **S2** — §5.4, literal: «**Estilo.** Marco con borde redondeado ensamblado con anchura exacta en
  celdas, barra de título con vista y filtros activos, barra de atajos que se degrada por prioridad
  (`q salir` nunca desaparece), recorte nítido del banner en las pantallas de datos, paleta oscura
  propia.»
- **S3** — §5.4, literal: «**Apertura.** Banner a color con el `tools/img2blocks.go` de trafico-cli,
  `TRAMITES-CLI` encima del dibujo, menú de inicio con descripciones. `q`, `esc` y `ctrl+c` salen.
  **Dibujo original** (por ejemplo, una ventanilla con un sello), sin escudos ni logos
  institucionales (H-04).»
- **S4** — §5.4, literal: «**Misma fuente de verdad.** Todo por `internal/app`; ninguna búsqueda ni
  cálculo propio.»
- **S5** — §5.4, literal: «**Verificación.** Tests del modelo de Bubbletea sin terminal y grabación
  VHS revisada a ojo. `CGO_ENABLED=0`.»
- **S6** — Barra de atajos por prioridad, con este orden y sin excepción: `q salir` > `esc volver` >
  `? ayuda`. A 40 celdas solo cabe `q salir`; el resto entra cuando cabe entero, nunca a medias.

## Restricciones

- `internal/tui` **no importa `internal/cli`** (ARCH-01) y no calcula plazos, calendarios ni
  búsquedas: pide a `internal/app` (S4).
- El marco se mide en **celdas**, no en bytes ni en runas: un acento o un `─` ocupan una celda y no
  dos. La única fuente de anchura es `github.com/charmbracelet/x/ansi` (ya en el stack).
- El banner es **original**: ningún escudo, logo ni color institucional (H-04). Se recorta con
  `…` cuando no cabe entero, nunca se parte una palabra por la mitad.
- Sin TTY no se dibuja: la ayuda de siempre, código 0 (S1). Y con TTY nunca se escribe nada por
  stdout que no sea el programa de Bubbletea.
- `CGO_ENABLED=0` y `bubbletea` en `go.mod`; ya está en el stack de `AGENTS.md` §9, así que no es una
  dependencia nueva por sorpresa.

## Tasks

| ID | Tarea | Specs | Ruta |
|---|---|---|---|
| T1 | Dependencia `bubbletea` y puerta del TTY: `tramites` sin argumentos en terminal arranca el programa; en tubería, la ayuda de siempre | S1, S5 | `go.mod`, `cmd/tramites/`, `internal/tui/` |
| T2 | Tema oscuro propio y marco: borde redondeado, barra de título, cuerpo y barra de atajos, con anchura exacta en celdas de 40 a 140 | S2, S6 | `internal/tui/` |
| T3 | Banner original de 5-6 líneas y menú de inicio con las cinco vistas y sus descripciones; `q`, `esc` y `ctrl+c` salen | S3 | `internal/tui/` |
| T4 | Tests del modelo sin terminal: anchura en celdas a 40/60/100/140, degradación de la barra de atajos, un acento y un `─` cuentan una celda, sin TTY no se dibuja | S1, S2, S5, S6 | `internal/tui/`, `cmd/tramites/` |

## Lo que no entra

- Las vistas (TUI-03 a TUI-05). Esta entrega deja el menú y el marco; pulsar `1` todavía no navega.
- La grabación VHS: necesita un Mac o Linux con `vhs` y ojo humano; va con TUI-05.

## Log

- **L1** (propietario): «que si, que sigas», tras cerrar SRC-03, REF-05 y OPS-03. La siguiente de la
  lista del plan es la TUI (Ola 6); REF-08 espera su decisión de derecho y REF-07 es un refactor
  pequeño que no bloquea nada.
- **L2** (hallazgo de arranque). `go.mod` **no tiene `bubbletea`**: solo `lipgloss`, `x/ansi` y
  `termenv`. El stack de `AGENTS.md` §9 sí la lista, así que añadirla es cumplir el plan, no
  improvisar. `internal/tui` son hoy 6 líneas de `doc.go` y no hay tests del paquete.
- **L3** (alcance). TUI-01 y la mitad de TUI-02 en la misma entrega: sin menú ni teclas de salida,
  TUI-01 dibujaría un marco del que no se puede salir. El menú de inicio es el contenido mínimo del
  marco y la salida es lo que lo hace usable; el resto de TUI-02 (VHS y pulido del banner) espera.
- **L4** (revisión y cierre). Seis commits en una sola entrega, con esta frontera de corte: la ficha
  (1), el paquete `internal/tui` con sus tests (2), la puerta del TTY en `cmd/tramites` (3), el ajuste
  de altura con el título centrado (4) y los dos avisos de la nativa (5, 6). Son 773 líneas nuevas de
  paquete más `go.mod`: una sola unidad de comportamiento (el armazón y su puerta), partida por
  unidades revisables, no por ficheros. Revisión nativa abierta como **ítem 5** por la dependencia
  nueva: `review-f83adc0338db4d45` aprobó antes del trabajo de altura y `review-9616e334a209a825` el
  candidato final, las dos con autoridad quemada. Verificador independiente: S1-S6 cumplidas, sin
  blockers, y las cuatro salidas de tubería idénticas byte a byte contra el binario de `dev`. Lo que
  encontró este agente mirando el render y no los tests: el contenido pegado a los raíles y la
  pantalla que no cabía en 80×24; los dos corregidos y con test. Informe en `odd/reviews/TUI-01.md`.
  Queda fuera, por diseño: las vistas (TUI-03 a TUI-05) y la grabación VHS.
