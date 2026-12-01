# CORE-01 · Contrato de salida: sobre JSON, errores y códigos

- **Estado**: abierta. El sobre, los errores y los códigos ya están en `dev`; queda T6, la salida legible.
- **Depende de**: OPS-01 (cerrada), ARCH-01 (cerrada)
- **Criterio de aceptación**: salida legible con las reglas de §5.2 y `--json`, sobre de error, códigos y procedencia; golden a 100 y 60, con y sin color, UTF-8 y ASCII; test de ancho

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila CORE-01, literal:

> | CORE-01 | Salida legible con todas las reglas de 5.2 (incluido el calendario dibujado) y `--json`, sobre de error, códigos, procedencia | OPS-01 | Golden a 100 y 60, color y sin color, UTF-8 y ASCII; test de ancho |

### S2 — El sobre JSON

De `docs/ARRANQUE.md` §6.1, literal:

> Un único valor JSON con `--json`, con `schema_version`, `meta.data_as_of`, `sources[]` y `warnings[]`. Fechas ISO 8601; horas con zona.

### S3 — Los errores

De `docs/ARRANQUE.md` §6.3, literal:

> ```json
> {"error": {"type": "calendar_missing", "message": "No hay calendario de días inhábiles transcrito para 2028 en region:CV.", "exit_code": 4, "hint": "Usa --assume-national-only o espera a que se publique y se transcriba."}}
> ```

Y la tabla de códigos: 0 éxito; 1 `internal`; 2 `usage`, `cancelled`, `confirmation_required`; 4 `not_found`, `data_missing`, `calendar_missing`; 5 `upstream_unavailable`, `rate_limited`, `blocked`; 6 `network`; 7 `source_changed`; 130 interrumpido. **No hay código 3.**

### S4 — stdout solo desde `output`

De `AGENTS.md` §5.1: «stdout solo desde `internal/output`», impuesto por `internal/arch`.

### S5 — Procedencia

De `AGENTS.md` §9: «Toda salida lleva `sources[]` con la cita que exige cada fuente, `meta.data_as_of` y `not_affiliated`.»

### S6 — Reglas de la salida legible

De `docs/ARRANQUE.md` §5.2, literal:

> - Tablas con lipgloss, formato es-ES, hora de Madrid, ancho adaptable (por debajo de 60 columnas, diseño vertical), ninguna línea fuera del ancho (test de 40 a 140 columnas medido en celdas), `NO_COLOR`, alternativa ASCII, estados con texto y símbolo, paleta propia, línea final de procedencia.
> - **Calendario dibujado** en `deadline` y `calendar`: el mes con el día de inicio, los inhábiles marcados con su símbolo y el vencimiento resaltado.
> - Golden a 100 y 60 columnas, con y sin color, UTF-8 y ASCII.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Tipos del sobre en `internal/model`: `Envelope`, `Meta`, `Source`, `Warning`, `schema_version`, sin lógica | S2, S5 | `internal/model/` | — |
| T2 | `internal/errs`: tipo de error con `type`, `message`, `exit_code`, `hint`, y la tabla de códigos de §6.3 como dato, no como `switch` disperso | S3 | `internal/errs/` | — |
| T3 | `internal/output`: escritura del sobre JSON (único valor, `--json`) y del sobre de error, con los códigos de salida aplicados en un único punto | S1, S2, S3, S4 | `internal/output/` | — |
| T4 | Tests: un error de cada código, comprobando tipo, mensaje, código de salida y que stdout lleva un único valor JSON; y que ningún paquete escribe stdout salvo `output` (ya lo cubre `internal/arch`) | S2, S3, S4 | `internal/output/` | — |
| T5 | Golden del sobre JSON vacío y de un error, y `schemas/` con el esquema del sobre y del error, validados contra la salida real | S1, S2 | `testdata/render/`, `schemas/` | — |
| T6 | **Segunda entrega, otro PR**: salida legible de §5.2 con calendario dibujado, anchos 40-140, color, ASCII y golden a 100 y 60 | S1, S6 | `internal/output/` | — |

## Reglas para quien lo ejecute

- Esta entrega es T1 a T5. **T6 va en otro PR** para que el review sea revisable.
- Nada de comandos de negocio: el sobre y los errores, no los datos.
- Un único punto de escritura a stdout, en `internal/output`.
- Los códigos de salida se aplican una sola vez; ningún paquete llama a `os.Exit`.
- Fechas ISO 8601 y horas con zona en el JSON.
- Nada de red.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario

### L2 — Segunda entrega (2026-11-30)

El sobre JSON, los errores y los códigos de salida están mergeados. T6 se entrega **sin comando de
negocio**: son las piezas de la salida legible y sus goldens, listas para que CMD-01 las use. Si T6
necesitara un comando para lucirse, sería señal de que está haciendo el trabajo de otra tarea.

Alcance de T6, por lo que exige §5.2:

- tablas con lipgloss, formato es-ES y hora de Madrid;
- ancho adaptable, con diseño **vertical por debajo de 60 columnas**;
- **ninguna línea fuera del ancho**, medido en celdas, de 40 a 140 columnas;
- `NO_COLOR` y alternativa **ASCII**;
- estados con texto y símbolo, paleta propia;
- línea final de procedencia;
- **calendario dibujado**, con día de inicio, inhábiles marcados y vencimiento resaltado;
- golden a 100 y 60 columnas, con y sin color, en UTF-8 y en ASCII.

Lenguaje y herramientas: lipgloss (está en la pila de `docs/ARRANQUE.md` §9) y `charmbracelet/x/ansi`
para medir en celdas. El calendario se dibuja a partir de una entrada explícita —mes, días marcados y
símbolos—, no de `internal/plazos`, que todavía no existe.

### L3 — Ronda de corrección de T6 (2026-11-30)

El review gate midió los 16 goldens con su propia cuenta de celdas: ninguna línea se sale. Pero encontró
lo que la medición de ancho no puede ver: **las columnas de la semana se desalinean dentro del mismo
mes**. En el golden de 100 columnas, el día 7 (jueves) cae en la columna 45 y el día 14 (también jueves)
en la 42; en diciembre el desfase llega a tres columnas. El ancho está bien; la rejilla miente.

Causa: las celdas marcadas ocupan tres celdas (dígito + símbolo) y las normales dos, unidas con un
espacio, sin colapsar el separador. El ejemplo de §5.2 lo hace al revés: `18○19·20·`, sin espacio tras
el símbolo.

Se corrige con **T7**: cada día ocupa una ranura fija, se regeneran los goldens y se añade una prueba que
verifique la alineación por columnas, no solo el ancho.

