# Informe de review: OPS-01

- **Revisor**: subagente de contexto limpio, solo lectura, con ejecución de los scripts en un árbol
  de pruebas fuera del repositorio
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..af85984` de `tm/OPS-01-esqueleto`, más las correcciones de esta ronda

## Lo primero: el gate no miente

Era la pregunta que decidía el PR. El revisor no lo leyó: **rompió cosas a propósito** en un árbol de
pruebas y miró el código de salida.

| Falla provocada | Resultado |
|---|---|
| Un `.go` sin gofmt | `gofmt found unformatted files:` → **rc 1** |
| Error de compilación | traza del compilador → **rc 1** |
| Un test que falla | `--- FAIL: TestNope` → **rc 1** |
| Linters ausentes, modo normal | `SKIP: … (CI installs it)` → rc 0, declarado |
| Linters ausentes, `--strict` | `FAIL: staticcheck is required with --strict` → **rc 1** |

Y ninguna línea `PENDIENTE` puede producir éxito ni fallo: la última línea lo dice con esas palabras.
Los checks verdes de verdad hoy son **seis** de los doce: gofmt, build, vet, staticcheck, govulncheck
y tests.

## Hallazgos

### 1. El PR no cumplía su propio gate — should-fix — corregido

El título nombra `OPS-01` y `scripts/require_review.sh` devolvía **rc 1**: no existía
`odd/reviews/OPS-01.md`. `AGENTS.md` §5.1 lo exige. Este documento cierra el círculo, y de paso
demuestra que el script funciona: obligó al PR a traer su informe.

### 2. El job `security` semanal no estaba declarado como ausente — should-fix — corregido

`docs/ARRANQUE.md` §12 promete un job semanal de `govulncheck` y revisión de licencias. No está, y el
comentario de `ci.yml` solo declaraba `live` y `calendar-reminder`. Es exactamente el tipo de hueco
callado que el PR dice combatir. Ahora está declarado, con el motivo (no hay dependencias que vigilar
más allá de cobra) y con la nota de que `govulncheck` ya corre en cada push dentro de `check.sh`.

### 3. «Hoy existen cuatro» era falso — nit — corregido

Son seis. Se corrige en el cuerpo del PR, no en el código: el error era mío al redactarlo.

### 4. `internal/source/doc.go` nombraba paquetes inexistentes — nit — corregido

Decía en presente que existen `internal/source/sia` y `internal/source/dir3`. Ahora dice que no
existen todavía y qué tareas las crean (SRC-01 y SRC-02).

### 5. Idioma en `odd/` y en los mensajes de los scripts — nit — corregido

`odd/reviews/README.md` y `_template.md` estaban en inglés; `AGENTS.md` §6.4 manda español en `odd/`.
Traducidos completos, conservando los encabezados `## Hallazgos` y `## Veredicto` que busca el gate
literalmente. Y el mensaje en español que se había colado dentro de `check-calendars.sh`, que está en
inglés, pasa a inglés.

### 6. Pinning de acciones inconsistente entre los dos workflows — nit — corregido por la vía dura

`release.yml` fija SHAs completas y `ci.yml` usaba etiquetas mutables. El revisor tiene razón en que
el argumento de cadena de suministro aplica a los dos. En vez de solo documentarlo, el job `check`
lleva ahora `permissions: contents: read`: el token no puede escribir nada, así que una etiqueta
comprometida no obtiene más de lo que ya tiene. Queda escrito el porqué de las dos políticas.

### 7. Cita a `§S7`, que no existe — nit — corregido

Era la etiqueta de un spec en `odd/tasks/`, no una sección de `docs/ARRANQUE.md`. Ahora cita
`AGENTS.md` §5.1 con la regla textual.

### 8. `install.sh` imprime mensajes en español — nit — **no aceptado, con motivo**

`AGENTS.md` §6.4 pide los «mensajes de error del programa» en inglés, y el instalador no es el
programa: es la primera cosa que ve una persona antes de tener el binario, y la salida legible del
proyecto es en español. El propio `install.sh` declara la elección en su cabecera. Lo dejo en español
y lo dejo escrito aquí: si el propietario prefiere inglés en el instalador, es un cambio de una línea
por mensaje y no toca nada más.

### 9. El README decía «no data has been downloaded yet» — nit — corregido

Impreciso: `testdata/dir3/` ya tiene fixtures sacadas de descargas reales. Ahora distingue entre no
haber construido la instantánea local y tener fixtures estáticas para tests.

### Fuera del gate, observado

`make golden` sale con 0 ejecutando cero tests, y `make check` no lo invoca. Está declarado en la
ayuda del target como «arguably empty until CORE-01». CORE-01 lo llena.

## Verificación ejecutada en esta ronda

```
$ bash scripts/check.sh            → rc 0 (gofmt, build, vet, staticcheck, govulncheck, test)
$ bash scripts/require_review.sh "<título del PR>"  → rc 0 con este informe presente
$ gofmt -l .                        → vacío
$ bash scripts/test-install.sh      → OK (33 tests)
```

Los cuatro escenarios de `require_review.sh` (sin ID, con ID e informe, con ID sin informe, ID en
minúsculas) dieron 0/0/1/1, y los 21 prefijos del script coinciden uno a uno con `docs/ARRANQUE.md`
§12.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El gate hace lo que promete —se comprobó
rompiendo el árbol a propósito— y el esqueleto no inventa funcionalidad. Lo que fallaba era el
envoltorio: el PR que blinda la puerta de review no traía su informe, y callaba un job ausente. Las
dos cosas dicen lo mismo del proceso: la puerta solo sirve si el que la construye pasa por ella.

### No verificado

La matriz de tres sistemas en GitHub Actions: no se ha ejecutado ningún workflow todavía, y el
resultado real de Linux y macOS se verá en el primer push a `dev`. `make check` no se ha ejecutado
localmente porque `make` no existe en esta máquina; su cuerpo entero es `scripts/check.sh`, que sí se
ejecutó.
