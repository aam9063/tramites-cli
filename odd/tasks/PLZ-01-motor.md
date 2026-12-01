# PLZ-01 · Motor de cómputo de plazos

- **Estado**: abierta
- **Depende de**: SPIKE-04 (cerrada: `docs/plazos.md` y 33 casos), H-03 (cerrada)
- **Criterio de aceptación**: los 33 casos en verde; verificador independiente; `calendar_missing` probado
- **Riesgo**: alto (`internal/plazos` está en la lista de `AGENTS.md` §5.4)

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila PLZ-01, literal:

> | PLZ-01 | Motor de plazos: días hábiles y naturales, meses, años, horas, último día inhábil, ámbitos combinados (riesgo alto) | SPIKE-04, CAL-01 | Los 30 casos en verde; verificador independiente; `calendar_missing` probado |

### S2 — Pureza

De `docs/ARRANQUE.md` §8.2 y el test de arquitectura: `internal/plazos` **no** importa `net/http`, ni
`os`, ni llama a `time.Now`. La fecha de hoy y los calendarios entran como argumentos.

### S3 — Todo plazo se explica

De `AGENTS.md` §9, literal:

> Todo plazo se explica: regla, inicio, días saltados con motivo y fuente, vencimiento.

Y de `docs/ARRANQUE.md` §5.1: «Ningún cálculo de plazo sale sin `rule`, `starts_on`, `skipped` y
`deadline`».

### S4 — Sin calendario no hay vencimiento

De `AGENTS.md` §9, literal:

> Nunca inventes un día inhábil ni un calendario. Sin calendario, `calendar_missing` o `assumed`.

### S5 — Las decisiones del propietario

De `docs/plazos.md` §3.0, literal:

1. Los días de ampliación corren **desde el día siguiente al vencimiento original**, marcado como
   interpretación.
2. Una petición de ampliación que **excede la mitad** se rechaza con `usage` (código 2), y la pista
   dice el máximo.
3. El tope en plazos de **meses o años** devuelve `pending_human_decision`.

### S6 — Los casos son el contrato

De `docs/ARRANQUE.md` §9: «**Nunca se edita un caso para que pase un test.**» Los 33 ficheros de
`testdata/plazos/` se leen tal cual, con su entrada, su calendario declarado y su resultado esperado.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Tipos de entrada y salida del cálculo, con `rule`, `starts_on`, `skipped[]`, `deadline`, `warnings[]` y los estados (`computed`, `no_deadline`, `pending_human_decision`, `calendar_missing`, `assumed`, `extension_after_deadline`) | S1, S3, S4 | `internal/plazos/` | — |
| T2 | Cómputo en días hábiles y naturales, con el inicio del 30.3 y la prórroga del 30.5 | S1, S3 | `internal/plazos/` | — |
| T3 | Meses y años con el anclaje del 30.4, incluido el día inexistente | S1, S3 | `internal/plazos/` | — |
| T4 | Horas: 24 como límite, más de 24 rechazado, horas hábiles | S1, S3 | `internal/plazos/` | — |
| T5 | Discrepancia de ámbitos del 30.6 y presentación electrónica en inhábil del 31.2.b | S1, S3 | `internal/plazos/` | — |
| T6 | Ampliaciones según las tres decisiones del propietario | S5 | `internal/plazos/` | — |
| T7 | Cargar los 33 casos y compararlos con el motor, sin editar ninguno | S6 | `internal/plazos/` | — |
| T8 | Calendarios: interfaz pura que recibe un consultor de días inhábiles; sin calendario, `calendar_missing` | S2, S4 | `internal/plazos/` | — |

## Reglas para quien lo ejecute

- Un caso que no pase se investiga, **nunca se edita**. Si un caso está mal, se para y se informa con
  el razonamiento: puede ser un error del caso o del motor, y eso lo decide el propietario.
- El calendario entra como función o interfaz, no como fichero: leer `data/calendarios/` es CAL-01.
- Nada de `time.Now`: la fecha de hoy es un argumento.
- Cada día saltado lleva su motivo y su fuente; sin eso, el resultado no sale.
- Tests con `CGO_ENABLED=0`, sin red.
- Documentación en español, identificadores en inglés.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> ok a todas tus recomendaciones

Sobre las tres preguntas de `docs/plazos.md` §3: días de ampliación desde el siguiente al vencimiento;
exceso del tope rechazado con `usage`; tope en meses o años a `pending_human_decision`.

### L2 — Primer intento fallido y por qué se parte (2026-11-30)

El primer worker de PLZ-01 murió sin escribir **nada**: `internal/plazos/` seguía con el `doc.go` del
esqueleto cuando el proceso falló sin informe. El diagnóstico es el mismo que en SPIKE-03: ocho
tareas y 33 casos de contrato en un solo ciclo de un dominio de riesgo alto, donde cada caso exige
leer su razonamiento antes de implementar.

**Replanteo: cuatro entregas, cada una con código que funciona y casos que pasan.**

| Entrega | Alcance | Casos que debe dejar en verde |
|---|---|---|
| A | días hábiles y naturales, inicio del 30.3, prórroga del 30.5, calendario inyectado, explicación con motivo y fuente, `calendar_missing` | plz01–plz06, plz15, plz18–plz20 |
| B | meses y años con el anclaje del 30.4 y el día inexistente | plz07–plz14, plz25 |
| C | horas (límite de 24 y más de 24 rechazado), presentación electrónica en inhábil, acto presunto | plz16, plz17, plz21–plz24, plz26–plz28, plz31 |
| D | ampliaciones según §3.0 | plz29, plz30, plz32, plz33 |

Cada entrega es un PR y un review. La A empieza hoy.

### L3 — Verificación independiente de la entrega A (2026-11-30)

El verificador recalculó los diez casos con su propio script, sin mirar la salida del motor: **las tres
cifras coinciden** —su aritmética, el caso escrito a mano y el motor—, y ninguna ruta inventa un
vencimiento con un calendario que se niega a responder (seis formas de negación probadas).

Encontró un fallo que era del orquestador, no del código: `go.mod` de esta rama arrastraba las
dependencias de SQLite, coladas cuando otro worker trabajaba en el mismo árbol por un cambio de rama
indebido. Corregido aquí.

Y cuatro sugerencias que se convierten en **requisitos de CAL-01**, porque solo duelen cuando el
calendario sea real:

1. El motor acepta hoy un día inhábil **sin motivo** si el calendario lo declara así. CAL-01 debe
   garantizar motivo no vacío, y su validador tiene que rechazar un día sin él.
2. La condición de sábado y domingo se delega **entera** al calendario: uno que no los declare
   convierte un domingo en vencimiento sin quejarse. CAL-01 debe declarar la regla semanal y su
   validador debe exigirla.
3. Un resultado de rechazo lleva `starts_on` a cero; si algún día se renderiza, hay que omitirlo.
4. Cuando los dos ámbitos declaran inhábil el mismo día con motivos distintos, se conserva el del
   interesado y se pierde el del órgano. Anotado para la entrega C, donde el 30.6 se ejercita más.

### L4 — Entrega B verificada (2026-11-30)

Nueve casos más en verde (plz07–plz14, plz25): **32 de 33**, y el único que faltaba era la errata de
`plz10`. El verificador recalculó los nueve con su propio script y **su aritmética, la del caso y la
del motor coinciden**, además de cinco escenarios que no están en ningún caso —31 de enero en año
bisiesto y no bisiesto, 29 de febrero más un año, 31 de diciembre más dos meses—. El más interesante:
**29 de febrero de 2032 más un año da el 28 de febrero de 2033**, no el 1 de marzo que produciría
`time.AddDate` a secas. La caída al último día del mes funciona.

**Decisión del propietario registrada aquí**: `plz10` decía que el cómputo arrancaba el
`2031-04-01` con una notificación del `2031-03-03`. Su propio razonamiento y sus casos hermanos lo
desmentían. Corregido a `2031-03-04`, con el mismo criterio que se autorizó para `plz01`. El
vencimiento y los saltos no se tocaron.

Nota de proceso, tercera vez: el árbol de trabajo compartido cambió bajo los pies del verificador
mientras revisaba. Desde esta ronda, la revisión y el trabajo nuevo se hacen en **worktrees separados**
(`git worktree add`), no cambiando de rama en el árbol principal.

### L5 — Entrega C abierta (2026-11-30)

Horas y presentación electrónica: plz16, plz17, plz21, plz22, plz23, plz24, plz26, plz27, plz28 y
plz31. Es la entrega donde el texto deja dos cosas sin resolver y el motor tiene que **negarse a
calcular** en vez de elegir:

- el 31.2.b limita el giro de la presentación en día inhábil a plazos «fijado en días hábiles», así que
  un plazo **de horas** presentado en inhábil no tiene regla: `pending_human_decision` (plz17);
- un acto presunto no tiene plazo de recurso cerrado: `no_deadline` (plz31).

### L6 — Entrega D abierta: la última (2026-11-30)

Ampliaciones: plz29, plz30, plz32 y plz33. Es la entrega que aplica las tres decisiones que el
propietario tomó y que están en `docs/plazos.md` §3.0:

1. Los días concedidos corren **desde el día siguiente al vencimiento original**, marcado como
   interpretación.
2. Una petición que **excede la mitad** del plazo se rechaza, con el máximo en la pista.
3. El tope de una ampliación sobre un plazo **de meses o años** devuelve `pending_human_decision`.

Y el resto del art. 32: la ampliación es una entrada explícita con su fecha de concesión (sin ella se
calcula el plazo original), y una concesión igual o posterior al vencimiento es error
`extension_after_deadline` (plz32). Para plazos de recurso, el aviso `extension_not_assumed` (plz30).

Con esta entrega el motor queda completo: 33 de 33.

### L7 — El propietario resuelve la tabla de §3.2 (2026-11-30)

El documento de plazos distingue ahora **cuatro filas** para la presentación electrónica y recomienda
calcular tres. Instrucción recibida, literal: «ya está el nuevo plazos.md».

Lo que se implementa en esta ronda:

- **Fila 2** (interesado, plazo de horas, presentación en día hábil): se **calcula** comparando el
  instante de presentación con el vencimiento (arts. 31.2 y 30.1). Ficha **plz34**.
- **Fila 2 fuera de plazo**: el mismo cálculo un minuto después del vencimiento. Ficha **plz35**.
- **Fila 4** (plazo de la Administración): el cómputo empieza en la fecha y hora efectiva de
  presentación (31.2.c), con las horas contadas solo dentro de días hábiles — lectura propia, marcada.
  Ficha **plz36**.
- **Fila 3** (interesado, horas, día inhábil) sigue **negándose**: ninguna fuente legal la resuelve. Es
  lo que ya hace `plz17`.

Y un cabo suelto que el documento deja apuntado: si el vencimiento original cae en inhábil y el 30.5 lo
prorroga, los días de ampliación corren desde el día siguiente al vencimiento **ya prorrogado**. Se
implementa así, marcado como interpretación, con ficha **plz37**, y queda pendiente de su confirmación.

### L8 — Las filas 2 y 4 de §3.2 (2026-11-30)

Con la entrega D el motor está completo para los 33 casos. Lo que queda no es un caso pendiente sino una
**decisión nueva del propietario**: su tabla de §3.2 distingue cuatro formas de presentación electrónica y
recomienda calcular dos que hoy se rechazan.

- **Fila 2** (interesado, plazo de horas, presentación en día hábil): calcular comparando el instante de
  presentación con el vencimiento. Fichas **plz34** (dentro de plazo) y **plz35** (un minuto después).
- **Fila 4** (plazo de la Administración): contar desde la fecha y hora efectiva de presentación, con las
  horas solo dentro de días hábiles — lectura marcada como interpretación. Ficha **plz36**.
- **plz37**: el ancla del vencimiento real para las ampliaciones, ya implementada en la entrega D con test,
  pero sin fichero de caso. Se crea aquí para que quede en el contrato y no solo en un test unitario.

La fila 3 (interesado, horas, día inhábil) **sigue negándose**: ninguna fuente legal la resuelve y el
propietario lo dejó escrito así.

