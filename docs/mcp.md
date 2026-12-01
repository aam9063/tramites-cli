# MCP

`tramites mcp` sirve la referencia local por el **Model Context Protocol**, en stdio, sin puerto y
sin token. Es una de las cuatro presentaciones del binario; las otras tres son el texto legible, el
`--json` y la TUI (pendiente).

## Arrancarlo

```bash
tramites mcp
```

Un cliente MCP lo lanza como proceso y habla JSON-RPC por su entrada y su salida. La forma de
declararlo depende del cliente; lo que hace falta es un servidor **stdio** con `tramites` y el
argumento `mcp`:

```json
{
  "mcpServers": {
    "tramites": { "command": "tramites", "args": ["mcp"] }
  }
}
```

El binario no pide credenciales ni abre puertos: solo lee la instantánea local y los calendarios
compilados.

## Qué expone

Todo lo que expone es de **solo lectura** y responde con **el mismo JSON que el comando `--json`
equivalente** —lo escribe la misma función de `internal/output`, así que la paridad es de bytes, y un
test la fija—.

| Herramienta | Comando que espeja |
|---|---|
| `calcular_plazo` | `tramites deadline --json` |
| `dias_inhabiles` | `tramites calendar --json` |
| `estado_datos` | `tramites data status --json` |
| `ver_unidad` | `tramites unit show --json` (y `unit tree --json` con `tree`) |

`docs/ARRANQUE.md` §6.6 nombra cuatro más (`buscar_tramite`, `ver_tramite`, `buscar_oficina`,
`ver_oficina`). **No están**, y no por olvido: dos esperan a la consulta del SIA y dos a una fuente
que traiga oficinas —`docs/fuentes.md` dice que la descarga en bloque no las incluye—. Una
herramienta que no puede responder no se expone, y una que inventara direcciones sería peor que
ninguna.

**`data update` no se expone nunca**: descarga, escribe y la decide la persona. El registro rechaza
cualquier herramienta con `Mutating: true`, así que no puede colarse.

Los errores viajan como el sobre de error de `docs/ARRANQUE.md` §6.3 marcado como error
(`isError`): por ejemplo, sin instantánea local, `estado_datos` responde `data_missing` con la pista
de `tramites data update`.

## Tres nombres para una misma cosa

Una fecha añadida por el usuario viaja con tres nombres, y conviene no confundirlos:

| Dónde | Nombre |
|---|---|
| Argumento de la herramienta | `extra_inhabil` |
| Flag del comando | `--extra-inhabil` |
| Eco en el sobre JSON | `extra_non_working` |

Los dos primeros son lo que escribe quien llama; el tercero es cómo lo devuelve el contrato, y por
eso los errores y el campo `source` de un día añadido nombran el **flag** (`--extra-inhabil`), no el
argumento: la respuesta es byte a byte la de `--json` y no se traduce a mitad de camino.

## Sonda

La sonda de `AGENTS.md` §2 son tres mensajes: `initialize`, `tools/list` y `tools/call`.

> **Cuidado con el EOF.** El protocolo vive mientras el cliente mantiene la conexión: si cierras la
> entrada justo después de escribir, la sesión termina y **no verás las respuestas**. Un
> `printf ... | tramites mcp` a secas devuelve vacío y parece que el servidor no arranca; no es eso.
> Mantén el pipe abierto.

```bash
(printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"probe","version":"1"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
  '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"calcular_plazo","arguments":{"from":"2026-12-18","amount":10,"unit":"business_days","scope":["state"]}}}' \
  ; sleep 1) | tramites mcp
```

La respuesta a `tools/call` es el mismo JSON de `tramites deadline --json --from 2026-12-18 --amount
10 --unit business_days --scope state`.

Con inspector, si lo tienes:

```bash
npx @modelcontextprotocol/inspector ./bin/tramites mcp
```

## Lo que dice siempre

El servidor repite en sus instrucciones el aviso de todas las presentaciones: **proyecto
independiente, sin vinculación con ninguna Administración; no es asesoramiento jurídico**. Y toda
fecha que devuelve es orientativa: manda la notificación y el órgano.

## Qué falta

- **MCP-03**: prompts (`que-tramite`, `donde-presento`, `cuando-vence`, `dias-inhabiles`) y los
  esquemas como resources (`tramites://schemas/<nombre>`, `docs/ARRANQUE.md` §6.6).
- Las cinco herramientas cuyos comandos aún no existen.
- **EVAL-01**: la evaluación de la skill y el MCP con juez de otro modelo (`AGENTS.md` §7).
