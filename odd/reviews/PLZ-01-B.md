# Informe de verificación: PLZ-01 · entrega B

- **Verificador**: subagente independiente que extrajo el commit a un directorio temporal y recalculó
  los nueve casos con su propio script
- **Fecha**: 2026-11-30
- **Alcance**: `dev..2b7611c` de `tm/PLZ-01-B`, entrega B (meses y años)

## Nueve de nueve, y cinco escenarios que no están en ningún caso

Recalculó cada caso desde su entrada, sin mirar el motor: **las tres cifras coinciden**. Y probó cinco
situaciones inventadas para la ocasión, que es donde se ve si el ancla está puesta o solo parece:

| Escenario | Lo que debe dar | Motor |
|---|---|---|
| 31 ene 2031 + 1 mes (no bisiesto) | 28 feb | ✅ |
| 31 ene 2032 + 1 mes (bisiesto) | 29 feb, domingo → **1 mar** con el salto registrado | ✅ |
| 30 ago 2031 + 1 mes | 30 sep | ✅ |
| **29 feb 2032 + 1 año** | **28 feb 2033** | ✅ |
| 31 dic 2030 + 2 meses | 28 feb 2031 | ✅ |

El cuarto es el que importa: `time.AddDate` a secas daría el **1 de marzo**. El motor baja al último día
del mes, que es lo que dice §3.8.

## Hallazgos

### 1. El árbol de trabajo cambió bajo los pies del revisor — third time — corregido en el proceso

Su primera lectura de los casos dio con el árbol de otra rama. No escribió nada: detectó el `reflog`,
extrajo el commit con `git archive` y verificó ahí. Es la tercera vez que me pasa, así que esta ronda
he cambiado el método: **el trabajo nuevo y las revisiones se hacen en worktrees separados**
(`git worktree add`), no cambiando de rama en el árbol compartido. Queda anotado en el documento de
tarea.

### 2. Un rechazo en meses citaba el art. 30.2 — nit — corregido

Un plazo en meses rechazado por entrada inválida devolvía `Articles: ["art. 30.2"]`, que no rige los
meses. No emitía vencimiento, así que no rompía el contrato, pero citaba mal. Ahora la lista de
artículos se construye por unidad antes de rechazar.

### 3. Los meses no se probaban con calendario del órgano — nit — corregido

La ruta 30.6 + meses estaba escrita pero ningún test la ejecutaba. Añadidos dos:

- **meses sin calendario** → `calendar_missing` y ningún vencimiento, igual que los días.
- **meses con conflicto de ámbitos**: notificación 2031-03-05 + 2 meses → nominal 5 de mayo, lunes y
  hábil para el interesado, declarado festivo por el órgano → **6 de mayo** con el salto
  `scope_conflict` registrado.

Mi primer intento de ese test puso el festivo del órgano en un **sábado**: ambos lados coincidían en
«inhábil» y el 30.6 no entraba. El test estaba mal, no el motor; corregido a un día laborable para el
interesado.

### 4. Faltaba el registro de la corrección de plz10 — nit — corregido

`plz10` decía que el cómputo arrancaba el `2031-04-01` con notificación del `2031-03-03`. Corregido a
`2031-03-04` con el mismo criterio que se autorizó para `plz01`, y ahora consta como decisión del
propietario en el registro de la tarea (L4), no solo como nota dentro del caso.

## No se tocó nada más

El diff de `testdata/` en la rama toca **solo** `plz10`. Los diez casos de la entrega A siguen en
verde, y la refactorización del camino de días naturales se comparó línea a línea contra el commit
anterior.

## Veredicto

**APROBADO en la primera ronda, con tres correcciones aplicadas.** El ancla del art. 30.4 resiste cinco
escenarios que nadie escribió como caso, incluido el salto de año bisiesto que `time.AddDate` haría
mal.

### No verificado

Entregas C y D: 14 casos que se saltan nominalmente diciendo cuál los trae.
