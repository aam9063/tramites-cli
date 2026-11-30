# Informe de verificación: PLZ-01 · entrega A

- **Verificador**: subagente independiente de contexto limpio, que **recalculó los diez casos con su
  propio script** sin mirar la salida del motor, y probó seis formas de calendario que se niega a
  responder
- **Fecha**: 2026-11-30
- **Alcance**: `dev..` la rama `tm/PLZ-01-motor`, entrega A (días hábiles y naturales)

## Diez de diez, y con tres cifras que coinciden

El verificador recalculó cada caso desde su entrada, con su propia tabla de días de la semana, y
comparó tres cosas: su aritmética, el `expected` escrito a mano y lo que produce el motor.

| Caso | Vencimiento esperado | Su recálculo | Motor |
|---|---|---|---|
| plz01 | 2031-03-17 | 2031-03-17 | ✅ |
| plz02 | 2031-01-14 | 2031-01-14 | ✅ |
| plz03 | 2031-04-25 | 2031-04-25 | ✅ |
| plz04 | 2031-03-13 | 2031-03-13 | ✅ |
| plz05 | 2031-03-10 | 2031-03-10 | ✅ |
| plz06 | 2031-01-08 | 2031-01-08 | ✅ |
| plz15 | 2031-03-18 | 2031-03-18 | ✅ |
| plz18 | 2031-06-10 | 2031-06-10 | ✅ |
| plz19 | 2031-06-06 | 2031-06-06 | ✅ |
| plz20 | 2031-03-17 | 2031-03-17 | ✅ |

## La regla de no inventar, probada por seis vías

Sin calendario, calendario mudo, calendario del órgano que no responde, día inrespondible a mitad de
cuenta y día inrespondible justo en el vencimiento natural: **ninguna ruta produce un vencimiento**.
Y en la dirección contraria —honestidad no sobreactuada— un calendario que solo se niega el día
siguiente al vencimiento deja que el cálculo termine correctamente.

## Hallazgos

### 1. `go.mod` arrastraba las dependencias de SQLite — corregido

Un fallo del orquestador, no del código: otro worker trabajaba en el mismo árbol por un cambio de
rama indebido, y sus dependencias entraron en esta rama. `go mod why` lo confirma: el módulo principal
no las necesita. Revertidas.

### 2. Cuatro sugerencias que se convierten en requisitos de CAL-01

Las cuatro solo duelen cuando el calendario sea real, así que no se arreglan aquí con parches sino
exigiendo al que traerá los calendarios de verdad:

1. El motor acepta un día inhábil **sin motivo** si el calendario lo declara así. CAL-01 debe
   garantizarlo y su validador rechazar el día sin motivo.
2. La condición de **sábado y domingo se delega entera al calendario**: uno que no las declare
   convierte un domingo en vencimiento en silencio. El verificador lo reprodujo. CAL-01 debe exigir
   `weekly_non_working`.
3. Un resultado de rechazo lleva `starts_on` a cero; hay que omitirlo si algún día se renderiza.
4. Cuando los dos ámbitos declaran inhábil el mismo día con motivos distintos, se pierde el del
   órgano. Se anota para la entrega C, donde el 30.6 se ejercita más.

## Pureza y determinismo

Sin `os`, sin `net/http`, sin `time.Now`; el uso de `time` es `time.Date`/`AddDate` en UTC a mediodía,
que es aritmética de calendario puro. `internal/arch` en verde. Sin orden dependiente de mapas.

## El caso corregido

plz01 tenía dos días de fin de semana sin listar. Añadidos con permiso del propietario. El verificador
comprueba que el cambio es **más estricto, no más laxo**: el vencimiento no se movió y ahora la
explicación dice lo que el cómputo hace de verdad.

## Veredicto

**APROBADO.** Diez de diez vencimientos confirmados por un cálculo independiente, ninguna ruta
inventa una fecha, y las cuatro sugerencias quedan convertidas en requisitos del siguiente paso en vez
de en deuda sin dueño.

### No verificado

Meses, años, horas, presentación en inhábil y ampliaciones: son las entregas B, C y D, y sus 23 casos
se saltan nominalmente diciendo cuál los trae.
