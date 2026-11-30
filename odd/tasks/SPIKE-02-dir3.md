# SPIKE-02 · DIR3: ficheros, formatos, campos y fixtures

- **Estado**: abierta
- **Depende de**: H-03 (cerrada, `docs/legal.md` §4: DIR3 en **GO** con atribución de la AEAD)
- **Criterio de aceptación**: `docs/fuentes.md#dir3` y `testdata/dir3/`

## Specs

### S1 — Contenido exigido por el backlog

De `docs/ARRANQUE.md` §14, fila SPIKE-02, literal:

> | SPIKE-02 | DIR3: ficheros, formatos (RDF/XML, Excel), tamaños, campos de oficinas, horarios, actualización | H-03 | `docs/fuentes.md#dir3`, `testdata/dir3/` |

### S2 — Lo ya confirmado, que hay que verificar y no repetir

De `docs/ARRANQUE.md` §2.2, literal:

> - **Qué es (confirmado).** Inventario común de unidades orgánicas, organismos públicos, oficinas asociadas y unidades de gestión económica de toda la Administración. En 2016 tenía más de 77.000 unidades y 5.900 oficinas del Estado, las comunidades y la administración local.
> - **Publicación (confirmado en la ficha de datos.gob.es y sus respuestas).** Ficha del Ministerio de Hacienda en datos.gob.es; descargas en `administracionelectronica.gob.es/ctt/dir3/descargas`. El listado completo de unidades está en RDF/XML; también hay Excel, pero con un fichero por nivel de administración. Se actualiza aproximadamente cada mes.
> - **No confirmado (SPIKE-02).** Nombres y tamaños exactos de los ficheros, campos de las oficinas (dirección, horario, tipo), si los horarios vienen en la descarga (el buscador web avisa de que los horarios los actualizan las propias oficinas) y la licencia exacta que figura en la ficha.

### S3 — Atribución obligatoria

De `docs/legal.md` §4, literal:

> «Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública».

### S4 — Cortesía

De `docs/ARRANQUE.md` §2.5: descarga en bloque, como mucho una vez al día, 1 petición por minuto por prudencia, `User-Agent` honesto con versión y URL del repositorio, parar ante `429`, `403` o reto.

### S5 — Tests sin red

De `AGENTS.md` §9: «Ningún test de PR toca la red». Las fixtures se recortan a mano y se guardan en el repositorio; la descarga real solo ocurre aquí, en el spike, y en el job nocturno.

### S6 — Forma inesperada

De `AGENTS.md` §9: si la descarga real no coincide con `docs/fuentes.md`, no se adapta el parser a ciegas: se para y se informa (posible `source_changed`).

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Comprobar la página de descargas de DIR3: qué ficheros hay, nombre exacto, formato, tamaño, frecuencia | S1, S2, S4 | `docs/fuentes.md#dir3` | — |
| T2 | Descargar el RDF/XML completo y el Excel de un nivel, y documentar los campos de oficina (dirección, horario, tipo, coordenadas) | S1, S2 | `docs/fuentes.md#dir3` | — |
| T3 | Confirmar en la ficha de datos.gob.es la licencia y las condiciones del conjunto | S1, S2, S3 | `docs/fuentes.md#dir3` | — |
| T4 | Recortar fixtures reales a `testdata/dir3/` (una unidad orgánica, una oficina, una unidad de gestión económica) con su procedencia anotada | S2, S5 | `testdata/dir3/` | — |
| T5 | Escribir `docs/fuentes.md#dir3` con todo lo anterior y con lo que quede sin verificar | S1, S2, S6 | `docs/fuentes.md` | — |

## Log

### L1 — Petición del propietario, literal (2026-11-30)

> ejecuta el gentle-ai sync y dale con lo otro

«Lo otro» se refiere a lo propuesto en la respuesta anterior: la puerta legal H-03 y, tras ella, los
spikes que desbloquea.
