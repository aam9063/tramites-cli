# Informe de review: CORE-03

- **Revisor**: subagente de contexto limpio que escribió sus propios programas contra el paquete
  (sonda de FTS5, ataque a la búsqueda, fidelidad, migración y permisos) en un worktree temporal fuera
  del repositorio
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..cf43574` de `tm/CORE-03-store`, más las correcciones de esta ronda

## FTS5 confirmado por segunda vía independiente

El PR afirmaba que `modernc.org/sqlite` v1.61.0 trae FTS5. El revisor no lo leyó: lo comprobó con su
propio programa.

```
sqlite_compileoption_used('ENABLE_FTS5') → 1
CREATE VIRTUAL TABLE … USING fts5(...) → ok
'nino', 'NINO', 'niño', 'cafe', 'CAFÉ' → todos encuentran «El Niño con Café»
```

## Ataque a la búsqueda: nada se rompe

`PADRÓN`, `PADRON`, `CAFÉ`, consultas de dos términos, cadena vacía, solo signos, y una inyección
SQL (`'; --`): cero errores, cero resultados falsos. Y la fidelidad aguanta: `El Niño con Café —
niños, GUÍA «oficial» ☺` se guarda byte a byte, la forma plegada vive **solo** en el índice, y al
borrar el documento se borran sus filas de índice.

## Hallazgos

### 1. `internal/search/doc.go` se quedaba mintiendo — should-fix — corregido

Decía que ese paquete es dueño de la normalización de acentos y mayúsculas. Ahora lo es `store`, que
es quien indexa y quien consulta. El revisor juzgó la decisión correcta —un solo dueño del plegado
evita que índice y consulta se separen— y pidió arreglar el papel. Hecho: el doc dice qué hará
`search` (la consulta y su orden) y qué no (el plegado), y remite a `store`.

### 2. Los permisos `0600` de la base no tenían ningún test — should-fix — corregido

`store.go` aplica `0600` al abrir, pero nada lo comprobaba: una regresión que lo perdiera pasaría el
CI entero en verde. Añadido `TestOpenTightensTheDatabaseFileTo0600`, que abre, afloja los permisos a
`0644` por detrás y **reabre** para exigir que vuelvan a `0600`.

**Honestamente: en esta máquina se salta**, porque los bits POSIX no existen en Windows. Lo
ejercitarán Linux y macOS en la matriz.

### 3. Los reintentos por `SQLITE_BUSY` no tienen test — nit — anotado

La lógica de reintento y la relectura de versión fuera de la transacción son sutiles. Los requisitos
secuenciales se verificaron (crear, reabrir tres veces, y rechazar una versión futura dejando el
fichero byte a byte intacto), pero la concurrencia real no se ha probado. Queda como deuda declarada.

### 4. La búsqueda es por palabra completa — preferencia del revisor, no defecto

`Renovación` no se encuentra buscando `ión`. Nada en el arranque ni en la tarea pide prefijos, y los
ejemplos exigidos (`paro`→`Paro`, `nino`→`niño`) pasan. Se anota: si el producto quiere prefijos, es
`"term"*` en FTS5.

### 5. Palabras clave corruptas degradan en silencio — nit — anotado

Un JSON de palabras clave roto se convierte en lista vacía sin error. El cuerpo del documento sigue
intacto y la búsqueda funciona, pero el silencio no encaja con el espíritu del proyecto. Queda escrito
para cuando exista el primer consumidor.

### Las tres interpretaciones, avaladas

- `Get` devuelve `(_, false, nil)` para ausencia: correcto, la ausencia de una fila no es un fallo del
  programa.
- Los fallos de apertura son `internal`, no `data_missing`: `data_missing` significa «no hay
  instantánea», que es otra cosa y la decidirá `internal/app` con `Count()==0`.
- La normalización vive en `store`: decisión correcta, papel corregido en el hallazgo 1.

## Verificación ejecutada en esta ronda

```
$ go test ./internal/store/ -count=1        → ok
$ go test -run TestOpenTightens -v           → SKIP en Windows (declarado)
$ bash scripts/check.sh                      → OK
$ go vet / staticcheck                        → silencio
```

## Veredicto

**APROBADO en la primera ronda, con dos correcciones aplicadas.** El store guarda el texto literal y
solo pliega en el índice; la búsqueda aguanta el ataque y la migración rechaza una base futura sin
tocarla. Los dos huecos que encontró —el documento que mentía y los permisos sin test— eran de
papelería y de cobertura, no de comportamiento.

### No verificado

Los bits POSIX en Linux y macOS (Windows se salta) y la concurrencia real bajo `SQLITE_BUSY`.
