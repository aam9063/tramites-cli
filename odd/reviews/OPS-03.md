# Informe de review: OPS-03

- **Revisores**: `gentle-ai-verify` (contexto limpio, solo lectura) y la **revisión nativa de RDD**,
  que abrió linaje propio por riesgo alto (`shell_source` sobre `.github/workflows/ci-macos.yml`):
  `review-fca278e1f32dad6c` revisó el diseño que solo se lanzaba a mano y `review-ff6f1fca601efaf4`
  el candidato final con el disparo por etiqueta, tres lentes (`risk`, `resilience`, `readability`),
  otro modelo. Las dos aprobadas y con la autoridad quemada. Además el agente orquestador consultó
  los rulesets por API y ejecutó el gate.
- **Fecha**: 2026-12-02
- **Alcance revisado**: `dev..11c82d1` sobre `tm/OPS-03-macos-on-demand` — 6 ficheros, 118 líneas
  originales: `.github/workflows/ci.yml` (matriz), `.github/workflows/ci-macos.yml` (nuevo),
  `AGENTS.md` §5.1, `docs/ARRANQUE.md` §12 y la fila de OPS-01, `docs/adr/0002-macos-on-demand.md`
  (nuevo) e `internal/cli/mcp_test.go`. **Riesgo alto por entrega y entorno**: cambia el gate que
  bloquea cada PR y qué sistemas dice el proyecto que verifica.
- **Cambio de ajustes del repositorio, autorizado**: el propietario autorizó explícitamente quitar
  `check (macos-latest)` de los checks requeridos, que `AGENTS.md` §6.1 no permite tocar sin
  permiso. Hecho por API y verificado leyendo los rulesets después.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| blocker · resuelto antes del PR | ruleset `dev` (28390392) y `main` (28390401) | `check (macos-latest)` era un check **requerido** en los dos. Quitarlo de la matriz sin quitarlo del ruleset deja cada PR esperando para siempre un check que ya no se reporta: un gate que bloquea sin decir por qué. | Se quitó solo ese contexto de los dos rulesets, con autorización del propietario, y se releyó por API: `dev` exige `check (ubuntu-latest)`, `check (windows-latest)` y `review-report`; `main`, los dos `check`. Nada más se tocó. |
| major · corregido | `.github/workflows/ci-macos.yml:12` | La primera versión solo se lanzaba con `workflow_dispatch`, y GitHub **rechaza** ese evento para un workflow que no está en la rama por defecto (`HTTP 404: workflow ci-macos.yml not found on the default branch`, comprobado). El workflow habría sido inusable hasta la siguiente release a `main`, que es justo quien lo necesita: un colaborador con un Mac. | El disparo principal es la **etiqueta `ci-macos`** en el PR (`pull_request: types: [labeled]`), que corre sobre la rama del propio PR y no puede bloquear ningún merge porque no es requerido. `workflow_dispatch` se queda para cuando el fichero esté en `main`. |
| nit · corregido | `.github/workflows/ci.yml` | El comentario decía que `release.yml` cruza a darwin; el cruce lo hace GoReleaser (`.goreleaser.yaml`), que `release.yml` invoca. | Comentario corregido: «release.yml still cross-compiles for darwin through GoReleaser». |
| nit · corregido | `docs/adr/0002-macos-on-demand.md` | Decía «a los 15 minutos»; fueron 15m01s, y el runner anotó que no consiguió adquirir la máquina tras varios intentos. | Precisado: 15 minutos y un segundo, cero pasos ejecutados, con la anotación del runner. |
| note | `internal/cli/mcp_test.go:88` | La espera de cierre pasó de 10 a 30 s y ahora imprime el tiempo transcurrido. Juicio explícito: **no debilita el check** — un cuelgue real nunca devuelve, y el mensaje dice cuánto tardó en vez de solo que fue lento. | Ninguna. Lo que no está verificado es el comportamiento real de macOS en ese apagado: se declara abajo en vez de suponerlo. |

## Lo verificado, con evidencia

- **La matriz**: `ci.yml` corre en `ubuntu-latest` y `windows-latest`; el resto del job
  (permisos de solo lectura, `timeout-minutes: 30`, linters, el camino bash en Windows, la guarda
  del cron, `review-report` y `calendar-reminder`) queda intacto según el diff.
- **El workflow a demanda** ejecuta el mismo gate que el job del PR: mismas versiones de acción,
  `go-version-file: go.mod`, `permissions: contents: read`, `macos-latest` con 30 minutos y
  `make check`. YAML validado con un parser, no a ojo.
- **Los rulesets**, releídos por API después del cambio: `dev` → `check (ubuntu-latest)`,
  `check (windows-latest)`, `review-report`; `main` → `check (ubuntu-latest)`,
  `check (windows-latest)`.
- **Nadie más afirma que el gate sea de tres sistemas**: `grep -rn "macos" AGENTS.md docs/ .github/
  README.md` deja solo las filas corregidas y dos menciones que no son del gate (WATCH-02 instala en
  la máquina del usuario, e `install.sh` sirve binarios darwin).
- **La evidencia del ADR se reproduce**: `gh run view 46682489401` muestra el job de macOS
  `cancelled` a los 15m01s sin un paso ejecutado.
- **El fallo que decidió la tarea era real y es este test**: el log del run 46858723836 dice
  `--- FAIL: TestMCPCommandAnswersToolsListOverStdin (10.01s)` / «the command did not return after
  the client hung up», y el mismo commit había pasado macOS dos veces esa mañana.
- `bash scripts/check.sh` completo en `==> check: OK`, tres veces sobre este candidato (antes y
  después de cada cambio).
- **El revisor independiente no encontró blockers**; sus dos nits están aplicados arriba y su
  juicio del cambio de test fue «weakens nothing».

## Veredicto

**Aprobado.** El gate que bloquea es de dos sistemas y todos los documentos lo dicen; la señal de
macOS sigue disponible para quien la pida, con la etiqueta o a mano, y no puede bloquear nada; el
único check que se relajó es una espera que un cuelgue real sigue rompiendo. Las dos revisiones
nativas aprobaron y quemaron su autoridad; la segunda cubre exactamente el candidato entregado.
El ruleset se cambió con autorización explícita del propietario y se verificó después.

### No verificado

- **El workflow `ci-macos` corriendo en macOS**: `workflow_dispatch` exige el fichero en la rama por
  defecto (404 comprobado), así que la primera ejecución real solo puede ser la del PR con la
  etiqueta `ci-macos`, que se pide al abrirlo. Si esa ejecución fallara por el propio YAML, se
  corregiría en este mismo PR.
- **El comportamiento real de macOS** en el apagado de `tramites mcp`: no hay Mac aquí. Lo que hay
  es que el mismo commit pasó macOS dos veces y falló una en la espera de 10 s, que es la razón de
  ensancharla y de imprimir el tiempo.
- `main` no recibe este cambio hasta la próxima release, como el resto de `dev`.
