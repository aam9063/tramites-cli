# Informe de review: TUI-03

- **Revisor**: `jd-judge-a` (contexto limpio, solo lectura, otro modelo). Además el agente
  orquestador ejecutó el binario, rompió los tests a mano y miró el render con datos reales.
- **Fecha**: 2026-12-02
- **Alcance revisado**: `dev..b0813f0` sobre `tm/TUI-03-vistas` — once ficheros, dos commits: las
  vistas Plazos y Calendario sobre `internal/app`, el mapa de funcionalidades, el backlog y la ronda
  de corrección. `internal/tui` no es paquete de riesgo alto en `AGENTS.md` §5.4, y `assess` de RDD
  dio medio con `reviewDue: false`, así que **no se abrió linaje nativo**; la revisión independiente
  de este informe es la del gate §6.2.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | `internal/tui/fetch.go`, `plazos.go` | **La respuesta del plazo no llevaba identidad de petición**: dos `enter` seguidos (o `enter`, `esc`, `3`) podían pintar un cálculo viejo bajo campos nuevos, o un vencimiento sobre un formulario vacío. Es exactamente el fallo que S5 prohíbe con más motivo: un número que nadie pidió. | La vista captura la entrada exacta al pulsar `enter`, la lleva en el mensaje y descarta la que no coincide — el mismo guarda que ya tenían el mes y el año—; `openPlazos` reinicia el token, así que el caso de reapertura no puede heredar nada. Dos tests nuevos lo prueban y **se comprobó que fallan** al quitar el guarda. |
| minor · corregido | `internal/tui/plazos.go` (`answerMonth`) | El guarda de respuestas viejas del **mes** no tenía test: borrarlo no rompía nada. | Gemelo del test del año, con un `monthMsg` de un mes o ámbito que la vista ya dejó. |
| minor · corregido | `internal/tui/plazos.go` (`plazosResultBlock`) | Solo se dibujaba el aviso `orientative` mientras el comentario prometía «todas»: un `stale_snapshot` del sobre no llegaba nunca al lector de la TUI. | Se dibujan todos los avisos con su mensaje y su pista. Y, al revisarlo, el código de máquina fuera: `warningLines` imprimía `orientative: …`, que la salida legible **no** imprime; ahora la TUI tampoco, y un test lo fija al revés (el código no debe aparecer). |
| minor · corregido | `internal/tui/plazos.go` | `artículos` estaba prometido en la tarea y en el log y no se dibujaba; el comentario se apoyaba en que la regla los nombra, cosa que el stub del test desmentía. | Se dibuja cuando la regla no los nombra ya, con las dos formas cubiertas en el test. |
| minor · corregido | `internal/tui/plazos.go` | El resultado del plazo no llevaba **procedencia ni `data_as_of`**, que `AGENTS.md` §9 exige a toda salida y que Calendario sí tenía. | Pie común con la atribución y `datos al …` del sobre, reutilizando la pieza de Calendario. |
| minor · corregido | `internal/tui/calendario.go` | El año tecleado no se veía: dígitos sin respuesta hasta `enter`. | Se muestra junto a `año` mientras no se ha confirmado. |
| nit · corregido | `internal/tui/views_test.go` | El comentario del corte a altura 7 era falso (`frameChrome` son 6) y el caso no estaba fijado. | Comentario corregido y comportamiento fijado. |
| nit · registrado | `internal/tui/grid.go` | La rejilla del mes **reimplementa** la de la página legible (`internal/output/calendar.go`), con la cabecera `lu ma mi ju vi sá do` escrita dos veces. Hoy es solo presentación —ninguna fecha se calcula dos veces— pero puede derivar. | `REF-09` en `odd/backlog.md`: extraer la rejilla a una pieza compartida, con su golden. No entra aquí: toca `internal/cli`/`internal/output` y obliga a regenerar goldens. |

## Lo verificado, con evidencia

- **La frontera (S3, S6)**: `internal/tui` importa `app`, `errs`, `output` y nada más. El test de
  arquitectura está en verde, y el revisor comprobó que no hay cálculo escondido: lo único con
  fechas es el movimiento del mes, el desfase de la rejilla y la validación del campo.
- **El contrato de teclas** que fija la ficha: `3`/`4` abren, `esc` vuelve, `q`/`ctrl+c` salen,
  foco con `tab`/`shift+tab`/flechas, `space` cicla las dos listas exactas, `enter` calcula,
  `←`/`→` mueven la rejilla sin recalcular. Los ciclos están fijados por un test que compara la
  lista, no solo su comportamiento.
- **Carga y fallo (S5)**: `cargando…` a los dos lados, mensaje y pista del error tipados tal cual, y
  **ningún vencimiento** cuando no lo hay. Con datos reales, el caso `calendar_missing` de 2031
  enseña el mensaje del motor y no inventa fecha.
- **El render con datos reales** (agente orquestador, `2026-01-02` + 10 hábiles en `state`): regla,
  empieza, siete días saltados con su motivo, ámbito y fuente, el aviso orientativo, la procedencia
  con `datos al 2026-11-30`, y la rejilla de **enero de 2026** con el 1 y el 6 marcados — la rejilla
  sigue al cómputo, no al reloj. Todos los anchos exactos a 100 celdas.
- **Los tests muerden**: quitar el guarda del token hace fallar los dos tests nuevos; reponer el
  token de estado hace fallar el suyo; desactivar el seguimiento del mes hace fallar el del render.
- `make check` entero en `==> check: OK`, cuatro veces sobre este candidato.

## Veredicto

**Aprobado tras una ronda de corrección.** La frontera con `internal/app`, el contrato de teclas y
las anchuras estaban bien desde el principio; la ronda arregló el único fallo que podía enseñar un
número que nadie pidió y cerró los huecos de procedencia y de fidelidad de los avisos. El nit de la
rejilla duplicada va al backlog con su `REF-09` en vez de colarse en esta entrega.

### No verificado

- **Una terminal interactiva**: aquí no hay TTY. Está verificado el modelo y el render como texto,
  no el dibujado real, la pantalla alternativa ni un `ctrl+c` en vivo; eso lo verá la grabación VHS
  de TUI-05.
- **La probabilidad real del fallo corregido** (dos `enter` concurrentes): la ruta de código estaba
  probada; la frecuencia depende de lo que tarde `internal/app`, y no se puede medir desde aquí.
- Trámites y Oficinas (TUI-04): la fuente todavía no trae esas fichas.
