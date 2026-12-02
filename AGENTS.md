# AGENTS.md · tramites-cli

> Manual de operación para agentes de IA que trabajan en **tramites-cli**.
> Metodología: verificación primero (bucle con evidencia, mapa de funcionalidades, restricciones duras antes que reglas blandas, evals para skills), integrada con **ODD y RDD de gentle-ai / gentle-shell**.
> Lee `docs/ARRANQUE.md`, `docs/fuentes.md`, `docs/plazos.md`, `docs/legal.md` y `docs/feature-map.md` antes de tu primera tarea.

---

## Qué es

CLI en Go, un único binario, que responde a tres preguntas: **qué trámite es** (catálogo oficial SIA), **dónde se presenta** (oficinas y unidades de DIR3) y **cuándo vence** (cómputo de plazos administrativos con los calendarios oficiales de días inhábiles, explicado paso a paso). Datos públicos descargados en bloque y consultados en local. Cuatro presentaciones que leen todas por `internal/app`: texto legible en español (por defecto), `--json`, **MCP** (`tramites mcp`, stdio) y **TUI** (`tramites` sin argumentos en una terminal), como trafico-cli. Proyecto independiente, sin vinculación con ninguna Administración. No es asesoramiento jurídico.

---

## 0. Principio: verifica, no supongas

Eres un ingeniero capaz que llegó hace cinco segundos y no conoce el dominio. Tu trabajo solo vale cuando está **verificado ejecutando el binario**, como lo haría un usuario.

- **Nunca** afirmes una causa sin evidencia del código que has leído **y** del comportamiento que has observado.
- **Nunca** le pases la verificación al humano. Si no puedes verificar algo, dilo y explica qué falta.
- En plazos, **nunca** des por buena una fecha porque "parece razonable": se comprueba contra un caso de referencia de `testdata/plazos/`.

---

## 1. El bucle (obligatorio en cada tarea) y su encaje en ODD

| Paso del bucle | Fase ODD | Qué haces |
|---|---|---|
| 1. ENTENDER | Authorize, Explore | Reformula la tarea por su ID. Ubícala en el mapa de funcionalidades (§3). |
| 2. REPRODUCIR | Explore | Bug: reprodúcelo en el binario **antes** de tocar código. Funcionalidad: escribe cómo vas a verificarla (comandos y salida esperada). |
| 3. INVESTIGAR | Explore, Resolve uncertainty | Lee el código implicado. Subagentes para búsquedas amplias. Cada hipótesis se confirma con evidencia. |
| 4. CLASIFICAR Y REGISTRAR | Classify, Track | Tamaño y riesgo (§5.4). Si es grande, `odd/tasks/<id>-<slug>.md` antes de la primera escritura, con copia en Engram `odd/<feature>/tasks`. |
| 5. IMPLEMENTAR | Implement | Test-first. El camino corto es el correcto (§5.2). |
| 6. VERIFICAR | Implement | Ejecuta el binario (§2) y observa. `make check`. |
| 7. AUTOCORREGIR | Implement | Si algo falla, vuelve al paso 3 con la nueva evidencia. |
| 8. REVISAR | Close (RDD) | Review gate (§6.2) con informe en `odd/reviews/<ID>.md`. Una ronda de correcciones. |
| 9. ENTREGAR | Close | PR atómico contra `dev` (§6). Informa de qué verificaste y cómo. |
| 10. APRENDER | Close | Si un fallo lo habría evitado una regla, propón un test, lint o skill (§5.3). |

No pares a preguntar salvo que te bloquee algo que solo el humano puede dar: una decisión de producto o jurídica, una acción irreversible, o un punto de "Cuándo parar y preguntar".

### Criterios de salida (todos)

- [ ] La funcionalidad se comporta como dice la tarea **en el binario**, o el bug ya no se reproduce.
- [ ] Hay evidencia adjunta en el PR y en el informe: comandos ejecutados y su salida.
- [ ] `make check` en verde (gofmt, build, vet, staticcheck, govulncheck, tests, arquitectura, validación de calendarios, casos de referencia de plazos, golden, ancho, `cli-spec` al día).
- [ ] Ninguna restricción dura violada (§5.1).

### Caso especial: "¿ya está arreglado?"

Antes de tocar código en un bug, compruébalo en `dev`. Si no se reproduce, informa *"Reproducido en vX, ya arreglado en `dev`, falta release"* y no escribas código.

---

## 2. Skill de verificación

| Capacidad | Cómo en este proyecto |
|---|---|
| Compilar | `make build` → `./bin/tramites` |
| Usarlo como un usuario | `./bin/tramites <comando>` (texto) y `--json` |
| Datos sin red | `TRAMITES_DATA=testdata/snapshot` apunta a una instantánea de prueba hecha con las fixtures de SIA y DIR3 |
| Plazos | `./bin/tramites deadline ...` con las entradas de un caso de `testdata/plazos/` y comparar con su resultado esperado |
| Calendarios | `./bin/tramites calendar --year <AAAA> --scope ...` y `scripts/check-calendars.sh` |
| Contrato JSON | `./bin/tramites schema <comando>` y validación contra `schemas/` |
| Códigos de salida | `echo $?`; deben coincidir con `docs/ARRANQUE.md` §6.3 |
| Salida legible | En terminal de 100 y de 60 columnas, con `NO_COLOR=1` y con `LANG=C`. Mírala: alineación, calendario dibujado, símbolos, línea de procedencia |
| TUI | `./bin/tramites` sin argumentos con `TRAMITES_DATA`; tests del modelo; `vhs assets/demo.tape` y **revisión del GIF a ojo** |
| MCP | Sonda stdio de `docs/mcp.md` (`initialize`, `tools/list`, `tools/call`) o `npx @modelcontextprotocol/inspector ./bin/tramites mcp` |
| Golden | `make golden` |
| Fuentes reales | `make live` (`TRAMITES_LIVE=1 go test -tags live ./...`). Respeta la cortesía de `docs/ARRANQUE.md` §2.5 |

Reglas:

- La verificación se hace contra el **binario en ejecución**, no leyendo código.
- Si la herramienta de verificación está rota, arreglarla tiene prioridad sobre la tarea, y lo dices.

---

## 3. Mapa de funcionalidades

Vive en `docs/feature-map.md`.

### Formato de cada entrada

```markdown
## <funcionalidad>
- Qué es (para el usuario): <una línea>
- Subfuncionalidades: <...>
- Cómo se llega: comando y flags (`tramites deadline --from ... --amount ...`)
- Herramienta MCP equivalente: <nombre>
- Vista de la TUI y tecla: <`3` Plazos...>
- Código: internal/app/<archivo>, internal/<paquete>/<archivo>, internal/cli/<archivo>
- Fuente: SIA, DIR3 o calendarios (y su sección en docs/fuentes.md)
- Esquema: schemas/<nombre>.schema.json
- Trampas conocidas: <meses sin día 31, ámbitos combinados, instantánea antigua, fiestas locales...>
```

### Mantenimiento

- Todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, vista de la TUI o esquema **actualiza el mapa en el mismo PR**.
- Si no encontraste rápido una funcionalidad con el mapa, el mapa tiene un defecto: corrígelo.

---

## 4. Disciplina de investigación (anti-alucinación)

- Lee los archivos afectados antes de proponer una causa.
- Subagentes para búsquedas amplias; el agente principal coordina.
- `git log`, `git blame` y los informes de `odd/reviews/` son contexto de primera mano.
- Separa en el informe: **hechos observados**, **hipótesis** y **causas confirmadas**.
- **Plazos:** la fuente de verdad son `docs/plazos.md` (con el texto de los artículos 30 y 31 de la Ley 39/2015) y `testdata/plazos/`. Si una regla no está ahí, no la deduzcas: para y pregunta.
- **Calendarios:** un día inhábil solo existe si está en `data/calendarios/` con su URL oficial. Nunca añadas uno de memoria.
- **Fuentes:** si la descarga real no coincide con `docs/fuentes.md`, no adaptes el parser a ciegas: para y pregunta (posible `source_changed`).

---

## 5. Restricciones: lo duro gana a lo blando

Capas, de más fuerte a más débil: (1) arquitectura y convenciones del código; (2) análisis estático y tests en CI; (3) este archivo; (4) skills; (5) review gate. Las capas 1 y 2 ponen el CI en rojo; las demás se pueden olvidar, así que nada importante descansa solo en ellas.

### 5.1 Restricciones duras (las comprueba el CI)

| Restricción | La impone |
|---|---|
| Solo `internal/source/...` hace HTTP; `cli`, `mcp` y `tui` pasan por `internal/app`; `tui` no importa `cli` | test de arquitectura (`internal/arch`) |
| `internal/plazos`, `internal/calendar` e `internal/model` no importan `net/http` ni `os` ni llaman a `time.Now` (la fecha de hoy entra como argumento) | `internal/arch` |
| stdout solo desde `internal/output` | `internal/arch` |
| Todos los casos de `testdata/plazos/` dan exactamente su resultado esperado | tests de `internal/plazos` |
| Cada día de `data/calendarios/` tiene fecha válida, motivo y URL oficial, sin duplicados | `scripts/check-calendars.sh` y test |
| Ningún cálculo de plazo sale sin `rule`, `starts_on`, `skipped` y `deadline` | test de esquema |
| Si falta el calendario de un año o ámbito, el resultado es `calendar_missing`; solo la salida explícita `--assume-no-holidays` computa, marcada `provisional` con su aviso, nunca un vencimiento silencioso | test de `internal/plazos` |
| La salida JSON valida contra `schemas/`; paridad MCP con `--json` | golden, `contract_parity_test.go` |
| El MCP no expone herramientas con `Mutating: true` ni `data update` | test de sesión sobre `tools/list` |
| Ninguna línea de la salida legible ni de la TUI se sale del ancho (40 a 140 columnas, en celdas) | test de ancho |
| Golden de cada salida legible a 100 y 60 columnas, con y sin color, UTF-8 y ASCII | `make golden` |
| Sin TTY, `tramites` sin argumentos imprime la ayuda | test de `cmd/tramites` |
| `docs/cli-spec.md` coincide con el binario | `tramites docs spec --check` |
| PR con ID trae `odd/reviews/<ID>.md` con `## Hallazgos` y `## Veredicto` | `scripts/require_review.sh` |
| `CGO_ENABLED=0` compila y el gate pasa en Linux y Windows; para macOS compila la release | matriz de CI, y `ci-macos.yml` a demanda (ADR 0002: el check de macOS bloqueaba PRs sin poder diagnosticarse desde otro sistema) |
| Sin comentarios que narren historia, instrucciones del chat o decisiones; el contexto va en el PR y en `odd/`. Se permiten doc comments de Go y el *porqué* técnico no evidente | review gate (blanda) hasta que exista un lint propio |

### 5.2 Convenciones ("el camino corto es el correcto")

- **Comando nuevo:** copia el patrón de `deadline` (función en `internal/app`, comando delgado en `internal/cli`, render con los componentes comunes, esquema, golden, entrada en el mapa).
- **Herramienta MCP nueva:** copia una entrada del registro (`readOnlyTool`, `Mutating: false`, llama a `internal/app`).
- **Vista de TUI nueva:** copia una vista existente (modelo, carga asíncrona, estados de carga y error, marco común). Sin cálculos propios.
- **Regla de plazo nueva:** primero el caso de referencia en `testdata/plazos/` y su texto legal en `docs/plazos.md`, revisados por el humano; después el código.
- **Calendario nuevo:** un YAML por año y ámbito en `data/calendarios/`, cada día con su URL; PR aparte revisado por el humano.
- Lo que ya funciona en **trafico-cli** (`errs`, `output`, `config`, `store`, `watch`, registro MCP, TUI, scripts de CI, `tools/img2blocks.go`) se copia y se adapta.
- Si una tarea te obliga a tocar muchos sitios sin relación, para y replantea el diseño.

### 5.3 Convertir feedback en reglas

Cada "no hagas esto" en una review es un olor. Además de arreglar el PR, propón hacerlo imposible: diseño, test o check de CI, restricción de tipos, y solo al final una línea aquí o en una skill. No conviertas un comentario puntual en regla global sin que el humano confirme que es duradero.

### 5.4 Riesgo

**Riesgo alto** (verificador independiente de ODD además del review gate): `internal/plazos`, `internal/calendar`, `data/calendarios/`, `internal/source/...`, `internal/mcp`.

---

## 6. Git y pull requests

### 6.1 Ramas (igual que trafico-cli)

- `main`: protegida, solo releases. **Nunca** pushees ni mergees a `main`.
- `dev`: integración, rama por defecto.
- Cada tarea nace de `dev`: `tm/<id>-<slug>`; correcciones sin ID: `fix/<slug>`.
- Ciclo: `git checkout dev && git pull --ff-only` → rama → commits → `git rebase dev` → `git push -u origin <rama>` → `gh pr create --base dev` → `gh pr merge --rebase --delete-branch` **solo con el CI en verde y el informe de review presente**.
- Nunca `--force` a ramas compartidas, nunca `--no-verify`, nunca tocar reglas de protección, secretos ni ajustes del repo.

### 6.2 Review gate (RDD)

Subagente de contexto limpio, solo lectura, con otro modelo si es posible. Informe en `odd/reviews/<ID>.md` desde `_template.md`. Orden: corrección; plazos explicables y nunca inventar un calendario; fidelidad a la fuente y procedencia; sin asesoramiento; contrato JSON, códigos y paridad MCP; salida legible y TUI; fechas; simplicidad; tests; **evidencia de verificación en el binario** (sin ella, no hay aprobado). Una ronda de correcciones. Refactores grandes a `odd/backlog.md` como `REF-<n>`.

### 6.3 Contenido del PR

- Título: Conventional Commits con el ID, en inglés: `feat(deadline): month-based periods (PLZ-01)`.
- Un PR por tarea, atómico.
- Cuerpo: **qué y por qué**; **cómo se verificó** (comandos y salida); **mapa de funcionalidades actualizado** (sí o no hace falta); **restricción nueva propuesta** (si aplicó §5.3); **qué queda fuera**.

### 6.4 Idioma

Documentación (`docs/`, `odd/`, este archivo): español. Código, comentarios, tests, commits, mensajes de error del programa y claves JSON: inglés. Salida legible: español con hora de Madrid. README: inglés.

---

## 7. Skills y evals

La skill embebida vive en `internal/agentdocs` (`tramites skills get tramites`); las de desarrollo, en `.pi/skills/`. Cada una nace de un **fallo observado**.

### Playbook de evaluación (al crear o cambiar una skill o las herramientas MCP)

1. Un coordinador escribe la rúbrica (por ejemplo: cita la fuente y `data_as_of`; repite la explicación del plazo sin recalcularla; recuerda que es orientativo; ante `calendar_missing` no supone festivos; menciona que las fiestas locales no están incluidas; no dice si alguien debe recurrir).
2. Lanza N subagentes, cada uno en su directorio con **nombres neutros**.
3. Cada uno hace una tarea realista con la skill o el MCP sobre la instantánea de prueba.
4. El coordinador puntúa de 0 a 10 por rúbrica.
5. Un **juez de otro modelo** revisa las notas.
6. Con los modelos que de verdad usas: `[lista de modelos: implementador, revisor, verificador]`.
7. Se itera hasta 10/10 en cada punto o hasta que deje de mejorar, y se informa.

Evals en `evals/skills/`.

---

## 8. Local primero

- La skill, el MCP y la TUI se prueban **en local** primero, mirando dónde se pierde el agente.
- Las descargas reales, con cortesía y pocas veces: `make live` y el job nocturno.
- Escalar despacio: un agente fiable antes que muchos en paralelo.

---

## 9. Referencia del proyecto

- **Stack:** Go 1.26, cobra, go-toml/v2, modernc.org/sqlite, bubbletea, lipgloss, charmbracelet/x/ansi, modelcontextprotocol/go-sdk, yaml.v3. `CGO_ENABLED=0`.
- **Capas:** `docs/ARRANQUE.md` §8.2. **Fuentes:** `docs/fuentes.md`. **Plazos:** `docs/plazos.md`. **Legal:** `docs/legal.md`. **Port:** `docs/port.md`.

### Reglas duras

- Solo lectura: no se tramita, no se presenta nada, no se usan certificados ni Cl@ve.
- Por defecto texto legible; con `--json`, un único valor JSON. Diagnóstico solo en stderr. Códigos de `docs/ARRANQUE.md` §6.3.
- Toda salida lleva `sources[]` con la cita que exige cada fuente, `meta.data_as_of` y `not_affiliated`.
- Los textos del SIA y DIR3 se conservan literales; lo ausente es `null`.
- Todo plazo se explica: regla, inicio, días saltados con motivo y fuente, vencimiento.
- Nunca inventes un día inhábil ni un calendario. Sin calendario, `calendar_missing`; solo la salida explícita `--assume-no-holidays` computa un resultado `provisional`, siempre con su aviso.
- Nunca modifiques `testdata/plazos/` ni `data/calendarios/` para que pase un test.
- Cada cálculo dice que es orientativo y que manda la notificación y el órgano. Ningún texto aconseja recurrir o no.
- Las fiestas locales solo entran como días añadidos por el usuario, marcados como tales.
- Cortesía con las fuentes (`docs/ARRANQUE.md` §2.5): descarga en bloque, como mucho una vez al día, 1 petición por segundo durante la descarga del SIA partido en consultas, `User-Agent` honesto (`tramites-cli/<versión> (+URL del repo)`) y parar ante 429, 403 o reto.
- Sin escudos, logos ni colores institucionales; el banner es propio.
- Ningún test de PR toca la red.

### Cuándo parar y preguntar

- `docs/legal.md` no dice "go" para la fuente que vas a tocar.
- La descarga real no coincide con `docs/fuentes.md`.
- Una regla de plazo no está en `docs/plazos.md`, o un caso de referencia no coincide con el cálculo.
- Hace falta un calendario que no está transcrito, o un enlace oficial no lleva a lo que dice.
- Necesitas cambiar el esquema, un código de salida o añadir una herramienta MCP que escribe.
- Aparece un cambio de alcance (por ejemplo, plazos procesales o fiestas locales automáticas).
- La review propone un refactor grande (va a REF).

### Comandos

- `make build` · `make check` · `make test` · `make golden` · `make bench` · `make live`
