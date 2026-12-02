# ADR 0002 · macOS fuera del gate que bloquea, a demanda

- **Fecha**: 2026-12-02
- **Estado**: aceptado por el propietario
- **Reemplaza a**: la fila de `AGENTS.md` §5.1 que exigía la matriz de CI en los tres sistemas

## Contexto

`ci.yml` corría `make check` en `ubuntu-latest`, `macos-latest` y `windows-latest`, y las tres
comprobaciones eran **requeridas** por el ruleset de `dev` (`review-report` aparte). Los runners de
macOS no fallaban por el código: se encolaban tarde y, al menos una vez, el trabajo se canceló a los
15 minutos y un segundo sin haber ejecutado un solo paso (`run 46682489401`, 2026-12-01: el runner
anotó que no consiguió adquirir la máquina tras varios intentos). El efecto era un PR bloqueado
por un check que desde Linux o Windows no se puede diagnosticar ni arreglar.

Los otros dos sistemas cubren el gate de verdad: es el mismo `scripts/check.sh`, y `release.yml`
cruza a `darwin` con `CGO_ENABLED=0`, así que el binario para macOS se sigue produciendo.

## Decisión

1. `ci.yml` corre la matriz en **Linux y Windows**.
2. `ci-macos.yml` corre el mismo `make check` en `macos-latest` cuando alguien **pide la señal**,
   y solo entonces: se dispara con la etiqueta `ci-macos` en un PR, y también a mano
   (`workflow_dispatch`) en cuanto el fichero esté en la rama por defecto, que es lo que GitHub
   exige para lanzarlo. La etiqueta es una petición, nunca un check requerido: no puede bloquear
   un merge. Sirve para quien tenga un Mac —propietario o colaborador— y para comprobar un cambio
   que toque algo específico de macOS.
3. El check de macOS **deja de ser requerido** en el ruleset de `dev` y `main`: un check requerido
   que no se lanza nunca bloquea para siempre.
4. Las releases siguen publicando `darwin` (amd64 y arm64) con GoReleaser.

## Consecuencias

- **Lo que se pierde**: la CI ya no detecta por sí sola una regresión que solo aparezca en macOS
  (rutas, permisos, `bash` 3.2, finales de línea). Quien mantenga el proyecto en Linux o Windows no
  la verá hasta que alguien con un Mac lance `ci-macos.yml` o `make check` en su máquina.
- **Lo que se gana**: los PR dejan de esperar un runner que a veces no llega, y el gate que sí
  bloquea es reproducible desde donde se trabaja.
- **Cómo se revierte**: devolver `macos-latest` a la matriz de `ci.yml` y volver a marcar el check
  como requerido en el ruleset. Son dos cambios y ninguno toca código.
- `scripts/require_review.sh` y `scripts/check*.sh` siguen escribiéndose portables (`bash` 3.2,
  sin utilidades GNU), porque el macOS de un colaborador es un destino real aunque no sea un gate.
