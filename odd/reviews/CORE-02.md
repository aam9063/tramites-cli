# Informe de review: CORE-02

- **Revisor**: subagente de contexto limpio que copió el paquete a un directorio de pruebas fuera del
  repositorio y lo llamó directamente, sin pasar por los tests del PR
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..` la rama `tm/CORE-02-config`, más las correcciones de esta ronda

## La regla que importaba: nada de defaults silenciosos

El revisor probó ocho formas de config rota llamando a `Load` con su propio programa:

| Entrada | Resultado |
|---|---|
| clave desconocida (`[weather]`) | `usage`, código 2 |
| tipo equivocado (`days = 5`) | `usage`, 2 |
| fecha imposible (`2027-02-30`) | `usage`, 2 |
| fecha en otro formato (`19/03/2027`) | `usage`, 2 |
| TOML roto | `usage`, 2 |
| día duplicado | `usage`, 2 |
| ruta que es un directorio | `usage`, 2 |
| fichero ausente o solo comentarios | `Default()` sin error — **correcto**: es arranque de cero |

La distinción entre «no hay config» y «hay una config rota» es la que sostiene todo lo demás, y
aguanta.

## La atomicidad también

Orden comprobado en el código y con una provocación real: `Marshal` → `MkdirAll 0700` →
`CreateTemp` en el mismo directorio → `Write` → `Sync` → `Close` → **`Chmod 0600` antes del
`Rename`** → `fsync` del directorio. Con el rename forzado a fallar, el fichero anterior queda byte a
byte idéntico y no sobrevive ningún temporal.

## Hallazgos

### 1. Un directorio preexistente demasiado abierto no se estrechaba — should-fix — corregido

`os.MkdirAll(dir, 0o700)` **no modifica** un directorio que ya existe. Uno creado a mano con 0755 —o
por una versión anterior— se quedaba así: el fichero dentro seguía en 0600, pero el listado de rutas
personales era visible para el grupo y para el resto, mientras `Load` rechazaba un fichero más abierto
que 0600 sin que nadie mirara el directorio.

**Corrección**: `ensurePrivateDir` comprueba el directorio y lo estrecha a 0700, o falla con un
mensaje que dice el comando a ejecutar. En Windows se salta por la misma razón que los tests de bits
POSIX: esos bits no existen.

**Test añadido**: `TestSaveNarrowsAnExistingOpenDirectory`. **Honestamente: en esta máquina no se ha
podido ver el rojo**, porque es Windows y el test se salta; se verá en la matriz de Linux y macOS.
Queda dicho en vez de presentarlo como probado.

### 2. `Save` no validaba antes de escribir — nit — corregido

Se podía escribir atómicamente una config que el propio `Load` rechazaría después. Ahora `Save`
valida primero: es imposible dejar en disco algo que la herramienta no sabría leer.

### 3. El error de fecha salía doble-envuelto — nit — corregido

`usage: config: the config file is not valid: toml: usage: config: "2027-02-30"…`. El tipo y el
código eran correctos; el mensaje, ilegible. `asUsage` ahora desenvuelve un `errs.Error` con
`errors.As` en vez de envolverlo otra vez.

### 4. Tres tests informaban de PASS sin comprobar su aserción — nit — corregido

En Windows hacían `return` en silencio; ahora `t.Skip`, así que el recuento dice la verdad. Lo mismo
en las dos provocaciones de atomicidad cuando la plataforma permite el reemplazo: se marcan como
saltadas en vez de pasar sin haber probado nada.

### 5. El nombre español de la tabla — avalado

La discrepancia aparente con `AGENTS.md` §6.4 no existe: §6.4 habla de «claves JSON», y esto es el
TOML de disco; §5.3 es la regla específica y escribe `[calendarios.alicante]` literalmente. Se
mantiene, y el test fija que `[calendars.*]` se rechaza.

## Verificación ejecutada en esta ronda

```
$ go test ./internal/config/ -count=1     → ok (27 PASS/SKIP)
$ go test -run TestSaveNarrows… -v        → SKIP en Windows (honesto)
$ bash scripts/check.sh                   → OK
$ gofmt -l internal/config/               → limpio
```

## Veredicto

**APROBADO en la primera ronda, con cuatro correcciones aplicadas.** La regla de no caer a defaults y
la atomicidad aguantaron las provocaciones de un revisor que llamó al paquete por su cuenta. El único
hueco real —el directorio demasiado abierto— era justo el que ningún test miraba.

### No verificado

Los bits POSIX en Linux y macOS: esta máquina es Windows y esos tests se saltan. La matriz de CI es la
que los ejercita.
