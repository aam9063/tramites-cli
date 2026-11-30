# Informe de review: OPS-02

- **Revisor**: revisión del propio orquestador, con simulación del paso y validación del YAML
- **Fecha**: 2026-11-30
- **Alcance revisado**: el job `calendar-reminder` de `.github/workflows/ci.yml`

## Contexto

OPS-02 pedía tres cosas: la puerta de review en el CI, el mapa de funcionalidades inicial y el
recordatorio anual de calendarios. Las dos primeras llegaron con OPS-01 (la puerta la ejerce
`scripts/require_review.sh` desde el job `review-report`, y `docs/feature-map.md` existe desde el
esqueleto). Lo que faltaba era el recordatorio.

## Qué se añadió

- Disparador `schedule` con `cron: '0 8 1 11 *'` —1 de noviembre, 08:00 UTC— y `workflow_dispatch`
  para poder probarlo a mano.
- Job `calendar-reminder` que **solo abre una issue**. No descarga, no transcribe y no deduce nada del
  año anterior: un calendario lo transcribe una persona desde la resolución oficial, y si un año no
  está publicado, para la CLI no existe.
- Lee los años realmente transcritos de `data/calendarios/` y calcula el siguiente. Hoy son 2026 y
  2027, así que el primer recordatorio real será para 2028.
- No duplica la issue: si ya existe una con ese título, termina sin hacer nada.
- `permissions: issues: write` y `contents: read`, nada más.

Y el job `check` pasa a no ejecutarse en el disparador programado: la matriz de tres sistemas no tiene
nada que decir en un tick de cron, y gastaría minutos de CI para nada.

## Verificación

```
$ python -c "import yaml; yaml.safe_load(open('.github/workflows/ci.yml'))"  → ok
$ jobs y disparadores                                        → check, review-report, calendar-reminder
                                                               push, pull_request, schedule, workflow_dispatch
$ simulación del paso de los años                            → transcritos: [2026 2027] → siguiente: 2028
```

Durante la escritura, el primer intento dejó un salto de línea literal dentro de las comillas de un
`tr '\n' ' '` y **rompía el YAML**. Se detectó validando el fichero con un analizador antes de
commitear, se sustituyó por `paste -sd' ' -`, y el fichero vuelve a parsear.

## Hallazgos

### 1. El recordatorio no tenía dueño — should-fix — corregido

`docs/ARRANQUE.md` §12 lo promete y el comentario de `ci.yml` lo listaba como pendiente de OPS-02
desde OPS-01. Ahora existe.

### 2. El cron es anual, no mensual — desviación declarada

El arranque dice «cada 1 de noviembre abre una issue "Transcribir calendarios de <año siguiente>"». El
cron dispara ese día, una vez al año, que es lo que pide. El comentario anterior de `ci.yml` decía
«monthly reminder»; era impreciso y se ha corregido.

### 3. La issue se abre sin comprobar si el calendario ya está publicado — aceptado

El 1 de noviembre el calendario de la AGE del año siguiente puede no estar aún en el BOE (el de 2027
salió el 14 de noviembre de 2026). Se acepta: la issue es un recordatorio para una persona, y su
primer punto es localizar la resolución. Si no está publicada, se cierra y se espera. Automatizar esa
comprobación sería otra tarea.

## Veredicto

**APROBADO.** El job hace una sola cosa y la hace honesta: recordar, nunca inferir.

### No verificado

La ejecución real del cron: no se puede disparar a mano sin `workflow_dispatch` en la rama por
defecto, y el primer 1 de noviembre no es hoy. La lógica del paso se simuló en local.
