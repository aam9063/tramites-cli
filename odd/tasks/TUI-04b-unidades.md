# TUI-04b · La vista Unidades (la tecla `2` deja de prometer oficinas)

Rama `tm/TUI-04b-unidades`, contra `dev`. Es la mitad de TUI-04 que los datos sostienen: **Trámites
no entra** (el catálogo del SIA no existe todavía) y **Oficinas** tampoco como estaba escrito (DIR3
no publica dirección, localidad ni provincia: `docs/fuentes.md`). La tecla `2` pasa a ser
**Unidades**, que es lo que la descarga trae de verdad.

## Specs

- **S1** — §5.4 cambia en un solo punto, con esta redacción: «`2` Unidades (buscador `/` por código
  DIR3 o por nombre, detalle con `enter`, con la jerarquía de la raíz a la unidad)». El resto de la
  línea de TUI-04 (`1` Trámites) se queda **marcado como bloqueado por la fuente**, no borrado.
- **S2** — §5.4, literal y vigente: «**Misma fuente de verdad.** Todo por `internal/app`; ninguna
  búsqueda ni cálculo propio.»
- **S3** — §5.4, literal: «`?` Ayuda. `esc` vuelve al menú.»
- **S4** — Lo que ya hace la CLI con la misma fuente, y la vista no puede contradecir: campos
  **literales** de DIR3 (`unit show`), el árbol de la raíz a la unidad con cada ancestro marcado
  «en la instantánea» o «fuera de la instantánea», y el nombre que declaró el hijo cuando el padre no
  está.
- **S5** — Estados: `cargando…` mientras se consulta; sin instantánea, el error tipado `data_missing`
  con su pista; sin resultados, una línea que lo diga (**nunca** una fila inventada); identificador
  desconocido, `not_found` con su mensaje.
- **S6** — Sin TTY nada de esto se dibuja (la puerta de TUI-01 sigue igual).

## Teclas

- `/` entra en el buscador (o escribir directamente con el foco en la lista); `enter` busca.
- `↑`/`↓` mueven la selección; `enter` abre el detalle de la unidad seleccionada.
- En el detalle: la tabla de campos literales y, debajo, el árbol de jerarquía; `esc` vuelve a la
  lista, y otro `esc` al menú.
- `tab` alterna entre código y nombre como criterio del buscador, y se ve cuál está activo.
- `q`/`ctrl+c` salen.

## Restricciones

- `internal/tui` **puede** importar `internal/app` y **no** `internal/cli`, `internal/store` ni
  `internal/plazos` (ARCH-01).
- La búsqueda por nombre necesita un caso de uso nuevo en `internal/app`
  (`SearchUnits(query string, limit int) ([]UnitRef, error)`) que delegue en la búsqueda de texto del
  store y devuelva solo unidades (`dir3_unit`), con su test. La TUI no toca el store.
- Las llamadas a la app se inyectan como en TUI-03/TUI-05: los tests no necesitan terminal ni datos
  reales.
- Anchura exacta en celdas (40 a 140) y la misma cesión por altura que las otras vistas.
- Sin dependencias nuevas.

## Tasks

| ID | Tarea | Specs | Ruta |
|---|---|---|---|
| T1 | `app.SearchUnits` sobre la búsqueda del store, solo unidades, con su test | S2, S5 | `internal/app/` |
| T2 | Vista Unidades: buscador por código o nombre, lista con selección, detalle con campos literales y árbol, estados de carga/vacío/error | S2, S4, S5 | `internal/tui/` |
| T3 | Tests del modelo sin terminal: búsqueda por código y por nombre, sin resultados, sin instantánea, detalle con árbol, anchuras a 40/60/100/140 y altura | S5, S6 | `internal/tui/` |
| T4 | §5.4 con la tecla `2` nueva y `1` marcada como bloqueada; `docs/feature-map.md` al día | S1 | `docs/` |

## Log

- **L1** (propietario): «sí, hacé la vista Unidades sobre DIR3». Cambia el diseño de §5.4 a
  sabiendas: la tecla `2` no promete oficinas que la fuente no trae.
- **L2** (estado). `dev` @ `fba0950`. Existe `app.Unit(UnitInput)` (show y árbol) y
  `store.Search(query, limit)`; no existe ningún caso de uso de búsqueda de unidades.
  TUI-01/03/05 están dentro: el armazón, las vistas Plazos y Calendario, y Datos y Ayuda.
- **L3** (CI). El PR n.º 48 no recibió checks: GitHub no disparó los eventos `push` ni `pull_request`
  de la rama (los mismos minutos en que la API devolvía 504). Un `workflow_dispatch` a mano corrió el
  gate —ubuntu y windows en verde— pero su `review-report` sale *skipped* porque ese trabajo solo vive
  en `pull_request`, y un check requerido en `skipped` no satisface la protección. Un commit más
  vuelve a disparar los eventos; queda escrito para no confundirlo con un fallo del código.
