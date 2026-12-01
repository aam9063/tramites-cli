# CORE-02 · Configuración XDG, permisos y escrituras atómicas

- **Estado**: abierta
- **Depende de**: OPS-01 (cerrada)
- **Criterio de aceptación**: tests con `HOME` temporal

## Specs

### S1 — Alcance

De `docs/ARRANQUE.md` §14, fila CORE-02, literal:

> | CORE-02 | Config XDG, permisos, escrituras atómicas | OPS-01 | Tests con HOME temporal |

### S2 — Dónde vive

De `docs/ARRANQUE.md` §7, literal:

> | Config (ámbitos por defecto, días añadidos, sinks) | `$XDG_CONFIG_HOME/tramites-cli/config.toml` | `0600` |

### S3 — Instantáneas y estado

De `docs/ARRANQUE.md` §7: las instantáneas de datos y las vigilancias viven bajo
`$XDG_DATA_HOME/tramites-cli/`, también con permisos de propietario.

### S4 — Días añadidos por el usuario

De `docs/ARRANQUE.md` §5.3, literal:

> `--extra-inhabil 2027-03-19,2027-06-24` añade fiestas locales u otros días. Se guardan con nombre en la config (`[calendarios.alicante]`) y se marcan en la salida como "añadido por el usuario", nunca como oficial.

### S5 — Escrituras atómicas

Del propio criterio de la tarea: una escritura interrumpida no puede dejar un fichero de config
truncado ni un fichero a medias con el nombre definitivo. Se escribe a un temporal en el mismo
directorio, se hace `fsync` y se renombra.

### S6 — Sin `os` en los paquetes puros

De `docs/ARRANQUE.md` §8.2: `plazos`, `calendar` y `model` no importan `os`. La config sí, y vive en
`internal/config`.

## Tareas

| ID | Tarea | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Resolver rutas XDG con sus valores por defecto (`~/.config`, `~/.local/share`) y permitir override por entorno | S2, S3 | `internal/config/` | — |
| T2 | Cargar y guardar TOML con `go-toml/v2`, con permisos `0600` en el fichero y `0700` en el directorio | S1, S2 | `internal/config/` | — |
| T3 | Escritura atómica: temporal en el mismo directorio, `fsync` del fichero y del directorio, `rename` | S5 | `internal/config/` | — |
| T4 | Modelo de los días añadidos por el usuario con nombre, tal como los guarda §5.3 | S4 | `internal/config/` | — |
| T5 | Tests con `HOME` temporal: rutas, permisos reales en disco, y una escritura interrumpida que no deja basura | S1 | `internal/config/` | — |

## Reglas para quien lo ejecute

- Nada de red, nada de datos de negocio.
- No se toca `internal/model` ni `internal/plazos`.
- Los tests deben comprobar los permisos con `stat`, no solo que el fichero exista.
- El test de escritura interrumpida debe provocar de verdad un fallo a mitad (por ejemplo, con un
  directorio de destino que no permite el rename) y comprobar que el original sigue intacto y que no
  quedan temporales.
- Documentación en español, identificadores y claves en inglés.

## Log

### L1 — Instrucción del propietario, literal (2026-11-30)

> continua. No pares hasta terminar, solo pregunta cuando sea necesario
