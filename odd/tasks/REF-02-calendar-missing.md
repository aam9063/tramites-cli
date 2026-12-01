# REF-02 · `calendar_missing` nombra año y ámbito también en `deadline`

Rama `tm/REF-02-calendar-missing`, contra `dev`. Cierra `REF-02` de `odd/backlog.md`.
Toca `internal/plazos`, que `AGENTS.md` §5.4 declara de riesgo alto.

## Specs

- **S1** — «`REF-02` (`odd/backlog.md`): que `calendar_missing` nombre año y ámbito también
  en `deadline`.» (petición del propietario, L1)
- **S2** — «`calendar_missing` dice el día que no puede resolver, pero no el **ámbito ni el año**
  que faltan. §6.3 los nombra («para 2028 en region:CV») y quien tenga que transcribir el
  calendario agradecería saberlo.» (`odd/backlog.md`, fila REF-02, L1)
- **S3** — El ejemplo de `docs/ARRANQUE.md` §6.3: «No hay calendario de días inhábiles transcrito
  para 2028 en region:CV.»
- **S4** — Lo que hoy hace `deadline` está mal por omisión: el mensaje es el aviso del motor,
  «the calendar cannot say whether 2028-03-10 is working», sin año ni ámbito nombrados
  (`internal/app/deadline.go:283-285`).
- **S5** — `calendar` ya cumple (`internal/app/calendar.go:138-140`); este trabajo alinea
  `deadline` con él, sin cambiar la salida de `calendar`.
- **S6** — Verificación ejecutando el binario, no leyendo (L1): los dos comandos, verde y rojo,
  con `./bin/tramites.exe`, y `make check` en verde.

## Restricciones

- No se toca `testdata/plazos/` ni `data/calendarios/`.
- El motor **sigue sin conocer los tokens de ámbito** (hoy no los conoce y eso no cambia): entrega
  el día que no pudo resolver; el ámbito lo pone `internal/app`, que sí los tiene.
- El sobre JSON no cambia de forma: `schemas/envelope.schema.json` intacto. El mensaje del sobre de
  error es texto libre según `schemas/error-envelope.schema.json:23-27`.
- Nada de mensajes que inventen un hecho: si el motor no entrega el día, se mantiene el mensaje
  actual en vez de suponer un año.

## Tasks

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | `plazos.Result` gana `Unanswered []Date` (los días que el calendario no pudo responder), la ayudante `withCalendarMissing` recibe el día en sus 9 llamadas, y tests que lo fijan para el día del cómputo y para el día de presentación | S4 | `internal/plazos/compute.go` | C1 |
| T2 | `app` compone el mensaje de `deadline` con año(s), ámbito(s) que faltan y el día, reutilizando la comprobación de cobertura de `calendar.go`; si `Unanswered` viene vacío, mensaje actual | S1, S2, S3, S5 | `internal/app/deadline.go` | C2 |
| T3 | Evidencia en el binario, test de CLI que exija año y ámbito en el mensaje de `deadline` (espejo de `calendar_test.go:212-228`), mapa de funcionalidades, cierre de `REF-02` en el backlog e informe `odd/reviews/REF-02.md` | S5, S6 | `internal/cli`, `docs/`, `odd/` | C3 |

## Log

- **L1** (petición del propietario, verbatim):

  > SIGUIENTE TRABAJO, EN ESTE ORDEN
  > 1. `docs/cli-spec.md` y `tramites docs spec --check`: es la última raya PENDIENTE
  >    del gate.
  > 2. `REF-02` (`odd/backlog.md`): que `calendar_missing` nombre año y ámbito también
  >    en `deadline`.

  y la fila del backlog, verbatim:

  > `calendar_missing` dice el día que no puede resolver, pero no el **ámbito ni el año** que faltan.
  > §6.3 los nombra («para 2028 en region:CV») y quien tenga que transcribir el calendario agradecería
  > saberlo. Necesita advertencias más ricas del motor, que es paquete de riesgo alto, así que va en su
  > propia tarea.

- **L2** (mapa, explorador `mx4iu6qk-3-x90y`). El motor no recibe año ni ámbito: `plazos.Input` solo
  lleva las interfaces `Calendar`/`BodyCalendar`. El ámbito y el año existen en
  `internal/calendar/index.go:88-98` (`l.scope`, `day.Year`) y se descartan en el `bool` de
  `NonWorking`. `deadline` reenvía el aviso del motor tal cual (`deadline.go:283-285`); `calendar`
  comprueba cobertura antes de caminar (`calendar.go:129-141`, `yearCovered` en `:191`) y por eso ya
  nombra los dos. Ningún test fija hoy el texto del mensaje de `deadline`; el único byte fijado es el
  golden del camino de `calendar` (`testdata/render/error-calendar-missing.json`).

- **L3** (diseño elegido). Se añade estructura al resultado del motor en vez de parsear el texto del
  aviso o de meter tokens de ámbito en `plazos`: el motor dice **qué día** no pudo resolver, y `app`
  —que tiene `scopes` y la cobertura— dice **qué año y qué ámbito** faltan. Los avisos del motor no
  cambian de texto, así que los goldens de `deadline` no se mueven.

- **L4** (cierre de T1-T2, worker `mx4iy2jm-4-t0r1`). `plazos.Result.Unanswered` existe y la
  ayudante `withCalendarMissing(res, why, day)` lo rellena en **ocho** llamadas — no nueve: el mapa
  contaba una de más y el grep del worker lo corrigió. `hoursWalk` y `pushToWorkingDay` devuelven
  ahora el día que no supieron resolver. `deadline` compone con `calendarMissingMessage`, que
  reutiliza `yearCovered`. Avisos del motor, goldens, `testdata/plazos/` y `data/calendarios/`
  intactos; `make check` verde.
- **L5** (evidencia en el binario, T3). `deadline --from 2027-03-10 --scope region:AN --json` →
  «no non-working-day calendar is transcribed for 2027 in region:AN, so the engine cannot say
  whether 2027-03-11 is working», `exit=4`. Con `--scope state,region:AN` y 2028 → nombra los dos
  ámbitos. `calendar --year 2027 --scope region:AN` → mensaje sin cambios. Dos tests de CLI nuevos
  fijan los dos casos.
- **L6** (ronda de review, verificador `mx4j9lc5-5-3h93`, esta vez completado). Sin bloqueantes. Dos
  *should-fix* aplicados: el fallback `missing == 0` pasa a `errs.Internal` («Report this: the
  coverage check and the walk must agree»), como ya hacía `calendar`; y un test nuevo fija la
  cobertura parcial (`state,region:AN` con 2027: solo se nombra `region:AN`). Aviso del revisor que
  va al backlog: `REF-05` (deriva de `docs/ARRANQUE.md` §6.3, preexistente).
