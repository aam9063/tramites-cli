# SRC-02b · Descargar DIR3 e importarlo al store

- **Estado**: abierta (segunda mitad de SRC-02)
- **Depende de**: SRC-02a (cerrada: lectores y tipos), CORE-03 (cerrada: el store)
- **Criterio de aceptación**: fixtures reales; `source_changed` ante forma inesperada
- **Riesgo**: alto (`internal/source/...` está en `AGENTS.md` §5.4)

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila SRC-02, literal:

> | SRC-02 | Descarga e importación de DIR3 desde las 17 distribuciones XLSX de la ficha (riesgo alto). Incluye capturar un `.xlsx` recortado real, porque las fixtures actuales son fragmentos de la hoja y no contenedores | SPIKE-02, CORE-03 | Fixtures reales; jerarquía reconstruida |

La lectura está hecha. Falta bajarlos y meterlos en el store.

### S2 — Cortesía

De `docs/ARRANQUE.md` §2.5: descarga en bloque, como mucho una vez al día, `User-Agent` honesto
(`tramites-cli/<versión> (+URL del repo)`), parar ante `429`, `403` o un reto devolviendo
`rate_limited` o `blocked`.

### S3 — Solo `internal/source` hace HTTP

Impuesto por `internal/arch`.

### S4 — Los tests no tocan la red

De `AGENTS.md` §9. Se inyecta un descargador de prueba; ni siquiera `httptest` en loopback: el paquete
recibe bytes, no una URL.

### S5 — Fidelidad y jerarquía

P-04: los textos se guardan verbatim. Y la jerarquía de unidades se reconstruye desde las columnas de
padre, no se inventa.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Cliente HTTP con la cortesía de §2.5, inyectable para tests | S2, S3, S4 | `internal/source/` | — |
| T2 | Catálogo de las 17 distribuciones con sus URLs y su tipo | S1 | `internal/source/dir3/` | — |
| T3 | Descarga y parseo de cada distribución a los tipos de SRC-02a | S1 | `internal/source/dir3/` | — |
| T4 | Importación al store: upsert por `kind` y `external_id`, borrado de lo que ya no está | S1, S5 | `internal/source/` | — |
| T5 | `source_changed` ante cualquier forma inesperada, sin escribir a medias: o entra todo o no entra nada | S1, S5 | `internal/source/` | — |
| T6 | Tests con descargador falso: importación completa desde fixtures, forma inesperada, y un fallo a mitad que no deje la base a medias | S4, S5 | `internal/source/` | — |

## Reglas para quien lo ejecute

- **Nada de red en tests.** Un descargador falso que devuelve las fixtures. Si te tienta `httptest`,
  no: el paquete tiene que poder probarse con bytes.
- La importación es **transaccional por fuente**: un fichero roto no puede dejar la base con medio DIR3.
- El `external_id` de cada tipo sale de la columna que lo identifica; no se inventa uno.
- No toques `internal/store` salvo que falte una operación; si falta, dilo y añádela con su test.
- `CGO_ENABLED=0`, `make check` verde.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> claro sigue el orden
