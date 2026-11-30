# Backlog de refactores

Trabajo identificado que **no** entra en la tarea que lo descubrió. `docs/ARRANQUE.md` §10.3/§10.5
manda aquí lo que aparece en una revisión y no es corrección de un blocker: una tarea, un PR, y se
discute en su momento en vez de colarse en la ronda de corrección de otra.

| ID | Origen | Qué | Por qué no se hizo en su momento |
|---|---|---|---|
| REF-01 | Review de CMD-01 (PR #25) | La carga del plazo (`rule`, `starts_on`, `skipped[]`, `deadline`, `status`) tiene que viajar en el sobre `--json`, y el esquema de `schemas/envelope.schema.json` tiene que admitirla. Hoy `--json` responde «cuándo vence» con `schema_version`, `meta`, `sources` y `warnings` y nada más: la información está en la salida legible y dentro de `internal/app`, pero no en el contrato de agente, y el MCP heredará el mismo hueco. Es además lo que cierra el punto 3 del review de CORE-01 (§4.3 frente a §6.1). | Es un **cambio de contrato** y `P-10` manda los cambios de contrato en PR aparte: no se cuela en el PR del comando. |
| REF-02 | Review de CMD-01 (PR #25) | `calendar_missing` dice el día que no puede resolver, pero no el **ámbito ni el año** que faltan. §6.3 los nombra («para 2028 en region:CV») y quien tenga que transcribir el calendario agradecería saberlo. Necesita advertencias más ricas del motor, que es paquete de riesgo alto, así que va en su propia tarea. | Toca `internal/plazos`, que es de riesgo alto; mezclarlo con el comando impide revisar las dos cosas por separado. |

## Cómo se usa

- Un hallazgo de revisión que **no** es blocker de la tarea actual: se anota aquí con su `REF-<n>`,
  se referencia en el informe y se sigue adelante.
- Se cierra con su propio PR, con tests, cuando el usuario lo priorice.
