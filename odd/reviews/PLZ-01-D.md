# Informe de verificación: PLZ-01 · entrega D (cierre del motor)

- **Verificador**: subagente independiente que extrajo el commit a un directorio temporal y recalculó
  los cuatro casos y once escenarios de tope con su propia aritmética
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/PLZ-01-D`, entrega D (ampliaciones), más las correcciones de
  esta ronda

## El motor está completo: 33 de 33, ninguno saltado

Los cuatro casos de ampliaciones coinciden con el cálculo independiente del verificador, y el ataque al
tope confirma la aritmética: mitad redondeada hacia abajo, rechazo con el máximo en la pista cuando se
excede, y `pending_human_decision` cuando el plazo es de meses.

| Caso | Esperado | Su cálculo | Motor |
|---|---|---|---|
| plz29 | 2031-03-24 | original 03-17 + 5 | ✅ |
| plz30 | 2031-04-03 con `extension_not_assumed` | 03-04 ancla → 04-03 | ✅ |
| plz32 | error `extension_after_deadline` | concesión 03-18 ≥ vencimiento 03-17 | ✅ |
| plz33 | 2031-03-12, tope 2 | original 03-10, cap ⌊5/2⌋ = 2 | ✅ |

## Hallazgos

### 1. El art. 32.3 comparaba con la fecha nominal, no con el vencimiento real — should-fix — corregido

El caso más fino que ha aparecido en todo el motor. Con notificación del 11 de abril de 2031 más un mes,
el ancla cae en **domingo 11 de mayo**; el 30.5 lo prorroga al **martes 13** porque el lunes 12 es
festivo. Una ampliación concedida el **lunes 12 —un día antes del vencimiento real—** se rechazaba
diciendo que se había concedido «en o después del vencimiento (2031-05-11)»: el motor afirmaba un hecho
falso y citaba como vencimiento un domingo.

Ocurría solo en la rama de meses y años; los días ya usaban el vencimiento definitivo.

**Corrección**: la comprobación usa el vencimiento **tal como cae de verdad**, ya prorrogado por el 30.5.
Es exactamente el «cabo suelto» que el propietario escribió en `docs/plazos.md` §3.0, y la ficha que
proponía: **plz37**. Probado en rojo volviendo al ancla nominal.

Y el aviso de interpretación de la ampliación lo dice ahora con todas las letras: los días concedidos
corren desde el día siguiente al vencimiento **real**, no al nominal.

### 2. Un caso se contradecía en su propia narración — nit — corregido

`plz32` decía en su razonamiento «la solicitud se pidió el 2031-03-17, el mismo día del vencimiento»,
mientras su propia entrada y sus notas dicen **2031-03-18**. Corregida la frase; los valores esperados no
se tocan.

### 3. Una entrada con la concesión anterior a la petición pasaba en silencio — nit — corregido

No lo pide ningún artículo, pero una concesión fechada antes de la petición que responde es una entrada
contradictoria y el motor la usaba como si nada. Ahora la rechaza diciendo por qué.

## Lo que se comprobó y estaba bien

- **Tope**: 5 días → 2; 3 → rechazo; 10 → 5; 6 → rechazo; 1 día → máximo 0; 3 naturales → 1. Todos
  coinciden con el cálculo independiente.
- **Concesión**: igual o posterior al vencimiento dispara el error; anterior no. No hay ruta que compute
  una ampliación concedida tarde.
- **Los días concedidos**: con fin de semana y dos festivos dentro, cuenta solo hábiles, registra cada
  salto con su fase (`original_deadline` / `extension`) y mantiene los dos vencimientos distinguibles.
- **El aviso `extension_not_assumed`** es la redacción literal del propietario, como hecho de la ley, sin
  consejo.
- **Ningún caso tocado** salvo la narración corregida de `plz32`, y **cero saltos**.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El tope, la concesión y los días concedidos
resisten once escenarios inventados; el fallo estaba en qué fecha se considera «el vencimiento» cuando el
30.5 mueve el día, y era un fallo que hacía afirmar al motor algo demostrablemente falso.

### No verificado

La superficie de CLI: `internal/app` y `internal/cli` siguen siendo `doc.go`, así que nada de esto se
puede ejercitar como un usuario hasta CMD-01. Las filas 2 y 4 de la presentación electrónica
(`docs/plazos.md` §3.2) son la ronda siguiente.
