# Informe de review: CORE-01 (entrega del sobre)

- **Revisor**: subagente de contexto limpio, solo lectura, que compiló el binario y atacó el validador
  de esquemas con documentos que lo violan
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..d9cc3d0` de `tm/CORE-01-sobre`, más las correcciones de esta ronda

## La tabla de §6.3, exacta en las dos direcciones

Trece tipos, trece filas, códigos 1, 2, 4, 5, 6, 7 y 130. **Ninguno inventado, ninguno perdido, y no
hay código 3.** El enum del esquema coincide con las constantes, y el binario clasifica con esa misma
tabla.

Y el punto que decidía la entrega: **`internal/output` es el único `os.Exit` y el único que escribe a
stdout**. El `os.Exit(1)` que quedaba en `main.go` desapareció. Probado en el binario: con `--json`
un único valor JSON; sin `--json`, stdout vacío y diagnóstico en stderr.

El validador de JSON Schema escrito a mano **puede fallar**: el revisor le lanzó catorce documentos
violatorios —`schema_version: 1.0`, `exit_code: "4"`, `4e0`, `not_affiliated: 1`, `meta` nulo,
`warnings` con cadenas— y los rechazó todos.

## Hallazgos

### 1. `--json=1` pedía JSON y devolvía texto — should-fix — corregido

`jsonRequested` leía la línea de comandos a mano y solo conocía `--json` y `--json=true`. pflag
acepta además `--json=1`, `--json=T` y demás formas booleanas: con `--json=1` y un flag inválido, el
usuario recibía **stdout vacío y un diagnóstico en texto** justo cuando había pedido JSON. Verificado
en el binario antes y después:

```
antes:   --json=1   rc=2  stdout 0 bytes
después: --json=1   rc=2  stdout 131 bytes (sobre de error)
         --json=0   rc=2  stdout 0 bytes (texto, correcto)
```

### 2. El comentario del test se pasaba de boca — nit — corregido

Decía «byte-exact» del golden. El golden es compacto y el ejemplo de §6.3 lleva espacios: el valor y
el orden de claves son idénticos, el espaciado no. Ahora dice lo que fija de verdad.

### 3. `warnings` como objetos frente al ejemplo de §4.3 — nit — diferido

`docs/ARRANQUE.md` §4.3 muestra `"warnings": ["…"]` como cadenas y el sobre los define como objetos.
§4.3 se presenta como ilustrativo y §6.1 no fija la forma, así que la elección es legítima. Se
reconciliará cuando llegue la carga de un comando real; hoy no hay carga.

### 4. Falso positivo futuro en el escaneo de `--json` — nit — diferido con aviso

Si algún día un flag toma `--json` como valor, el escaneo lo leería como modo JSON. Hoy es imposible
—no hay flags de negocio—, pero queda anotado para el primer comando que los traiga.

### 5. `tramites loquesea` sale con 0 e imprime la ayuda — observación, deuda anterior

Verificado también en `dev`: la raíz no valida argumentos posicionales. Cuando lleguen los comandos
hace falta `cobra.NoArgs` y clasificar como `not_found` (código 4). No es de este PR, y queda escrito
para que no se pierda en el siguiente.

### 6. `AGENTS.md` §9 contra el ejemplo de §6.3 — nit, conflicto documental

§9 dice que **toda** salida lleva `sources[]` y `meta.data_as_of`; el ejemplo canónico de error de
§6.3 no lleva ninguno de los dos. La implementación sigue el ejemplo explícito, que es lo correcto,
pero conviene una frase en la documentación diciendo qué manda en el sobre de error. Es del
propietario, no mío: no toco `AGENTS.md`.

## Verificación ejecutada en esta ronda

```
$ go build -o bin/tramites ./cmd/tramites
$ ./bin/tramites --json --not-a-flag      → rc 2, 131 bytes en stdout, cobra en stderr
$ ./bin/tramites --json=1 --not-a-flag    → rc 2, 131 bytes (corregido)
$ ./bin/tramites --json=0 --not-a-flag    → rc 2, 0 bytes en stdout
$ ./bin/tramites --not-a-flag             → rc 2, stdout vacío
$ ./bin/tramites                          → ayuda, rc 0
$ CGO_ENABLED=0 go test ./...             → ok
$ bash scripts/check.sh                   → OK
```

## Veredicto

**APROBADO en la primera ronda, con una corrección aplicada.** La tabla de códigos es fiel a §6.3 en
las dos direcciones, el escritor único aguanta en el código y en el binario, y el validador de
esquemas no deja pasar nada de lo que usa. El único hallazgo funcional —`--json=1`— se corrigió antes
de mergear.

### No verificado

La matriz de tres sistemas en Actions: el workflow todavía no ha corrido para esta rama. El
comportamiento de `sources[]` con datos reales: no hay comando que los produzca.

---

# Segunda entrega: T6, salida legible (PR #13)

- **Revisor**: subagente de contexto limpio que midió los 16 goldens con su propia cuenta de celdas y
  comparó el resultado contra los ejemplos de `docs/ARRANQUE.md` §5.2
- **Rondas**: 1

## Lo que aguantó

**Ninguna línea se sale de su ancho**: medido a mano, los 16 ficheros quedan entre una y dos celdas
por debajo de su límite. Sin dependencia del reloj, del locale ni de la zona horaria: los goldens se
regeneran idénticos bajo `TZ=Australia/Sydney`, `TZ=UTC` y `LANG=C`. Los goldens sin color no llevan
ni un escape, y los que llevan color tienen sus secuencias SGR balanceadas.

## Hallazgos

### 1. Las columnas de la semana se desalineaban — blocker — corregido

El defecto que la medición de ancho no puede ver. En el golden de 100 columnas, el jueves 7 caía en
la columna 45 y el jueves 14 en la 42; diciembre acumulaba tres columnas de desfase. Causa: celdas
marcadas de tres celdas y normales de dos, unidas por un espacio.

**Corrección**: cada día ocupa una ranura fija de tres celdas, con el número alineado a la derecha y
el símbolo en la tercera, y el separador se colapsa como en el ejemplo de §5.2. Se añade
`TestCalendarWeekdayColumnsAlign` y `TestCalendarWeekdayHeaderAlignsWithGrid`: si el mismo día de la
semana no cae en la misma columna que el de la semana anterior, o si no cae bajo su nombre en el
encabezado, fallan.

**Verificado por el orquestador** con un comprobador propio que deduce las columnas del encabezado y
comprueba día a día en 100, 60 y 52 columnas: los 62 días de los dos meses caen en su ranura.

*Nota honesta: mis tres primeros intentos de ese comprobador dieron «desalineado» y los tres eran
errores míos —contaban números de la tabla inferior y de los dos meses a la vez—. El defecto original
era real, según el revisor y según el golden anterior; el estado actual está alineado.*

### 2. El modo ASCII era medio ASCII — should-fix — corregido

Los símbolos se sustituían bien, pero quedaba un `·` en el encabezado mientras el calendario imprimía
`-` para el mismo glifo en la misma página.

**Regla fijada**: sin dibujos, emoji ni símbolos no-ASCII, pero **el texto español conserva sus
tildes**: convertir «días» en «dias» sería corromper el idioma del producto. Se aplica en cada punto
de entrada de texto y se fija con `TestASCIIMode`, que comprueba que no hay escapes, que no sobrevive
ningún símbolo no-ASCII y que las tildes siguen ahí.

### 3. La paleta se fijaba en un `init()` global — should-fix — corregido

`lipgloss.SetColorProfile` al importar cambiaba el renderer por defecto del proceso entero: la TUI o
cualquier comando futuro habría perdido su propia detección sin enterarse. Ahora el perfil se fija por
llamada, en un renderer propio, y `Mode.Color` es lo único que decide color en este paquete.

### 4. Nits corregidos

Encabezado con anchura mínima antes de apilar el estado (antes se rompía una letra por línea), el
`2026` huérfano del pie, la coherencia del `Vence:` con dos puntos, y **ocho goldens nuevos a 52
columnas** para que el diseño vertical tenga algo que mirar.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** La medición de ancho estaba bien y no bastaba:
el calendario es la función estrella de §5.2 y sus columnas mentían. Es el mejor argumento que ha dado
este proceso para que el review gate mida lo que el test no mide.

### No verificado

La legibilidad de los layouts verticales por debajo de 60 columnas a ojo humano, más allá del golden a
52; y el aspecto en un terminal real con fuentes distintas de la del entorno de desarrollo.
