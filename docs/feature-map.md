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
- Trampas conocidas: el tractor sería la lista de ámbitos: sin calendario para ese año o ámbito, el resultado es `calendar_missing` (código 4) con pista, nunca una fecha supuesta; los nombres de unidad del motor (`business_day`, `natural_day`, `month`, `year`, `hour`) se traducen en la frontera (internal/app) y llegan a la ayuda; `TerritoryName` (internal/app) da el nombre en español de cada token para el encabezado y la tabla — es vocabulario de presentación, el JSON y el motor conservan el token; dos calendarios que citan a la misma resolución llevan la citación una sola vez en el pie; la cláusula «hasta las 23:59 en presentación electrónica» del ejemplo de ARRANQUE §5.2 no se imprime: ninguna regla transcrita fija esa hora y imprimirla sería inventar una regla (caso L2 de `odd/tasks/CMD-01-deadline.md`); los plazos por horas necesitan la hora y el minuto del disparo (art. 30.1) y este comando lleva solo una fecha, así que `starts_at`/`deadline_at` no existen hoy: si la hora viaja algún día, será con zona, como dice ARRANQUE §6.1.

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

## tramites (comando raíz)

- Qué es (para el usuario): punto de entrada del binario: `tramites` imprime su ayuda; los comandos se registran en `internal/cli`.
- Subfuncionalidades: ayuda de la raíz (`tramites`, `tramites --help`) y el flag persistente `--json`; el árbol lleva ya los comandos `deadline` (CMD-01) y `calendar` (CMD-01b).
- Cómo se llega: `./bin/tramites` sin argumentos o `./bin/tramites --help` (cobra); `--json` en la raíz lo heredan todos los comandos.
- Herramienta MCP equivalente: ninguna todavía (llega con MCP-*).
- Vista de la TUI y tecla: ninguna todavía (llega con TUI-*; `tramites` sin argumentos solo imprime ayuda validada en esqueleto).
- Código: cmd/tramites/main.go (bucle de ejecución, escaneo de `--json`, salida por código), internal/cli/root.go (árbol de comandos), internal/model/envelope.go, internal/errs/errs.go, internal/output/envelope.go
- Fuente: ninguna (no consulta datos).
- Esquema: `schemas/envelope.schema.json`, `schemas/error-envelope.schema.json`; goldens en `testdata/render/`.
- Trampas conocidas: `--json` solo cambia la salida de los comandos y la del error, no la ayuda (que sale en texto y con código 0). Los mensajes de error del programa van en inglés y los `hint` también, salvo el ejemplo literal de `docs/ARRANQUE.md` §6.3, que se conserva tal cual. No hay código de salida 3.

## Contrato de salida (CORE-01, entrega del sobre)

- Qué es (para el usuario): toda salida del programa, con y sin `--json`, pasa por un único sobre con procedencia y avisos; los errores llevan tipo, mensaje, pista y código de salida.
- Subfuncionalidades: sobre de éxito (`schema_version`, `meta.data_as_of`, `meta.not_affiliated`, `sources[]`, `warnings[]` y, desde REF-01, la carga de cada comando integrada en el nivel superior del mismo objeto); sobre de error (`type`, `message`, `exit_code`, `hint`, sin versión); tabla tipo→código (1, 2, 4, 5, 6, 7, 130).
- Cómo se llega: cualquier comando con `--json`; el sobre de error sale con el código que fija la tabla.
- Herramienta MCP equivalente: el MCP devolverá el mismo sobre (MCP-*).
- Vista de la TUI y tecla: no aplica; la TUI lee de `internal/app` como todas.
- Código: internal/model/envelope.go, internal/errs/errs.go, internal/output/envelope.go
- Fuente: ninguna; es contrato, no dato.
- Esquema: `schemas/envelope.schema.json`, `schemas/error-envelope.schema.json`.
- Trampas conocidas: `schema_version` es numérico (`2` desde REF-01: la carga de `deadline` viaja en el sobre; los próximos comandos se fundirán en él igual); el aviso `interrupted` (código 130) no aparece con nombre en `docs/ARRANQUE.md` §6.3 y es el nombre adoptado; `warnings[]` son objetos, no cadenas; el sobre de **error** no lleva `schema_version`: mantiene su `type`/`message`/`exit_code`/`hint` intacto (ARRANQUE §6.3).
