# SPIKE-03b · Calendarios autonómicos, tanda 1

- **Estado**: abierta
- **Depende de**: SPIKE-03 (cerrada: AGE 2026 y 2027), CAL-01 (cerrada: el formato y su validador)
- **Criterio de aceptación**: `data/calendarios/` revisado por el propietario, cada día con su URL

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila SPIKE-03, literal:

> | SPIKE-03 | Calendarios: transcribir AGE 2026 y 2027 y las 19 comunidades de 2026 y las que ya tengan 2027, cada día con su URL; comprobar cada enlace a mano | | `data/calendarios/` revisado por ti |

La AGE está hecha. Esta tanda cubre **cinco comunidades de 2026**: Andalucía, Aragón, Asturias,
Canarias y Cantabria. Las siguientes, en tandas del mismo tamaño: son 19 revisiones humanas de
enlaces y meterlas en un solo PR garantiza que nadie las revise.

### S2 — El formato ya existe y no se negocia

De CAL-01: un YAML por año y ámbito en `data/calendarios/<año>/<ámbito>.yaml`, con `scope`, `year`,
`source`, **`weekly_non_working` obligatorio**, y `days[]` donde cada día lleva `date`, `reason` y su
propia `url`. El validador de `internal/calendar` los comprueba en CI.

### S3 — Nunca inventar un día inhábil

De `AGENTS.md` §4: «un día inhábil solo existe si está en `data/calendarios/` con su URL oficial.
Nunca añadas uno de memoria».

### S4 — Las fiestas de ámbito nacional también cuentan

La resolución autonómica declara sus propias fiestas, pero el 1 de enero, el 6 de enero, el Viernes
Santo, el 1 de mayo, el 15 de agosto, el 12 de octubre, el 1 de noviembre, el 6 y el 8 de diciembre
son nacionales: si la resolución autonómica no las repite, van igualmente en el fichero con la URL de
la resolución autonómica o con la de la AGE, diciendo cuál.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Localizar la resolución oficial de cada una de las cinco comunidades y verificar que el enlace lleva a lo que dice | S1, S3 | — | — |
| T2 | Transcribir cada calendario a `data/calendarios/2026/<ámbito>.yaml` con la forma que exige CAL-01 | S2 | `data/calendarios/2026/` | — |
| T3 | Escribir la lista de lo no verificado: enlaces muertos, comunidades sin resolución localizada | S1, S3 | `docs/fuentes.md#calendarios` | — |

## Reglas para quien lo ejecute

- Un día entra solo si aparece **literalmente** en la resolución citada. Si no se puede leer, no entra.
- Cada día lleva su URL. No vale una URL en la cabecera.
- El ámbito se escribe en el campo `scope`. Usa un token estable y en inglés para cada comunidad
  (`region:AN`, `region:AR`, `region:AS`, `region:CN`, `region:CB`), y dilo en el informe para que
  CMD-01 pueda casarlo con `--scope`.
- No copies la lista de festivos de memoria ni de otro año: cada comunidad y cada año se leen de su
  resolución.
- Los ficheros deben pasar el validador: `bash scripts/check-calendars.sh`.
- Cortesía: `User-Agent` honesto, una petición cada vez, parar ante 429, 403 o reto.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario
