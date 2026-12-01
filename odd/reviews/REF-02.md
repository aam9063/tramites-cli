# Informe de review: REF-02

- **Revisores**: (1) `gentle-ai-verify`, subagente independiente de contexto limpio y solo lectura,
  que esta vez **sí terminó** (la primera tentativa de la sesión se colgó y esta se le dio con reglas
  duras: nada de `git archive`/`tar`/`cp -r`/`make`, y cualquier comando de más de 60 s se mata y se
  reporta); (2) el agente orquestador, ejecutando el binario.
- **Fecha**: 2026-12-01
- **Alcance revisado**: `dev..` sobre `tm/REF-02-calendar-missing` — `internal/plazos/compute.go`,
  `internal/app/deadline.go`, sus tests y el test de CLI espejo. Paquete de riesgo alto
  (`AGENTS.md` §5.4): `internal/plazos`.
- La revisión nativa de RDD de esta entrega se salta por la disposición registrada en
  `odd/tasks/AGENT-01a-cli-spec.md` (L6): la autoridad ofrecida deriva su base del commit inicial de
  `main`, no de `dev`.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| major · corregido | internal/app/deadline.go `calendarMissingError` | El fallback `missing == 0` degradaba a un `calendar_missing` (código 4) un estado que significa que la comprobación de cobertura y el camino del motor **no coinciden**: eso es un defecto de `app`, no un dato que falte, y culpaba a los datos. | Como en el hermano `calendar` (`calendar.go:150-153`): ahora es `errs.Internal` con «Report this: the coverage check and the walk must agree». Corregido en la ronda de review. |
| minor · corregido | internal/cli/deadline_test.go | La propiedad «solo se nombra el ámbito que de verdad carece del año» no estaba fijada: una regresión que nombrara todos los ámbitos entraría en verde. | Test nuevo con `state,region:AN` y 2027 (state transcrito, region:AN no): exige `region:AN` y prohíbe `state`. Añadido en la ronda de review. |
| note | internal/app/deadline.go | La maquinaria multi-año (`seenYear` + `sort.Ints`) es inalcanzable hoy: cada fallo retorna en la primera consulta, así que `Unanswered` lleva un solo día. | Se deja: es generalidad barata y correcta, y quien lea el campo merece que no le sorprenda. Declarada aquí, no «cubierta». |
| note | internal/app/deadline.go | El fallback de `Unanswered` vacío (aviso del motor) es inalcanzable por la interfaz pública. | Se deja: prefiere el texto del motor antes que suponer un año, que es la restricción de la spec. |

Comprobado y **sin** hallazgo, ejecutando el binario de la rama:

```
$ ./bin/tramites.exe deadline --from 2027-03-10 --amount 3 --unit business_days --scope region:AN --json
… "no non-working-day calendar is transcribed for 2027 in region:AN, so the engine cannot say
   whether 2027-03-11 is working" …                                                          exit=4

$ ./bin/tramites.exe deadline --from 2028-01-10 --amount 3 --unit business_days --scope state,region:AN --json
… "for 2028 in state, region:AN, so the engine cannot say whether 2028-01-11 is working"     exit=4

$ ./bin/tramites.exe deadline --from 2027-01-10 --amount 3 --unit business_days --scope state,region:AN --json
… "for 2027 in region:AN, …"   (solo el que carece del año, no state)                        exit=4

$ ./bin/tramites.exe calendar --year 2027 --scope region:AN --json
… "no non-working-day calendar is transcribed for 2027 in region:AN"   (sin cambios)         exit=4
```

- Los avisos del motor **no cambiaron de texto**, así que los 25 goldens de `deadline` siguen byte a
  byte y el sobre JSON no se movió; `git diff dev..HEAD -- testdata/ data/` vacío, confirmado por el
  revisor independiente.
- `internal/plazos` sigue sin conocer tokens de ámbito: los compone `app` con `yearCovered`, la misma
  regla de cobertura que usa `calendar`, sin duplicarla.

## Veredicto

**Aprobado**: el mensaje de `deadline` nombra año, ámbito(s) y día; `calendar` no cambió; los dos
hallazgos del revisor independiente están corregidos con test. Queda una condición declarada que este
informe no tapa: la revisión nativa de RDD se saltó por la decisión del propietario sobre el
candidato mal derivado.

### No verificado

- El caso de presentación electrónica por horas (§3.2) que provoca el fallo en el día de
  presentación: sus tests son del motor; por CLI no es alcanzable porque `--unit hours` se rechaza.
- Los dos fallbacks, declarados inalcanzables por la interfaz pública.
- El runner de macOS/Windows del CI: lo dirá el PR.
- **Deriva documental preexistente** que el revisor encontró al pasar: `docs/ARRANQUE.md:303` muestra
  un mensaje en español y una pista con `--assume-national-only` que el binario no sirve ni antes ni
  después de este cambio. No es de este PR; queda como `REF-05` en `odd/backlog.md`.
