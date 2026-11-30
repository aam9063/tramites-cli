# Informes de review (`odd/reviews/`)

Un informe de review es el registro de la pasada de revisión independiente que cierra una tarea
(`docs/ARRANQUE.md` §10.3). Existe para que los hallazgos —y el veredicto— sobrevivan a la
conversación en la que se hicieron, y para que el CI pueda comprobar de forma mecánica que un PR con
ID de tarea trae su informe.

## La puerta

El CI ejecuta `scripts/require_review.sh` en cada pull request (`.github/workflows/ci.yml`, job
`review-report`):

- Si el título del PR **no** nombra ningún ID de tarea (`<PREFIJO>-<número>`, prefijos `H`, `SPIKE`,
  `OPS`, `CORE`, `ARCH`, `SRC`, `CAL`, `PLZ`, `SRCH`, `CMD`, `MCP`, `TUI`, `WATCH`, `STORE`, `AGENT`,
  `EVAL`, `PORT`, `QA`, `REL`, `REF`, `CHORE` — por ejemplo `H-01`, `SPIKE-01`, `OPS-02`, `PLZ-02`),
  la puerta deja pasar: no todo PR corresponde a una tarea del backlog.
- Si nombra un ID de tarea, `odd/reviews/<ID>.md` tiene que existir, contener exactamente los
  encabezados `## Hallazgos` y `## Veredicto`, y llevar al menos 200 bytes de contenido además de
  esos encabezados. Un informe vacío que satisface la puerta es peor que no tener puerta.

La puerta es mecánica a propósito: comprueba estructura, nunca calidad.

## Orden de revisión exigido (`docs/ARRANQUE.md` §10.3, en este orden)

1. **Corrección.** ¿Hace lo que dice la tarea, y bien?
2. **P-07 (plazos explicables), P-08 (nunca inventar un calendario), P-04 (fidelidad a la fuente),
   P-05 (procedencia), P-09 (sin asesoramiento)** — en ese orden.
3. **Contrato JSON, códigos de salida y paridad MCP** (`docs/ARRANQUE.md` §6.3): nada inventado, lo
   ausente es `null`, `sources[]` y `meta.data_as_of` presentes.
4. **Salida legible y TUI** (ancho 40–140, calendario dibujado, ASCII).
5. **Fechas y zona horaria** (Madrid; `time.Now` nunca en paquetes puros).
6. **Simplicidad y duplicación.**
7. **Tests:** ¿caso de referencia en `testdata/plazos/`? ¿fixture real?
8. **Evidencia de verificación en el binario.** Sin ella, no hay aprobado.

## Hallazgos: escala de severidad

| Severidad | Significado |
|---|---|
| blocker | Hay que arreglarlo antes del merge; el cambio es incorrecto, inseguro o viola una restricción dura (§5.1, P-04/05/07/08/09, nada de red). |
| major   | Defecto real o desviación de contrato que dolerá más adelante; se arregla ya o se abre una tarea con seguimiento. |
| minor   | Defecto pequeño, de nombre o de claridad; se arregla en la ronda de corrección. |
| nit     | Gusto o pulido; se anota y no bloquea. |

## Reglas

- El informe vive en `odd/reviews/<ID>.md`, uno por tarea, con el nombre del ID de tarea (`OPS-02` →
  `odd/reviews/OPS-02.md`). Nunca se inventa un informe de una tarea que no se revisó.
- Hay **una** ronda de corrección. Después, el veredicto es definitivo: o los hallazgos están
  atendidos o están diferidos de forma explícita.
- Un refactor grande propuesto en la review no amplía el alcance de la tarea: va a `odd/backlog.md`
  como `REF-<n>`.
- Se empieza por `odd/reviews/_template.md` y se dejan los encabezados exigidos tal cual, o la puerta
  falla.

## Límites conocidos de la puerta

La puerta es mecánica, y estos son los agujeros que deja a sabiendas. Están escritos para que nadie
confunda pasarla con haber sido revisado.

- **Un encabezado dentro de un bloque de código la satisface.** Un informe cuyos `## Hallazgos` y
  `## Veredicto` vivan dentro de un bloque ``` pasa, siempre que además lleve 200 bytes de texto.
  Analizar Markdown sin dependencias no merece la complejidad: el revisor firma el informe y una
  persona lo lee.
- **Se siguen los enlaces simbólicos.** `odd/reviews/<ID>.md` apuntando al informe de otra tarea pasa.
  El enlace se ve en el diff, así que el coste del agujero es bajo y la alternativa (rechazarlos)
  rompería los legítimos.
- **Un título que cita un ID que no le corresponde abre la puerta de la tarea equivocada.** La puerta
  lee el título; no puede saber a qué tarea corresponde el cambio.
- **El mínimo de 200 bytes cuenta los saltos de línea**, así que una línea de 199 caracteres pasa. El
  límite es `< 200` falla, `== 200` pasa.
- **Los IDs con ceros cuentan literalmente**: un título que diga `OPS-2` exige
  `odd/reviews/OPS-2.md`, no `OPS-02.md`. Falla del lado seguro.
- **Nada de esto juzga la calidad.** Un informe completo, honesto y bien argumentado y otro completo y
  mentiroso son idénticos para el script.
