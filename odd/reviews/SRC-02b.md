# Informe de review: SRC-02b (descargar e importar DIR3)

- **Revisor**: subagente de contexto limpio que **atacó la transacción de verdad**: tres formas de dejar
  la base a medias, y comparó el fichero SQLite **byte a byte**, no por recuentos
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/SRC-02b-dir3-import`, más las correcciones de esta ronda

## La transacción aguantó el ataque

Su frase, que es la que importa: «**no conseguí dejar la base a medias**». Probó tres formas —un fallo de
descarga después de haber parseado unos cuantos, un Excel corrupto, y un callback de escritura que
modifica dos documentos y falla— y en las tres el fichero de base quedó **idéntico byte a byte** al
último estado bueno, incluidos los identificadores sobrescritos.

## El catálogo, comparado entrada por entrada

El revisor comprobó que `Catalogue()` son **17 entradas en el mismo orden** que la tabla de
`docs/fuentes.md#dir3`, con las URL exactas, el guion de `Listado-UGEP-EELL` y hasta la errata de la
fuente `Institucionles` conservada. Once llevan lector; las seis de catálogos no, y hay test de que no se
piden.

## Hallazgos

### 1. Un listado con la cabecera buena y cero filas se aceptaba en silencio — should-fix — corregido

El peor de los tres, y era sutil: un libro cuya hoja tiene **la cabecera exacta y ninguna fila de datos**
parseaba limpio, devolvía cero documentos, y como el borrado solo mira los tipos producidos en la
ejecución, **los datos anteriores de ese tipo se quedaban** mientras el informe decía que todo fue bien.

**Corrección**: un listado con la cabecera buena y cero registros es `source_changed`. Un DIR3 sin
entidades no es algo que la fuente publique. Con test, y comprobado en rojo quitando el rechazo: el test
falla con «an empty listing must be refused».

### 2. El corte de la celda fundida de UGEP podía leer mal un estado, y no estaba escrito — should-fix — corregido

Si una denominación legítima acaba en `42`, `44`, `14`, `11` o una `V` suelta, el corte la parte ahí y el
estado queda mal, con la ejecución en verde. El código solo documentaba el caso de solapamiento, y
`docs/fuentes.md` recogía la fusión pero no el falso positivo.

**Corrección**: la limitación está ahora en el comentario de la función y en las trampas de
`docs/fuentes.md`, con el arreglo correcto escrito —contrastar con la columna de denominación de la misma
fila, no ampliar el vocabulario—.

### 3. Un enlace roto se trataba como caída, y el registro dice otra cosa — should-fix — corregido

`docs/fuentes.md` manda tratar un enlace roto como `source_changed`, y el cliente lo mapeaba a
`upstream_unavailable`, o sea «vuelve más tarde», cada día, para siempre.

**Corrección**: 404 es `source_changed` con su enlace a la issue prellenada. Los tests que esperaban el
mapeo viejo se actualizaron con el porqué citado.

### 4. Restos muertos con un comentario falso — nit — corregido

Una línea `var _ = os.Getenv // placeholder removed by the real timeout below` que no hacía nada y
narraba algo que no era cierto, más dos envoltorios de una sola rama. Fuera.

### 5. Las seis declaradas sin lector eran invisibles — nit — corregido

`Dir3ImportStats` gana `Declared`, para que el futuro informe de `data update` pueda decir «declaradas,
no parseadas» en vez de insinuar cobertura completa.

### 6. La lectura del conjunto obsoleto va fuera de la transacción — nit, aceptado y anotado

El autor lo declara: es un CLI de un solo proceso. El revisor lo acepta hoy y avisa de lo que falta
mañana: **nada impide dos actualizaciones a la vez**, porque no hay cerrojo en la capa de comando. Se
anota aquí para cuando se cablee `data update`.

### 7. La validación de `Put` en la transacción es más laxa — nit, anotado

`txStore.Put` no comprueba `kind`/`id` vacíos como el `Put` suelto. Ningún llamador actual los produce y
el camino de datos ya rechaza registros sin identificador, pero la invariante solo se comprueba en una de
las dos puertas.

## Verificación ejecutada

```
$ go test ./internal/source/ ./internal/source/dir3/ ./internal/store/ -count=1   → ok
$ go test -run TestImportRefusesAListingWithNoRecords                            → ok (rojo sin el rechazo)
$ make check                                                                     → OK
```

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** La garantía que el PR prometía —todo o nada por
fuente— sobrevivió a un ataque real con evidencia byte a byte. Los tres defectos estaban en los bordes:
una forma vacía que se colaba, un corte que podía mentir sin decirlo, y una regla del registro de fuentes
que el código no cumplía.

### No verificado

Ninguna petición real: la cortesía se implementó, no se midió. Y los seis catálogos de referencia siguen
sin lector.
