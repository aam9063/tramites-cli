# REF-03 · El sello de la instantánea viaja en la transacción del store

Rama `tm/REF-03-stamp-atomic`, contra `dev`. Cierra `REF-03` de `odd/backlog.md`.
Toca datos guardados (`internal/store`) y la migración de una base existente: riesgo de datos.

## Specs

- **S1** — «El par base + sello **no es atómico** entre la importación y la escritura del sello: un
  `kill -9` o un disco lleno en esa ventana deja la base nueva con el sello viejo, y `data status`
  informa de una fecha anterior a los datos hasta el día siguiente o hasta `--force`. Arreglo
  posible: llevar el sello dentro de la transacción del store.» (`odd/backlog.md`, fila REF-03, L1)
- **S2** — «`Commits en unidades revisables (~400 líneas), tests y docs con el código`» (L1): el
  mapa de funcionalidades cambia en este PR.
- **S3** — Decisión del propietario (L2): **el sello vive solo en la base**, en una fila de la tabla
  `snapshot`, escrita en la misma transacción que la importación. Se retira `snapshot-dir3.json`.
- **S4** — Una instalación existente no pierde su sello: si la base no tiene fila y el fichero
  antiguo está y se puede leer, `data status` sigue informando de esa fecha (sin escribir nada), y
  el primer `data update` deja la fila escrita y retira el fichero.
- **S5** — Nada de medias respuestas: sin base, `data_missing`; con base y sin sello, `data_missing`
  con su pista; un `updated_at` ilegible se trata como ausente y se dice. El sobre JSON no cambia de
  forma (`meta.data_as_of`, `updated_at`, `age_days`, `files`, `units`, `ugeps`, `services`,
  `deleted`, `declared_unparsed`).
- **S6** — Verificación ejecutando el binario y con la simulación del fallo dentro de la
  transacción: un fallo en el callback no deja ni documentos ni sello; un commit deja los dos.

## Restricciones

- `testdata/plazos/` y `data/calendarios/` no se tocan.
- `internal/store` no conoce nada de DIR3 ni de la CLI: guarda un sello opaco (`updated_at` + los
  tres recuentos del informe).
- La migración es un paso más de `migrationSteps`, con `schemaVersion` a 2; una base con versión
  mayor que la compilada se sigue rechazando.
- `data status` **no escribe el sello** nunca: lee. Abrir la base puede migrar el esquema (v1 → v2),
  que es la ubicación prevista (`store.Open`) y ya ocurría antes de este cambio.

## Tasks

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Store: `schemaVersion` 2, paso de migración que crea `snapshot`, `Snapshot`/`PutSnapshot` (este último en `Writable`, para la transacción), tests de migración desde v1 y de rollback | S1, S5 | `internal/store/` | C1 |
| T2 | `source`: `ImportDir3` acepta el sello (`WithSnapshot`) y lo escribe dentro de la misma `st.Update` que los documentos | S1, S3 | `internal/source/` | C1 |
| T3 | `app`: `readRecord` lee la fila (con respaldo de solo lectura al fichero antiguo, S4), desaparece `writeRecord`, `DataUpdate` deja el sello en la transacción y retira el fichero heredado, `snapshotMissing`/mensajes de `data_missing` al día | S3, S4, S5 | `internal/app/` | C2 |
| T4 | Tests de `app`/`cli`: el fallo de 429 no deja nada; una base v1 con sello en fichero sigue informando; el sello va en la transacción (fallo del callback → ni documentos ni sello) | S5, S6 | `internal/app/`, `internal/cli/` | C2 |
| T5 | Mapa de funcionalidades (el par deja de ser par), cierre de `REF-03` en el backlog, informe `odd/reviews/REF-03.md`, evidencia en el binario | S2, S6 | `docs/`, `odd/` | C3 |

## Log

- **L1** (petición del propietario, verbatim):

  > 3. `REF-03`: el par base + sello de `data update` no es atómico ante una muerte abrupta;
  >    llevar el sello a la transacción del store.

  y la fila del backlog, verbatim: la de S1.

- **L2** (decisión del propietario sobre el diseño, ver B4 más adelante en la conversación): «Solo
  en la base». Se retira `snapshot-dir3.json` en vez de mantenerlo como espejo: dos fuentes de la
  misma verdad es el defecto que este trabajo cierra.

- **L3** (mapa, explorador `mx4nkkfj-6-09m3`). Hoy: `DataUpdate` abre el store, `source.ImportDir3`
  commitea en `dir3docs.go:177` (`st.Update`), y **después** `writeRecord` (`data.go:447-477`)
  renombra el sello; entre commit y renombre está la ventana. `Writable` (`internal/store/tx.go:13`)
  solo tiene `Put`/`Delete` y no lee. `schemaVersion` está en 1 y `migrationSteps` se indexa por la
  versión de la que migra, con el paso `0:` creando el esquema base; el commit de los pasos y el
  `PRAGMA user_version` van en una sola transacción. Hallazgo extra: `writeRecord` hace temp+rename
  **sin `fsync`** del fichero ni del directorio, así que su comentario promete más de lo que cumple
  ante un corte de energía — con la fila en la base ese agujero desaparece.

- **L4** (implementación, T1-T3). Store: `schemaVersion` a 2 con el paso `1:` creando `snapshot`
  (una fila, `CHECK (id = 1)`), `store.Snapshot` y `PutSnapshot` **en `Writable`** para que el sello
  solo se pueda escribir dentro de una transacción; un sello sin `updated_at` se rechaza. Source:
  `ImportDir3(st, fetch, opts...)` con `WithStamp(instant)`, y `writeDir3` compone el sello con los
  recuentos de esa misma corrida (el declarado se cuenta en la lista, no en la descarga) y lo escribe
  dentro del `st.Update`. App: `readStamp` lee la fila y, solo si no hay fila, el fichero heredado;
  `writeRecord` desaparece; `DataUpdate` abre el store antes de la puerta diaria (sin base no hay nada
  que gatear), estampa dentro de la importación y retira el fichero heredado.
- **L5** (tests). Store: roundtrip, ausencia en base nueva, transacción fallida que no deja ni sello
  ni documentos, sello sin fecha rechazado y migración desde una base v1. App: el fallo de 429 ya no
  «no cambia el sello» sino «no deja sello nuevo» (nada que escribir), y una base v1 con sello en
  fichero sigue informando y el primer update traslada el sello y retira el fichero.
- **L6** (ronda de review, verificador `mx4o4y1u-7-wndq`). Sin bloqueadores. Aplicado: `readStamp`
  propaga un error real de la base en vez de caer al fichero heredado (era el defecto que REF-03
  cierra, reintroducido por la puerta de atrás); el paso de migración reconstruye la tabla `snapshot`
  en vez de tolerarla con `IF NOT EXISTS`; y el commit se parte en dos unidades. Aclarada la letra de
  «`data status` no escribe» y fijado con `TestStatusDoesNotWriteTheDatabase`.
- **L7** (revisión nativa de RDD, linaje `review-d7311bc22c389bf8`). Pedida acotada al work unit
  (`baseRef=dev`, `committedOnly: true`) por decisión del propietario: 12 ficheros, 813 líneas,
  `risk_tier: medium`, tres lentes con otro modelo (`nan/qwen3.6`). **Aprobada**, autoridad quemada.
  Tres hallazgos no bloqueantes; R1-001/R4-001 (la retirada silenciosa del fichero heredado) van al
  backlog como `REF-06`, y R1-002 es la aclaración de S4 que ya recoge el informe.
