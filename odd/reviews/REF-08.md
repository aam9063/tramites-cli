# Informe de review: REF-08 (PR A, el motor)

- **Revisores**: `gentle-ai-verify` (contexto limpio, solo lectura) y la **revisión nativa de RDD**,
  abierta por el agente como **ítem 3** (`internal/plazos` es paquete de riesgo alto, `AGENTS.md`
  §5.4, y el motor gana un estado nuevo en su contrato): linaje `review-0e70775307124f88`, tres
  lentes, otro modelo, aprobada y con la autoridad quemada.
- **Fecha**: 2026-12-02
- **Alcance**: `dev..` sobre `tm/REF-08-assume-no-holidays` — el motor (`compute.go`, `assume.go`),
  dos casos de referencia nuevos (`plz38`, `plz39`), sus tests y `docs/plazos.md` §3.6/§5. El flag,
  el esquema JSON, el MCP y los manuales son el **PR B** y no se revisan aquí.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | `internal/plazos/assume.go` (`assumedWarning`) | El aviso que lee una persona llevaba **dos citas en español** de documentos internos (`docs/plazos.md §3.6`, «nunca se inventa un festivo») dentro de un mensaje en inglés, contra `AGENTS.md` §6.4, y metía nuestra burocracia en la pantalla. | Aviso solo en inglés, sin referencias a documentos: «only Saturdays and Sundays were counted as non-working, and no declared holiday; no non-working-day calendar is transcribed for 2032 in calendar:interested_party». La justificación (P-09, §3.6) queda en el comentario del código. |
| minor · corregido | `testdata/plazos/plz38`, `plz39` | Las fichas esperaban **dos** avisos y el motor emite **uno**: el harness iguala por subcadena, así que pasaba, pero la ficha —que es la verdad del contrato— describía mal la estructura. | Un solo objeto con el literal completo del motor en cada ficha. |
| minor · corregido | `internal/plazos/assume_test.go` | No había test que combinara el flag con el par de calendarios del art. 30.6, ni que fijara la procedencia (`assume_no_holidays`) de los días saltados. | Test nuevo con dos calendarios que declaran un festivo dentro de la ventana: bajo el flag ningún salto es festivo, todos son fin de semana y todos dicen su procedencia; sin el flag el festivo sí se resta, que es lo que hace que lo anterior signifique algo. |
| minor · corregido | `internal/plazos/assume_test.go` | **R3-001 (nativa)**: la sonda de cobertura del lado del **órgano** no tenía test. | Test nuevo: con el calendario del órgano sin cubrir el año, el aviso nombra `calendar:body` y no el lado que sí está transcrito. |
| note · aceptado | `internal/plazos/assume.go` (`uncoveredYears`) | Interpretación (L3 de la ficha): con el flag no se toma **ningún veredicto** de los calendarios, pero después del cómputo se les pregunta **solo cobertura** para poder nombrar los años y ámbitos que faltan. El verificador la juzgó compatible con S4/S5 (sin ella el aviso no podría ser veraz) y dijo que la habría hecho igual. | Se documenta; si el propietario prefería cero consultas, se borra `uncoveredYears` y el aviso pierde precisión. |

## Lo verificado, con evidencia

- **Las fechas, a mano**: 17 días hábiles desde el 2031-12-11 saltando solo sábados y domingos dan
  el **2032-01-02** (viernes) con seis saltos en diciembre — calculado con Python `datetime`, no
  leído del motor. `plz39` da el 2031-03-10 (el festivo del 5 de marzo se cuenta bajo el flag).
- **Ningún caso previo se tocó** (`git diff testdata/`): los 38 casos siguen siendo el contrato.
- **Una sola ruta de veredicto**: todo el cómputo pasa por `dayOff`, que bajo el flag responde antes
  de tocar ningún calendario; el verificador revisó las rutas de horas, la reubicación del 31.2, la
  prórroga del 30.5, las extensiones y el par del 30.6.
- **Sin silencio**: sin flag sigue siendo `calendar_missing` con el día que no supo responder; con
  flag, `provisional` + aviso que nombra la cobertura que falta.
- **Pureza**: `internal/plazos` sigue sin `os`, `net/http` ni `time.Now` (`internal/arch` verde), sin
  dependencias nuevas.
- `make check` entero en `==> check: OK`, tres veces sobre este candidato.

## Veredicto

**Aprobado tras una ronda de corrección.** El fondo estaba bien desde el principio —una sola ruta de
veredicto, marcado entero, casos de referencia escritos antes del código y fechas comprobadas a
mano—; la ronda sacó el español del mensaje del programa, alineó las fichas con lo que el motor
emite de verdad y cerró los dos huecos de test que las revisiones señalaron. Sin blockers.

### No verificado

- El **flag de la CLI**, la página legible, el enum del esquema y el MCP: son el PR B, por diseño.
- El RED original no es observable de forma independiente (el caso y el código entraron en el mismo
  commit); estructuralmente el caso no compila contra el motor de `dev`.
- Ningún cómputo con datos reales descargados: los casos usan calendarios de prueba, como todos.

## PR B · el flag, el contrato y los papeles

- **Revisores**: `gentle-ai-verify` (contexto limpio) y la nativa de RDD, abierta otra vez como
  **ítem 3** por el contrato público (enum del estado, flag nuevo, entrada MCP): linaje
  `review-18691fe7c9d4a587`, tres lentes, aprobada y quemada.
- **Alcance**: `deadline --assume-no-holidays`, el rechazo en `calendar`, el enum y la validación del
  sobre, la paridad MCP, los goldens nuevos (13) y los documentos.

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | `internal/output/jsonschema_test.go` | El sobre **provisional** estaba fijado byte a byte pero **no validado contra el esquema**: revertir el enum dejaba toda la suite en verde con el contrato mintiendo. | El golden nuevo entra en `TestGoldenValidatesAgainstSchemas`, al lado del de `computed`. Probado rompiéndolo: quitar `provisional` del enum hace fallar el test con «not in enum … got provisional». |
| minor · corregido | `docs/plazos.md:197` | Seguía ofreciendo «`status: assumed` si aún se emite un resultado a falta de año o ámbito», una rama que no existe y que confunde `assumed` (hora 00:00 del registro) con esta salida. | Nombra `calendar_missing` y, con el flag, `provisional` con su aviso. |
| minor · corregido | `internal/plazos/doc.go:7` | La misma afirmación obsoleta en el doc del paquete de riesgo alto. | Reescrita nombrando `AssumeNoHolidays` y `provisional`. |
| minor · corregido | `internal/cli/calendar.go` | La pista del rechazo citaba `docs/plazos.md §3.6`, una ruta del repositorio, a una persona que usa la CLI. | La pista manda al comando que sí acepta el flag, sin rutas internas. |
| note · descartado | `internal/app/deadline.go:696` | **R3-scope-mutation (nativa)**: «mutación de una copia en un `range`, puede no persistir». Revisado: `skippedRow` **construye y devuelve** un valor (`row.Scope = …` sobre la variable local, que se retorna) y los dos `range` que lo rodean solo leen (`payloadDays` arma una lista nueva). No hay mutación de copia que se pierda. | Se descarta con la evidencia; no se toca. |
| note · aceptado | `internal/app/deadline.go` | Con el flag, `sources[]` viaja **vacío** y `meta.data_as_of` **ausente**: ninguna fuente contribuyó veredicto, y estampar la fecha de una instantánea que no se consultó sería mentir. `meta.not_affiliated` sigue ahí. El verificador lo juzgó honesto y dentro del esquema publicado. | Se documenta aquí y en el esquema. |

- **Lo verificado**: sin el flag, la salida es **byte a byte** la de `dev` (comparada contra un binario
  de línea base; los 13 goldens nuevos no modifican ninguno existente); con el flag, `provisional` en
  la línea del vencimiento y el aviso **verbatim**; `calendar --assume-no-holidays` sale 2 con
  mensaje y pista; el sobre valida; `calcular_plazo` responde **idéntico** a `deadline --json` (misma
  salida byte a byte en una sesión stdio real); `docs/cli-spec.md` regenerado y comprobado por su
  gate; `make check` en `==> check: OK`.
- **Veredicto**: **aprobado** tras la ronda. Las dos revisiones dan por buena la semántica —que el
  motor no consultó nada y que el papel lo dice en texto, JSON y MCP— y la única corrección de fondo
  era la guarda del esquema, que ahora muerde.
- **No verificado**: el aspecto y el tacto en una terminal real con colores de la página provisional
  (los goldens cubren anchos, color y ASCII); `make live` no aplica; `staticcheck`/`govulncheck` solo
  en CI (el verificador los reportó como no instalados en su copia).
