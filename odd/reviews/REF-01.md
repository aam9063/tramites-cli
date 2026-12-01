# Informe de review: REF-01 (la carga del plazo en el sobre)

- **Revisor**: subagente de contexto limpio que construyó el binario desde un `git archive` y comparó
  **byte a byte** la salida vieja y la nueva, además de sondear el validador de esquemas
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/REF-01-json-payload`, más las correcciones de esta ronda

## El JSON responde a la pregunta

Todos los campos de §4.3 viajan, con sus nombres y en el nivel superior: `input` con sus cinco claves,
`rule`, `starts_on`, `deadline`, `skipped` con `date`/`reason`/`source`, `status`, más el marco
(`meta`, `sources`, `warnings`). Un solo valor en stdout, nada en stderr, salida 0. Fechas ISO.

Y lo que no debía moverse no se movió: el sobre de **error** es idéntico byte a byte al de `dev` en los
tres casos probados (sin calendario, horas, cantidad 0), con sus códigos 4/2/2 y sin versión.

## Hallazgos

### 1. El ejemplo de §4.3 seguía contradiciendo al binario — should-fix — corregido

El PR decía haber corregido el ejemplo, pero solo cambió `schema_version`. `rule` seguía diciendo «Ley
39/2015, art. 30.2 y 30.4» mientras el binario emite «art. 30.2 + art. 30.3», y `starts_on` decía 21 de
diciembre donde el binario da el 19 —el día siguiente a la notificación, aunque sea sábado, porque el
30.3 no espera al primer día hábil—.

**Corregido**: el ejemplo es ahora la salida real del caso, con una nota que explica por qué `starts_on`
cae en sábado y que los `reason` van abreviados.

### 2. El esquema declaraba un mínimo que el validador no comprobaba — should-fix — corregido

Este PR añadía `"minimum": 1` a `amount`, pero el validador casero no implementaba esa palabra clave y su
propio comentario se compromete a añadir una rama cuando aparezca una nueva. El revisor lo probó:
`input.amount: -5` **validaba**. Un documento que un validador draft-07 rechazaría pasaba la puerta del
proyecto.

**Corregido**: rama `minimum` que trabaja con `json.Number` —el validador los usa—, y caso nuevo en
`TestValidatorCatchesSchemaViolations`. Comprobado en rojo quitando la rama: falla nombrando el caso.

### 3. El comentario de `starts_on` decía lo contrario de lo que hace — nit — corregido

Decía «el día siguiente al disparador, cuando ese día es laborable» y el campo se emite **siempre**,
también en sábado. Ahora dice que es siempre el día siguiente y que, si no sirve, aparece además en
`skipped`.

### 4. Los fines de semana se atribuyen a la resolución del BOE — observación, anterior a este PR

Un día de fin de semana lleva como `source` la resolución del calendario, que no establece los fines de
semana: eso viene del art. 30.2. No es defecto de este PR —viene igual en la salida legible desde
CMD-01— y queda anotado para cuando se revise la procedencia de los motivos.

## Las tres decisiones declaradas, avaladas

- **Horas sin modelar**: el comando rechaza `--unit hours` en el uso, así que no hay forma de horas que
  modelar. Coherente.
- **Sin campo `scope` por día saltado**: §4.3 fija tres campos y no se inventa un cuarto.
- **`rule` con los artículos del motor**: es lo que el motor produce y documenta; el ejemplo se alineó a
  él, no al revés.

## Verificación ejecutada

```
$ ./bin/tramites.exe deadline --json --from 2026-12-18 --amount 10 --unit business_days --scope state
  → un valor, schema_version 2, deadline 2027-01-05, 8 días saltados
$ go test ./internal/output/ -run TestValidatorCatchesSchemaViolations   → ok (rojo sin la rama)
$ make check → verde, con la comprobación nueva que valida los bytes reales contra schemas/
```

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** La carga viaja completa y nada del contrato
anterior se movió; lo que fallaba era la coherencia entre el documento que se cita como especificación y
el binario que la implementa, y una garantía del esquema que nadie comprobaba.

### No verificado

El MCP, que heredará esta forma cuando exista. Y la forma de horas, que no existe hasta que el comando
pida la hora de notificación.
