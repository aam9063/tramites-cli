# SRC-02a · Leer los XLSX de DIR3

- **Estado**: abierta (primera mitad de SRC-02)
- **Depende de**: SPIKE-02 (cerrada: `docs/fuentes.md#dir3`), CORE-03 (cerrada: el store)
- **Criterio de aceptación**: los parsers se prueban contra fixtures reales; sin red en tests
- **Riesgo**: alto (`internal/source/...` está en la lista de `AGENTS.md` §5.4)

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, filas SPIKE-02 y SRC-02, literales:

> | SPIKE-02 | DIR3: ficheros, formatos (17 XLSX, **sin RDF/XML**), tamaños, campos de oficinas (no vienen), horarios (no vienen), actualización (sin declarar) | H-03 | `docs/fuentes.md#dir3`, `testdata/dir3/` |
> | SRC-02 | Descarga e importación de DIR3 desde las 17 distribuciones XLSX de la ficha (riesgo alto). Incluye capturar un `.xlsx` recortado real, porque las fixtures actuales son fragmentos de la hoja y no contenedores | SPIKE-02, CORE-03 | Fixtures reales; jerarquía reconstruida |

Esta entrega es **leer** los XLSX. La descarga HTTP y la importación al store son SRC-02b.

### S2 — Qué hay en los ficheros

De `docs/fuentes.md#dir3`, que es lo verificado el 2026-11-30:

- 17 distribuciones XLSX en `administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/…`.
- Los listados de unidades y de UGEP van por nivel de administración; hay siete catálogos de apoyo.
- La cabecera de cada hoja está en la fila 2, no en la 1.
- Columnas con el mismo nombre repetido (`C_DNM_UD_ORGANICA` aparece tres veces): **no se puede
  indexar por nombre**, hay que ir por posición y por hoja.
- No hay oficinas, ni direcciones, ni horarios: lo único de oficinas es el catálogo de servicios.

### S3 — Solo `internal/source` hace HTTP

De `docs/ARRANQUE.md` §8.2, impuesto por `internal/arch`. Y en esta entrega **no hay HTTP**: se lee un
fichero que ya está en disco.

### S4 — Los tests no tocan la red

De `AGENTS.md` §9. Las fixtures son estáticos.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Elegir lector de XLSX puro (sin cgo) y justificarlo; es una dependencia nueva y se declara | S3 | `go.mod` | — |
| T2 | Capturar **un `.xlsx` recortado de verdad** —contenedor zip con una hoja y dos o tres filas— desde el fichero original, con su sha256 en el README de fixtures | S2, S4 | `testdata/dir3/` | — |
| T3 | Parser de un listado de unidades: fila de cabecera 2, acceso por posición, columnas repetidas, tipos | S2 | `internal/source/dir3/` | — |
| T4 | Parser del catálogo de servicios de oficina | S2 | `internal/source/dir3/` | — |
| T5 | Tipos del dominio de DIR3 (unidad, unidad de gestión económica, servicio) sin lógica de store | S2 | `internal/source/dir3/` | — |
| T6 | Tests contra las fixtures, incluidos los casos que el fichero real trae: fila de cabecera en 2, columna repetida, celda vacía | S2, S4 | `internal/source/dir3/` | — |

## Reglas para quien lo ejecute

- **Una sola descarga** del fichero original para recortar la fixture, con el `User-Agent` honesto y
  respetando la cortesía. Después, ni una petición más: los tests leen la fixture.
- Si el fichero real no se parece a lo que dice `docs/fuentes.md#dir3`, **para y repórtalo**: puede ser
  `source_changed`.
- Los textos se conservan literales (P-04): nada de recortar espacios ni normalizar acentos aquí.
- Nada de store en este paquete: devuelve tipos, no escribe en la base.
- `CGO_ENABLED=0`, `make check` verde.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> claro sigue el orden
