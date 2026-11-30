# CMD-01 · El comando `deadline`

- **Estado**: abierta (primera mitad: `deadline` de punta a punta)
- **Depende de**: PLZ-01 (cerrada, 37 casos), CAL-01 (cerrada), CORE-01 (cerrada, sobre y salida legible)
- **Criterio de aceptación**: golden; verificación en el binario con los casos de referencia

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila CMD-01, literal:

> | CMD-01 | `deadline` y `calendar` con calendario dibujado y explicación | PLZ-01 | Golden; verificación en el binario con los casos de referencia |

Esta entrega hace **`deadline`**. `calendar`, `cli-spec` y el resto de comandos vienen después.

### S2 — El comando

De `docs/ARRANQUE.md` §5.1, literal:

> `deadline --from <fecha> --amount <n> --unit business_days\|calendar_days\|months\|years\|hours --scope state[,region:XX] [--extra-inhabil fecha,...]`

Nota: el motor nombra las unidades `business_day`, `natural_day`, `month`, `year`, `hour`. **El CLI no
cambia los nombres del motor**: traduce en la frontera y lo dice en la ayuda.

### S3 — Todo plazo se explica

De `AGENTS.md` §9: «Todo plazo se explica: regla, inicio, días saltados con motivo y fuente,
vencimiento.» Y el ejemplo de salida de `docs/ARRANQUE.md` §5.2 es el objetivo visual, incluido el
calendario dibujado.

### S4 — Contrato de agente

De `docs/ARRANQUE.md` §6.1: con `--json`, un único valor con `schema_version`, `meta.data_as_of`,
`sources[]` y `warnings[]`. Los códigos de salida, los de §6.3.

### S5 — Los calendarios van dentro

De `docs/ARRANQUE.md` §2.3: los calendarios «se compilan en el binario». `internal/calendar` es puro y
recibe bytes; quien los mete en el binario es la capa que sirve los datos.

### S6 — Verificar en el binario

De `AGENTS.md` §2: la verificación se hace contra el binario en ejecución, no leyendo código. Y de §9:
ningún test de PR toca la red.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | `internal/app`: caso de uso del plazo que toma la entrada del CLI, resuelve los calendarios por ámbito y llama al motor | S3, S5 | `internal/app/` | — |
| T2 | Calendarios en el binario: `//go:embed` **dentro de `data/calendarios/`**, en un paquete `calendarios` que expone los ficheros como bytes; `internal/app` lo importa y `internal/calendar` sigue puro | S5 | `data/calendarios/` | — |
| T3 | `internal/cli`: comando `deadline` con sus flags, ayuda en inglés, mensajes de error tipados | S2, S4 | `internal/cli/` | — |
| T4 | Salida legible: el ejemplo de §5.2 con el calendario dibujado y la explicación, usando las piezas de CORE-01 | S3 | `internal/cli/`, `internal/output/` | — |
| T5 | Chequeo de ámbito: `--scope state` y `--scope region:AN` (los tokens que existen hoy), y error `calendar_missing` cuando no hay | S2, S3 | `internal/cli/` | — |
| T6 | Goldens del comando en los dos anchos y en `--json`, y `docs/feature-map.md` actualizado | S1, S3 | `testdata/`, `docs/` | — |

## Reglas para quien lo ejecute

- El comando **no calcula nada**: todo por `internal/app`, que es quien llama al motor.
- Nada de red en los tests.
- Una fecha de hoy real no puede hacer tambalear un golden: los goldens fijan una fecha de referencia
  explícita.
- Los casos de `testdata/plazos/` son la referencia: el comando, ejecutado con la entrada de un caso,
  tiene que dar el mismo vencimiento que el motor.
- `docs/feature-map.md` se actualiza en el mismo PR (AGENTS.md §3).

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> ok a todo

### L2 — Dos decisiones del orquestador (2026-11-30)

**`go:embed` no puede salir de su directorio.** Verificado por el worker: un patrón con `..` es
sintaxis inválida, y la directiva solo ve ficheros del propio paquete. El encargo decía «`internal/app/`
o `internal/calendar/`» y era imposible desde ahí.

**Decisión: el embed vive con los datos.** Un `embed.go` dentro de `data/calendarios/`, paquete
`calendarios`, con `//go:embed 2026 2027` y una función que devuelve los bytes. `internal/app` lo importa
y `internal/calendar` sigue puro. Se descarta copiar los YAML a otro sitio: dos copias de datos revisados
a mano solo se mantienen iguales hasta que alguien olvide copiar.

**La hora del ejemplo de §5.2 no se imprime.** El ejemplo del arranque termina el bloque con «(hasta las
23:59 en presentación electrónica)», y el propio documento lo declara *inventado*: no hay regla
transcrita que fije esa hora para un plazo en días. Imprimirla en la salida real sería inventar una
regla, que es justo lo que prohíben `AGENTS.md` §4 y §9. La salida dice `Vence: <fecha>` y nada más. Si
el proyecto quiere un corte horario para la presentación electrónica, necesita su regla y su fuente, y
eso es una tarea aparte.

La desviación respecto del ejemplo queda dicha aquí y en el PR, no escondida.
