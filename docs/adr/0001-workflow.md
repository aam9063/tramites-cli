# ADR 0001 — Flujo de trabajo, ramas y harness

- **Estado**: aceptado
- **Fecha**: 2026-11-30
- **Tarea**: H-01
- **Sustituye**: `docs/ARRANQUE.md` §0 paso 2, §10.4 y §14 (H-02) y `AGENTS.md` §6.1, allí donde
dicen que `dev` es la rama por defecto, por decisión del propietario del 2026-11-30

## Contexto

H-01 pide un ADR «con versiones y avisos» (`docs/ARRANQUE.md` §14) y §10.1 fija este archivo como
su destino. El motivo es que las versiones de `pi`, `gentle-ai` y del propio repositorio condicionan
el ciclo de trabajo, y una versión distinta cambia lo que el agente puede hacer; sin dejarlas
anotadas, un cambio de harness se descubre cuando algo falla. H-02 pide el repositorio con `main` y
`dev` y reglas de protección.

El repositorio nace vacío. En su arranque hay una decisión explícita del propietario del proyecto
que contradice el arranque: la rama por defecto es `main`, no `dev`, y las dos ramas se suben al
remoto desde el primer commit, para que el proyecto empiece sincronizado.

## Decisión

### Ramas

| Rama | Quién escribe | Regla |
|---|---|---|
| `main` | solo una persona | Solo releases (`v0.x.y`). **Es la rama por defecto del repositorio.** |
| `dev` | el agente, vía PR | Integración continua. |
| `tm/<id>-<slug>` | el agente | Una tarea del backlog por rama, nacida de `dev`. |
| `fix/<slug>` | el agente | Corrección puntual sin ID de tarea. |

Ciclo por tarea (§6.1 de `AGENTS.md`):

1. `git checkout dev && git pull --ff-only` antes de crear la rama.
2. Trabajo en commits de unidad revisable (~400 líneas cambiadas), con tests y docs junto al código.
3. `git rebase dev` si `dev` avanzó.
4. `git push -u origin tm/<id>-<slug>` y `gh pr create --base dev`.
5. `gh pr merge --rebase --delete-branch`, solo con el CI en verde y el informe de review presente.
6. La rama se borra: no se dejan ramas muertas.

`dev` a `main` solo con decisión humana explícita. El cierre de una ola es el momento natural para
proponerlo, no para ejecutarlo.

### Desviación respecto del arranque: la rama por defecto es `main`

El arranque (§10.4) y `AGENTS.md` (§6.1) dicen que `dev` es la rama por defecto. Se cambia a `main`
por decisión del propietario el 2026-11-30, en el arranque del proyecto, para que el remoto quede
completo y legible desde el primer día: quien entre al repositorio ve la rama de releases.

Consecuencias que esta decisión asume:

- **Un clon nuevo aterriza en `main`, no en `dev`.** Todo trabajo empieza con
  `git checkout dev && git pull --ff-only`, nunca desde la rama en la que caiga el clon. El primer
  comando del ciclo de arriba deja de ser una comodidad y pasa a ser obligatorio.
- Los enlaces por defecto del repositorio y las acciones de GitHub que asumen integración continua
  apuntan a `main`. El CI de PR no depende de la rama por defecto: dispara por evento.
- Se puede volver atrás en cualquier momento con `gh repo edit --default-branch dev`, sin tocar el
  historial.

**El manual sigue sin corregir.** `AGENTS.md` §6.1 describe `dev` como rama por defecto y no se
toca en este PR: el cambio de `AGENTS.md` va con OPS-01, que es donde nace el esqueleto y donde el
manual se copia y adapta entero. Hasta entonces, este ADR es la referencia vigente para las ramas y
el desacuerdo está a la vista, no escondido. Si OPS-01 no llega, este ADR queda como única fuente y
el desacuerdo se cierra en el primer PR que toque `AGENTS.md`.

### Reglas de protección

Pendientes, y a propósito. Las reglas de H-02 exigen un check de CI llamado `check` en `main` y
`dev`, más `review-report` en `dev` (§12 del arranque). Ese workflow se crea en OPS-01/OPS-02. Un
check requerido que ningún workflow publica deja **todos** los PR bloqueados para siempre, incluido
el PR de prueba que OPS-01 debe mergear.

Orden decidido:

1. OPS-01 trae `.github/workflows/ci.yml` con `check` y `review-report`.
2. OPS-02 deja `docs/feature-map.md` y `scripts/require_review.sh`.
3. Con los dos checks ya publicados al menos una vez, se activan las reglas de protección en `main`
   y `dev`: PR obligatorio, checks requeridos, sin force-push, sin push directo.

Mientras tanto, el merge a `dev` se apoya en `make check` local ejecutado por el agente, y cada PR
lo dice en su cuerpo. La protección se pide en la review de OPS-02, no antes.

### Idioma de los artefactos

- **Documentación del proyecto** (`docs/`, `AGENTS.md`, ADR, `odd/`): español, porque la fuente de
  verdad (`docs/ARRANQUE.md`) y el público objetivo son hispanohablantes.
- **`README.md`: inglés**, como fijan `AGENTS.md` §6.4 y `docs/ARRANQUE.md` §14 (AGENT-02). No es
  una excepción a la regla anterior: es la que se aplica al README.
- **Código, comentarios de código, nombres de tests, mensajes de commit, mensajes de error del
  programa y claves JSON**: inglés.
- **Salida legible de la CLI y de la TUI**: español, con hora de Madrid.

### Harness verificado (2026-11-30)

| Pieza | Versión / estado |
|---|---|
| `pi` (gentle-shell) | 1.7.0, en `C:\nvm4w\nodejs\pi.cmd` |
| `gentle-pi` (paquete de Pi) | 5.0.0 |
| `gentle-ai` | 5.1.0 |
| Go | go1.26.1 windows/amd64 |
| Node | 24.22.1 |
| `gh` | 2.97.0 |
| `git` | 2.49.0.windows.1 |
| Memoria | Engram alcanzable por handshake MCP stdio |
| RDD | `on` por decisión global; `clone-local` sin definir |
| Agentes configurados por gentle-ai | cursor, vscode-copilot, claude-code, pi |

`gentle-ai doctor` el 2026-11-30 antes de `sync` → 6 comprobaciones OK, 0 fallos, 5 avisos, estado
`degraded`. Avisos y qué hacer con ellos:

1. **`tool:gentle-ai` duplicado en PATH** (`C:\Users\alber\go\bin\gentle-ai.exe` 5.1.0 y
   `C:\Users\alber\AppData\Local\gentle-ai\bin\gentle-ai.exe`). Resuelve la 5.1.0. Deuda de entorno
   del propietario, no del proyecto: si el orden del PATH cambia, se ejecutaría la otra versión sin
   aviso.
2. **`tool:engram` duplicado** (`AppData\Local\engram\bin` y `go\bin`). Misma lectura: deuda de
   entorno. Resuelve la buena.
3. **`tool:claude` duplicado** (`C:\nvm4w\nodejs\claude.cmd` y `AppData\Roaming\npm\claude.cmd`).
   `claude` no se usa en este proyecto; se ignora.
4. **`installed:asset_version`** — los assets están configurados por gentle-ai 5.0.0 y el binario es
   5.1.0. Requiere `gentle-ai sync`. **Resuelto el 2026-11-30**: el propietario autorizó `sync` y se
   ejecutó; `installed:asset_version` pasó a `installed assets match running binary version
   (5.1.0)` y el doctor a 7 OK, 0 fallos, 4 avisos. Efectos colaterales, todos esperados: los 8
   agentes nativos de review de `~/.claude/agents/` (`jd-fix-agent`, `jd-judge-a`, `jd-judge-b`,
   `review-readability`, `review-refuter`, `review-reliability`, `review-resilience`, `review-risk`)
   se **preservaron sin actualizar** porque su ownership no se pudo verificar. Siguen funcionando;
   adoptarlos exige borrarlos uno a uno tras respaldarlos, y es decisión del propietario del
   entorno, no de este repositorio. El paquete `gentle-pi` sigue en 5.0.0: `sync` actualiza los
   assets configurados, no ese paquete. La integración CodeGraph queda pendiente de verificación
   automática en esta versión de Pi.
5. **`pi:mcp`** — Pi tiene MCP deshabilitado en `settings.json` y `pi-mcp-adapter` no está. Engram
   responde por su propia integración, así que no bloquea nada de este repositorio. El servidor MCP
   propio (`tramites mcp`) se prueba con la sonda stdio de `docs/mcp.md`, no con Pi.

Ninguno de los avisos que quedan bloquea el trabajo. Los tres duplicados son deuda de entorno del
usuario; este repositorio no los toca.

## Consecuencias

- El agente tiene autonomía hasta `dev` y ninguna sobre `main`: `dev` es reversible con un revert de
  PR, una release publicada no.
- El CI es el guardián real del merge en cuanto exista. Hasta entonces lo es `make check` local, y
  el PR lo declara.
- Las protecciones llegan después del CI, en el orden de arriba, para no bloquear los PR de la
  propia Ola 1.
- Todo clon nuevo aterriza en `main`: el `checkout dev` deja de ser opcional.

## Verificación

- `pi --version` → 1.7.0; `gentle-ai --version` → 5.1.0; `go version` → go1.26.1.
- `gentle-ai doctor` antes de `sync` → 6 OK, 0 fallos, 5 avisos (arriba, uno por uno); después de
  `sync` → 7 OK, 0 fallos, 4 avisos, `installed assets match running binary version (5.1.0)`.
- `gentle-ai review mode status` → `on` global, `clone-local: unset`.
- `git ls-remote --heads origin` → `main` y `dev` en el remoto, mismo commit inicial.
- `gh repo view aam9063/tramites-cli --json defaultBranchRef` → `main`, repositorio no vacío.
