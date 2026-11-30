# Review gate — SPIKE-04 · ronda T6 (resoluciones a las fichas)

- **PR**: `tm/SPIKE-04-fichas` → `dev`, commit `0f66d46` más las correcciones de esta ronda
- **Alcance**: aplicar a `testdata/plazos/` las ocho resoluciones que el propietario escribió en
  `docs/plazos.md` §3, tal como su §7 las enumera
- **Revisor**: subagente de contexto limpio, solo lectura, con recálculo independiente de todas las
  fechas en el calendario de 2031
- **Fecha**: 2026-11-30
- **Rondas**: 1

## Lo que aguantó

**Todas las fechas de los seis casos son correctas**, recalculadas de cero:

| Caso | Lo que dice | Recalculado |
|---|---|---|
| plz29 original | 10 hábiles desde el 03-03 → **17/03 lunes** | idéntico |
| plz29 ampliación | mitad de 10 = 5 exactos, desde el 18 → **24/03 lunes** | idéntico |
| plz30 | 1 mes anclado al día de la notificación → **03/04 jueves** | idéntico |
| plz33 original | 5 hábiles → **10/03 lunes** | idéntico |
| plz33 ampliación | mitad de 5 = 2,5 → 2 días → **12/03 miércoles** | idéntico |
| plz32 | vencimiento original = día de la petición → **17/03 lunes** | idéntico |

También aguantó lo que más me importaba: **las resoluciones del propietario no se reescribieron**. El
diff de `docs/plazos.md` tiene cuatro hunks, todos de índice o de coherencia (§2.9, «efecto en las
fichas», tabla de §5, §7 punto 4); §3.2 a §3.8 están byte a byte iguales.

Y los 27 casos no tocados siguen intactos; los 33 conservan `pending_human_review` sin validar.

## Hallazgos

### 1. plz32 disparaba el error por una puerta que §3 no abre — should-fix — corregido

El caso tenía la **petición** en el día del vencimiento y **ninguna fecha de concesión**. Pero
§3.1 punto 1 dice que la ampliación es una entrada explícita con fecha de concesión y que «sin ella el
cálculo es el del plazo original»; y el punto 3 ancla el error en que «la **fecha de concesión** es
igual o posterior al vencimiento». Leído al pie de la letra, esa ficha tenía que devolver el
vencimiento original —17/03—, no el error.

**Corrección**: petición y concesión pasan al **martes 2031-03-18**, ambas posteriores al vencimiento
del lunes 17. Así se cumplen a la vez las dos redacciones del propietario, que no dicen lo mismo: el
punto 3 ancla en la concesión y la viñeta de §3.1 describe el caso como ampliación «pedida después
del vencimiento». El caso no elige entre ellas: las satisface ambas.

**Lo que queda declarado y sin cubrir**, en las notas de la ficha: petición anterior al vencimiento
con concesión posterior. Ahí el error lo dispararía solo la fecha de concesión, y merece ficha aparte
si el propietario la quiere. No la he creado yo.

### 2. plz32 se describía de dos maneras distintas — nit — corregido

La fila de §5 decía «pedida en el día del vencimiento» mientras §3.1 decía «pedida después». Ahora
las dos dicen «pedida y concedida después del vencimiento».

### 3. El aviso de plz30 no era literal — nit — corregido

Decía «Una solicitud…» con mayúscula; §3.1 punto 4 lo fija en minúscula. Ahora es la cadena exacta,
sin punto final añadido.

### 4. La familia de cinco fichas no era uniforme — nit — corregido

`plz29` llevaba `external_rule_warning` y las otras cuatro, que declaran la misma dependencia externa
(arts. 122.1, 124.1, 32.1, 32.3), no. Ahora las cinco lo llevan, con el texto adaptado a si la
dependencia es la ampliación (art. 32) o el plazo del recurso (arts. 122 y 124).

### 5. plz33 atribuía al punto 1 algo que el punto 1 no dice — nit — corregido

Decía que el «inicio explícito de la ampliación» venía del punto 1 de §3.1. El punto 1 exige la
entrada explícita con fecha de concesión; **no** fija desde qué día corren los días concedidos. Ahora
el razonamiento separa las dos cosas y marca la segunda como la interpretación compartida con PLZ-29.

### Sin hallazgo, comprobado

- plz17 es ya un rechazo: sin pregunta ni opciones, con los textos literales del 31.2.b y el 30.1,
  ambos verificados palabra por palabra contra §1, y con el motivo exacto de §3.2.
- plz31 devuelve `no_deadline` y presenta los arts. 122.1/124.1 como cita, nunca como transcripción.
- Las citas de preceptos externos a los arts. 30 y 31 se identifican como tales en las cinco fichas.
- Barrido de artefactos: cero tokens en inglés, portugués o francés, cero restos de plantilla, cero
  escapes `\uXXXX` en los 33 ficheros.

## Huecos que §3 no cierra y que las fichas no rellenan

Quedan escritos, no resueltos:

1. **Desde qué día corren los días concedidos.** Las fichas usan «el día siguiente al vencimiento
   original», marcado como interpretación. Afecta a plz29 y plz33.
2. **Petición que excede el tope.** El máximo está fijado; si se recorta o se rechaza, no.
3. **Tope en plazos de meses o años.** §3.1 los manda a `pending_human_decision`, así que hoy no es
   computable una ampliación sobre un plazo de recurso de un mes.
4. **Forma de la entrada en acto presunto.** Se usó el patrón de plz15.

Ninguno lo decidió esta ronda: los cuatro son del propietario.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El recálculo independiente confirmó todas
las fechas, las resoluciones quedaron intactas y las tres fichas nuevas hacen lo que su §3 manda; lo
único que no se sostenía era el disparador de plz32, que ahora cumple las dos frases del propietario
en vez de elegir una. Los cuatro huecos siguen abiertos y escritos, que es donde tienen que estar.
