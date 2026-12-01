# AGENT-01a · `docs/cli-spec.md` generado y comprobado en CI

Entrega de `docs spec` (ARRANQUE §582, fila AGENT-01): el documento de referencia
de la CLI se genera desde el árbol de comandos y el gate comprueba que coincide
con el binario. Rama `tm/AGENT-01a-cli-spec`, contra `dev`.

## Specs

- **S1** — «`docs/cli-spec.md` y `tramites docs spec --check`: es la última raya
  PENDIENTE del gate.» (petición del propietario, L1)
- **S2** — «`docs/cli-spec.md` **generado y comprobado en CI**» (`docs/ARRANQUE.md:582`);
  «`docs/cli-spec.md` coincide con el binario | `tramites docs spec --check`»
  (`AGENTS.md:137`).
- **S3** — El gate no admite verde falso: un paso `PENDIENTE` «does not fail the
  run, and it never counts as green: a check that pretends to be green is worse
  than no check» (`scripts/check.sh:9-17`). Implementar S1-S2 es borrar la línea
  `scripts/check.sh:140` y poner un paso que salga distinto de cero al no coincidir.
- **S4** — «Verifica ejecutando el binario, no leyendo código» y «`make check` en
  verde» (L1). La evidencia del PR son comandos y su salida, con `./bin/tramites.exe`
  en Windows.
- **S5** — «Commits en unidades revisables (~400 líneas), tests y docs con el
  código, y Conventional Commits con el ID en inglés. No commitees a `dev`
  directamente: rama, PR, CI en verde, merge.» (L1)
- **S6** — «Todo PR con ID lleva su informe en `odd/reviews/<ID>.md` con
  `## Hallazgos` y `## Veredicto`» (L1): este PR entrega `odd/reviews/AGENT-01.md`.
- **S7** — El documento es **solo lo derivable** del binario: comandos, flags,
  tipo, obligatoriedad, valor predeterminado y textos de ayuda. Ni versión ni
  fecha: obligarían a regenerar en cada release y convertirían el gate en ruido
  (decisión aprobada, L2).

## Tasks

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | `internal/clispec`: renderer determinista del árbol cobra a markdown, sin `os` ni `time`, con regla explícita de exclusión (`help`, `completion`, `-h/--help`) | S2, S7 | `internal/clispec/` | C1 |
| T2 | `output.Wrap`: exportar el ajuste a celdas ya probado de `width.go`, sin cambiar su comportamiento | S2 | `internal/output/width.go` | C1 |
| T3 | `tramites docs spec`: imprime el documento por `internal/output`, `--json` responde con el sobre de error de uso (§6.3), ayuda en inglés como sus hermanos | S2, S7 | `internal/cli/docs.go` | C2 |
| T4 | `docs spec --check`: compara con `--file` (predeterminado `docs/cli-spec.md`), falla con diagnóstico y el comando de regeneración | S1, S2, S3 | `internal/cli/docs.go` | C3 |
| T5 | `docs/cli-spec.md` generado de verdad + borrar `scripts/check.sh:140` + paso `go test -run TestDocSpecMatchesRepositoryDoc` + entrada en `docs/feature-map.md` + `REF-04` en `odd/backlog.md` | S1, S3 | `docs/`, `scripts/`, `odd/` | C3 |
| T6 | Informe `odd/reviews/AGENT-01.md`, verificador independiente y revisión nativa (riesgo item 5: toca CI) | S6 | `odd/reviews/` | C3 |

Orden: C1 → C2 → C3. Cada uno con sus tests; `make check` verde al cerrar cada uno.

## Decisiones de diseño (aprobadas en L2, salvo donde se indique)

1. **Fuente de verdad = árbol de cobra.** El documento no se escribe a mano.
2. **Nada no derivable dentro.** Sin versión, sin fecha, sin prosa manual.
3. **Idioma según `AGENTS §6.4`.** Prosa del documento en español; textos de
   ayuda citados tal cual los sirve el binario (hoy: descripciones largas en
   inglés, flags en español). Unificar el idioma del `Long` es `REF-04`, fuera
   de este PR.
4. **Exclusión explícita de lo que añade el framework.** El documento no lista
   `help`, `completion` ni `-h/--help`, y lo dice en su cabecera; un test falla si
   aparece un tercer comando automático.
5. **Ancho fijo de 80 celdas**, no el de la terminal: `--check` necesita una
   forma canónica del documento. Garantizado por test celda a celda.
6. **`--json` no aplica**: `docs spec` es un documento de texto; con `--json`
   responde el sobre de error de uso. Sin esquema nuevo, sin golden JSON.
7. **Pendiente de decisión del propietario (S3/T4)**: el código de salida de una
   comprobación fallida no existe en §6.3 (0,1,2,4,5,6,7,130). No se inventa: se
   pregunta antes de C3.

## Log

- **L1** (petición del propietario, verbatim, extracto que autoriza esta entrega):

  > SIGUIENTE TRABAJO, EN ESTE ORDEN
  > 1. `docs/cli-spec.md` y `tramites docs spec --check`: es la última raya PENDIENTE
  >    del gate.
  >
  > CÓMO SE TRABAJA AQUÍ (esto costó errores reales)
  > - Verifica ejecutando el binario, no leyendo código. `make build` y luego
  >   `./bin/tramites.exe ...` (en Windows el `.exe`; un `bin/tramites` viejo sin
  >   extensión te hará perder media hora).
  > - Decide tú el tamaño: cada entrega se parte hasta que quepa en un review.
  >   Los intentos grandes murieron sin escribir nada.
  > - NUNCA cambies de rama mientras un worker siga vivo. Si hay trabajo en paralelo,
  >   usa `git worktree add`. `gh pr merge` funciona desde cualquier rama, así que no
  >   hay excusa para mover el árbol con trabajo en vuelo.
  > - Todo PR con ID lleva su informe en `odd/reviews/<ID>.md` con `## Hallazgos` y
  >   `## Veredicto`; el gate lo exige y falla si falta. El nombre del fichero usa el
  >   ID tal como lo lee el gate: `SRC-02a` exige `SRC-02.md`.
  > - Commits en unidades revisables (~400 líneas), tests y docs con el código, y
  >   Conventional Commits con el ID en inglés. No commitees a `dev` directamente:
  >   rama, PR, CI en verde, merge.
  >
  > Empieza proponiendo el plan del primer punto (`docs/cli-spec.md`) antes de escribir
  > código.

- **L2** (decisiones del propietario sobre el plan, verbatim de sus respuestas):
  «Aprobar el plan y empezar ya» y «Documentar tal cual + REF-04 en el backlog».
  Con eso: fuente de verdad derivada (S7), idioma sin tocar (REF-04), item 5 de
  riesgo asumido con verificador independiente.

- **L3** (observación del binario, `./bin/tramites.exe --help`, exit 0): la
  superficie real es `deadline`, `calendar`, `data status`, `data update`, `--json`
  global, más los comandos `help` y `completion` que cobra añade solo. De ahí la
  regla de exclusión explícita (decisión 4) y el hallazgo del idioma mixto (REF-04).

- **L4** (corte en tres commits, no dos): C1 renderer+tests (~270), C2 comando
  (~140), C3 check+documento+gate (~250). Mismo plan aprobado, revisión más pequeña.

- **L5** (decisión del propietario: tipo `spec_outdated` y código 8). Se entrega
  en **este mismo PR**, en su propio commit, y no en un PR aparte: `P-10`
  («Contrato estable. JSON con `schema_version`; cambios en PR aparte») apunta a
  modificaciones de un contrato que otros ya consumen, y esto es un tipo de error
  **aditivo** que nace con el comando que lo necesita y no cambia ningún tipo
  existente. Si el revisor lo lee al revés, el cambio está aislado en un commit y
  se puede sacar a su propio PR sin tocar el resto.

- **L6** (disposición del propietario: **saltar la revisión nativa de este
  candidato**). `gentle_review inspect` ofreció `review.start` con
  `--base-ref=2e43e33 --committed-only=true`, y ese `2e43e33` es el commit
  inicial de `main` («docs: add project manual and startup brief»): el candidato
  ofrecido son 349 ficheros y 35.501 líneas, la historia entera del proyecto, no
  esta entrega. La autoridad es `not_replayable`, así que empezarla sobre el
  artefacto equivocado no se deshace. Se salta, se entrega con el review gate de
  `AGENTS.md` §6.2 (subagente de contexto limpio que recalcula) y se anota el
  defecto: con PRs contra `dev`, la base derivada debería ser `dev`, no `main`.

- **L7** (cierre). Entregado en 9 commits: `internal/clispec` (renderer + `Compare`), `output.Wrap`,
  `tramites docs spec` con `--check`/`--file`, `docs/cli-spec.md` generado (306 líneas tras el
  `probe` de prueba, 292 en la entrega), el paso nuevo de `scripts/check.sh` y la fila `REF-04`.
  Evidencia: `docs spec` verde (`exit=0`), documento alterado `exit=8` nombrando línea, `--json`
  `exit=2`, gate rojo al añadir un comando y verde al revertir, `make check` con `==> check: OK`.
  Dos condiciones **no** cumplidas y declaradas en `odd/reviews/AGENT-01.md`: el revisor de contexto
  limpio se colgó 30 min (la ronda no fue independiente) y la revisión nativa se saltó por L6.
