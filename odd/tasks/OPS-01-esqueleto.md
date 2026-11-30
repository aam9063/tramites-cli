# OPS-01 · Esqueleto del repositorio copiado de trafico-cli

- **Estado**: abierta
- **Depende de**: H-02 (ramas creadas; las protecciones llegan con OPS-02)
- **Criterio de aceptación**: `make check` verde y un PR de prueba mergeado a `dev`

## Specs

### S1 — Alcance exigido por el backlog

De `docs/ARRANQUE.md` §14, fila OPS-01, literal:

> | OPS-01 | Esqueleto copiado de trafico-cli (Makefile, scripts, CI, GoReleaser, `install.sh`, `odd/`, `AGENTS.md`, `CLAUDE.md`) | H-02 | `make check` verde en los tres SO; PR de prueba mergeado a `dev` por el agente |

### S2 — El camino corto

De `AGENTS.md` §5.2, literal:

> - Lo que ya funciona en **trafico-cli** (`errs`, `output`, `config`, `store`, `watch`, registro MCP, TUI, scripts de CI, `tools/img2blocks.go`) se copia y se adapta.

### S3 — Estructura del repositorio

De `docs/ARRANQUE.md` §8.3, literal:

> ```
> tramites-cli/
>   cmd/tramites/
>   internal/...                         (8.2)
>   data/calendarios/<año>/<ámbito>.yaml  (cada día con su URL oficial)
>   schemas/
>   docs/ARRANQUE.md docs/feature-map.md docs/fuentes.md docs/plazos.md docs/legal.md
>   docs/port.md docs/mcp.md docs/cli-spec.md docs/adr/
>   odd/backlog.md odd/tasks/ odd/reviews/_template.md odd/reviews/README.md
>   evals/skills/
>   testdata/sia/ testdata/dir3/ testdata/plazos/ testdata/render/
>   assets/banner/banner.png assets/demo.tape assets/*.gif
>   tools/img2blocks.go
>   scripts/check.sh scripts/require_review.sh scripts/test-install.sh scripts/check-calendars.sh
>   .github/workflows/ci.yml .github/workflows/release.yml
>   .goreleaser.yaml install.sh Makefile AGENTS.md CLAUDE.md LICENSE README.md CHANGELOG.md
> ```

### S4 — Qué comprueba `make check`

De `AGENTS.md` §1, criterio de salida, literal:

> - [ ] `make check` en verde (gofmt, build, vet, staticcheck, govulncheck, tests, arquitectura, validación de calendarios, casos de referencia de plazos, golden, ancho, `cli-spec` al día).

### S5 — `CLAUDE.md`

De `docs/ARRANQUE.md` §11, literal:

> `CLAUDE.md` contiene solo `@AGENTS.md`.

### S6 — La puerta de review en CI

De `docs/ARRANQUE.md` §12, literal:

> - **review-report**: `scripts/require_review.sh` con los prefijos `H|SPIKE|OPS|CORE|ARCH|SRC|CAL|PLZ|SRCH|CMD|MCP|TUI|WATCH|STORE|AGENT|EVAL|PORT|QA|REL|REF|CHORE`. Título del PR por variable de entorno, nunca interpolado.

### S7 — CGO apagado

De `AGENTS.md` §5.1: «`CGO_ENABLED=0` compila en Linux, macOS y Windows».

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Crear `go.mod` (`go 1.26`), `cmd/tramites/main.go` mínimo, `internal/app` y los paquetes vacíos de §8.2 con su doc comment | S1, S3, S7 | `go.mod`, `cmd/`, `internal/` | — |
| T2 | Copiar y adaptar de trafico-cli: `Makefile`, `scripts/check.sh`, `scripts/require_review.sh`, `scripts/check-calendars.sh`, `scripts/test-install.sh` | S1, S2, S4, S6 | `Makefile`, `scripts/` | — |
| T3 | Copiar y adaptar `.github/workflows/ci.yml` y `release.yml`, `.goreleaser.yaml`, `install.sh`, `LICENSE`, `README.md` mínimo, `CHANGELOG.md`, `.editorconfig` | S1, S2, S7 | `.github/`, raíz | — |
| T4 | Crear `CLAUDE.md` con solo `@AGENTS.md`, `odd/backlog.md`, `odd/reviews/_template.md`, `odd/reviews/README.md`, `docs/feature-map.md` inicial | S3, S5 | `CLAUDE.md`, `odd/`, `docs/` | — |
| T5 | `scripts/check.sh` ejecuta lo que existe y **declara lo que falta**, sin fingir verde: si no hay calendarios o casos, lo dice y no falla | S4 | `scripts/check.sh` | — |

## Reglas para quien lo ejecute

- El proyecto de referencia es `/c/Users/alber/orca/trafico-cli`. Se lee y se adapta; no se copia nada que hable de tráfico, DGT, carreteras o incidentes.
- Todo nombre de módulo, binario y ruta es `tramites` / `tramites-cli`.
- `scripts/check.sh` no puede mentir: un check que aún no aplica se imprime como pendiente y no cuenta como verde.
- Sin código de negocio: los paquetes de `internal/` nacen vacíos con su doc comment, nada de lógica.
- Nada de red en los tests.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario
