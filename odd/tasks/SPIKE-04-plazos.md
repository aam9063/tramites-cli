# SPIKE-04 · Reglas de plazos y casos de referencia

- **Estado**: abierta
- **Depende de**: H-03 (cerrada: `docs/legal.md` §5, BOE en **GO** con cita obligatoria)
- **Criterio de aceptación**: `docs/plazos.md` y `testdata/plazos/` revisados por el propietario

## Specs

### S1 — Contenido exigido por el backlog

De `docs/ARRANQUE.md` §14, fila SPIKE-04, literal:

> | SPIKE-04 | `docs/plazos.md`: reglas de los artículos 30 y 31 de la Ley 39/2015 con su texto del BOE y 30 casos de referencia a mano | | `docs/plazos.md` y `testdata/plazos/` revisados por ti |

### S2 — Reglas que el documento debe cubrir

De `docs/ARRANQUE.md` §2.3, literal:

> - Días: hábiles por defecto, sin sábados, domingos ni festivos; naturales solo si se dice expresamente. Se cuenta desde el día siguiente a la notificación, la publicación o el silencio.
> - Meses y años: desde el día siguiente a la notificación, terminan el mismo día del mes o año de vencimiento; si ese día no existe, el último día del mes.
> - Si el último día es inhábil, el plazo pasa al siguiente hábil.
> - Si un día es hábil donde vive el interesado e inhábil en la sede del órgano, o al revés, cuenta como inhábil.
> - Una presentación electrónica en día inhábil se entiende hecha a primera hora del siguiente hábil, salvo norma en contra.
> - Horas: hábiles las de un día hábil; más de 24 horas se expresa en días.
> - Ampliación: hasta la mitad del plazo, antes de que venza; los plazos de recurso en general no se amplían.

### S3 — Los casos son independientes del lenguaje

De `docs/ARRANQUE.md` §3, P-12, literal:

> | P-12 | **Portable.** El motor de plazos y sus casos de referencia (`testdata/plazos/*.json`) son independientes del lenguaje, para que un port (por ejemplo a TypeScript en Reforma Digital) los reutilice tal cual. |

### S4 — Un caso de referencia no se toca para que pase un test

De `docs/ARRANQUE.md` §9, literal:

> **Nunca se edita un caso para que pase un test.**

### S5 — Citas del BOE

De `docs/legal.md` §5: reutilización **GO**, con la cita «Fuente de los datos: Agencia Estatal Boletín Oficial del Estado» y enlace, y la marca de que el texto consolidado es «de carácter meramente informativo» cuando se reproduzca.

### S6 — Si una regla no está en el texto legal, se para

De `AGENTS.md` §4, literal:

> **Plazos:** la fuente de verdad son `docs/plazos.md` (con el texto de los artículos 30 y 31 de la Ley 39/2015) y `testdata/plazos/`. Si una regla no está ahí, no la deduzcas: para y pregunta.

### S7 — Aviso de orientativo

De `AGENTS.md` §9: cada cálculo dice que es orientativo y que manda la notificación y el órgano. Ningún texto aconseja recurrir o no.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Descargar del BOE el texto consolidado de la Ley 39/2015 y transcribir literalmente los artículos 30 y 31, con URL, fecha de consolidación y la marca de texto informativo | S1, S2, S5 | `docs/plazos.md` | — |
| T2 | Redactar la sección de reglas: qué dice la ley, qué añade la interpretación y qué **no** está en el texto (lista explícita de lo que hay que preguntar) | S1, S2, S6 | `docs/plazos.md` | — |
| T3 | Escribir 30 casos de referencia en JSON, calculados a mano, uno por archivo, con su razonamiento paso a paso: días hábiles cruzando Navidad y Semana Santa, naturales, meses con día inexistente (31 de enero más un mes), años bisiestos, último día inhábil, discrepancia de ámbito interesado/órgano, horas, presentación electrónica en día inhábil, cambio de año | S1, S3, S7 | `testdata/plazos/` | — |
| T4 | Dejar cada caso marcado como pendiente de revisión humana, sin dar por validado ninguno | S1, S4 | `testdata/plazos/` | — |
| T5 | Ronda de corrección tras el review gate: recalcular PLZ‑09, barrer los artefactos de máquina que quedaron en la prosa, restaurar los acentos y `anno`/`ano` → `año`, y añadir a §3 la tensión interna del 30.4 | S1, S3, S6 | `docs/plazos.md`, `testdata/plazos/` | — |
| T6 | Bajar las resoluciones de §3 del propietario a las fichas: PLZ‑17 pasa a error con su motivo, PLZ‑30 pasa a comportamiento definido con `extension_not_assumed`, y se crean PLZ‑31 (`no_deadline` en acto presunto), PLZ‑32 (`extension_after_deadline`) y PLZ‑33 (mitad redondeada hacia abajo en plazo de 5 días). Actualizar el índice de §5 y las referencias de §3 | S1, S3, S4, S6 | `docs/plazos.md`, `testdata/plazos/` | — |

## Reglas para quien lo ejecute

- Un caso de referencia incluye: entrada, resultado esperado, y el razonamiento día a día con el calendario usado.
- Los calendarios oficiales no están transcritos todavía (SPIKE-03). Los casos que necesiten festivos concretos usan un calendario **declarado en el propio caso** y lo dicen; no se inventa ningún día inhábil real.
- Si un caso depende de un artículo de la Ley 39/2015 que no es el 30 ni el 31, se dice y se para.
- No se escribe código Go en esta tarea.

## Log

### L1 — Petición del propietario, literal (2026-11-30)

> ejecuta el gentle-ai sync y dale con lo otro

### L2 — Continuación, literal (2026-11-30)

> ok

### L3 — Review gate de SPIKE-04 (2026-11-30)

Veredicto CAMBIOS. Lo grave: **PLZ‑09 estaba mal**. Notificación del 31/12/2030 más dos meses: bajo
el anclaje del §2.4 el vencimiento sería el día 31 de febrero, que no existe, luego el **28/02/2031**
(viernes). El caso decía 31/03/2031, un mes tarde, y sin marca de interpretación. Se corrige en T5.

Además: el worker declaró haber barrido los tokens de máquina y no lo hizo; quedan en PLZ‑02, 03, 16,
17, 20, 24 y 28, algunos en campos que el usuario llegará a leer. Y la prosa mezcla `anno`/`ano` con
`año`.

Hallazgo propio de esta ronda, no del revisor: el 30.4 se contradice a sí mismo — «el mismo día en que
se produjo la notificación» frente al fallback «día equivalente a aquel en que comienza el cómputo».
Va a §3 como pregunta abierta, porque de ahí salen dos vencimientos distintos para el mismo caso.

### L4 — Documentos nuevos del propietario (2026-11-30)

El propietario reescribe §3 de `docs/plazos.md` con ocho resoluciones (resuelta por el texto / por
interpretación / abierta con comportamiento definido) y sustituye la viñeta de ampliación de
`docs/ARRANQUE.md` §2.3 por la regla del art. 32 con los arts. 122.1 y 124.1. Su §7 enumera los
efectos en las fichas. Instrucción literal recibida:

> continua. No pares hasta terminar, solo pregunta cuando sea necesario

T6 baja esas resoluciones a `testdata/plazos/`, sin cambiar ninguna resolución y sin validar ninguna
ficha.
