# Informe de review: TUI-01

- **Revisores**: `gentle-ai-verify` (contexto limpio, solo lectura) y la **revisión nativa de RDD**,
  que abrió linaje propio al escalarla el agente como ítem 5 (dependencia nueva y cambio de lo que
  hace el comando desnudo): `review-f83adc0338db4d45` aprobó el candidato antes del trabajo de
  altura, `review-9616e334a209a825` aprobó el candidato final, tres lentes (`risk`, `reliability`,
  `readability`), otro modelo. Las dos con la autoridad quemada. Además el agente orquestador
  ejecutó el binario y rompió a mano los tests para comprobar que muerden.
- **Fecha**: 2026-12-02
- **Alcance revisado**: `dev..` sobre `tm/TUI-01-marco` — seis commits: la ficha, el paquete
  `internal/tui` completo (marco, tema, banner, menú, modelo y tests), la puerta del TTY en
  `cmd/tramites`, el ajuste de altura y dos correcciones de los avisos de la revisión. 773 líneas
  nuevas en el paquete, más `go.mod`.
- **Riesgo declarado**: **ítem 5** (entrega y entorno: una dependencia de ejecución nueva,
  `bubbletea`, en un proyecto que distribuye un binario estático, y un cambio en lo que hace
  `tramites` sin argumentos).

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | `internal/tui/frame.go` (`contentRow`) | El marco dejaba el contenido **pegado a los raíles**: la barra de título se dibujaba `│inicio` y las descripciones acababan en el borde, sin una celda de aire. Se veía en el render a 40 y a 100 columnas. | Una celda de relleno a cada lado de toda fila de contenido (`contentRow`), con la anchura exacta intacta; el cuerpo ahora calcula su ancho útil con el mismo dato. Verificado a ojo a 40 y a 100 celdas. |
| major · corregido | `internal/tui/banner.go`, `frame.go`, `model.go` | La pantalla de apertura pedía **36 filas** y no miraba la altura de la terminal: en una ventana de 80×24 la mitad de abajo —y la barra de atajos— se caía de la pantalla. Es lo primero que ve una persona. | El cuerpo recibe las filas disponibles y cede en orden: primero el dibujo (las descripciones se quedan), después las descripciones, y solo lo que no cabe se corta con `…`. Altura 0 significa «sin medir» y lo dibuja todo, así que el contrato de anchura no cambia. Tres tests lo fijan (24, 25 y 50 filas). |
| minor · corregido | `internal/tui/frame.go` (`Shortcut.width`) | `staticcheck` en rojo: un método muerto (`U1000`) que el gate convierte en bloqueo. | Eliminado; el ancho de un atajo ya lo calcula `footJoin`. |
| minor · corregido | `internal/tui/banner.go` (`bannerTitle`) | El título del banner se centraba contra la anchura del **dibujo** (13 celdas) en vez de la suya (23): quedaba cinco celdas a la derecha. | Centrado contra su propia anchura (aviso del verificador). |
| minor · corregido | `internal/tui/model.go` (`statusNotReady`) | Pulsar `1` respondía «vista todavía no disponible: se entrega con TUI-03 a TUI-05»: nuestros números de tarea en la cara del usuario. | «esa vista todavía no está disponible», con el rango de tareas en el comentario (aviso de la nativa R2-002). |
| minor · corregido | `internal/tui/banner.go` (`bannerTitle`) | El nombre se construía con `strings.Join(strings.Split(...), " ")` para espaciar las letras. | Literal con los espacios puestos (aviso R2-003). |
| nit · corregido | `cmd/tramites/main.go` (`shell`), `internal/tui/width.go` (`clip`) | `shell` se llamaba como sustantivo siendo un predicado, y el comentario de `clip` prometía «words are never split» cuando corta por celda. | `opensShell`, y el comentario dice la verdad: corta por celda y puede caer dentro de una palabra; quien preserva palabras es `wrapWords`. Los dos avisos de la nativa final, aplicados **sin** volver a revisar: solo cambian un nombre y un comentario, ningún comportamiento. |
| note · aceptado | `internal/tui/frame.go` (`footBar`) | La escalera de atajos no es monótona al cambiar de candidato (barra de vistas ↔ `[inicio]`): al pasar de 69 a 53 celdas reaparecen dos atajos. Es el mismo patrón de dos candidatos de trafico-cli y S6 se cumple en todo momento. | Se documenta; no se cambia. |
| note · preexistente | `cmd/tramites/main.go` (`outIsTTY`) | Si `output.Stdout` no es un `*os.File`, la comprobación de TTY responde «no» y la TUI no arranca: es el lado seguro (se imprime la ayuda) pero esconde la frontera. | Se documenta. La regla de arquitectura prohíbe referenciar `os.Stdout` directamente; el envoltorio de `output` es el único camino permitido. |

## Lo verificado, con evidencia

- **La puerta del TTY (S1)**: `opensShell` es cierto solo sin argumentos y con los dos flujos en
  terminal; tabla de verdad en `TestShellGate`. Contra el binario: sin TTY imprime la ayuda,
  `exit=0`; `--help` igual que antes; `calendar --year 2026 --scope state` sigue respondiendo su
  página. El verificador comparó además el binario nuevo contra el de `dev` con tuberías y las
  cuatro salidas fueron **idénticas byte a byte**.
- **La anchura en celdas (S2)**: la única fuente de medida es `charmbracelet/x/ansi`; el verificador
  barrió **todas** las anchuras de 40 a 140 y todas las filas salieron exactas, incluido el caso sin
  `WindowSizeMsg` y el de terminal más estrecha que 40 o más ancha que 140. Rompiendo el relleno una
  celda fallan tres tests.
- **La barra de atajos (S6)**: la escalera observada es 40 → `[inicio] · q salir`, 41 → `+esc volver`,
  53 → `+? ayuda`, 69 → lista de vistas + `q salir`, 96 → barra completa. `q salir` no se cae nunca
  (hay un test con presupuesto 1). Los atajos entran enteros o no entran.
- **El banner y el menú (S3)**: dibujo original (ventanilla, sello en rosa), sin escudo ni color
  institucional; las cinco descripciones son las de §5.4 literales; `q`, `esc` y `ctrl+c` devuelven
  `tea.Quit` y el programa termina con código 0.
- **La altura**, después del arreglo: 80×24 dibuja 22 filas con las descripciones y sin dibujo;
  80×25 igual; 80×50 lo dibuja todo. Rompiendo `frameChrome` el test de 24 filas falla con
  «drew 28 rows».
- **La dependencia**: solo `bubbletea v1.3.4` y sus indirectas; `x/ansi` sigue en v0.8.0, ningún
  módulo existente se actualiza, sin `replace`, `CGO_ENABLED=0` compila y `govulncheck` no encuentra
  nada llamable.
- `bash scripts/check.sh` completo en `==> check: OK`, cuatro veces sobre este candidato.

## Veredicto

**Aprobado** por las dos vías. El verificador independiente no encontró blockers (S1-S6 cumplidas,
con la reproducción byte a byte del comportamiento anterior) y la revisión nativa aprobó el
candidato final con su autoridad quemada; los dos avisos de esa última pasada solo tocan un nombre y
un comentario y están aplicados. Los dos arreglos que más importan —el aire dentro del marco y que
la pantalla quepa en una terminal de 24 filas— los encontró este agente mirando el render, no los
tests: es exactamente lo que la revisión no puede ver por mí.

### No verificado

- **Una terminal interactiva de verdad**: aquí no hay TTY. Está verificado el camino (la puerta, el
  modelo que devuelve `tea.Quit`, que el error va por `output.Exit`) y el render como texto, pero no
  el dibujado real, la restauración de la pantalla alternativa ni un `ctrl+c` en vivo. La grabación
  VHS de TUI-05 es donde eso se ve con ojos.
- **El juicio estético del banner**: lo aprobó una persona mirando el texto, no una grabación.
- Las vistas (TUI-03 a TUI-05): esta entrega no navega y pulsar una tecla lo dice.
