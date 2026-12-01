# MCP-01 · Servidor MCP por stdio y registro de solo lectura

Rama `tm/MCP-01-mcp`, contra `dev`. Primera entrega de la Ola 5 (`docs/ARRANQUE.md:584`).
`internal/mcp` es paquete de riesgo alto (`AGENTS.md` §5.4) y añade una dependencia.

## Specs

- **S1** — «`mcp` | Servidor MCP por stdio (6.6)» (`docs/ARRANQUE.md:209`).
- **S2** — «Mismo diseño que `trafico mcp`: SDK oficial `github.com/modelcontextprotocol/go-sdk`,
  stdio, sin puerto ni token, registro con marca `Mutating` y un test que impide exponer
  escrituras.» (`docs/ARRANQUE.md:349`)
- **S3** — «El MCP no expone herramientas con `Mutating: true` ni `data update`» — «test de sesión
  sobre `tools/list`» (`AGENTS.md:133`).
- **S4** — «`cli`, `mcp` y `tui` pasan por `internal/app`; `tui` no importa `cli`» — test de
  arquitectura (`AGENTS.md:125`).
- **S5** — «stdout solo desde `internal/output`» (`AGENTS.md:125`, `internal/arch` regla
  `stdout-only-output`).
- **S6** — Después de esta entrega, `tramites mcp` responde `initialize` y `tools/list` por stdio,
  verificado con una sonda real sobre `./bin/tramites.exe` (L2).

## Restricciones

- **El transporte recibe sus streams, no los busca**: `internal/mcp` no nombra `os.Stdout` ni llama
  a `fmt.Print*`; `internal/cli/mcp.go` le pasa `output.Stdout` como `io.Writer` y la entrada
  estándar como `io.Reader`. Así la regla de `internal/arch` se cumple **sin excepción** (L3).
- Ninguna herramienta que escriba entra en el registro: el constructor falla en voz alta si alguien
  registra una con `Mutating: true`, y `data update` no se expone nunca (`ARRANQUE.md:364`).
- Esta entrega **no** expone herramientas de negocio: eso es C2. Aquí se prueba el mecanismo.
- No se toca `internal/app`, ni `schemas/`, ni el contrato JSON.

## Tasks

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | SDK fijado en `go.mod`, comprobando que su transporte stdio acepta `io.Reader`/`io.Writer` | S1, S2 | `go.mod` | C1 |
| T2 | `internal/mcp`: registro con `Mutating` y constructor que rechaza lo que escribe | S2, S3 | `internal/mcp/` | C1 |
| T3 | `internal/mcp`: servidor sobre el registro con los streams inyectados | S1, S5 | `internal/mcp/` | C1 |
| T4 | `tramites mcp` en `internal/cli/mcp.go`, cableado con `output.Stdout` | S1, S5 | `internal/cli/` | C1 |
| T5 | Tests: el registro rechaza una herramienta que escribe; una sesión real lista cero herramientas mutantes; sonda stdio en el binario | S3, S6 | `internal/mcp/`, `internal/cli/` | C1 |
| T6 | Informe `odd/reviews/MCP-01.md` y `docs/mcp.md` con la sonda | S6 | `odd/`, `docs/` | C2 |

## Log

- **L1** (petición del propietario, verbatim):

  > SIGUIENTE TRABAJO, EN ESTE ORDEN
  > 4. MCP (Ola 5) y TUI (Ola 6): heredan el contrato JSON ya hecho.

  y la aprobación del plan: «ok c1».

- **L2** (alcance decidido en el plan, aprobado). El arranque enumera **ocho** herramientas
  (`docs/ARRANQUE.md:353-363`) y solo **tres** tienen caso de uso en `internal/app` hoy
  (`calcular_plazo`, `dias_inhabiles`, `estado_datos`). Las otras cinco necesitan `search`, `show`,
  `office` y `unit`: las dos primeras son el SIA, bloqueado por la consulta sin enviar, y las dos
  últimas no tienen caso de uso. Exponerlas sería inventarlas. Esta ola entrega el **servidor** y el
  mecanismo; las herramientas de negocio son C2 y las cinco restantes llegan con su caso de uso.

- **L3** (la contradicción del stdout y su salida). `internal/arch` prohíbe que cualquier paquete
  que no sea `internal/output` nombre `os.Stdout` o llame a `fmt.Print*`
  (`internal/arch/analyser.go:284-341`); un servidor MCP por stdio escribe por stdout y los
  documentos no deciden el caso. Ruta elegida: inyectar los streams (`io.Reader`, `io.Writer`) y que
  `internal/cli/mcp.go` le pase `output.Stdout`, de modo que stdout siga teniendo un solo dueño y la
  regla se cumpla sin excepción. Si el SDK no acepta writers, **se para y se pregunta**: la
  alternativa (una excepción en el analizador) cambia una restricción dura.

- **L4** (C1 entregado). SDK fijado: `github.com/modelcontextprotocol/go-sdk v1.9.0`. Su
  **`IOTransport`** acepta `io.ReadCloser`/`io.WriteCloser`, así que la ruta decidida en L3 funciona
  sin excepción en el analizador: `internal/mcp` recibe los streams y `internal/cli/mcp.go` le pasa
  `cmd.InOrStdin()` y `output.Stdout`. `internal/mcp` no nombra `os.Stdout` ni imprime.
- **L5** (hallazgo del SDK, medido). El servidor cierra la sesión al ver **EOF** en la entrada y no
  vuelca las respuestas pendientes: `printf ... | tramites mcp` devuelve vacío y `exit=0`; con el
  pipe vivo (`(printf ...; sleep 1) |`) responde `initialize` y `tools/list` correctamente. No es un
  defecto nuestro y no se parchea: los clientes reales mantienen la conexión. Se refleja en el test
  del comando (conduce el protocolo como un cliente de verdad y cierra al final) y se documentará en
  `docs/mcp.md` para que la sonda de `AGENTS.md` §2 no mienta. Un `printf` a secas parece que el
  servidor no arranca.
- **L6** (verificación de C1). Test de sesión sobre el comando real: `initialize` y `tools/list`
  respondidos, lista vacía, y `data_update` ausente. Registro que rechaza `Mutating: true`, nombre
  vacío y duplicados. El aviso literal de `ARRANQUE.md:113` viaja en las instrucciones del servidor.
  `tramites mcp --json` se rechaza con `usage` (código 2). `docs/cli-spec.md` regenerado (320 líneas)
  porque el comando nuevo lo cambia: el gate funcionó como debía.
- **L7** (C2 y C3, revisión y cierre). Tres herramientas (`calcular_plazo`, `dias_inhabiles`,
  `estado_datos`) con **paridad de bytes** con `--json` —el test se probó rompiéndolo— y errores
  como sobre de §6.3 marcado `isError`. `docs/mcp.md` con la sonda y la trampa del EOF; mapa de
  funcionalidades actualizado. Revisión **nativa acotada a `dev`** (linaje `review-f29c17c3e48f4070`,
  16 ficheros, 985 líneas, `risk_tier: medium`, otro modelo): aprobada con un aviso (R3-001: el
  global `output.Stdout` de los arneses de test, hoy sin `t.Parallel`), aplicado como aviso escrito.
  Verificador independiente: sin bloqueadores, tres `should-fix` aplicados. Informe en
  `odd/reviews/MCP-01.md`.
