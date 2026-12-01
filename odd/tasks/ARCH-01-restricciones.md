# ARCH-01 · Restricciones duras como tests

- **Estado**: abierta
- **Depende de**: OPS-01 (cerrada: esqueleto y `make check`)
- **Criterio de aceptación**: cada regla falla con un ejemplo malo

## Specs

### S1 — Alcance exigido por el backlog

De `docs/ARRANQUE.md` §14, fila ARCH-01, literal:

> | ARCH-01 | Restricciones duras como tests (importaciones, `time.Now` en paquetes puros, stdout solo en `output`) | OPS-01 | Cada regla falla con un ejemplo malo |

### S2 — Las cuatro reglas de capas

De `docs/ARRANQUE.md` §8.2, literal:

> Reglas (test de arquitectura, ARCH-01): solo `internal/source/...` hace HTTP; `cli`, `mcp` y `tui` pasan por `app`; `tui` no importa `cli`; `plazos`, `calendar` y `model` no importan `net/http` ni `os` ni llaman a `time.Now`.

### S3 — stdout solo desde `internal/output`

De `AGENTS.md` §5.1, literal:

> | stdout solo desde `internal/output` | `internal/arch` |

### S4 — Por qué importa

De `AGENTS.md` §5, literal:

> Capas, de más fuerte a más débil: (1) arquitectura y convenciones del código; (2) análisis estático y tests en CI; (3) este archivo; (4) skills; (5) review gate. Las capas 1 y 2 ponen el CI en rojo; las demás se pueden olvidar, así que nada importante descansa solo en ellas.

### S5 — El check ya reservado

De `scripts/check.sh`, el bloque `PENDIENTE` nombra: «arquitectura — import rules as tests (ARCH-01; §8.2 layers, stdout only in output)». Cuando este paquete exista, esa línea deja de ser pendiente.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Paquete `internal/arch` con un analizador que lea los imports reales del módulo (sin ejecutar el binario) | S1, S2 | `internal/arch/` | — |
| T2 | Implementar las cuatro reglas de §8.2 y la de stdout, cada una con su mensaje de error citando la restricción | S2, S3 | `internal/arch/` | — |
| T3 | Por cada regla, un caso malo sintético que el analizador **debe** detectar, y un caso bueno que **no** debe marcar | S1, S4 | `internal/arch/testdata/` | — |
| T4 | Conectar el check en `scripts/check.sh`: deja de ser `PENDIENTE` y pasa a ejecutarse de verdad | S5 | `scripts/check.sh` | — |

## Reglas para quien lo ejecute

- El analizador no ejecuta el binario ni el código analizado: lee imports con `go/parser` y `go/ast`.
- No puede haber falso verde: si el analizador no encuentra paquetes, falla, no aprueba.
- Los casos malos viven en `internal/arch/testdata/` y **no** se compilan como parte del módulo.
- Cada regla cita la restricción de origen en el mensaje de error, con el fichero y el número de línea.
- Nada de red.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario
