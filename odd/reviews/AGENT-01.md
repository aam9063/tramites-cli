# Informe de review: AGENT-01a

- **Revisor**: el agente orquestador, con cada afirmación recalculada ejecutando el binario y
  contando por su cuenta, no leyendo el código. **El subagente independiente de contexto limpio se
  colgó 30 minutos** en una llamada `bash` y se dio por no disponible: `AGENTS.md` §6.2 pide
  contexto limpio y esta ronda no lo tuvo. Queda declarado, no disimulado.
- **Fecha**: 2026-12-01
- **Alcance revisado**: `dev..7e0decd` (7 commits; el documento generado y el gate incluidos).
  La revisión nativa de RDD se saltó por decisión del propietario: la autoridad ofrecida tomaba como
  base el commit inicial de `main` y su candidato era la historia entera del proyecto
  (`odd/tasks/AGENT-01a-cli-spec.md`, L6).

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | internal/clispec/clispec.go:154 | `UseLine()` de cobra depende de si el árbol ya se ejecutó — solo entonces fusiona los flags persistentes — así que el mismo árbol imprimía dos documentos distintos: «tramites» antes de ejecutar y «tramites [flags]» después. `--check` habría fallado o pasado según el orden de las llamadas. | Derivado del árbol con `useLines`, y un test que ejecuta el árbol y vuelve a renderizar exigiendo los mismos bytes. Corregido en `c7abefd`. |
| minor · corregido | internal/clispec/clispec_test.go | Sin cobertura de un flag con *shorthand* ni de un comando con argumentos posicionales: dos ramas del renderer que ningún comando usa todavía. | Dos tests sintéticos añadidos en la ronda de corrección. |
| minor | internal/cli/docs.go:80 | `--json` se comprueba antes que `--check`: `docs spec --check --json` responde «no tiene forma JSON» en vez del veredicto de la comprobación. Es coherente (la referencia es texto y el gate usa el test), pero la ayuda no lo dice. | Ninguna ahora. Si un consumidor necesita el veredicto en JSON, se decide con esquema y versión, no por la puerta de atrás. |
| nit | docs/cli-spec.md:91 | El documento llega a **80 celdas exactas** en una línea: está dentro del límite, pero una palabra más larga se parte por la mitad. | Ninguna: se parte en el límite, no antes, y el test lo vigila. |

Comprobado y **sin** hallazgo:

- Ancho contado a mano con `awk` sobre `docs/cli-spec.md`: máximo 80 caracteres, línea 91.
- `--file` apuntando a un directorio: `spec_outdated`, `exit=8`, con pista.
- Gate rojo de verdad: añadido un comando `probe` al árbol, `TestDocSpecMatchesRepositoryDoc` falla
  en la línea 56 («the binary prints "- `probe` — Gate probe"»); revertido, verde otra vez.
- Finales de línea: `.gitattributes` fija `text=auto eol=lf` y `git ls-files --eol` confirma
  `i/lf w/lf` en este Windows con `core.autocrlf=true`, así que el gate no puede fallar por CRLF.
- `spec_outdated` aparece una vez como tipo, con código 8, en `internal/errs`, en la tabla de
  `docs/ARRANQUE.md` §6.3 y en **los dos** enums de `schemas/error-envelope.schema.json`.
- `make check` entero, incluido el paso nuevo: `==> cli-spec — docs/cli-spec.md matches the binary`
  y `==> check: OK`.

## Veredicto

**Aprobado**, con dos condiciones declaradas y no cumplidas que el propietario debe conocer: esta
ronda no tuvo revisor de contexto limpio (§6.2), porque el subagente se colgó, y la revisión nativa
de RDD se saltó por su decisión sobre el candidato mal derivado. La entrega se sostiene en evidencia
ejecutada —verde, rojo y restaurado, más `make check`— y en un gate que se probó rompiéndolo.

### No verificado

- El comportamiento en el runner de Windows, macOS y Linux de GitHub: lo dirá el CI del PR.
- Ningún consumidor externo del tipo de error nuevo: no existe todavía el MCP.
- La revisión de un segundo modelo sobre estos mismos bytes.
