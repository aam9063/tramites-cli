# Informe de review: SPIKE-03b (tanda 1 de calendarios autonómicos)

- **Revisor**: subagente de contexto limpio que **descargó las cinco resoluciones** y comparó día a día,
  y que probó la puerta duplicando un día en una copia de pruebas
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/SPIKE-03-ccaa-1`, más las correcciones de esta ronda

## Las cinco transcripciones coinciden con su resolución

| Comunidad | Días en el fichero | Días en la resolución | ¿Coinciden? |
|---|---|---|---|
| Andalucía (BOJA 187) | 12 | 12 | ✅ exacto |
| Aragón (BOA 135) | 12 | 12 | ✅ exacto |
| Asturias (BOPA 228) | 12 | 12 | ✅ exacto |
| Canarias (BOC 88) | 11 | 11 + 7 insulares excluidos por ámbito | ✅ exacto |
| Cantabria (BOC 238) | 12 | 12 | ✅ exacto |

Sin sobrantes ni faltantes, identificadores y fechas de publicación comprobados contra la fuente.

## La duda del PR sobre Canarias se resuelve a favor del fichero

El decreto canario dice, literalmente, que el descanso del lunes 7 de diciembre se sustituye por el 30
de mayo, Día de Canarias. Los 11 días son correctos. El fichero lo presentaba como «no incluido por la
Comunidad» cuando es una sustitución explícita: **redacción mejorada**, mismo resultado.

## Hallazgos

### 1. Aflojar la regla del fin de semana era correcto — verificado

El revisor no se fio de mi justificación: comprobó que la regla antigua habría rechazado **cuatro de
los cinco ficheros** de este mismo PR (el 15 de agosto de 2026 es sábado y varias resoluciones lo
declaran). Un validador que rechaza datos oficiales transcritos es un defecto, no un antivirus. Y la
brecha que deja es estrecha: la única clase de error que antes se atrapaba y ahora no es «día en fin de
semana», porque un festivo inventado entre semana ya se escapaba antes.

### 2. Nada garantizaba que una comunidad no olvidara un festivo nacional — should-fix — corregido

Un calendario regional **no tiene respaldo** en el estatal: si un fichero autonómico se olvida del 25
de diciembre, el motor lo cuenta como hábil para ese ámbito y el CI sigue verde.

**Corregido** con `TestRegionalCalendarsKeepTheNationalWorkingDays`: cada calendario regional debe
declarar todos los festivos nacionales que caen en día laborable. Los que caen en fin de semana quedan
fuera a propósito, porque cada comunidad los traslada o sustituye y eso se declara día a día.

Probado en rojo quitando el 25 de diciembre de Asturias: falla nombrando el día y el ámbito.

### 3. El motivo de una fiesta en sábado se perdía — nit — corregido

La consulta miraba primero la regla semanal, así que el 28 de febrero de 2026 salía como «weekend» y no
como «Día de Andalucía» con su resolución. Ahora **el día declarado manda**: un ciudadano merece el
nombre de su fiesta, no la etiqueta del calendario.

### 4. Comentario obsoleto en `Validate` — nit — corregido

Seguía enumerando la regla del fin de semana que se había eliminado dos párrafos más abajo.

### 5. La página de Cantabria era la 48359, no la 48360 — nit — corregido

48360 es donde empiezan las fiestas locales.

### 6. Las condiciones de reutilización de los cuatro boletines no están en `docs/legal.md` — pendiente del propietario

`docs/legal.md` cubre BOE, datos.gob.es y el PAe. Los boletines autonómicos, no. Y `AGENTS.md` dice
parar cuando el documento legal no da el «go» para una fuente que se toca.

**En curso**: se están recogiendo las citas literales de los avisos legales de BOJA, BOA, BOPA y BOC
para añadirlas a `docs/legal.md` y que el propietario las firme. **Este PR no se mergea hasta que esa
sección exista**; los datos son correctos, pero la puerta legal es la puerta legal.

## Honestidad de lo declarado

Las tres advertencias del PR —Cantabria sale de la resolución de fiestas laborales y no de una de
plazos, Canarias tiene 11 días, las fiestas insulares quedan fuera— son exactas, y el revisor verificó
que no hay nada más escondido.

## Veredicto

**APROBADO en los datos, pendiente de la puerta legal.** Las cinco transcripciones son fieles, la
puerta del calendario falla de verdad ante datos rotos, y el aflojamiento estaba justificado y ahora
está mejor guardado que antes con el cruce de festivos nacionales.

### No verificado

La exactitud día a día contra la resolución es lo que hizo el revisor; la revisión humana enlace a
enlace que pide el arranque sigue pendiente. Las 14 comunidades restantes y los 2027 autonómicos, fuera
de alcance.
