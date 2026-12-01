# Informe de review: REF-03

- **Revisores**: `gentle-ai-verify`, subagente independiente de contexto limpio (reglas duras para
  no repetir el cuelgue de 30 min de una tentativa anterior: sin `git archive`/`tar`/`cp -r`/`make`,
  cualquier comando de más de 60 s se mata), y el agente orquestador ejecutando el binario.
- **Fecha**: 2026-12-01
- **Alcance revisado**: `dev..` sobre `tm/REF-03-stamp-atomic` — `internal/store` (esquema v2,
  `snapshot`), `internal/source` (el sello dentro de la importación), `internal/app` (lectura y
  migración del sello heredado) y sus tests. **Riesgo de datos**: migración de esquema.
- Veredicto del revisor independiente: **aprobado sin bloqueantes**, con dos correcciones
  («debería corregirse») ya aplicadas abajo.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | internal/app/data.go `readStamp` | Si `st.Snapshot()` devolvía un **error real** (no «no hay fila»), se caía al fichero heredado. Una base corrupta hacía que `data status` informara la fecha del fichero y que la puerta diaria de `data update` se satisficiera con una fecha heredada, mientras las filas eran más nuevas: exactamente el defecto que REF-03 cierra. | El respaldo al fichero ocurre solo en la ausencia (`ok == false`, sin error); un error se propaga. El comentario ya lo decía y el código no lo cumplía. |
| minor · corregido | internal/store/store.go paso `1:` | `CREATE TABLE IF NOT EXISTS` ocultaba una tabla `snapshot` preexistente en una base v1 (estado solo alcanzable manipulando el fichero): si su esquema difería, el primer update fallaba con un error SQL sin tipar. | `DROP TABLE IF EXISTS` + `CREATE TABLE` dentro de la misma transacción: la tabla se reconstruye con el esquema escrito. Lo que hubiera era un sello que el siguiente update reescribe. |
| minor · corregido | commits | Un solo commit de ~497 líneas, cuando S2 pide unidades revisables. | Partido en dos: el store y el source por un lado, la app y los documentos por otro. |
| note · aclarado | odd/tasks/REF-03-stamp-atomic.md, Restricciones | La spec dice «`data status` no escribe nunca» y abrir la base **puede migrar el esquema** (comportamiento que ya existía desde CMD-02a). | La letra se corrige: el status nunca escribe **el sello**; abrir la base puede migrar, que es la ubicación prevista (`store.Open`). Fijado además por `TestStatusDoesNotWriteTheDatabase` en una base ya migrada. |
| note | internal/store/tx.go | `PutSnapshot` vive en `Writable` y no en `Store`: no hay forma de escribir el sello fuera de una transacción. A cambio, todo futuro implementador de `Writable` tiene que implementarlo. | Se deja: hoy hay un único implementador y la restricción es el objetivo del cambio. |
| note | internal/app/data.go `DataStatus` | `buildSnapshotResult` abre un segundo manejador del mismo fichero. | Venía de CMD-02a; no se toca aquí. |

Comprobado y **sin** hallazgo:

```
$ (dir XDG vacío) ./bin/tramites.exe data status
error: data_missing: there is no local snapshot yet: nothing has been downloaded   exit=4

$ (solo snapshot-dir3.json heredado, sin base) ./bin/tramites.exe data status
error: data_missing: there is no local snapshot yet: nothing has been downloaded   exit=4
```

- **La ventana está cerrada por construcción**: el sello se escribe con `store.Writable.PutSnapshot`
  **dentro** del mismo `st.Update` que los documentos, y el importador compone los recuentos de su
  propia corrida. La única sentencia `INSERT INTO snapshot` del proyecto es la de la transacción.
- **La migración es segura**: paso y `PRAGMA user_version` en una sola transacción; una base más nueva
  que la compilada se rechaza dos veces (fuera y dentro de la transacción).
- **Un fallo no deja sello**: `TestFailedTransactionLeavesNoSnapshot`.
- **Instalación heredada**: `TestStatusReadsTheStampOfAnUpgradedDatabase` (lee el fichero, el update
  traslada el sello y retira el fichero).
- **El status no escribe**: `TestStatusDoesNotWriteTheDatabase` compara los bytes del fichero antes y
  después en una base ya migrada.
- **El sobre no cambia**: los 25 goldens de `testdata/render/cmd-data-*` pasan sin tocarlos
  (`==> golden — data commands readable …` en `make check`), y `make check` termina en `==> check: OK`.

## Veredicto

**Aprobado**: sin bloqueadores, y las dos correcciones del revisor independiente están aplicadas con
test o con partido de commits. La propiedad central —datos y sello en la misma transacción— se
sostiene por construcción, no por una comprobación de tiempo.

### No verificado

- **La importación real con red**: el `data update` de verdad descarga DIR3 y la cortesía de §2.5
  prohíbe hacerlo como verificación. El camino de importación se prueba con descargador inyectado, no
  con el binario.
- Un corte de energía real: la propiedad se prueba por construcción y con el fallo del callback, no
  con `kill -9` sobre SQLite.
- Apertura concurrente de dos procesos migrando la misma base v1: existe el reintento con
  `isBusyError`, pero ningún test fija la convergencia de los dos.
- La revisión nativa de RDD de esta entrega se salta por la disposición del propietario registrada en
  `odd/tasks/AGENT-01a-cli-spec.md` (L6): la autoridad ofrecida deriva su base del commit inicial de
  `main`.
- El runner de macOS/Windows del CI: lo dirá el PR.

## Revisión nativa de RDD

Se pidió **acotada al work unit** —`review.start` con `baseRef=dev` y `committedOnly: true`— después de que la
base derivada por defecto fuera el commit inicial de `main`. Linaje `review-d7311bc22c389bf8`: 12
ficheros, 813 líneas, `risk_tier: medium`, tres lentes (`risk`, `resilience`, `reliability`) corridas
por otro modelo (`nan/qwen3.6`) y **aprobada**, con la autoridad quemada
(`gentle-ai.review-acknowledged/v1`; `delivery: ordinary-repository-policy`).

Hallazgos **no bloqueantes** que la revisión devolvió, con su afirmación literal:

| ID | Lente | Ubicación | Gravedad | Afirmación del revisor |
|---|---|---|---|---|
| R1-001 | risk | internal/app/data.go:294 | SUGGESTION | «Ignoring error from os.Remove may mask disk-full or permission issues during legacy sidecar cleanup.» |
| R1-002 | risk | internal/app/data.go:323 | WARNING | «data status now triggers schema migration on first read, altering the database mtime and structure for observers relying on file immutability.» |
| R4-001 | resilience | internal/app/data.go:275 | WARNING | «Silent failure to remove the legacy sidecar file after migration» |

R1-001 y R4-001 son el mismo hecho: el `os.Remove` del fichero heredado es best-effort. Es deliberado
—el sello ya vive en la base y el fichero viejo no miente— pero **callarlo es peor que avisar**: va al
backlog como `REF-06` (un aviso `snapshot_sidecar_left` cuando la retirada falla). R1-002 es la letra
de S4 que este mismo informe ya aclaró: `data status` no escribe el sello, y abrir la base puede
migrar el esquema, que es la ubicación prevista.
