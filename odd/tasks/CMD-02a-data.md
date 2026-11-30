# CMD-02a · `data update` y `data status`

- **Estado**: abierta
- **Depende de**: SRC-02b (cerrada: descarga e importación), CORE-02 (cerrada: config y rutas), CORE-03 (cerrada: store)
- **Criterio de aceptación**: golden; verificación en el binario

## Specs

### S1 — Alcance, y lo que NO entra

De `docs/ARRANQUE.md` §14, fila CMD-02, literal:

> | CMD-02 | `search`, `show`, `data update/status`; enlace trámite a unidad gestora cuando se pueda | SRC-02, CMD-02 | Golden |

Esta entrega hace **`data update` y `data status`**. `search` y `show` quedan fuera porque leen el SIA,
y el SIA está bloqueado por la puerta legal: su descarga espera a la consulta escrita (`docs/legal.md`
§3). No se construye la mitad de un producto sobre datos que no se pueden tener.

### S2 — `data update`

De `docs/ARRANQUE.md` §2.5: descarga en bloque, como mucho **una vez al día** salvo `--force`, y cortesía
por petición.

### S3 — `data status`

De `docs/ARRANQUE.md` §5.1: `data update` · `data status` — estado y fecha de cada instantánea. Y de
P-06: la frescura se ve; una instantánea de más de 31 días se advierte.

### S4 — El contrato de siempre

De §6.1 y P-10: sobre con `schema_version: 2` y la carga del comando en el nivel superior, como
`deadline` y `calendar`. De §6.3: `data_missing` (4) cuando no hay instantánea; `rate_limited` y
`blocked` (5) cuando la fuente para.

### S5 — El comando no hace el trabajo

De §8.2: todo por `internal/app`; `internal/cli` no llama a `internal/source` directamente.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | `internal/app`: caso de uso de actualización (una vez al día, `--force`, informe de lo importado) y de estado (fecha, recuento, antigüedad) | S2, S3, S5 | `internal/app/` | — |
| T2 | `internal/cli`: los dos comandos, con su ayuda en inglés y los errores tipados | S4 | `internal/cli/` | — |
| T3 | Salida legible de ambos, con la procedencia y el aviso de antigüedad | S3, S4 | `internal/cli/` | — |
| T4 | `--json` con la carga de cada comando y su esquema | S4 | `schemas/` | — |
| T5 | Goldens, mapa de funcionalidades y el `PENDIENTE` de `cli-spec` si toca | S1 | `testdata/render/`, `docs/` | — |

## Reglas para quien lo ejecute

- **Ningún test toca la red**: el descargador se inyecta, como ya hace `internal/source`.
- La base de datos de los tests es temporal; jamás la del HOME.
- Una actualización fallida **no deja la base a medias** (ya lo garantiza SRC-02b; el comando no lo
  rompe).
- El aviso de antigüedad es de P-06: se dice, no se bloquea.
- `make check` verde, `docs/feature-map.md` al día.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> claro sigue el orden
