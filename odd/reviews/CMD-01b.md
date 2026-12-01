# Informe de review: CMD-01b (el comando `calendar`)

- **Revisor**: subagente de contexto limpio que extrajo el commit, **construyó el binario** y contó los
  días **por su cuenta** contra los YAML
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/CMD-01-calendar`

## Los días cuadran, uno a uno

| Calendario | Declarados | Sáb+Dom 2026 | Total | Lo que dice el comando |
|---|---|---|---|---|
| state 2026 | 7 | 52+52 | 111 | **111** ✅ |
| state 2027 | 7 | 52+52 | 111 | **111** ✅ |
| region:AN | 12 (2 en sábado) | 104 | 114 | **114** ✅ |
| region:AR / AS | 12 (1 en sábado) | 104 | 115 | **115** ✅ |
| state+AN (30.6) | 104 fin de semana + 7 comunes + 3 solo de AN | — | 114 | **114** ✅ |

Comprobó además que no hay fechas repetidas, que están en orden, que ningún día de lunes a viernes se
marca como fin de semana, y que un festivo que cae en sábado conserva el motivo `holiday` y no el de fin
de semana.

## Los dos comandos no pueden discrepar, y no discrepan

Cruzó `deadline` y `calendar` sobre el mismo periodo, incluido un caso de conflicto del art. 30.6 y uno
que cruza de mes: **mismo día, mismo motivo, misma fuente, uno a uno**.

## Códigos de salida

Probó once combinaciones: años sin calendario, ámbitos desconocidos, tres ámbitos, ámbitos repetidos,
año 0, flags ausentes. Todas con el código de §6.3, y el año ausente falla cerrado sin lista vacía.

## Hallazgos

### 1. A 60 columnas se corta el identificador de la fuente — acepción razonada

En la página de 60 columnas, `Fuente` imprime `BOE-A-2025-237` donde `deadline`, al mismo ancho, imprime
`BOE-A-2025-23702`. El revisor lo reprodujo y comprobó que el suelo de columnas contribuye… **y que sin
el suelo también pasa**: esta página tiene cuatro columnas de contenido real y a 60 no caben todas.

**Lo intenté arreglar y lo empeoré.** Tres intentos sobre el renderizador compartido —suelo
condicionado, suelo como mínimo duro, suelo solo por encima de 60— y todos rompían algo: un intento
dejó el fichero con tres copias de la función por una edición mal recortada. Restaurado del commit
revisado y en verde.

**Decisión**: se acepta el corte y se documenta, porque el dato no se pierde —el identificador completo
está en el pie de la página y en el `--json`— y porque el precedente existe ya en una página de
`deadline` a 60 columnas (el caso de dos ámbitos). Lo que **no** se rompe es la regla dura: ninguna
línea sale del ancho.

Si el propietario prefiere que a 60 columnas el calendario se dibuje en vertical, es cambiar el umbral
de esa página, no el renderizador. Queda como decisión suya y no la tomo yo sobre código compartido.

### 2. Dos ámbitos ocultan el nombre de la fiesta — nit, conocida

Un 28 de febrero andaluz, bajo `state,region:AN`, responde «fin de semana» porque ambos lados lo son. La
fiesta se ve consultando solo Andalucía. Coincide con lo que hace `deadline`: una sola voz para los dos
comandos.

### 3. El conflicto del 30.6 no repite el texto de la fiesta — nit, deliberada

Bajo dos ámbitos, el 2 de abril se explica como conflicto, no como Jueves Santo. El motivo que el lector
pregunta ahí es el conflicto, y así consta en la salida legible y en el JSON.

### 4. El esquema no puede impedir que convivan las dos cargas — nit, deliberado

Un sobre con `input` y `year` a la vez validaría: draft-07 no tiene una forma cómoda de excluir dos
familias que comparten el mismo objeto. Está documentado en el esquema y comprobado en Go.

## Verificación ejecutada

```
$ ./bin/tramites.exe calendar --year 2026 --scope state   → 111 días, exit 0
$ ./bin/tramites.exe calendar --year 2027 --scope region:AN → calendar_missing, exit 4
$ --json → schema_version 2, year, scopes, 111 días, weekly_non_working
$ goldens de deadline en el diff: 0 ficheros
$ make check → verde, con dos puertas nuevas
```

## Veredicto

**CAMBIOS en la primera ronda; aprobado con una acepción razonada.** Los días son exactos contra los
datos, los dos comandos coinciden día a día, y los códigos son los del contrato. El corte del
identificador a 60 columnas es un compromiso de maquetación que se acepta por escrito, no un defecto
escondido.

### No verificado

La legibilidad a ojo humano en un terminal real con otra fuente. Y el payload de `calendar` en el MCP,
que no existe todavía.
