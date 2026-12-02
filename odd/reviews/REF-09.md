# Informe de review: REF-09

- **Revisor**: `jd-judge-a` (contexto limpio, solo lectura). El primer intento murió con el reinicio
  del equipo; se relanzó y terminó. Además el agente orquestador comprobó el render y el gate.
- **Fecha**: 2026-12-02
- **Alcance**: `dev..` sobre `refactor/REF-09-rejilla` — `internal/output/calendar.go`,
  `internal/tui/grid.go`, un test nuevo y el cierre de REF-09 en el backlog. Sin dependencias nuevas
  y sin tocar `internal/plazos`, `internal/source` ni `internal/mcp` (ningún paquete de riesgo alto).

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| warning · corregido | `internal/tui/views_test.go` | **JD-A-001**: la prueba de «los bytes no cambian» solo la daban los goldens de la página legible; la rejilla de la TUI **no tenía ningún test de salida exacta** (sus tests comparaban subcadenas), así que una regresión de dibujo podía pasar la suite entera. | `internal/tui/grid_test.go`: las líneas **exactas** de diciembre de 2026 sin marcas y con marcas (fin de semana y declarado), la anchura fija de cada semana (21 celdas + la sangría de la vista) y que una marca no desplaza ninguna columna. El color no se fija ahí: eso lo fijan los goldens de la página legible. |
| suggestion · corregido | `internal/output/calendar.go` | **JD-A-002**: `emptyCell` era el literal `"   "` aunque su comentario lo ataba a `MonthSlotWidth`: podían derivar. | `var emptyCell = strings.Repeat(" ", MonthSlotWidth)`. |
| note · aceptado | `internal/tui/grid.go` | La TUI conserva su sangría de una celda y su relleno a `MonthGridWidth`, y su leyenda; la página legible conserva el número en negrita del vencimiento y su paleta. El dibujo comparte geometría y tabla de glifos, no paleta. | Se documenta: es la costura correcta. `gridMonth` ordena los días antes de doblarlos, así que el orden del mapa no llega a la salida. |

## Lo verificado, con evidencia

- **Los bytes de la página legible no cambiaron**: `git status --short testdata/render/` **vacío**
  antes y después, y los goldens de `calendar`/`deadline` se comparan byte a byte en la suite. Es la
  prueba fuerte, y es la que pedía la tarea.
- **La TUI dibuja lo mismo**: render real a 60 columnas con el marco, la rejilla de diciembre de 2026
  (`5· 6·`, `8✕`, `25✕`) y la leyenda, todas las líneas exactas a la anchura del marco; y ahora con
  un test de líneas exactas que faltaba.
- **Una sola definición**: la cabecera `lu ma mi ju vi sá do`, la fila de semanas, la anchura de celda
  y el `%2d` viven solo en `internal/output`; los ayudantes viejos (`DayKind.symbol`,ebizitza
  `weekdayHeader`, `daySlot`, `gridWidth`) están borrados, no deprecados.
- `make check` entero en `==> check: OK`, tres veces sobre este candidato.

## Veredicto

**Aprobado tras corregir dos avisos.** La extracción es fiel —la página legible lo demuestra byte a
byte con sus goldens intactos— y la prueba que faltaba era justamente la de la TUI, que ahora existe
y fija cada celda. El hueco que el backlog describía, la cabecera escrita dos veces, está cerrado.

### No verificado

- El color de la rejilla de la TUI (sus estilos ANSI) contra una captura previa: el test nuevo fija
  texto y geometría, no la paleta; la paleta de la página legible sí está fijada por sus goldens.
- El aspecto en una terminal real: aquí no hay TTY.
