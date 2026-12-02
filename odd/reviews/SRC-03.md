# Informe de review: SRC-03

- **Revisores**: `gentle-ai-verify` (contexto limpio, solo lectura) y la **revisión nativa de RDD**
  acotada al work unit (linaje `review-0fba942914ee1937`, tres lentes —`risk`, `resilience`,
  `reliability`—, otro modelo `nan/qwen3.6`, aprobada y con la autoridad quemada). El agente
  orquestador ejecutó además el lector nuevo y el viejo sobre los bytes reales del fichero.
- **Fecha**: 2026-12-02
- **Alcance revisado**: `dev..4e893bc` sobre `tm/SRC-03-servicios-fila2` — 8 ficheros, 417 líneas
  (dos commits: la apertura de la tarea y la corrección). `internal/source` es paquete de riesgo
  alto (`AGENTS.md` §5.4), así que la revisión nativa se escaló como ítem 3.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| note · informativo | `internal/source/dir3/services.go:36` | **R4-001 (nativa)**: «Introduces explicit layout validation that converts a previous silent misread into a deterministic failure, preventing phantom service ingestion.» La lente de resiliencia aprueba el cambio: la forma desconocida falla, no se adivina. | Ninguna: es la conducta que pedía la tarea. Se cita para que conste que la nativa lo miró. |
| minor · preexistente · registrado | `internal/source/dir3/services.go:82-88` | Un **registro** con contenido más allá de la columna C se lee por B/C y el resto se ignora en silencio (mismo comportamiento que `units.go` desde el principio; este cambio no amplía la tolerancia). La cabecera sí se pinea posición a posición con `headerMatchesFrom`, así que una tabla que ganara una columna reventaría en la fila 2 antes de llegar aquí. | `REF-07` en `odd/backlog.md`: extender a los registros la comprobación de columnas de cola vacías. No entra en la ronda de corrección: no es blocker y tocarlo después del cierre obligaría a revisar otro candidato. |
| note · preexistente | `internal/source/dir3/services.go:62` | Las filas en blanco entre la cabecera y la fila de anchos, o entre registros, se saltan como separadores. Es conducta heredada del lector anterior, no una tolerancia nueva. | Ninguna. Queda dicho porque «una sola forma documentada» invita a preguntarlo. |

## Lo verificado, con evidencia

- **S1 (la reproducción) — cumplida.** Sobre el fichero real (`/tmp/dir3probe/servicios.xlsx`,
  sha256 `7419b33aa6724679c409a40c313c6bab31af9031148c459b1c4debe83d3b7176`, 9.459 bytes) el lector
  **anterior** (`dev`) falla con `dir3: unexpected sheet header (source_changed): sheet "Catálogo
  Servicios Oficina" row 1: got [], want ["Cod." "Servicio"]` — el mensaje de la tarea, palabra por
  palabra — y el **nuevo** devuelve `COUNT: 15`, códigos 1 a 15 con los nombres literales.
- **S2 (la fuente no cambió) — cumplida.** sha256 y tamaño del fichero real coinciden con los
  registrados el 2026-11-30; `docs/fuentes.md` y `testdata/dir3/README.md` lo dicen con la fecha de
  verificación del 2026-12-01 y el mismo sha256, y el `<sha256-orig>` de la fixture es idéntico.
- **S3 (la forma) — cumplida.** `services.go:22` fija la cabecera en la fila 2 y `:27-30` las
  columnas B/C (1-based, columna A vacía); la fila de anchos es obligatoria (`:74-80`, `isWidthRow`
  en `:33-47` exige `A(<n>)` en toda celda no vacía desde B) y se salta, así que no se publica un
  servicio `A(2)`; un registro bajo la cabecera (`:76`), una hoja sin fila de anchos (`:105-107`) y
  un registro sin código (`:84-86`) se rechazan. No hay camino que adivine otra fila. Los cuatro
  tests negativos fijan el centinela con `errors.Is`; ninguno se conforma con «hubo un error», y dos
  además fijan el texto («header on row 2», «column-width»).
- **S4 (la documentación) — cumplida.** La forma real con fecha y sha256 en `docs/fuentes.md`, en
  `testdata/dir3/README.md:11-13,24,56-66` y en la fixture (`oficina-servicios.xml:8-12,21-30`:
  filas 2-4, cabecera B2/C2, anchos B3/C3, registro B4/C4, sin restos en A1/B1). Un `grep` por el
  repositorio no encuentra ninguna otra afirmación de «cabecera en la fila 1».
- **Las tres fixtures que dibujaban la forma falsa** (`internal/source/dir3import_test.go`,
  `internal/app/data_test.go`) están corregidas; el commit las arregla, no las esquiva.
- `go test -count=1 ./internal/source/... ./internal/app/` → `ok` en los tres paquetes;
  `bash scripts/check.sh` completo → última línea `==> check: OK`.
- La celda del nombre del código 15 trae el código repetido y seis espacios
  (`15      Oficina ORD`, 19 bytes, medido): las celdas se conservan literales, así que el catálogo
  publica ese valor con el defecto de la fuente, y `docs/fuentes.md` lo deja dicho en vez de
  limpiarlo por su cuenta.

## Veredicto

**Aprobado** por las dos vías: el verificador independiente da S1-S4 por cumplidas con evidencia
sobre el fichero real, y la revisión nativa aprueba el candidato con la autoridad quemada
(`gentle-ai.review-acknowledged/v1`, linaje `review-0fba942914ee1937`). Sin blockers. Los dos
hallazgos preexistentes quedan declarados; el único con trabajo detrás va al backlog como `REF-07`
en vez de colarse en esta ronda.

### No verificado

- `tramites data update` **contra la URL viva**: la cortesía de `docs/ARRANQUE.md` §2.5 prohíbe
  descargar para verificar. La reproducción se hizo en el lector y su centinela, que es el texto
  exacto que `data update` publica (`source_changed`).
- El runner de macOS y Windows del CI: lo dirá el PR (`CGO_ENABLED=0`, sin red).
- Que existan más formas del catálogo en el futuro: solo se puede afirmar que la del fichero
  registrado se lee y que cualquier otra se rechaza.
