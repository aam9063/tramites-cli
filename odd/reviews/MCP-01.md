# Informe de review: MCP-01

- **Revisores**: `gentle-ai-verify` (subagente independiente de contexto limpio y solo lectura) y la
  **revisión nativa de RDD** acotada al work unit (linaje `review-f29c17c3e48f4070`, tres lentes
  corridas por otro modelo, `nan/qwen3.6`). Además, el agente orquestador ejecutando el binario.
- **Fecha**: 2026-12-01
- **Alcance revisado**: `dev..` sobre `tm/MCP-01-mcp` — 16 ficheros, 985 líneas. `internal/mcp` es
  paquete de **riesgo alto** (`AGENTS.md` §5.4) y la entrega añade una dependencia.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| minor · corregido | docs/mcp.md | Una fecha añadida por el usuario viaja con tres nombres —`extra_inhabil` (argumento), `--extra-inhabil` (flag) y `extra_non_working` (eco del sobre)— y el documento no lo decía: quien leyera solo el esquema de la herramienta creería que el error nombra otro campo. | Tabla de los tres nombres añadida, con por qué el error y el `source` nombran el flag. |
| minor · corregido | internal/cli/mcp_test.go | El rechazo de `tramites mcp --json` (`usage`, código 2) no tenía test: la promesa del flag global quedaba sin fijar. | `TestMCPRefusesJSON`, con tipo y código. |
| note · verificado | — | El verificador no podía correr el gate de arquitectura (regla dura de su encargo), así que S4 quedaba «no verificado». | Corrido por el orquestador: `go test ./internal/arch/` → `ok`. |
| note · corregido | internal/cli/contract_parity_test.go | **R3-001 (revisión nativa, fiabilidad)**: «Package-level `output.Stdout` override in the test harness may race with concurrent tests in the `cli` package.» | Cierto y latente: hoy ningún test usa `t.Parallel`. Se deja un aviso explícito en los dos arneses que cambian el global. |
| note | internal/mcp/registry.go | La marca `Mutating` es declarativa: una herramienta marcada `false` cuyo handler escribiera pasaría el guard. No se puede comprobar estáticamente. | Aceptado y declarado: los tres handlers solo llaman a `Deadline`, `Calendar` y `DataStatus`, y `app.DataUpdate` es inalcanzable desde el paquete (grep del verificador). |

Comprobado y **sin** hallazgo:

- **`internal/mcp` no toca los streams del proceso**: ni `os.Stdout`, ni `os.Stderr`, ni `fmt.Print*`,
  ni `print`/`println` (los únicos hits son comentarios). El acoplamiento está en una línea de
  `internal/cli/mcp.go`, que pasa `output.Stdout` — el dueño único— y no `os.Stdout`.
- **Paridad de bytes**, no semejanza: `calcular_plazo` y `dias_inhabiles` responden exactamente el
  JSON de `deadline --json` y `calendar --json`. Y el test **puede fallar**: desviando un byte a
  propósito se pone rojo y vuelve a verde al restaurar.
- **Errores**: `estado_datos` sin instantánea responde el sobre de §6.3 (`data_missing`, `exit_code`
  4) con la pista, marcado como error.
- **Nada que escriba en el listado**: `tools/list` real devuelve `calcular_plazo`, `dias_inhabiles` y
  `estado_datos`; `data_update` no aparece y el registro rechaza `Mutating: true`, nombre vacío y
  duplicados.
- **La sonda de `docs/mcp.md` funciona tal como está escrita**, y el resultado de la herramienta
  coincide con el del comando equivalente.
- `make check` entero en `==> check: OK`, con el gate de `cli-spec` regenerado (320 líneas) porque el
  comando nuevo lo cambia.

## Veredicto

**Aprobado** por las dos vías y con la autoridad nativa quemada
(`gentle-ai.review-acknowledged/v1`; `delivery: ordinary-repository-policy`). Los tres `should-fix`
del verificador independiente y el único aviso de la nativa están aplicados o declarados.

### No verificado

- **La importación real con red**: ninguna herramienta descarga; `data update` no se expone y la
  cortesía §2.5 prohíbe descargar como verificación.
- El comportamiento contra clientes MCP reales (Claude Code, Cursor): se probó con el cliente del
  SDK sobre pipes y con la sonda de `docs/mcp.md`, no con cada cliente.
- Un `-race` real: el detector necesita cgo en Windows; el aviso R3-001 se cubre con la regla escrita
  (sin `t.Parallel` en los arneses que cambian el global).
- El runner de macOS/Windows del CI: lo dirá el PR.
