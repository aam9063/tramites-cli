# Informe de review: CAL-01

- **Revisor**: subagente de contexto limpio que copió el paquete a un directorio de pruebas y le lanzó
  **trece entradas hostiles**, y que reprodujo la integración con su propio programa
- **Fecha**: 2026-11-30
- **Alcance**: `dev..` la rama `tm/CAL-01-calendarios`, más las correcciones de esta ronda

## Trece formas de calendario roto, trece rechazos

Todas con error tipado: sin regla semanal, día sin motivo, día sin URL, 31 de febrero (entrecomillado y
sin entrecomillar), fecha con hora, fecha no canónica (`2026-1-1`), duplicado, sábado declarado
inhábil, día de otro año dentro del fichero, y dos calendarios para el mismo año y ámbito.

Y tres que no estaban en la lista, encontradas por el revisor: una clave mal escrita
(`weekly_nonworking`), un `["sabado"]` en español sin tilde, y una clave de día con errata. **Ruido
tipográfico rechazado en voz alta, no aceptado en silencio.**

## La consulta no adivina

- Año ausente → `ok=false` → el motor devuelve `calendar_missing` y **ningún vencimiento**. Reproducido
  de punta a punta.
- **25 de diciembre de 2027**, sábado y deliberadamente ausente del YAML → inhábil con motivo
  `weekend` y la resolución de 2027 como fuente, nunca como festivo declarado.
- Un día laborable responde `NonWorking=false`, no un «inhábil» falso.

## La integración, reproducida por segunda vez

El revisor no se fiaba del PR y repitió el cálculo con su propio programa: notificación 2026-12-21,
10 días hábiles → **2027-01-07**, con los mismos siete días saltados y los identificadores del BOE de
cada año. Coincide exactamente.

## Hallazgos

### 1. El gate podía convertirse en un no-op silencioso — should-fix — corregido

`scripts/check-calendars.sh` seleccionaba el test con `-run 'TestRepositoryCalendars|…'`. Verificado:
con un patrón que no casa con nada, `go test` imprime «[no tests to run]» y **sale con 0**. El día que
alguien renombre el test, el gate seguiría diciendo «validando cada calendario…» sin validar nada.

Corregido: se ejecuta **el paquete entero, sin filtro**. Es pequeño y rápido, y así no se puede
desactivar por accidente.

### 2. El `Makefile` describía el pasado — nit — corregido

Su ayuda decía «pendiente hasta que SPIKE-03 transcriba los calendarios» y «se declara pendiente
mientras esté vacío». Eso era el año pasado: hoy hay dos calendarios y un validador que los comprueba.
Es prosa, pero es exactamente la prosa que se cree un lector cansado.

### 3. Un ámbito desconocido falla del lado seguro — nit, diferido

`Scope` admite cualquier token no vacío. Una errata en un futuro fichero autonómico pasaría el gate y
respondería «no tengo calendario», que es el lado correcto —nunca una fecha equivocada— pero deja el
gate en verde sobre un fichero inútil. Se anota para cuando existan las comunidades: entonces habrá una
lista de ámbitos que servir y el test podrá cruzarla.

### 4. La URL se valida como presencia, no como autenticidad — observación

El validador comprueba que hay URL; que sea la oficial de verdad solo lo decide la revisión humana de
la transcripción, que es lo que el arranque exige para estos datos. El revisor comprobó de paso que
2026 cita siempre su resolución y 2027 la suya, que el 15 de agosto de 2026 no aparece porque cae en
sábado, y que el 1 de noviembre de 2027 es lunes y sí está. Nada inventado.

## Verificación ejecutada en esta ronda

```
$ bash scripts/check-calendars.sh        → ok (paquete completo, sin filtro)
$ bash scripts/check.sh                  → OK
$ # integración propia: 2026-12-21 + 10 hábiles → 2027-01-07 con los dos calendarios
```

## Veredicto

**APROBADO en la primera ronda, con dos correcciones aplicadas.** Trece entradas hostiles rechazadas,
la consulta falla del lado seguro y la integración con los datos reales coincide en dos
reproducciones independientes. El hallazgo que importaba —el gate deseleccionable— era un fallo de
diseño del gate, no del paquete.

### No verificado

La exactitud del contenido de cada día contra el BOE: eso es la revisión humana enlace a enlace que
`docs/ARRANQUE.md` exige, y sigue pendiente. Las 19 comunidades, fuera de alcance.
