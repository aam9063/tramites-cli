# Informe de review: TUI-05

- **Revisor**: `jd-judge-a` (contexto limpio, solo lectura, otro modelo). Además el agente
  orquestador ejecutó el binario, rompió los tests a mano y **grabó la cinta** —esto último a medias,
  ver abajo—.
- **Fecha**: 2026-12-02
- **Alcance revisado**: `dev..8c6d746` sobre `tm/TUI-05-datos-ayuda` — la vista `5` Datos, la vista
  `?` Ayuda, sus tests, la cinta de la demo y la ronda de corrección. `internal/tui` no es paquete de
  riesgo alto (§5.4) y `assess` de RDD dio medio con `reviewDue: false`: **no se abrió linaje
  nativo**.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | `internal/tui/datos.go` (`u`, `answerDatosUpdate`, `datosStateBlock`) | Una persona que pulsaba `u` y `enter` **antes de que llegara la primera respuesta de estado** confirmaba una descarga que nunca se dibujaba (la confirmación quedaba debajo de `cargando…`), y si esa descarga fallaba la vista se quedaba en `cargando…` para siempre, escondiendo el error tipado. Rompía justo la regla de S6: un fallo siempre se lee. | `u` no abre nada mientras el estado está en vuelo; la confirmación abierta gana a la espera; y una descarga fallida termina la espera (`loading = false` también en el camino de error). Dos tests nuevos fijan la ventana del «descarga invisible» y el `enter` sin confirmación. |
| minor · corregido | `internal/tui/datos_test.go` | Nada fijaba que un `enter` **sin** confirmación no descarga, ni que `u` deja la llamada de descarga a cero: la garantía central de S6 podía romperse en silencio. | Test nuevo con las dos aserciones. |
| minor · corregido | `internal/tui/datos_test.go` (recorrido de altura) | El barrido de 60 a 7 filas solo cubría la vista cargada y la ayuda: `data_missing` y la confirmación no tenían altura fijada. | Las dos pantallas entran en el recorrido, con sus keepers. |
| nit · corregido | `assets/demo.tape` | La cinta grababa el ejemplo de §5.2 solo en fecha y cantidad, con el ámbito por defecto: el ejemplo literal lleva **dos** ámbitos y esta TUI cicla uno. | Una línea en la cinta que lo dice. No es un defecto de la cinta: es un límite del diseño (un ámbito a la vez, y `region:VC` no está transcrito). |

## Lo verificado, con evidencia

- **La regla de la descarga (S6)**: el único camino que dispara la descarga es `u` → `enter`; `u` no
  pregunta nada a la app; `esc` cancela sin descargar; `enter` es inerte mientras descarga, así que
  una confirmación es exactamente una descarga; tras el éxito se recarga el estado; un fallo enseña
  su error tipado. **Se probó rompiéndolo**: hacer que `u` descargue directamente pone en rojo dos
  tests.
- **La frontera (S3)**: solo `internal/app`. Sin instantánea, `data_missing` con su pista y **nada**
  inventado: ni fecha, ni recuentos, ni «datos al». El test lo fija al revés, buscando esas palabras.
- **Identidad de petición** en las dos llamadas (estado y descarga), y al reabrir la vista todo se
  reinicia; el revisor lo comprobó y encontró la única arista que faltaba (arriba).
- **La ayuda (S2, S5)**: los tres avisos son literales de `docs/ARRANQUE.md` §1.1/§5.2 y
  `AGENTS.md` §9, y las cuatro presentaciones coinciden con la lista del contrato.
- **Anchuras**: cinco estados nuevos a 40/60/100/140 celdas, y el barrido de altura con las cuatro
  pantallas.
- `make check` entero en `==> check: OK`, tres veces sobre este candidato (una de ellas para
  descubrir que `staticcheck` marcaba una variable sin usar en mi propio test).

## Veredicto

**Aprobado tras una ronda de corrección.** El fallo mayor era real y del tipo que más importa: una
acción destructiva (descargar) confirmada a ciegas y un error que no se podía leer. La ronda lo
cierra con tests que fallan si vuelve, y deja la cinta declarada.

### No verificado

- **La cinta no se pudo grabar aquí.** `vhs` funciona y la cinta **valida** (`vhs validate`, exit 0),
  pero el shell que levanta en este contenedor no consigue ejecutar `./bin/tramites` («No such file or
  directory») y las ejecuciones que terminaron produjeron un GIF **en negro** con el error del shell
  dentro. Ese GIF se borró: un artefacto engañoso es peor que ninguno. Queda la cinta con su comando
  y su nota; el GIF y el enlace del README son el paso pendiente, en una máquina con terminal de
  verdad.
- **Una terminal interactiva**: el dibujado real, la pantalla alternativa y un `ctrl+c` en vivo no se
  pueden ver desde aquí.
- **Una descarga real**: los tests siempre usan la función inyectada; `data update` de verdad no se
  ejecuta (cortesía §2.5 y ningún test toca la red).
- TUI-04 (Trámites y Oficinas): sigue fuera, la fuente no trae esas fichas.
