# Mapa de funcionalidades

Índice vivo de lo que existe en `tramites-cli`, con el formato de `AGENTS.md` §3.
Se actualiza en el mismo PR cualquier cambio que añada, mueva, renombre o quite
un comando, flag, herramienta MCP, vista de la TUI o esquema. Si algo no está
aquí, no existe; si buscar aquí algo no te llevó rápido a su código, corrige el
mapa.

## tramites (comando raíz, esqueleto OPS-01)

- Qué es (para el usuario): punto de entrada del binario: `tramites` imprime su ayuda y nada más.
- Subfuncionalidades: ayuda de la raíz (`tramites`, `tramites --help`) y el flag persistente `--json`.
- Cómo se llega: `./bin/tramites` sin argumentos o `./bin/tramites --help` (cobra); `--json` en la raíz lo heredan todos los comandos.
- Herramienta MCP equivalente: ninguna todavía (llega con MCP-*).
- Vista de la TUI y tecla: ninguna todavía (llega con TUI-*; `tramites` sin argumentos solo imprime ayuda en este esqueleto).
- Código: cmd/tramites/main.go, internal/model/envelope.go, internal/errs/errs.go, internal/output/envelope.go
- Fuente: ninguna (no consulta datos).
- Esquema: `schemas/envelope.schema.json`, `schemas/error-envelope.schema.json`; goldens en `testdata/render/`.
- Trampas conocidas: `--json` solo cambia la salida de los comandos y la del error, no la ayuda (que sale en texto y con código 0). Los mensajes de error del programa van en inglés y los `hint` también, salvo el ejemplo literal de `docs/ARRANQUE.md` §6.3, que se conserva tal cual. No hay código de salida 3.

## Contrato de salida (CORE-01, entrega del sobre)

- Qué es (para el usuario): toda salida del programa, con y sin `--json`, pasa por un único sobre con procedencia y avisos; los errores llevan tipo, mensaje, pista y código de salida.
- Subfuncionalidades: sobre de éxito (`schema_version`, `meta.data_as_of`, `meta.not_affiliated`, `sources[]`, `warnings[]`); sobre de error (`type`, `message`, `exit_code`, `hint`); tabla tipo→código (1, 2, 4, 5, 6, 7, 130).
- Cómo se llega: cualquier comando con `--json`; el sobre de error sale con el código que fija la tabla.
- Herramienta MCP equivalente: el MCP devolverá el mismo sobre (MCP-*).
- Vista de la TUI y tecla: no aplica; la TUI lee de `internal/app` como todas.
- Código: internal/model/envelope.go, internal/errs/errs.go, internal/output/envelope.go
- Fuente: ninguna; es contrato, no dato.
- Esquema: `schemas/envelope.schema.json`, `schemas/error-envelope.schema.json`.
- Trampas conocidas: `schema_version` es numérico (`1`); el aviso `interrupted` (código 130) no aparece con nombre en `docs/ARRANQUE.md` §6.3 y es el nombre adoptado; `warnings[]` son objetos, no cadenas; el sobre todavía no lleva carga de datos porque no hay comando de negocio.
