# Informe de review: SPIKE-03 (calendarios de la AGE)

- **Revisor**: subagente de contexto limpio, solo lectura, que volvió a bajar las dos resoluciones del
  BOE y **recalculó la Pascua con el algoritmo gregoriano** en vez de fiarse de las fechas del fichero
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..c5389e4` de `tm/SPIKE-03-calendarios-v2`, más las correcciones de esta
  ronda

## Los catorce días, rederivados desde cero

| Año | Días del anexo (extracción del revisor) | Días del fichero | ¿Coinciden? |
|---|---|---|---|
| 2026 | 01-01, 01-06, 04-03, 05-01, 10-12, 12-08, 12-25 | idénticos | **sí, en las dos direcciones** |
| 2027 | 01-01, 01-06, 03-26, 10-12, 11-01, 12-06, 12-08 | idénticos | **sí, en las dos direcciones** |

Sin bloqueos. Tres comprobaciones que importaban:

- **Ningún día autonómico o local se coló** en el calendario estatal. El revisor revisó línea por línea
  el anexo por comunidades; la cobertura máxima fuera de «todo el territorio nacional» es 17 de 19
  (Jueves Santo), de modo que ninguna fiesta queda implícitamente nacional por la cláusula de
  «totalidad de las Comunidades Autónomas».
- **Viernes Santo verificado contra la Pascua**, no contra el fichero: Pascua 2026-04-05 → Viernes
  Santo 04-03 ✓; Pascua 2027-03-28 → 03-26 ✓.
- **El 25 de diciembre de 2027 falta a propósito**: cae en sábado y el anexo no lo declara nacional.
  Que falte es lo correcto, y el revisor lo verificó en vez de suponer un error.

## Hallazgos

### 1. El hueco de 2027 se podía cerrar hoy — should-fix — corregido

Yo había escrito que el identificador de la resolución de fiestas laborales de 2027 «no se ha
localizado». El revisor lo encontró: **BOE-A-2026-21254**, Resolución de 8 de octubre de 2026 de la
Dirección General de Trabajo. Lo he verificado yo mismo antes de citarlo —título, fecha y presencia de
los nombres— y ahora está en `docs/fuentes.md` con las dos resoluciones localizadas.

Lo que queda no es buscar: es **cruzar** la tabla de fiestas laborales con el calendario, sacar la
columna nacional y llevar el nombre a cada día. Eso sigue siendo trabajo aparte, pero ya no tiene
ninguna incógnita de fuente.

### 2. La regla a) estaba entrecomillada sin ser literal — nit — corregido

El encabezado decía que el anexo declara inhábiles «los sábados y los domingos» entre comillas. El
texto real de la regla a) sigue: «los sábados, los domingos y los días declarados como fiestas de
ámbito nacional no sustituibles, o sobre las que la totalidad de las Comunidades Autónomas no han
ejercido la facultad de sustitución». La sustancia era cierta; las comillas, una paráfrasis.

Corregido con el texto literal completo en los dos ficheros. En un proyecto donde P-04 exige
fidelidad a la fuente, unas comillas de más son una falta real, no cosmética.

### 3. No se registraba la fecha de actualización del documento — nit — corregido

`docs/legal.md` §5 (condición 5 del BOE) obliga a mencionar la fecha de última actualización cuando el
documento la trae. El XML del BOE la trae (`fecha_actualizacion`: 2025-12-20 para el de 2026, 2026-11-16
para el de 2027) y no estaba. Añadida como `document_updated_at` en la cabecera de los dos ficheros.

### Comprobado sin hallazgo

- Ambos YAML parsean, sin fechas duplicadas, y cada día lleva fecha, motivo y URL propia.
- Las dos URL por día resuelven con HTTP 200.
- La cabecera lleva resolución, identificador, fecha de publicación (coincide con `fecha_publicacion`
  del XML), fecha de transcripción y la cita de atribución del BOE.
- `reason` reproduce literalmente el anexo y **no se inventa ningún nombre de fiesta**: el revisor
  confirmó expresamente que no se importaron nombres de la resolución laboral.
- El registro del incidente (131 turnos sin escritura, cambio de rama bajo el worker) coincide con los
  hechos, y el PR #11 figura **cerrado sin mergear**.

## Verificación ejecutada en esta ronda

```
$ # extracción propia de los días nacionales desde diario_boe/xml.php, los dos años
2026 -> 7 días, idénticos al fichero
2027 -> 7 días, idénticos al fichero
$ curl … id=BOE-A-2026-21254 → 200, título «fiestas laborales para el año 2027», nombres presentes
$ bash scripts/check.sh → OK (el validador estructural de calendarios sigue pendiente de CAL-01,
  y el script lo dice al encontrar los dos YAML en vez de callarse)
```

## Veredicto

**APROBADO en la primera ronda, con tres correcciones aplicadas.** Los dos calendarios se rederivan
exactamente de la fuente oficial, no hay un solo día inventado, y el hueco de los nombres queda
cerrado hasta donde se puede cerrar sin cruzar tablas. Los tres hallazgos eran de fidelidad y de
registro, no de datos.

### No verificado

- El cruce con los nombres de las fiestas: no está hecho, y es la tarea siguiente.
- Los 19 calendarios autonómicos: fuera de alcance por diseño.
- La revisión humana enlace a enlace que `docs/ARRANQUE.md` exige para dar estos datos por buenos.
- La validación estructural automática: `scripts/check-calendars.sh` informa de los dos ficheros pero
  su validador real llega con CAL-01.
