# Mapa de funcionalidades

Índice vivo de lo que existe en `tramites-cli`, con el formato de `AGENTS.md` §3.
Se actualiza en el mismo PR cualquier cambio que añada, mueva, renombre o quite
un comando, flag, herramienta MCP, vista de la TUI o esquema. Si algo no está
aquí, no existe; si buscar aquí algo no te llevó rápido a su código, corrige el
mapa.

## deadline (CMD-01)

- Qué es (para el usuario): calcula un plazo administrativo con los calendarios oficiales de días inhábiles y explica todo el cómputo: la regla, el día de inicio, cada día saltado con su motivo y su fuente, y el vencimiento.
- Subfuncionalidades: unidades `business_days`, `calendar_days`, `months`, `years` (`hours` se rechaza de momento con error `usage`); ámbitos `state` y `region:AN/AR/AS` (uno o dos; con dos rige el art. 30.6); fiestas añadidas por el usuario con `--extra-inhabil`; salida legible con calendario dibujado y leyenda; `--json` con el sobre de CORE-01 v2 y la carga del plazo de ARRANQUE §4.3 en el mismo objeto (REF-01); errores tipados (`usage` código 2, `calendar_missing` código 4).
- Cómo se llega: `tramites deadline --from 2026-12-18 --amount 10 --unit business_days --scope state` (con `--scope state,region:AN` para el art. 30.6, con `--extra-inhabil fecha,...` para fiestas locales añadidas).
- Herramienta MCP equivalente: `calcular_plazo` (llega con MCP-*; este caso de uso de `internal/app` es el que servirá).
- Vista de la TUI y tecla: `3` Plazos en el diseño (llega con TUI-*; hoy no hay TUI).
- Código: internal/app/deadline.go (caso de uso y resolución de calendarios), data/calendarios/embed.go (`go:embed` de los YAML), internal/cli/deadline.go, root.go, mode.go (comando, árbol, modo), internal/cli/render.go (salida legible con las piezas de CORE-01). El motor (internal/plazos), el calendario (internal/calendar) y las piezas de salida (internal/output) no cambian para este comando.
- Fuente: calendarios de días inhábiles (sección correspondiente de docs/fuentes.md; los artículos 30/31 de la Ley 39/2015 están en docs/plazos.md).
- Esquema: `schemas/envelope.schema.json` (v2 desde REF-01: el `--json` sirve el sobre de CORE-01 con la carga de ARRANQUE §4.3 — `input`, `rule`, `starts_on`, `deadline`, `skipped`, `status` — en el nivel superior del objeto; el sobre de error no cambia de forma).
- Trampas conocidas: el tractor sería la lista de ámbitos: sin calendario para ese año o ámbito, el resultado es `calendar_missing` (código 4) con pista, nunca una fecha supuesta; desde REF-02 el mensaje nombra **el año, el ámbito o ámbitos que faltan y el día que no pudo resolverse** (`internal/app/deadline.go`, `calendarMissingMessage`), porque el motor ya no entrega solo un aviso sino `plazos.Result.Unanswered` con los días que el calendario no supo contestar — el motor sigue sin conocer los tokens de ámbito; los nombres de unidad del motor (`business_day`, `natural_day`, `month`, `year`, `hour`) se traducen en la frontera (internal/app) y llegan a la ayuda; `TerritoryName` (internal/app) da el nombre en español de cada token para el encabezado y la tabla — es vocabulario de presentación, el JSON y el motor conservan el token; dos calendarios que citan a la misma resolución llevan la citación una sola vez en el pie; la cláusula «hasta las 23:59 en presentación electrónica» del ejemplo de ARRANQUE §5.2 no se imprime: ninguna regla transcrita fija esa hora y imprimirla sería inventar una regla (caso L2 de `odd/tasks/CMD-01-deadline.md`); los plazos por horas necesitan la hora y el minuto del disparo (art. 30.1) y este comando lleva solo una fecha, así que `starts_at`/`deadline_at` no existen hoy: si la hora viaja algún día, será con zona, como dice ARRANQUE §6.1.

## calendar (CMD-01b)

- Qué es (para el usuario): lista los días inhábiles de un año civil y territorio, leídos de los calendarios oficiales compilados en el binario: cada festivo declarado con su texto transcrito, cada sábado y domingo bajo la regla semanal y — con dos territorios — cada conflicto del art. 30.6; cada día con su motivo y su fuente, y el pie de procedencia.
- Subfuncionalidades: ámbitos `state` y `region:AN/AR/AS` (uno o dos; con dos rige el art. 30.6); año con `--year` (sin año transcrito → error `calendar_missing` código 4, nunca una lista vacía); salida legible agrupada por mes — una fila por mes para los días de la regla semanal con sus fechas en la columna Fecha, y una fila por festivo declarado — sin calendarios dibujados; `--json` con el sobre de CORE-01 v2 y la carga en el nivel superior (`year`, `scopes`, `days`, `weekly_non_working`; sin objeto `input`: dos ecos `input` de un mismo objeto entrarían en conflicto, REF-01, y los tokens `weekend/holiday/scope_conflict` viajan en cada día); errores tipados (`usage` código 2, `calendar_missing` código 4).
- Cómo se llega: `tramites calendar --year 2026 --scope state` (con `--scope state,region:AN` para el art. 30.6).
- Herramienta MCP equivalente: llega con MCP-*; este caso de uso de `internal/app` es el que servirá.
- Vista de la TUI y tecla: `4` Calendario en el diseño (llega con TUI-*; hoy no hay TUI).
- Código: internal/app/calendar.go (caso de uso: reutiliza loadCalendars, wireCalendars, usedCalendars, provenance y la resolución de vocabulario de internal/app/deadline.go — mismos calendarios, misma cadena de consulta, mismas filas), internal/cli/calendar.go, internal/cli/render_calendar.go y root.go (comando, árbol, modo), internal/cli/calendar_golden_test.go (goldens y test de ancho), internal/model/calendar.go (CalendarPayload y CalendarDay), internal/output/dates.go (FormatMonthYearES y FormatWeekdayShortES: piezas reutilizables que monthTitle ya usa).
- Fuente: calendarios de días inhábiles (sección correspondiente de docs/fuentes.md; 2026 con `state` y tres regiones, 2027 solo `state`).
- Esquema: `schemas/envelope.schema.json` (v2; añade `year`, `scopes`, `days` y `weekly_non_working` en el nivel superior; la carga de `deadline` no cambia de forma ni de bytes).
- Trampas conocidas: un año o ámbito sin calendario transcrito es `calendar_missing` (código 4) con pista que nombra año y ámbitos, nunca una lista vacía; `days: []` sería un hecho declarado (hoy imposible: la regla semanal es obligatoria en la validación de CAL-01); con dos ámbitos, el festivo declarado vence a la regla semanal (28 feb 2026 en `region:AN` es `holiday`, no `weekend`); cuando los dos lados declaran un mismo día, el veredicto es el del lado del interesado con las dos resoluciones unidas (el 1 de enero de 2026 con `state,region:AN`); la legible colapsa los fines de semana en una fila por mes con las fechas — el JSON mantiene una entrada por día — para no imprimir un muro de 104 filas iguales; el comando no lleva `--extra-inhabil`: los días añadidos por el usuario llegan con otra tarea y nunca aparecen como oficiales.

## data update / data status (CMD-02a)

- Qué es (para el usuario): descarga las distribuciones oficiales en bloque a una instantánea local (`data update`) y dice cuándo se tomó, qué contiene y cuántos días tiene (`data status`). `search` y `show` quedan fuera de CMD-02a: leen el SIA y su descarga espera a la consulta escrita (`docs/legal.md` §3).
- Subfuncionalidades: `data update` baja las 17 distribuciones del catálogo DIR3 registradas en `docs/fuentes.md#dir3` (11 con lector hoy; las 6 sin lector se declaran, nunca se adivinan), cortesía §2.5 (un fichero cada vez, User-Agent honesto, sin reintentos), «como mucho una vez al día» medido en días civiles de Madrid, salvo `--force`; el aviso de repetido del mismo día es código `updated_today` con éxito, no error; la importación escribe todo en una transacción (la de `internal/source`), y el sello `snapshot-dir3.json` se escribe solo tras el éxito: una descarga que falla deja la instantánea y su sello intactos; `data status` lee el sello y los recuentos vivos de la base (unidades, UGEP y servicios), y avisa con código `stale_snapshot` (P-06) una vez pasados 31 días civiles sin bloquear; sin instantánea (sin base o sin sello, nunca una mitad) es `data_missing` (código 4) con la pista de `tramites data update`; errores de fuente tipados (`rate_limited`, `blocked`, `upstream_unavailable`: código 5; `network`: código 6; `source_changed`: código 7).
- Cómo se llega: `tramites data update` (`--force` para saltar la regla diaria), `tramites data status`; los dos con `--json` heredado.
- Herramienta MCP equivalente: `estado_datos` llegará con MCP-* (este caso de uso de `internal/app` es el que servirá); `data update` no se expone por MCP: es una descarga y la decide el usuario (ARRANQUE §14).
- Vista de la TUI y tecla: `5` Datos (llega con TUI-*; hoy no hay TUI).
- Código: internal/app/data.go (caso de uso: puerta de la instantánea — sello `snapshot-dir3.json` y base `tramites.db` del directorio XDG de datos, puerta de una vez al día, recuentos vivos, avisos P-06), internal/app/data_test.go (descargador inyectado con los xlsx de prueba; ningún test toca la red ni el HOME), internal/source/dir3import.go e internal/source/dir3docs.go (la importación real, sin cambiar de forma), internal/cli/data.go, render_data.go, root.go (comandos, árbol, modo), internal/cli/data_golden_test.go (goldens y test de ancho), internal/model/data.go (DataPayload y el campo anónimo del sobre), schemas/envelope.schema.json (T4).
- Fuente: DIR3 (sección de docs/fuentes.md#dir3; las 17 URL registradas en internal/source/dir3/catalogue.go; la citación obligatoria del PAe va en cada salida).
- Esquema: `schemas/envelope.schema.json` (v2; añade `updated_at`, `age_days`, `files`, `units`, `ugeps`, `services`, `deleted`, `declared_unparsed` y `force` en el nivel superior; las cargas de `deadline` y `calendar` no cambian de forma ni de bytes; `force` solo viaja en la respuesta de update y como eco del flag).
- Trampas conocidas: el fichero de la instantánea es un par inseparable (`tramites.db` + `snapshot-dir3.json`): sin una de las dos mitades, `status` es `data_missing`, nunca una media respuesta; un sello corrupto o ilegible se trata como ausente — la base es la verdad del contenido y el siguiente update reescribe el sello —; la regla diaria compara días civiles de Madrid (con `time/tzdata` incluido en el binario, nunca el reloj del sistema); los recuentos de `status` son vivos de la base (el sello solo guarda lo que hizo la última corrida); las 6 distribuciones sin lector se cuentan como `declared_unparsed` y nunca se descargan; el importador borra los registros que la fuente ya no lleva, y el test de fallo pinnea que ni base ni sello cambian tras un rechazo (429); los xlsx de prueba se construyen con las cabeceras registradas (las del fichero real `testdata/dir3/unidades-age.xlsx`), de modo que el informe de la corrida y los totales de la base coinciden.

## tramites (comando raíz)

- Qué es (para el usuario): punto de entrada del binario: `tramites` imprime su ayuda; los comandos se registran en `internal/cli`.
- Subfuncionalidades: ayuda de la raíz (`tramites`, `tramites --help`) y el flag persistente `--json`; el árbol lleva ya los comandos `deadline` (CMD-01), `calendar` (CMD-01b), `docs` con su subcomando `spec` (AGENT-01a) y `data` con sus subcomandos `update` y `status` (CMD-02a).
- Cómo se llega: `./bin/tramites` sin argumentos o `./bin/tramites --help` (cobra); `--json` en la raíz lo heredan todos los comandos.
- Herramienta MCP equivalente: ninguna todavía (llega con MCP-*).
- Vista de la TUI y tecla: ninguna todavía (llega con TUI-*; `tramites` sin argumentos solo imprime ayuda validada en esqueleto).
- Código: cmd/tramites/main.go (bucle de ejecución, escaneo de `--json`, salida por código), internal/cli/root.go (árbol de comandos), internal/cli/docs.go (comando `docs`), internal/model/envelope.go, internal/errs/errs.go, internal/output/envelope.go
- Fuente: ninguna (no consulta datos).
- Esquema: `schemas/envelope.schema.json`, `schemas/error-envelope.schema.json`; goldens en `testdata/render/`.
- Trampas conocidas: `--json` solo cambia la salida de los comandos y la del error, no la ayuda (que sale en texto y con código 0). Los mensajes de error del programa van en inglés y los `hint` también, salvo el ejemplo literal de `docs/ARRANQUE.md` §6.3, que se conserva tal cual. No hay código de salida 3.

## Contrato de salida (CORE-01, entrega del sobre)

- Qué es (para el usuario): toda salida del programa, con y sin `--json`, pasa por un único sobre con procedencia y avisos; los errores llevan tipo, mensaje, pista y código de salida.
- Subfuncionalidades: sobre de éxito (`schema_version`, `meta.data_as_of`, `meta.not_affiliated`, `sources[]`, `warnings[]` y, desde REF-01, la carga de cada comando integrada en el nivel superior del mismo objeto); sobre de error (`type`, `message`, `exit_code`, `hint`, sin versión); tabla tipo→código (1, 2, 4, 5, 6, 7, 8, 130).
- Cómo se llega: cualquier comando con `--json`; el sobre de error sale con el código que fija la tabla.
- Herramienta MCP equivalente: el MCP devolverá el mismo sobre (MCP-*).
- Vista de la TUI y tecla: no aplica; la TUI lee de `internal/app` como todas.
- Código: internal/model/envelope.go, internal/errs/errs.go, internal/output/envelope.go
- Fuente: ninguna; es contrato, no dato.
- Esquema: `schemas/envelope.schema.json`, `schemas/error-envelope.schema.json`.
- Trampas conocidas: `schema_version` es numérico (`2` desde REF-01: la carga de `deadline` viaja en el sobre; los próximos comandos se fundirán en él igual); el aviso `interrupted` (código 130) no aparece con nombre en `docs/ARRANQUE.md` §6.3 y es el nombre adoptado; `spec_outdated` (código 8) lo trajo AGENT-01a para «el documento de referencia no coincide con el binario»: es aditivo y no cambia ningún tipo existente; `warnings[]` son objetos, no cadenas; el sobre de **error** no lleva `schema_version`: mantiene su `type`/`message`/`exit_code`/`hint` intacto (ARRANQUE §6.3).

## docs spec (AGENT-01a)

- Qué es (para el usuario): imprime el documento de referencia de la CLI —comandos, flags, cuáles son obligatorios, qué ayuda sirve cada uno— generado del árbol de comandos del propio binario, y comprueba que `docs/cli-spec.md` coincide con él.
- Subfuncionalidades: `docs spec` imprime el markdown canónico por stdout; `--json` se rechaza con el sobre de error de uso (código 2) porque la referencia es un documento y no una carga JSON.
- Cómo se llega: `tramites docs spec`; el paso del gate ejecuta el test que genera y compara sin reescribir nada.
- Herramienta MCP equivalente: ninguna; no es un dato consultable, es documentación del binario.
- Vista de la TUI y tecla: ninguna.
- Código: internal/clispec/clispec.go (renderer puro del árbol cobra: comandos en orden alfabético, flags propios y heredados separados, obligatoriedad, predeterminados, ajuste a 80 celdas, cabecera fija), internal/clispec/clispec_test.go, internal/cli/docs.go (comando delgado), internal/cli/docs_test.go, internal/output/width.go (`Wrap`, expuesto para el renderer), docs/cli-spec.md (el documento, generado).
- Fuente: ninguna; describe el binario, no consulta datos.
- Esquema: ninguno nuevo; el rechazo de `--json` usa `schemas/error-envelope.schema.json`.
- Trampas conocidas: el documento no lista `help`, `completion` ni `-h/--help` —los añade el framework de comandos— y lo dice en su cabecera; no lleva versión ni fecha, para que el gate solo hable cuando cambian los comandos; el ancho es fijo (80 celdas) y no el de la terminal, porque la comprobación necesita una forma canónica del documento; añadir un comando sin regenerar pone el CI en rojo, que es justo el objetivo.
