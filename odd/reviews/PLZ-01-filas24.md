# Informe de verificación: PLZ-01 · filas 2 y 4 de §3.2

- **Verificador**: el orquestador, en línea. **El subagente independiente se colgó 30 minutos** en un
  `bash` dentro de su copia temporal —probablemente compilando sin caché— y se canceló. No se relanzó a
  ciegas: se verificó en línea con una sonda temporal, y se dice aquí porque una verificación propia no
  vale lo mismo que una independiente.
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/PLZ-01-filas24`

## La matriz, celda a celda

| Quién | Unidad | Presentación | Resultado observado | ¿Como la tabla de §3.2? |
|---|---|---|---|---|
| interesado | horas | hábil | calcula 15:00 (10:00 + 5 h) | ✅ fila 2 |
| interesado | horas | inhábil | `pending_human_decision` | ✅ fila 3, negativa |
| interesado | días | inhábil | traslada | ✅ fila 1 |
| Administración | horas | hábil | calcula 16:00 (11:00 + 5 h) | ✅ fila 4 desde la hora efectiva |
| Administración | horas | inhábil (sábado 11:00) | salta el finde → lunes 05:00 | ✅ interpretación marcada |
| Administración | días hábiles | cualquiera | calcula | ⚠ sin caso, declarado |
| Administración | naturales o meses | cualquiera | `pending_human_decision` | ✅ declarado |
| — | — | calendario mudo | `calendar_missing` | ✅ no inventa |

## Los cuatro casos, con la aritmética comprobada

- **plz34**: 2031-03-05 es **miércoles**; 10:42 + 5 h = 15:42; presentado 15:41 → `on_time` verdadero.
- **plz35**: el mismo, presentado 15:43 → mismo vencimiento, `on_time` falso.
- **plz36**: viernes 2031-03-07 23:00 + 24 h; sábado y domingo saltados → lunes 2031-03-10 23:00.
- **plz37**: la notificación del 11 de abril ancla en **domingo 11 de mayo**, el 30.5 lo lleva al
  **martes 13** por el festivo del lunes 12; la concesión del lunes 12 ya no dispara
  `extension_after_deadline` y el `original_deadline` es el 13. Un ancla nominal habría fallado aquí.

## Hallazgos

### 1. El verificador independiente no llegó a entregar — incidente — no repetido a ciegas

Se colgó en `bash` 30 minutos. Causa probable: compilar el paquete en un directorio temporal sin caché
de módulos. **No se relanzó el mismo intento**: se verificó en línea y queda dicho que esta vez el par de
ojos no fue independiente. Si el propietario quiere la garantía completa, la matriz de arriba es la lista
de comprobaciones que un revisor tendría que repetir.

### 2. Tres comportamientos implementados sin caso — declarado, no oculto

Fila 4 en días naturales o meses (se niega), fila 4 en días hábiles (calcula) y fila 4 con más de 24
horas (rechaza). Ninguno puede producir una fecha equivocada en silencio, porque los dos que podrían
—naturales y meses— se niegan. Faltan fichas: tres ficheros, ninguna línea de motor.

### 3. La mentira del calendario mudo, cerrada — corregido

Si el calendario no puede responder sobre el día de presentación, antes se devolvía el mensaje que
afirmaba «cayó en día inhábil». Ahora devuelve `calendar_missing`. Misma clase de defecto que el de la
entrega C, y ya no queda ninguna ruta que lo cometa.

## Lo que no se tocó

Los 33 casos anteriores están intactos: el diff sobre `testdata/plazos/` en la rama son **solo los cuatro
ficheros nuevos**. La suite informa de 37 casos y **cero saltos**.

## Veredicto

**APROBADO con verificación no independiente**, y así consta. La matriz coincide con la tabla del
propietario en todas las celdas que el documento fija, la aritmética de los cuatro casos cuadra, y lo que
no está pinado está declarado.

### No verificado por un tercero

Todo: el par de ojos independiente se cayó. Es la primera vez en el proyecto que una ronda de review no
llega a término.
