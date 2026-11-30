# Informe de verificación: PLZ-01 · entrega C

- **Verificador**: subagente independiente que extrajo el commit con `git archive` a un directorio
  temporal y recalculó los diez casos con su propio script
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/PLZ-01-C`, entrega C (horas, presentación electrónica, acto
  presunto)

## Diez de diez, y ocho ataques más

Recalculó cada caso desde su entrada: **coinciden los diez**. Y probó ocho escenarios que ningún caso
cubre, buscando el off-by-one que siempre esconde la aritmética de horas:

| Escenario | Su cálculo | Motor |
|---|---|---|
| 23:30 + 2 h | 01:30 del día siguiente | ✅ |
| 23:30 viernes + 2 h | salta sábado y domingo → lunes 01:30 | ✅ |
| 00:00 + 1 h | 01:00 | ✅ |
| 24 h desde viernes 09:00 | lunes 09:00 con los saltos | ✅ |
| 24 h con el día siguiente festivo | viernes 09:00 | ✅ |
| 22:00 + 2 h con el día siguiente inhábil | 00:00 del inhábil (frontera, plz26) | ✅ |

**Ningún off-by-one.** El caso de la frontera solo emite el 00:00 del día siguiente cuando el cómputo
agota exactamente un día hábil, y un día inhábil siempre se salta con motivo y fuente antes.

## Hallazgos

### 1. El motor llamaba «inhábil» a un día hábil — should-fix — corregido

`computeFiling` rechazaba un plazo de horas presentado electrónicamente **siempre**, y el aviso
afirmaba que la presentación «cayó en día inhábil» **sin preguntar al calendario**. Con una
presentación en viernes, el usuario leía una explicación falsa.

**Corrección**: se consulta el calendario y el rechazo dice en qué mundo está. Sigue negándose a
calcular en los dos —§3.2 solo fija el caso inhábil— pero ya no miente. Añadido
`TestHoursFilingRefusalTellsTheTruth`, comprobado en rojo revirtiendo la corrección.

Y queda como **pregunta abierta para el propietario** en `docs/plazos.md` §3.2: un plazo de horas
presentado en **día hábil** no tiene regla, y hoy se rechaza. Si debe contar desde el instante de la
presentación, es una línea y una ficha.

### 2. El arnés no comprobaba el texto legal de los rechazos — nit — corregido

Para un resultado de rechazo solo se exigía «hay algún aviso». Un cambio que rebajara la cita del
límite de 24 horas habría pasado en verde.

**Corrección**: ahora se exige que el texto legal **entrecomillado** del caso sobreviva en el aviso. No
se compara la frase que lo envuelve, porque el mensaje del programa va en inglés y la cita del
artículo no se traduce: es exactamente la distinción que el proyecto hace.

### 3. La verificación en el binario no es posible todavía — observación, no defecto

`internal/app` y `internal/cli` siguen siendo `doc.go`. Ni `--unit hour` ni la presentación
electrónica existen como superficie. Es lo que dice el plan de entregas; se podrá verificar como un
usuario cuando llegue CMD-01.

## Lo que confirma

- **Ningún caso tocado**: `git diff origin/dev...HEAD -- testdata/` vacío, y los diez ejecutados, no
  saltados.
- Los tres rechazos se niegan a sí mismos: `pending_human_decision`, `input_rejected` y `no_deadline`,
  cada uno con su artículo, y **no se puede hacer que 25 horas emitan una fecha**.
- Un calendario que no responde produce `calendar_missing` también para plazos de horas.
- Pureza y determinismo: sin `os`, sin `net/http`, sin `time.Now`; `internal/arch` en verde.

## Veredicto

**APROBADO en la primera ronda, con dos correcciones aplicadas.** Diez de diez casos y ocho escenarios
inventados coinciden con un cálculo independiente, y el único defecto real era un mensaje que afirmaba
un hecho que nadie había comprobado.

### No verificado

La entrega D (cuatro casos de ampliaciones) y la superficie de CLI, que llega con CMD-01.
