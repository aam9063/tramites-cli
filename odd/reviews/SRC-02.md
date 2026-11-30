# Informe de review: SRC-02a (leer los XLSX de DIR3)

- **Revisor**: subagente de contexto limpio que **abrió la fixture por su cuenta** —11 partes del zip,
  hoja, cadenas compartidas— y comparó una fila contra el fragmento XML de SPIKE-02
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/SRC-02a-dir3-xlsx`, más las correcciones de esta ronda

## La fixture es un contenedor de verdad, y coincide con lo ya registrado

Verificó el zip: 11 partes, hoja `Unidades AGE V+T` con la cabecera en la **fila 2** y la columna A
ausente, tres filas de datos, y el sha256 del recorte coincide con el del README. Más fino todavía:
comparó la fila `E03168302` byte a byte contra el fragmento que SPIKE-02 recortó a mano, y **los trece
valores son idénticos** — la única diferencia es que en el fragmento dos celdas están presentes y vacías
y en la fixture ausentes, y ambas decodifican a `""`.

Y el original coincidía con lo registrado: mismo tamaño y mismo sha256 que la investigación de DIR3. Sin
`source_changed`.

## Hallazgos

### 1. Un fichero que GANA una columna se leía sin avisar — should-fix — corregido

El fallo que importa: la comprobación de cabecera verificaba que los quince nombres estuvieran donde
deben, pero **no que no hubiera más**. Un fichero con una decimosexta columna, o con contenido en la
columna A, se parseaba sin error y el dato nuevo se tiraba a la basura — exactamente la deriva silenciosa
que el propio paquete promete no tragarse.

**Corrección**: la cabecera tiene que coincidir **exactamente**: nada después del último campo y nada
antes del primero. Añadido `TestParseUnitsRejectsAGainedColumn`, con los dos casos, comprobado en rojo
revirtiendo la comprobación.

### 2. Los fallos del lector salían como errores de terceros — nit — corregido

Un fichero que no es un zip devolvía `zip: not a valid zip file` sin envolver, y una hoja inexistente,
el error de excelize. Quien llame tendría que hacer coincidencia de cadenas para saber si eso es «la
fuente cambió» o «esto no es un Excel». Ahora hay centinela `ErrUnreadableBook`, con test.

### 3. Un test de servicios aceptaba cualquier error que dijera «row» — nit — corregido

Doble negación: pasaba con `ErrUnexpectedHeader` o con cualquier error que mencionara «row». Ahora exige
`ErrUnexpectedLayout`, que es lo que el propio `%w` ya envolvía.

### 4. La aritmética del README de fixtures no cuadraba — nit — corregido

Decía «19.914 filas más» donde 19.919 menos las 3 conservadas son **19.916**.

### 5. El comentario de `StateID` invitaba a normalizar — nit — corregido

Citaba los códigos del catálogo (11 Vigente, 42 Extinguido…) cuando el dato real trae la letra `V`. Ahora
dice que se conserva literal y que no se normalice, que es lo que P-04 manda.

## Las dos decisiones grandes, avaladas con matices

- **`excelize`**: el revisor comprobó que aparece en **un solo paquete**, que no se filtra a los tipos de
  dominio y que las hojas se leen por filas en vez de cargarlas enteras. Avalado, con una nota: amplía el
  árbol de dependencias indirectas.
- **`toolchain go1.26.11`**: es la respuesta correcta a que `govulncheck` marque vulnerabilidades de la
  biblioteca estándar —la herramienta analiza la stdlib del compilador que construye, así que fijar la
  toolchain es el pin más fuerte disponible—. Coste real y ya declarado en el PR: un entorno con Go viejo
  y `GOTOOLCHAIN=local` no podrá construir el módulo. Los tres runners del CI se la bajaron y pasaron.

## Verificación ejecutada

```
$ go test ./internal/source/dir3/ -count=1     → ok
$ # sin el pin de columna extra: FAIL, "ParseUnits error = <nil>, want ErrUnexpectedHeader"
$ make check                                   → OK con la toolchain nueva
$ CI: ubuntu, macos y windows en verde
```

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El lector, las trampas y la fixture están bien;
lo que faltaba era cerrar el lado del hueco por el que un fichero puede **crecer** sin que nadie se
entere, que es justo el que un importador no perdona.

### No verificado

Las filas 3 y 4 de la fixture descansan en la única descarga que se hizo, registrada en el README; el
revisor no gastó otra. Y el parser de servicios no tiene contenedor real: la descarga se gastó en los
listados de unidades, y está escrito.
