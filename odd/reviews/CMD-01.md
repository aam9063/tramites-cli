# Informe de review: CMD-01

- **Revisor**: subagente de contexto limpio que extrajo el commit con `git archive`, **construyó el
  binario y ejecutó 22 comandos**, y recalculó cuatro plazos a mano
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/CMD-01-deadline`, más las correcciones de esta ronda

## Cuatro recuentos a mano, cuatro coincidencias

| Entrada | Lo que da el binario | Su cuenta |
|---|---|---|
| 10 hábiles desde 2026-12-18 | 5 ene 2027 | 21-24 (4) + 28-31 (8) + 4-5 (10) ✅ |
| 3 hábiles desde 2026-04-21 con dos ámbitos | 27 abr, con el 23 de abril como conflicto de ámbitos | 22 (1), 23 saltado, 24 (2), 27 (3) ✅ |
| + dos días añadidos por el usuario | 8 ene 2027 | ✅ |
| 1 mes desde 2026-11-13 | 14 dic, con el 13 en la tabla como fin de semana | ✅ |

Y el calendario dibujado, comprobado **celda a celda contra los YAML** en 100, 60 y 52 columnas, en
ASCII, UTF-8 y color.

## Lo que no puede fallar, y no falla

`calendar_missing` **no cae al calendario del Estado**: probado con cinco combinaciones de ámbitos y dos
lados del orden, siempre salida 4 y nunca una fecha supuesta. Los ámbitos desconocidos y las unidades
desconocidas dan `usage` (2) nombrando las que existen. Y no aparece ni una hora prometida, ni una
sugerencia de recurrir: el revisor buscó «recurrir», «conviene» y «puede apelar» en toda la salida.

## Hallazgos

### 1. El `--json` no lleva el plazo, y eso tiene que quedar rastreado — should-fix — corregido

Bien encontrado y bien matizado: la omisión es honesta y está dicha en tres sitios, pero **no había
ninguna tarea que la llevara**. El backlog estaba vacío y el único rastro era una frase en el mapa de
funcionalidades.

**Corregido**: `odd/backlog.md` tiene ahora `REF-01`, que describe el hueco y por qué no se arregla aquí
—es un cambio de contrato y `P-10` manda los cambios de contrato en PR aparte—. De paso se añade
`REF-02` para el otro hallazgo.

### 2. `calendar_missing` no nombra el ámbito ni el año — nit — diferido a REF-02

Dice el día que no puede resolver, pero no el ámbito ni el año que faltan. El mensaje de §6.3 los nombra
(«para 2028 en region:CV») y quien tenga que transcribir el calendario agradece saberlo. Necesita
advertencias más ricas del motor, que es paquete de riesgo alto: va en su propia tarea.

### 3. La explicación de meses omitía la cláusula del día inexistente — nit — corregido

Decía que el plazo vence el mismo día del mes de la notificación, pero no decía qué pasa cuando ese día
no existe. El «31 de enero más un mes da el 28 de febrero» quedaba implícito. Ahora la frase cita los dos
periodos del art. 30.4.

### 4. Dos meses no adyacentes se dibujan pegados — nit — aceptado con motivo

Un plazo de un año dibuja diciembre al lado de diciembre. El ejemplo de §5.2 especifica **dos meses** y
dibujar los doce llenaría la pantalla de una cosa que no se lee. Se deja como está y se dice: quien lea
los encabezados ve los meses que son.

## La pregunta del invento, resuelta a favor de la decisión

La caída de «hasta las 23:59 en presentación electrónica» es correcta: §2.1 deja marcado que un día hábil
no tiene banda horaria, §5.2 declara el ejemplo inventado, y el propio `dates.go` reconoce que ese reloj
era un ejemplo. Imprimirla habría inventado una regla.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** Un comando que se comporta como dice el
documento en los veintidós casos probados, con cuatro recuentos a mano que cuadran y el calendario
dibujado exacto contra los datos. Lo único que faltaba no era código: era **dejar rastro del hueco**.

### No verificado

El comportamiento en un terminal real con otra fuente y otro ancho de ventana; y el payload del JSON, que
es REF-01.
