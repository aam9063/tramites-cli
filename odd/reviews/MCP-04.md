# Informe de review: MCP-04

- **Revisor**: el agente orquestador (diagnóstico y verificación). No hubo revisor de contexto limpio:
  esto es un **hotfix con `dev` en rojo**, y el turno se gastó en reproducir y entender el fallo.
- **Fecha**: 2026-12-02
- **Alcance**: `internal/cli/mcp_test.go` — el test `TestMCPCommandAnswersToolsListOverStdin`, que
  tumbó el CI de `dev` (run 46934629849).

## Hallazgos

| Severidad | Fichero | Hallazgo | Arreglo |
|---|---|---|---|
| blocker · corregido | `internal/cli/mcp_test.go` | El test abandonaba el lector de un `io.Pipe` y cualquier escritura posterior del servidor quedaba bloqueada para siempre: `dev` en rojo a los 30 s. | Buffer con candado para la salida y pipe del sistema para la entrada; sin lector que se vaya. |

## El fallo

`dev` quedó en rojo porque ese test no terminaba: `--- FAIL: TestMCPCommandAnswersToolsListOverStdin
(30.00s)`. Antes había fallado en macOS a los 10 s, y en OPS-03 ensanché la espera a 30 s creyendo que
era un runner lento. Estaba equivocado: el fallo no era lentitud, era el test.

**Causa**: el test montaba dos `io.Pipe`. El lector de la salida **abandonaba el pipe** en cuanto veía
`"tools"`, y un `io.Pipe` bloquea toda escritura hasta que alguien la lee: si el servidor escribía
algo más al cerrar la sesión, se quedaba para siempre. Dependía del momento, y por eso aparecía solo
bajo carga.

**Prueba de que el producto estaba bien**: el binario real, con las mismas peticiones y la entrada
abierta unos segundos, responde 5.255 bytes con `tools` y sale con **código 0** en cuanto se cierra el
pipe. No hay cuelgue en `tramites mcp`.

## El arreglo

El test ya no usa `io.Pipe` en la salida: el programa escribe en un buffer con candado
(`syncBuffer`), así que ninguna escritura puede bloquearse en un lector que se fue; y la entrada es un
pipe del sistema, que se cierra cuando la respuesta ya está en el buffer. Sin `io.Pipe`, sin lector
abandonado, sin carrera: el test lee el buffer después de recibir el resultado.

- `go test -count=20 -run TestMCPCommandAnswersToolsListOverStdin` → verde, 0,36 s las veinte veces.
- `make check` entero en `==> check: OK`.

## Veredicto

**Aprobado y a mergear cuanto antes**, porque `dev` está en rojo por este test. Lo que se arregla es
la prueba, no el producto: la conducta que la prueba vigila —responder y salir al colgar el
cliente— sigue verificada, y además queda verificada contra el binario real en este informe.

### No verificado

- La repetición exacta del fallo original: no se puede provocar a voluntad; lo que hay es el
  mecanismo identificado (escritura bloqueada en un `io.Pipe` sin lector), el arreglo que lo elimina
  por construcción y veinte ejecuciones seguidas en verde.
- No hubo revisor independiente: se declara arriba.

## Nota de CI (2026-12-02)

GitHub Actions tardó en despachar los eventos de esta rama: los `push` y `pull_request` llegaron con
minutos de retraso y un `workflow_dispatch` a mano sirvió para ver el gate en verde mientras tanto
(ubuntu y windows `success`; `review-report` sale `skipped` en un dispatch porque ese trabajo solo vive
en `pull_request`, y un requerido en `skipped` no satisface la protección). Este commit existe para
volver a disparar los eventos; no cambia nada del arreglo.
