# Informe de review: REF-05

- **Revisor**: `jd-judge-a` (contexto limpio, solo lectura, otro modelo). Además, el agente
  orquestador ejecutó el binario y el test nuevo, y probó el golden rompiéndolo.
- **Fecha**: 2026-12-02
- **Alcance revisado**: `dev..` sobre `tm/REF-05-error-example` — 6 ficheros, 66 líneas de cambio
  efectivo: `docs/ARRANQUE.md` §6.3, el golden `testdata/render/error-calendar-missing.json`, las dos
  muestras de `internal/output` que lo fijaban, el test nuevo de `internal/app` y `odd/backlog.md`.
  La revisión nativa de RDD no se abrió: `assess` del rango dio **medio** con `reviewDue: false`
  (`under_budget`, 66 líneas) y no aplicaba ningún ítem de riesgo alto.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | `odd/backlog.md:20,25` | Las dos entradas nuevas citan `odd/reviews/REF-05.md` y el fichero **no existía** todavía: `scripts/require_review.sh` extrae `REF-05` del título del PR y sale con 1 sin él, así que el PR habría fallado su propia puerta mecánica. | Este informe. La puerta se comprueba en local antes de abrir el PR: `require_review: odd/reviews/REF-05.md present and structurally complete for task REF-05`. |
| nit · corregido | `internal/app/deadline_test.go` | El test nuevo depende de una precondición de datos —`region:AN` sin calendario transcrito para 2028— que no declaraba. Transcribir ese calendario (un PR de datos legítimo) lo rompería, y con razón, pero sin decir por qué. | Una línea en el comentario del test nombrando la precondición, que es como los casos de `testdata/plazos/` declaran sus entradas. |
| nit · corregido | `odd/backlog.md:20` | La entrada de REF-08 atribuía el `status: assumed` al art. «31.2.a»; el código no es coherente consigo mismo (el comentario de `EffectiveFilingAt` en `internal/plazos/compute.go:245` dice **31.2.b** y el aviso de `:622` dice **31.2.a**). | Se cita el artículo sin la letra (`art. 31.2`) y las dos líneas del código, para no fijar en el backlog una atribución que aún está sin resolver. |
| note | `internal/app/deadline_test.go` | El acoplamiento intencionado: si alguien retoca el mensaje o la pista, fallan a la vez el ejemplo del manual, el golden y el test que los ata. Es lo que se busca: la alternativa es exactamente la deriva que motivó REF-05. | Ninguna. |

## Lo verificado, con evidencia

- **La salida real.** El binario compilado (`cmd/tramites`) con
  `deadline --from 2028-01-10 --amount 5 --unit business_days --scope region:AN --json` responde
  `exit=4` y unos bytes **idénticos** al golden (`diff` sin diferencias, incluido el salto de línea
  final); el bloque JSON de `docs/ARRANQUE.md` §6.3 también es idéntico al golden. La fecha de
  captura que declaran el documento y los dos comentarios (2026-12-02) es la del sistema.
- **No queda ninguna promesa inventada en documentación viva.** `assume-national-only`,
  `assume-no-holidays` y el mensaje español solo aparecen en `odd/` (histórico: la especificación
  original de CORE-01, el informe de REF-02 y las entradas de backlog, donde nombrarlos es su
  trabajo) y en `docs/plazos.md` y P-08, que **no se tocan**: son REF-08, una decisión de producto y
  de derecho. Cero apariciones en código, tests, goldens, `schemas/` o documentación viva.
- **El test nuevo ata de verdad, y se probó rompiéndolo.** No compara tres copias del mismo literal:
  llama a `Deadline` (la entrada que usa la CLI), exige el `errs.Error` tipado con `errors.As`, lee y
  decodifica el golden del disco y compara las estructuras. Mutar la pista del golden → rojo con el
  «real … want …» a la vista; mutar el mensaje → rojo; restaurar → verde en `internal/app` y en
  `internal/output`, que además cubre lo que la comparación de estructuras no ve (orden de claves y
  espacios del sobre).
- **Las dos muestras de `internal/output`** son los literales del binario, y sus comentarios dicen la
  verdad: fecha de captura, comando exacto y por qué el mensaje va en inglés (`AGENTS.md` §6.4).
- **Alcance.** El diff no toca `docs/plazos.md` ni P-08, y la entrada de REF-08 describe lo que
  dicen los documentos y lo que hace el código: ninguno de los dos flags existe (`deadline --help` no
  los lista; `--assume-national-only` da `usage: unknown flag`) y `plazos.StatusAssumed` existe solo
  para la hora 00:00 del registro abierto 24 h.
- `bash scripts/check.sh` completo en `==> check: OK`, antes y después de los arreglos de esta ronda.

## Veredicto

**Aprobado tras una ronda de corrección.** El cambio de fondo era correcto desde el principio —el
ejemplo es la salida real del binario y su golden está atado al fallo que el comando produce—; la
ronda añadió el informe que faltaba, la precondición de datos que el test daba por sabida y una
atribución de artículo que no debía quedar fijada. Sin blockers.

### No verificado

- `make check` corrido por el revisor: sus límites de tiempo se lo impidieron, y lo hizo el agente
  orquestador en su lugar (`==> check: OK`, dos veces). El revisor lo declara en vez de suponerlo.
- La regeneración por el mecanismo de `make golden`: la igualdad se comprobó contra el binario
  directamente, que es más fuerte.
- Las superficies TUI y MCP de este error: fuera del diff, y un `grep` confirma que no llevaban los
  literales viejos.
- Las fuentes reales: esta tarea no descarga nada.
