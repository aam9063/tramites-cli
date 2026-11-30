# Informe de review: ARCH-01

- **Revisor**: subagente de contexto limpio, solo lectura, que rompió el módulo en copias de fuera del
  repositorio para atacar el muro
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..358fd08` de `tm/ARCH-01-restricciones`, más las correcciones de esta ronda

## El muro aguanta lo que dice, y falló donde no lo decía

El revisor plantó 16 violaciones en copias fuera del repo. **Catorce las cazó**, incluidas las que un
implementador perezoso se deja: `net/http` con alias, `time.Now` por alias (`import t "time"`), `os`
en `model`, `fmt.Println` por alias, `tui` importando `cli` con la ruta completa del módulo, y
`modernc.org/sqlite` en `mcp`. Sin falsos positivos: `time.Time` sin `Now`, `net/http` dentro de
`source`, `Fprintln` dentro de `output` y los cuatro casos buenos pasan limpios.

Las tres garantías contra el falso verde se verificaron a mano: sin ficheros falla, sin paquetes
falla, y un error de sintaxis en cualquier punto es error duro, nunca salto silencioso.

## Hallazgos

### 1. La regla 2 dejaba pasar `internal/source/sia` y `source/dir3` — **blocker** — corregido

`isInternalPkg` casaba con `internal/source` exacto o sufijo, y **no** con sus subpaquetes. El
revisor plantó `import "internal/source/sia"` en `internal/mcp` y no saltó nada: una capa de puerta
podía leer el SIA directamente y el CI seguía verde. Son justo los dos paquetes que `docs/ARRANQUE.md`
§8.2 nombra por su nombre.

**Corrección**: nueva función `isInside` con alcance de prefijo, la misma que la regla 1 ya usaba, y
caso malo en `testdata/bad/layer_reaches_source_subpackage.go` para que no vuelva.

Probado en rojo y en verde sobre el módulo real, no solo con fixtures:

```
$ # import "internal/source/sia" plantado en internal/mcp
--- FAIL: TestSkeletonModuleIsClean
    arch_test.go:237: internal/mcp/doc.go:7: import of "internal/source/sia" —
    docs/ARRANQUE.md §8.2 (ARCH-01): cli/mcp/tui must consult through internal/app
$ # revertido
ok  github.com/aam9063/tramites-cli/internal/arch
```

### 2. La regla 2 era más estrecha que el texto y no lo declaraba — should-fix — corregido

Solo prohibía `source`, `store` y el driver de SQLite. `internal/cli` importando `internal/search`
pasaba sin ruido. Se amplía a `source` (con subpaquetes), `store`, `search`, `plazos` y `calendar`, y
se declara lo que la regla hace y lo que no: exige **no saltarse `app`**, no exige importarlo. Una
capa de puerta sin imports la cumple, que es lo correcto para un esqueleto.

### 3. El comentario de `checkStdout` prometía más de lo que comprobaba — should-fix — corregido

Decía que cubría las variantes `S`/`F` por prefijo de nombre; el código comprueba
`HasPrefix(Name, "Print")`, que por construcción excluye `Sprint*` y `Fprint*`. El revisor lo probó:
`fmt.Fprintln(w)`, `fmt.Fprintf(w)` y `fmt.Fprint(w)` en `internal/cli` no disparaban nada.

**Corrección**: el comentario dice ahora qué se detecta —`fmt.Print`, `Printf`, `Println`,
`os.Stdout`, `print`/`println` y `OutOrStdout`— y declara el límite con su motivo: `Sprint` no escribe
nada, y `Fprint` escribe en el writer que recibe, que la sintaxis no puede resolver. Es el límite de
flujo de datos, escrito en vez de disimulado.

### 4. La declaración de límites estaba incompleta — should-fix — corregido

El PR declaraba tres límites y faltaban dos reales: los ficheros `_test.go` quedan fuera del análisis,
y `Fprint*` no se sigue. Los cinco están ahora en el comentario del código y en el cuerpo del PR.

### 5. Los `_test.go` no se analizan y no se decía — nit — declarado

Un `time.Now()` en `internal/plazos/x_test.go` no se marca. Es defendible —un test pasa fechas a
propósito— pero tenía que estar dicho. Ahora lo está.

### 6. La prueba de «sin paquetes» solo cubría una rama — nit — corregido

Solo probaba la falta de `go.mod`. Añadida `TestCheckModuleRootWithNoPackagesRefusesGreen`: un módulo
con `go.mod` y cero paquetes también falla.

### 7. El paso del gate dependía de la caché de `go test` — nit — corregido

El analizador lee fuentes que Go no considera entradas de compilación. El revisor no consiguió un
falso verde, pero el paso pasa a `go test -count=1 ./internal/arch/` y deja de depender de la política
de caché.

### 8. `watch` y la cita del documento — nit — corregido en el documento

La regla 2 incluye `internal/watch`, que §8.2 no nombraba. La extensión es razonable —`internal/app`
la menciona bajo ARCH-01— y ahora también la nombra el documento, así que la cita es cierta. Y la
lista de paquetes que el test exige haber visto incluye `search` y `watch`, que faltaban.

## Verificación ejecutada en esta ronda

```
$ go test ./internal/arch/ -v      → 8 PASS
$ bash scripts/check.sh            → rc 0
$ gofmt -l internal/arch/          → vacío
$ # violación plantada en el módulo real (net/http en search, source/sia en mcp)
    → rojo con fichero, línea e import; revertida → verde
```

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El analizador caza catorce de dieciséis
ataques y no da falsos positivos, pero dejaba abierta la puerta que el propio documento nombra —los
subpaquetes de `source`— y prometía en un comentario una comprobación que no hacía. Las dos cosas son
la misma lección: un muro solo vale por el hueco que no tiene.

### No verificado

Que la matriz de tres sistemas esté verde en GitHub Actions: no se ha ejecutado ningún workflow. El
comportamiento del analizador bajo `GOOS` distinto: solo se ejecutó en Windows.
