# Review gate — SPIKE-04

- **PR**: #5, `tm/SPIKE-04-plazos` → `dev`
- **Alcance revisado**: commits `6204f40` (documento de tarea), `a3d4730` (trabajo), `579f983` y
  `2739e73` (ronda de corrección y anotación del arranque), más el commit de arreglos de esta ronda
- **Revisor**: subagente de contexto limpio, solo lectura, con una petición propia al BOE y
  comparación programática (difflib a nivel de palabra y puntuación, y recálculo de 14 casos con
  Python `date`)
- **Fecha**: 2026-11-30
- **Rondas**: 1

## Lo primero: la transcripción aguantó, y era lo que había que romper

Comparación literal contra el texto consolidado del BOE:

| Bloque | Resultado |
|---|---|
| art. 30.1–30.8 | **ratio 1.0000**, 500 palabras frente a 500, puntuación incluida |
| art. 31.1–31.3 | **ratio 1.0000**, 351 frente a 351 |

Ninguna palabra añadida, quitada ni alterada. El documento que gobierna todo el cálculo de plazos no
tiene una sola licencia poética.

## Hallazgos

### 1. PLZ-09 calculaba un mes de más — **blocker** — corregido

El caso más importante de la ronda. Notificación del **31/12/2030 más dos meses**. El fichero decía
que vencía el **31/03/2031** con el razonamiento «el plazo concluye el día 31 en el segundo mes
siguiente: marzo de 2031». Contaba los meses mal: el segundo mes siguiente a diciembre es febrero.

Bajo el anclaje que el propio §2.4 fija —día del mes de la notificación, y si no existe, último día
del mes— el vencimiento es el **28/02/2031, viernes**, hábil, sin prórroga del 30.5.

No era un detalle de estilo: PLZ-01 se iba a escribir contra ese caso y habría calculado un mes de
más. Alguien habría presentado fuera de plazo con la herramienta diciéndole que iba bien.

Se corrigió quitando también toda huella de la lectura vieja: `grep 2031-03-31` sobre el fichero
devuelve vacío.

### 2. El barrido de artefactos que el worker dijo haber hecho no estaba hecho — should-fix — corregido

Quedaban tokens de máquina en la prosa, algunos en campos que el usuario llega a leer:
`neighborhoods`, `un fork`, `correer`, `se marcar`, «expréselo el plazo en dias» (mensaje de rechazo),
`Crucete`, `annabs`-style en PLZ-02/16/17/20/24/28 y `inhabilities`. Corregidos uno a uno y verificados
con un grep que ahora solo devuelve `pending_human_decision`, que es un token de máquina legítimo.

### 3. Acentos y `anno`/`ano` — should-fix — corregido

La prosa de los casos estaba acentuada a medias y mezclaba `anno`, `ano` y `año`. `title_es` es lo
primero que lee la persona que revisa los casos. Normalizado: `año`, `día`, `hábil`, `presentación`,
`cómputo`, etc. Verificado que solo cambia la prosa: `id`, `sources`, `expected` y `review` son
idénticos byte a byte al commit anterior en las 30 fichas, salvo el vencimiento de PLZ-09.

### 4. La regla de recursos sin respaldo seguía viva en el arranque — should-fix — anotada, no decidida

`docs/ARRANQUE.md` §2.3 afirma que «los plazos de recurso en general no se amplían». El revisor leyó
el artículo 32 completo en la misma página del BOE: 32.1 (ampliación hasta la mitad, salvo precepto en
contrario), 32.2 (misiones diplomáticas), 32.3 (antes del vencimiento, no ampliable a vencido, la
denegación no recurrible), 32.4/32.5 (incidencias técnicas). **Ninguna exclusión para plazos de
recurso.**

La regla es del propietario y no la borro yo: queda **anotada** en §2.3 con la advertencia y la
referencia a `docs/plazos.md` §3.1, y PLZ-30 devuelve `pending_human_decision`. Decisión pendiente: o
se aporta la norma que la sostiene, o se retira la regla.

### Hallazgo propio, que el revisor no vio

**El artículo 30.4 se contradice a sí mismo.** La frase principal ancla en «el mismo día en que se
produjo la notificación»; el relleno habla de «día equivalente a aquel en que **comienza el cómputo**»,
que es el día siguiente. Para el mismo caso, una lectura da 28/02/2031 y la otra 01/03/2031 —que, al
ser sábado, el 30.5 prorroga al 03/03/2031. Queda como **§3.8**, con la lectura adoptada marcada como
interpretación y la otra descrita. Esto no lo decidimos hoy: lo decidís vos.

### 5. Una coma añadida a un literal — nit — corregido

El documento citaba «Última actualización**,** publicada el 06/11/2024»; la página no lleva coma.

### 6. PLZ-06 tenía dos días de la semana mal en la prosa — corregido fuera de la lista

Decía «miércoles 2030-12-24» y «jueves 2030-12-25»; son martes y miércoles. El worker lo detectó al
recalcular, corrigió solo las palabras y **no tocó los valores esperados**, que eran correctos. Lo
declaró en vez de esconderlo, que es lo que se le pedía.

### 7. Variaciones de forma en el JSON — nit — aceptado

Cinco fichas no llevan `notes` y PLZ-29 añade `external_rule_warning`. Las claves están en inglés,
`review.status` es `pending_human_review` con `validated: false` y `reviewed_by: null` en **las 30**, y
nada se ha validado. La variación no rompe nada; se deja como está y se resolverá si el esquema se
formaliza en CORE-01.

## Verificación ejecutada en esta ronda

```
$ python: 30/30 ficheros parsean; review.status correcto en 30/30
$ plz09 → deadline 2031-02-28, weekday Friday; sin rastro de 2031-03-31
$ grep -rni "anno|neighborhoods|correer|crucete|inhabilities|saturals|samedi" → 0 resultados
$ git show HEAD:testdata/plazos/plz01… vs working: id, sources, expected y review idénticos
$ git diff HEAD -- plz01… → solo líneas de prosa (title_es, note, reasoning)
```

Los días de la semana de los casos se comprobaron con `date -d` y con Python, nunca de memoria.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** La transcripción era perfecta y 29 de 30
casos aguantaron el recálculo independiente; el que falló fallaba de un mes entero, en silencio y sin
marca de interpretación, que es exactamente el fallo que este proyecto no puede permitirse. Con PLZ-09
corregido, la prosa limpia y las dos preguntas abiertas escritas en vez de resueltas a escondidas, el
contrato entre la ley y el motor queda listo para que lo firme el propietario.
