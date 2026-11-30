# CORE-03 · Store SQLite con búsqueda de texto completo

- **Estado**: abierta
- **Depende de**: OPS-01 (cerrada), CORE-02 (cerrada: rutas XDG y escritura atómica)
- **Criterio de aceptación**: `CGO_ENABLED=0`; búsqueda sin acentos ni mayúsculas probada

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila CORE-03, literal:

> | CORE-03 | Store SQLite con búsqueda de texto completo pure Go | OPS-01 | `CGO_ENABLED=0`; búsqueda sin acentos ni mayúsculas probada |

### S2 — Qué debe permitir buscar

De `docs/ARRANQUE.md` §5.1, literal:

> Búsqueda: texto completo en SQLite (FTS5 si `modernc.org/sqlite` lo trae; se confirma en CORE-03), sin distinguir mayúsculas ni acentos, con resultados ordenados por relevancia y con el motivo de la coincidencia.

### S3 — Dónde vive la base

De `docs/ARRANQUE.md` §7: la base de datos vive bajo `$XDG_DATA_HOME/tramites-cli/`
(`tramites.db`), con permisos de propietario. La ruta la resuelve `internal/config`.

### S4 — Stack

De `docs/ARRANQUE.md` §9: `modernc.org/sqlite`, `CGO_ENABLED=0`. Se copia el patrón de `store` de
trafico-cli cuando sirva (`AGENTS.md` §5.2).

### S5 — Nadie más toca el fichero

Del test de arquitectura: `internal/store` es el único que abre la base. Las capas de puerta
(`cli`, `mcp`, `tui`, `watch`) no lo importan; pasan por `internal/app`.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Abrir/cerrar la base con `modernc.org/sqlite`, confirmando si esta versión trae FTS5 | S1, S4 | `internal/store/` | — |
| T2 | Migración inicial y versión de esquema, idempotente al reabrir | S1 | `internal/store/` | — |
| T3 | Normalización para la búsqueda: minúsculas y sin acentos, con su tabla de caracteres | S2 | `internal/store/` | — |
| T4 | Insertar y buscar documentos, con resultado ordenado por relevancia y el motivo de la coincidencia | S2 | `internal/store/` | — |
| T5 | Tests con `CGO_ENABLED=0`: búsqueda de `paro` que encuentra `Paro`, `empadronamiento` que encuentra `Empadronamiento`, `nino` que encuentra `niño`, y una base temporal por test | S1, S2 | `internal/store/` | — |

## Reglas para quien lo ejecute

- Nada de datos reales: documentos inventados y pequeños en los tests.
- Sin red.
- La base de datos de los tests va a un `t.TempDir()`, nunca al HOME del usuario.
- Si `modernc.org/sqlite` de esta versión **no** trae FTS5, se dice en el informe y se implementa la
  búsqueda con lo que sí tenga, sin fingir que hay FTS.
- No se toca `internal/config`, `internal/app` ni los paquetes de presentación.
- Documentación en español, identificadores y SQL en inglés.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario
