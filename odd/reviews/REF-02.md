# Informe de review: REF-02

- **Revisor**: el agente orquestador, con verificación ejecutada en el binario. La revisión
  independiente de contexto limpio se pidió y **volvió a colgarse**; queda declarada abajo. La
  revisión nativa de RDD de esta entrega se salta por la disposición registrada en
  `odd/tasks/AGENT-01a-cli-spec.md` (L6): la autoridad ofrecida deriva su base del commit inicial de
  `main`, no de `dev`.
- **Fecha**: 2026-12-01
- **Alcance revisado**: `dev..` sobre `tm/REF-02-calendar-missing` — `internal/plazos/compute.go`,
  `internal/app/deadline.go`, sus tests y el test de CLI espejo. Paquete de riesgo alto
  (`AGENTS.md` §5.4): `internal/plazos`.

## Hallazgos

| Severidad | Fichero:línea | Hallazgo | Propuesta |
|---|---|---|---|
| minor | internal/app/deadline.go `calendarMissingMessage` | La rama defensiva (`len(missing) == 0` → aviso del motor) es **inalcanzable por la interfaz pública**: los buscadores se construyen a partir de `loaded`. No tiene test posible sin inventar un estado imposible. | Aceptada como defensa: conserva el mensaje antiguo en vez de suponer un año. Queda anotada aquí, no «cubierta». |
| minor | internal/app/deadline.go `calendarMissingMessage` | La forma **multi-año** («for 2026, 2027 in …») no tiene test: haría falta un cómputo que cruce el año con los dos años sin transcribir. | Aceptada: es la extensión natural del mensaje de `calendar`, y el caso de un año sí está fijado por test y por binario. |
| nit | internal/plazos/compute.go `withCalendarMissing` | El prefijo del aviso se poda con `string(plazos.StatusCalendarMissing)+": "`; acopla el texto al nombre del estado, que es lo correcto, pero el formato del aviso sigue siendo una cadena. | Ninguna: estructurar el aviso entero es un cambio de contrato que nadie pidió. |

Comprobado y **sin** hallazgo, ejecutando el binario de la rama:

```
$ ./bin/tramites.exe deadline --from 2027-03-10 --amount 3 --unit business_days --scope region:AN --json
{"error":{"type":"calendar_missing","message":"no non-working-day calendar is transcribed for 2027
 in region:AN, so the engine cannot say whether 2027-03-11 is working","exit_code":4,...}}   exit=4

$ ./bin/tramites.exe deadline --from 2028-01-10 --amount 3 --unit business_days --scope state,region:AN --json
… "for 2028 in state, region:AN, so the engine cannot say whether 2028-01-11 is working"      exit=4

$ ./bin/tramites.exe calendar --year 2027 --scope region:AN --json
… "no non-working-day calendar is transcribed for 2027 in region:AN"   (sin cambios)          exit=4
```

- Los avisos del motor **no cambiaron de texto**: los goldens de `deadline`
  (`testdata/render/cmd-deadline-envelope.json` y los 12 renders) siguen byte a byte, así que el
  sobre JSON no se movió (S-restr.).
- `testdata/plazos/` y `data/calendarios/` intactos: `make check` corre los 37 casos de referencia y
  la validación de calendarios en verde.
- `internal/plazos` sigue sin conocer tokens de ámbito: el ámbito lo compone `app` con `yearCovered`,
  la misma regla de cobertura que usa `calendar`, sin duplicarla.

## Veredicto

**Aprobado**: el mensaje de `deadline` nombra año, ámbito(s) y día, y `calendar` no cambió. Tres
notas menores, ninguna bloqueante, y dos condiciones declaradas —revisor independiente no disponible
y nativa saltada por decisión del propietario— que no las tapa este informe.

### No verificado

- El caso de presentación electrónica por horas (§3.2) que provoca el fallo en el día de
  presentación: sus tests son del motor; por CLI no es alcanzable porque `--unit hours` se rechaza.
- La forma multi-año del mensaje, como se dijo arriba.
- El runner de macOS/Windows del CI: lo dirá el PR.
