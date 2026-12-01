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
| REF-03 | Review de CMD-02a (PR #30) | El par base + sello **no es atómico** entre la importación y la escritura del sello: un `kill -9` o un disco lleno en esa ventana deja la base nueva con el sello viejo, y `data status` informa de una fecha anterior a los datos hasta el día siguiente o hasta `--force`. No hay pérdida y se cura solo, pero el comentario del código promete más de lo que garantiza para una muerte abrupta. Arreglo posible: llevar el sello dentro de la transacción del store. | Toca el contrato entre `internal/app` y `internal/store`; merece su propia ronda y su propio review, y no bloquea nada hoy. |
| REF-04 | Observación de AGENT-01a (`./bin/tramites.exe --help`) | Las descripciones largas (`Long`) de `deadline`, `calendar`, `data` y `data update` están en inglés, mientras que sus flags están en español y `AGENTS.md` §6.4 dice «Salida legible: español». El documento generado `docs/cli-spec.md` las fotografiará tal cual, así que unificarlas después obliga a regenerarlo en el mismo PR. | Es texto ya entregado, con sus goldens de ayuda y sus tests: arreglarlo junto al generador mezcla dos revisiones. El propietario eligió documentar tal cual (decisión L2 de `odd/tasks/AGENT-01a-cli-spec.md`). |

## Cerrados

- **REF-02** — cerrado en `tm/REF-02-calendar-missing`: el motor entrega `Result.Unanswered` con los días que el calendario no supo contestar, y `deadline` compone el mensaje con el año, los ámbitos que faltan y el día, igual que hacía `calendar`. Informe en `odd/reviews/REF-02.md`.
- **REF-05** — hallazgo del review de REF-02, preexistente: `docs/ARRANQUE.md` §6.3 muestra un mensaje de error en español y una pista con `--assume-national-only`, y el binario sirve el mensaje en inglés y no tiene ese flag. Es deriva documental del contrato, no del código. Cierra con su PR propio, regenerando el ejemplo a partir de la salida real.
- **REF-03** — cerrado en `tm/REF-03-stamp-atomic`: el sello es la fila única de la tabla `snapshot` (esquema v2) y se escribe en la misma transacción que la importación (`store.Writable.PutSnapshot`, `source.WithStamp`), así que no hay ventana entre datos y sello; `snapshot-dir3.json` deja de escribirse y el de una instalación anterior se lee una vez y se retira. El `fsync` ausente del antiguo fichero deja de importar porque el fichero deja de existir. Informe en `odd/reviews/REF-03.md`.
- **REF-06** — hallazgo del review nativo de REF-03 (R1-001 / R4-001): la retirada del `snapshot-dir3.json` heredado es best-effort y su fallo se calla. No miente —el sello ya vive en la base— pero un disco lleno o un permiso raro desaparecen sin rastro. Cierra con un aviso `snapshot_sidecar_left` en el resultado de `data update` y su test.
