# Informe de review: TUI-04

Reviews **TUI-04b**, la mitad de TUI-04 que los datos sostienen (la vista Unidades). La otra mitad,
`1` Trámites, sigue bloqueada por la fuente y no entra aquí. El fichero se llama TUI-04 porque es el
identificador de tarea que nombra el título del PR (la puerta lee `TUI-04` de `TUI-04b`).

- **Revisor**: `jd-judge-a` (contexto limpio, solo lectura). El primer intento devolvió un informe
  vacío; se relanzó con un encargo más corto y terminó. Además el agente orquestador miró el render y
  ejecutó el gate.
- **Fecha**: 2026-12-02
- **Alcance**: `dev..` sobre `tm/TUI-04b-unidades` — el caso de uso `app.SearchUnits`, la vista
  Unidades (`internal/tui/unidades.go` + tests), el cableado en `model.go`/`fetch.go` y los dos
  documentos. Cierra la mitad de TUI-04 que los datos sostienen; **Trámites sigue bloqueada** por la
  fuente y así queda escrito.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| medium · corregido | `internal/tui/unidades.go` (`esc` en el detalle) | Salir de un detalle **con la consulta en vuelo** solo lo ocultaba: la respuesta tardía llegaba con la identidad buena y volvía a abrir el detalle que la persona acababa de dejar. | `esc` sobre un detalle en vuelo sube el contador (invalida la petición) y apaga `loading`. Test `TestLeavingADetailInFlightDropsItsLateAnswer`: la respuesta vieja ya no abre nada y no queda ningún `cargando…`. |
| medium · corregido | `internal/tui/unidades.go` (`lookupUnit`) | Si una consulta de detalle adelantaba a una búsqueda en vuelo, el descarte por identidad dejaba `searching` encendido: la lista se quedaba en `cargando…` para siempre y tapaba cualquier error posterior. | `lookupUnit` apaga `searching` al lanzar su petición (la respuesta vieja ya no la va a apagar nadie). Test `TestADetailAskEndsASearchInFlight`. |
| low · corregido | `internal/tui/unidades.go` (teclas del detalle) | Con el detalle en pantalla, `tab`, `/`, runas, `backspace`, flechas y `enter` editaban el buscador **que no se ve**: las flechas movían una selección invisible y `enter` podía abrir una fila que nadie estaba mirando. | Con el detalle en pantalla solo actúan `esc` y las teclas de salida. Test `TestTheDetailScreenIgnoresTheSearcher`, que además comprueba que ninguna de esas teclas dispara una consulta. |
| note · aceptado | `internal/tui/unidades.go` (criterio y consulta) | La consulta se comparte entre criterios: escribir un nombre, cambiar a «código DIR3» y pulsar `enter` lo busca como identificador y responde `not_found`. | Se acepta: el error es el del motor, literal, y el criterio activo se ve siempre. Cambiarlo por un borrado automático escondería lo que la persona escribió. |
| note · corregido por el orquestador | `internal/app/unit.go` (`SearchUnits`) | El barrido pedía **todas** las coincidencias (`Search(query, 0)`) y filtraba después: una consulta de una palabra como «de» cargaba el catálogo entero en memoria para llenar una lista de veinte. | Sobrel ectura acotada (20 × límite, entre 200 y 2000), con el porqué y el rincón que admite escritos en el comentario: si el ranking enterrara todas las unidades bajo el techo, la respuesta sería más corta de lo pedido — el precio de no leer 20.000 filas. |

## Lo verificado, con evidencia

- **La puerta de la instantánea** es la misma que la de `Unit`: sin base, `data_missing` tipado con su
  pista; nunca una lista vacía disfrazada.
- **La vista no inventa nada**: las filas salen solo de lo que respondió la app, los campos son los
  literales del registro y el árbol marca cada ancestro dentro o fuera de la instantánea conservando
  el nombre que declaró el hijo.
- **Los cuatro estados** son alcanzables y honestos: `cargando…`, `data_missing`, `not_found` y «sin
  resultados para «…»».
- **Anchuras exactas** en celdas a 40/60/100/140 en los ocho estados, y el barrido de altura de 60 a 7
  filas con el mismo orden de cesión que las otras vistas.
- **Render mirado**: la vista abre en el buscador con el criterio visible (`[código DIR3]`), el cursor
  y la barra de atajos; sin instantánea dice lo que pasa.
- `make check` entero en `==> check: OK`, tres veces sobre este candidato.

## Veredicto

**Aprobado tras corregir dos `medium` y un `low`.** El caso de uso y los estados estaban bien; los
fallos estaban en las transiciones de teclas con algo en vuelo, que es justo lo que un test de modelo
no ve si nadie lo busca: ahora los tres tienen test que falla si vuelven. El sobre-barrido del store
se acotó en la misma ronda.

### No verificado

- **Una terminal real**: la vista no se ha ejecutado interactivamente ni tiene grabación; el dibujo
  está verificado como texto y por anchuras.
- **El ranking real** de la búsqueda con un catálogo de 19.900 unidades: el techo de 2000 admite un
  rincón (una consulta cuyas unidades queden enterradas) que no se puede provocar sin datos reales
  descargados, y está escrito en el comentario.
- Que la carta del SIA esté enviada: no lo está.
