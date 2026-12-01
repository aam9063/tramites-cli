# SPIKE-02 · DIR3: ficheros, formatos, campos y fixtures

- **Estado**: **cerrada** el 2026-11-30. Entregada en el PR #4, commit `fe82efd`.
- **Cambio de plan durante la tarea**: T2 planificaba descargar el RDF/XML completo. Al comprobar la
  ficha se vio que **esa distribución ya no existe** (17 XLSX y un PDF). T2 se rehizo como inspección
  de los XLSX reales. La premisa falsa de S2 se conserva arriba, sin reescribir, y la corrección está
  en `docs/ARRANQUE.md` §2.2 y en la sección de discrepancias de `docs/fuentes.md`.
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
| T1 | Comprobar la página de descargas de DIR3: qué ficheros hay, nombre exacto, formato, tamaño, frecuencia | S1, S2, S4 | `docs/fuentes.md#dir3` | `fe82efd` |
| T2 | Descargar el RDF/XML completo y el Excel de un nivel, y documentar los campos de oficina (dirección, horario, tipo, coordenadas) | S1, S2 | `docs/fuentes.md#dir3` | `fe82efd` |
| T3 | Confirmar en la ficha de datos.gob.es la licencia y las condiciones del conjunto | S1, S2, S3 | `docs/fuentes.md#dir3` | `fe82efd` |
| T4 | Recortar fixtures reales a `testdata/dir3/` (una unidad orgánica, una oficina, una unidad de gestión económica) con su procedencia anotada | S2, S5 | `testdata/dir3/` | `fe82efd` |
| T5 | Escribir `docs/fuentes.md#dir3` con todo lo anterior y con lo que quede sin verificar | S1, S2, S6 | `docs/fuentes.md` | `fe82efd` |

Todas cerradas. Lo que **no** quedó cubierto y se traspasa: no hay oficina real ni horario porque la
descarga no los trae (T2 y T4 se cumplen con lo que existe, no con lo que el plan suponía), y el
`.xlsx` recortado de verdad va con SRC-02 porque estas fixtures son fragmentos de hoja.

## Log

### L1 — Petición del propietario, literal (2026-11-30)

> ejecuta el gentle-ai sync y dale con lo otro

«Lo otro» se refiere a lo propuesto en la respuesta anterior: la puerta legal H-03 y, tras ella, los
spikes que desbloquea.

### L2 — Continuación, literal (2026-11-30)

> ok

### L3 — Evidencia que cambió el plan (2026-11-30)

La ficha de `datos.gob.es` declara hoy 17 distribuciones XLSX y ninguna RDF/XML. La premisa de S2 y
de T2 era falsa; se documenta como `source_changed` en lugar de adaptar la documentación para que el
arranque pareciera correcto.
