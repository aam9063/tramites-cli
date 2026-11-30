# SPIKE-03 · Calendarios de días inhábiles

- **Estado**: abierta
- **Depende de**: nada bloqueante. H-03 dejó el BOE en **GO** con cita (`docs/legal.md` §5)
- **Criterio de aceptación**: `data/calendarios/` revisado por el propietario, cada día con su URL oficial

## Specs

### S1 — Contenido exigido por el backlog

De `docs/ARRANQUE.md` §14, fila SPIKE-03, literal:

> | SPIKE-03 | Calendarios: transcribir AGE 2026 y 2027 y las 19 comunidades de 2026 y las que ya tengan 2027, cada día con su URL; comprobar cada enlace a mano | | `data/calendarios/` revisado por ti |

### S2 — Formato y procedencia

De `docs/ARRANQUE.md` §2.3, literal:

> - **Formato (confirmado).** PDF y páginas del BOE; **ningún ICS ni CSV**. El BOE ofrece además EPUB y XML del documento: SPIKE-03 comprueba si el anexo viene estructurado. Por eso los calendarios se transcriben a `data/calendarios/<año>/<ámbito>.yaml`, **con la URL de la resolución oficial en cada día**, revisados por ti, y se compilan en el binario.

### S3 — Nunca inventar un día inhábil

De `AGENTS.md` §4, literal:

> **Calendarios:** un día inhábil solo existe si está en `data/calendarios/` con su URL oficial. Nunca añadas uno de memoria.

### S4 — Validación automática del contenido

De `AGENTS.md` §5.1, literal:

> Cada día de `data/calendarios/` tiene fecha válida, motivo y URL oficial, sin duplicados

### S5 — Fiestas locales fuera de la v1

De `docs/ARRANQUE.md` §2.3, literal:

> - **Fiestas locales.** No hay fuente única: fuera de la v1 salvo como días añadidos por el usuario (`--extra-inhabil`).

### S6 — Cortesía y cita

De `docs/ARRANQUE.md` §2.5 y `docs/legal.md` §5: descarga en bloque, `User-Agent` honesto, parar ante `429`, `403` o reto; y al reutilizar texto del BOE, cita «Fuente de los datos: Agencia Estatal Boletín Oficial del Estado» con enlace.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Localizar la resolución oficial de cada calendario (AGE 2026 y 2027 y las comunidades de 2026, más las que ya tengan 2027), con su URL de BOE o del boletín autonómico | S1, S3, S6 | `data/calendarios/` | — |
| T2 | Comprobar si el anexo del BOE viene estructurado (XML o EPUB); si viene, usarlo como fuente de la transcripción y decirlo | S2 | `data/calendarios/` | — |
| T3 | Transcribir cada calendario a `<año>/<ámbito>.yaml`, con fecha, motivo y la URL de la resolución en cada día | S1, S2, S3 | `data/calendarios/` | — |
| T4 | Escribir la lista de lo que no se pudo verificar: enlaces muertos, comunidades sin resolución localizada, años sin publicar | S1, S3 | `docs/fuentes.md#calendarios` | — |

## Reglas para quien lo ejecute

- Un día entra solo si aparece **literalmente** en la resolución oficial que se cita. Si no se puede leer, no entra: va a la lista de no verificado.
- Cada día lleva su propia URL; no vale «la URL del calendario» en la cabecera y nada más.
- Si dos fuentes discrepan para el mismo día, se para y se reporta; no se elige una.
- No se transcriben fiestas locales. El ámbito más fino es autonómico.
- El archivo no es código todavía: no se escribe Go ni tests en esta tarea.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario

### L2 — Incidente: primer intento sin resultado (2026-11-30)

El primer worker pasó **131 turnos y 142 llamadas sin escribir un solo fichero**: `data/` no existía
y el árbol estaba limpio. No hay evidencia de que estuviera atascado en una fuente concreta, y sí de
que el alcance era demasiado ancho para una sola pasada: 21 resoluciones oficiales, cada una con su
verificación de enlace, a una petición por minuto.

Parte del incidente fue del orquestador: se cambió de rama mientras el worker estaba en marcha, de
modo que su contexto de trabajo dejó de ser el que tenía al arrancar. No hubo escritura parcial que
lamentar, porque no hubo escritura.

**Replanteo**: se entrega por partes y escribiendo en cuanto se verifica cada ámbito, no al final.
Esta rama hace **AGE 2026 y 2027**, que es lo que desbloquea los casos de plazos y la validación del
calendario. Las 19 comunidades van en una tarea aparte, con su propio PR y su propia revisión.
