# REF-08 · `--assume-no-holidays`: la única salida de emergencia, y marcada

Rama `tm/REF-08-assume-no-holidays`, contra `dev`. Cierra la deriva de REF-08 con la decisión del
propietario: **una** salida de emergencia, **un** nombre, **un** estado, y siempre visible.

Se entrega en **dos PRs**: el motor primero (PR A), y el flag, el contrato y la documentación después
(PR B). El estado nuevo es un cambio de contrato (`docs/ARRANQUE.md` P-10) y merece su propio review.

## Specs

- **S1** — `docs/plazos.md` §3.6, literal, es la promesa que se cumple: «Hay una salida explícita, no
  silenciosa: con `--assume-no-holidays` calcula solo con sábados y domingos y marca el resultado
  `provisional`, con aviso visible en texto, JSON y MCP. Nunca se inventa un festivo (P-09).»
- **S2** — **Un solo nombre**: `--assume-no-holidays`. Se retira `--assume-national-only` de
  `docs/ARRANQUE.md` P-08, que nunca existió y cuyo nombre además mentía (no es «nacional», es «sin
  festivos»).
- **S3** — **Un solo estado**: `provisional`. `assumed` sigue significando lo suyo —la hora 00:00 de
  un registro abierto 24 h, art. 31.2— y no se reutiliza para esto: dos cosas distintas, dos nombres.
- **S4** — **Semántica sin mezclas**: con el flag, el cómputo entero cuenta **sábados y domingos y
  ningún festivo declarado**, tenga o no calendario transcrito el año o el ámbito. No hay cómputo a
  medias —mitad oficial, mitad supuesto—: el resultado se marca entero y el aviso dice qué cobertura
  falta.
- **S5** — **Nunca en silencio**: sin el flag, falta de calendario = `calendar_missing` (código 4),
  como hoy. Con el flag, el resultado lleva `status: provisional` y un aviso que nombra los años y
  ámbitos sin calendario y dice que se ha contado solo con fines de semana. En texto, en `--json` y
  por MCP, igual.
- **S6** — **Sin asesoramiento y sin invención**: el aviso no dice «puedes presentar», y el motor no
  añade ningún día inhábil que no venga de la fuente: solo deja de restar los que no conoce.
- **S7** — `internal/plazos` sigue siendo puro (sin `net/http`, sin `os`, sin `time.Now`) y sus casos
  de `testdata/plazos/` siguen siendo la verdad: **el caso nuevo se escribe antes del código y no se
  toca ninguno existente**.

## PR A · el motor

- **T1** — `plazos.Status` gana `StatusProvisional` (`"provisional"`) con su comentario; nada más
  cambia de significado.
- **T2** — `plazos.Input` gana `AssumeNoHolidays bool`. Con `true`, la resolución de calendarios no
  consulta los transcritos: el cómputo avanza solo con sábados y domingos, y `Result` sale con
  `Status: StatusProvisional` y un aviso `calendar_assumed` que nombra los años y ámbitos que
  faltaban (los mismos tokens que ya usa `calendar_missing`).
- **T3** — Caso de referencia nuevo en `testdata/plazos/` (`plz38` o el número libre siguiente), con
  el mismo ejemplo de §3.6: un plazo que cruza un año sin calendario, contado con el flag, con sus
  días saltados (sábados y domingos, ninguno festivo) y su `status: provisional`. Se calcula a mano
  con `date`/Python y se anota en `docs/plazos.md` §3.6.
- **T4** — Tests de `internal/plazos`: el caso nuevo en verde, `calendar_missing` intacto sin el flag,
  y el flag **no** cambia un cómputo que ya tenía calendario salvo en lo que S4 manda (contar sin
  festivos), con su caso.

## PR B · el flag, el contrato y los papeles

- **T5** — `deadline --assume-no-holidays` (ayuda en inglés, como el resto de flags) y la página
  legible diciendo `provisional` en la línea del vencimiento, con el aviso completo debajo.
- **T6** — Contrato: `schemas/envelope.schema.json` (el enum del estado y el aviso) y paridad de
  bytes con `--json`; la herramienta MCP `calcular_plazo` gana el booleano y responde lo mismo.
- **T7** — Documentación: P-08 reescrito con el nombre real, §3.6 apuntando al caso de referencia,
  `AGENTS.md` §5.1/§9 sin la mención a `assumed` para esto, `docs/cli-spec.md` regenerado y
  `docs/feature-map.md` al día.

## Restricciones

- El flag **no** se admite en `calendar`: esa vista lista días inhábiles transcritos y con el flag no
  habría nada oficial que listar. `calendar --assume-no-holidays` es `usage`, y se dice en la ayuda y
  en P-08.
- Sin red en ningún test. Sin dependencias nuevas.
- Los goldens de la salida legible se regeneran por el mecanismo del repo, nunca a mano.

## Log

- **L1** (propietario, decisión de derecho): «B · Implementar una sola salida, `--assume-no-holidays`
  → `provisional`». Sustituye a las dos promesas contradictorias (P-08 con
  `--assume-national-only`/`assumed`, §3.6 con `--assume-no-holidays`/`provisional`).
- **L2** (estado). `dev` @ `3fd7558`. Hoy: el binario no tiene ninguno de los dos flags; el motor solo
  emite `assumed` para la hora 00:00 del registro abierto 24 h (art. 31.2), y `calendar_missing`
  siempre que falta cobertura.
- **L3** (implementación, PR A T2 — decisión de motor). "Sin consultar los calendarios" es sobre el
  cómputo: la cuenta no toma ningún veredicto de los calendarios inyectados (S4). Para que el aviso
  nombre con verdad «los años y ámbitos sin calendario» (S5), después de un resultado provisional el
  motor pregunta cobertura —solo cobertura, veredictos descartados— por cada año del tramo recorrido
  y cada ámbito inyectado, y nombra lo descubierto con el vocabulario de `calendar_missing` (`Unanswered`
  queda vacío: la cuenta nunca se quedó sin respuesta). No implementar la sonda obligaría al aviso a mentir
  (listaría años con calendario como «sin calendario»), que es lo que S5 prohíbe. Caso plz38 y el caso con
  calendario completo de T4 fijan ambas conductas.
