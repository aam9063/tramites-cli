# Informe de review: <ID-DE-TAREA>

- **Revisor**: <nombre o modelo del subagente revisor, de contexto limpio y solo lectura>
- **Fecha**: <AAAA-MM-DD>
- **Alcance revisado**: <rango del diff, por ejemplo `dev..<sha>`>

<!-- Revisado en una pasada de contexto limpio y solo lectura (docs/ARRANQUE.md §10.3).
     Los hallazgos siguen este orden: corrección; P-07 (plazos explicables),
     P-08 (nunca inventar un calendario), P-04 (fidelidad a la fuente),
     P-05 (procedencia), P-09 (sin asesoramiento); contrato JSON, códigos de
     salida y paridad MCP; salida legible y TUI (ancho, calendario dibujado,
     ASCII); fechas y zona horaria; simplicidad y duplicación; tests; y
     evidencia de verificación en el binario. Los dos encabezados de abajo se
     dejan exactamente como están: la puerta del CI (scripts/require_review.sh)
     los busca literalmente. -->

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| <blocker\|major\|minor\|nit> | <ruta>:<línea> | <qué está mal> | <propuesta concreta, o `REF-<n>` si va al backlog> |

## Veredicto

<aprobado / aprobado tras una ronda de corrección / rechazado — y en una o dos frases, por qué.>

### No verificado

<Qué no comprobó esta review: por ejemplo el comportamiento real de las fuentes, el runner de
Windows, rendimiento en otra máquina, o cualquier cosa fuera del rango congelado del diff.>
