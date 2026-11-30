# Mapa de funcionalidades

Índice vivo de lo que existe en `tramites-cli`, con el formato de `AGENTS.md` §3.
Se actualiza en el mismo PR cualquier cambio que añada, mueva, renombre o quite
un comando, flag, herramienta MCP, vista de la TUI o esquema. Si algo no está
aquí, no existe; si buscar aquí algo no te llevó rápido a su código, corrige el
mapa.

## tramites (comando raíz, esqueleto OPS-01)

- Qué es (para el usuario): punto de entrada del binario: `tramites` imprime su ayuda y nada más.
- Subfuncionalidades: ayuda de la raíz (`tramites`, `tramites --help`).
- Cómo se llega: `./bin/tramites` sin argumentos o `./bin/tramites --help` (cobra).
- Herramienta MCP equivalente: ninguna todavía (llega con MCP-*).
- Vista de la TUI y tecla: ninguna todavía (llega con TUI-*; `tramites` sin argumentos solo imprime ayuda en este esqueleto).
- Código: cmd/tramites/main.go y, más adelante, internal/cli
- Fuente: ninguna (no consulta datos).
- Esquema: ninguno.
- Trampas conocidas: ninguna; es un esqueleto. El contrato real de la CLI (comandos, `--json`, códigos de salida) lo define CORE-01 y no se extiende este comando hasta entonces.
