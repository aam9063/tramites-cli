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
