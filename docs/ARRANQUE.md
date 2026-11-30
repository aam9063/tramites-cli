# tramites-cli: documento de arranque

Versión 0.1 · 28 de noviembre de 2026 · Estado: diseño. Ningún código de este documento se ha ejecutado todavía.

> Este documento es la fuente de verdad para crear el repositorio. Lo leen tus agentes en gentle-shell (Pi) con ODD y RDD. Si algo de aquí contradice a `AGENTS.md`, manda `AGENTS.md` y se corrige este documento en un PR. La plantilla de proyecto es **trafico-cli** (`github.com/aam9063/trafico-cli`, commit `4e5d19d`): lo que allí ya funciona se copia y se adapta.

**Por qué este proyecto.** Reforma Digital (`github.com/samuelcorsan/reforma-digital`) quiere que relacionarse con la Administración sea más claro: encontrar el trámite, entender cada paso. Tiene 17 servidores MCP de datos públicos (y uno es un port de tu trafico-cli), pero **ninguno cubre el catálogo oficial de trámites, el directorio de oficinas ni el cómputo de plazos**. Su búsqueda de trámites se apoya en búsqueda web sobre dominios oficiales. tramites-cli llena ese hueco con datos públicos y cálculo determinista, y se diseña para que ellos lo puedan portar igual que hicieron con trafico-cli.

---

## 0. Cómo usar este documento

1. Haz la Ola 0 (sección 14): harness, repo con `main` y `dev`, puerta legal (H-03) y los cuatro spikes.
2. Crea el repo `aam9063/tramites-cli` con `dev` como rama por defecto. Copia este archivo como `docs/ARRANQUE.md`, el `AGENTS.md` que lo acompaña a la raíz y un `CLAUDE.md` que contenga solo `@AGENTS.md`.
3. Abre gentle-shell en la carpeta del repo y pega el prompt de la sección 16.
4. Autoriza ola por ola. Los agentes commitean, pushean, abren el PR contra `dev` y lo mergean con el CI en verde. **`main` solo la mueves tú.**

---

## 1. Qué es y para qué sirve

**tramites-cli** es una herramienta de línea de comandos open source (MIT), un único binario en Go, que responde a tres preguntas de cualquiera que tenga que hacer algo con la Administración:

1. **¿Qué trámite es?** Busca en el catálogo oficial de procedimientos (SIA) y muestra su ficha: organismo, requisitos, cómo se inicia, efecto del silencio, nivel de tramitación electrónica, sistema de identificación y enlace oficial.
2. **¿Dónde lo presento?** Busca oficinas y unidades del Directorio Común (DIR3): oficinas de registro y atención, con su organismo y su jerarquía.
3. **¿Cuándo vence?** Calcula plazos administrativos (días hábiles, naturales, meses, años) con los calendarios oficiales de días inhábiles, y **explica cada paso del cálculo**.

Se sirve en cuatro presentaciones que leen todas por `internal/app`, igual que trafico-cli:

- **texto legible** en español, bien formateado, por defecto;
- **`--json`**, un único valor JSON con contrato estable;
- **MCP** (`tramites mcp`, stdio) para hablarle en lenguaje natural desde Claude, Cursor, Codex o Pi;
- **TUI** (`tramites` sin argumentos en una terminal) con banner, menú y vistas navegables.

Ejemplos de uso real con un agente:

- "Me han notificado hoy una resolución y tengo un mes para recurrir. ¿Cuándo vence?"
- "Tengo 10 días hábiles desde el 22 de diciembre para subsanar en un trámite de la Generalitat Valenciana. ¿Qué días no cuentan?"
- "¿Qué trámite necesito para pedir la prestación por nacimiento? ¿Se puede hacer online y con qué identificación?"
- "¿Qué oficinas de registro de la Administración del Estado hay en Alicante?"
- "¿A qué ministerio pertenece la unidad E04990101?"

### 1.1 Lo que NO hace (no objetivos)

- **No tramita nada.** No inicia, presenta ni consulta expedientes. No usa certificados ni Cl@ve. Enlaza a la sede oficial.
- **No es asesoramiento jurídico.** El cálculo de plazos es orientativo y muestra sus reglas y fuentes; manda lo que diga la notificación y el órgano. Se dice en el README, en `doctor`, en la skill, en el MCP y al pie de cada cálculo.
- **No calcula plazos procesales (judiciales)** en la v1. Siguen otra ley (por ejemplo, agosto inhábil) y quedan fuera (D-05).
- **No cubre fiestas locales automáticamente** en la v1: se pueden añadir a mano (5.3).
- **No es oficial** ni está vinculado a ninguna Administración, ni a Reforma Digital (2.6).
- **No lleva un LLM dentro.** Búsqueda local determinista y cálculo puro; el agente razona.

### 1.2 Qué existe ya

Búsqueda hecha el 28-11-2026 (no exhaustiva):

| Qué | Límite |
|---|---|
| Buscador de trámites del Punto de Acceso General (`administracion.gob.es`), con exportación CSV y XML | Web; sin API documentada; exportación limitada a 10.000 resultados por consulta |
| Buscador de oficinas del Punto de Acceso General | Web |
| Ficha de DIR3 en datos.gob.es y descargas en el Centro de Transferencia de Tecnología | Ficheros; nadie los sirve a agentes |
| Calendarios de días inhábiles en `administracion.gob.es` | PDF y enlaces a boletines; sin formato legible por máquina |
| Reforma Digital: 17 MCP públicos (Congreso, BOE, BORME, INE, Catastro, Ayuntamientos, tráfico...) | Ninguno de trámites, oficinas ni plazos |

No he encontrado ninguna CLI ni servidor MCP que haga esto. Repite la búsqueda antes de publicar (QA-01).

---

## 2. Las fuentes de datos

### 2.1 Trámites: SIA

- **Qué es (confirmado).** El SIA cumple la obligación de las administraciones de publicar y mantener actualizada la relación de sus procedimientos (artículo 21.4 de la Ley 39/2015). Se consulta en el buscador de trámites del Punto de Acceso General, que filtra por materias, ámbito y código SIA.
- **Cobertura (confirmado en el buscador).** Ámbitos: Administración del Estado, Autonómica, Local, Universidades y Otras Instituciones; filtro por las 17 comunidades más Ceuta y Melilla; unas 35 materias; búsqueda libre y por código SIA numérico.
- **Exportación (confirmado en el buscador).** CSV y XML, **máximo 10.000 resultados** por descarga. En CSV se eligen hasta 25 campos: código de administración, ámbito, código SIA, comunidad, departamento, denominación, descripción, enlace web, efecto del silencio, forma de iniciación, materias, ministerio, nivel de administración electrónica, normativa, si pone fin a la vía administrativa, requisitos, tipo de trámite, tipología, unidad gestora y sistema de identificación. **La exportación la hace una persona desde el navegador** (ver 2.4): la CLI la consume con `data import <csv>`.
- **No confirmado (SPIKE-01).** Bajo qué URL se sirve la exportación (si bajo `/buscador` o fuera, que es lo que decide si puede automatizarse), los parámetros de esa exportación (la página no los documenta), si existe una descarga completa o una API, cómo se parte el catálogo en exportaciones de menos de 10.000 resultados **hechas a mano** desde el buscador y con qué frecuencia cambia.

### 2.2 Oficinas y unidades: DIR3

- **Qué es (confirmado).** Inventario común de unidades orgánicas, organismos públicos, oficinas asociadas y unidades de gestión económica de toda la Administración. En 2016 tenía más de 77.000 unidades y 5.900 oficinas del Estado, las comunidades y la administración local.
- **Publicación (verificado el 2026-11-30, SPIKE-02).** Ficha del Ministerio de Hacienda en `datos.gob.es` (`e05251701-directorio-comun-de-unidades-organicas-y-oficinas-dir3`). Declara **17 distribuciones, todas XLSX**, servidas desde `administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/…`: los listados de unidades y de UGEP por nivel de administración, más siete catálogos de apoyo (localidades, países, provincias, tipos de entidad pública, tipos de unidad orgánica, comunidades autónomas y servicios de oficinas). **Ya no se publica el listado en RDF/XML**: esa distribución no aparece en la ficha ni la sirve la página de descargas. Consecuencia para el parser: se leen XLSX, no RDF/XML.
- **Cortesía y ruta de descarga (verificado el 2026-11-30).** `administracionelectronica.gob.es/ctt/dir3/descargas` es una carcasa genérica de la aplicación: no lista los ficheros. El descargador apunta a las URLs de la ficha, no a esa página.
- **Campos de las oficinas (verificado el 2026-11-30).** La descarga **no trae oficinas**: trae unidades orgánicas, unidades de gestión económica y los catálogos de apoyo. No hay dirección, teléfono ni horario de oficinas en los ficheros. Lo único relacionado con oficinas es el catálogo de servicios (registro, atención, etc.), que no las localiza.
- **Cadencia (sin confirmar).** La ficha no declara periodicidad; hay una nota del Ministerio de 2023 que dice aproximadamente mensual y una noticia del CTT de 2016 que decía semanal. **No se da por buena ninguna de las dos**: se comprueba con el job nocturno.
- **Licencia (verificado el 2026-11-30).** La ficha no declara condiciones especiales; cada distribución remite al aviso legal del PAe, cuya atribución obligatoria recoge `docs/legal.md` §4.
- **Detalle completo:** `docs/fuentes.md#dir3`, con tamaños, campos por fichero y trampas del parser. Las fixtures recortadas están en `testdata/dir3/`.

### 2.3 Plazos: calendarios de días inhábiles y reglas

- **Reglas (confirmado en `administracion.gob.es`, artículos 30 y 31 de la Ley 39/2015):**
  - Días: hábiles por defecto, sin sábados, domingos ni festivos; naturales solo si se dice expresamente. Se cuenta desde el día siguiente a la notificación, la publicación o el silencio.
  - Meses y años: desde el día siguiente a la notificación, terminan el mismo día del mes o año de vencimiento; si ese día no existe, el último día del mes.
  - Si el último día es inhábil, el plazo pasa al siguiente hábil.
  - Si un día es hábil donde vive el interesado e inhábil en la sede del órgano, o al revés, cuenta como inhábil.
  - Una presentación electrónica en día inhábil se entiende hecha a primera hora del siguiente hábil, salvo norma en contra.
  - Horas: hábiles las de un día hábil; más de 24 horas se expresa en días.
  - Ampliación: hasta la mitad del plazo, antes de que venza (art. 32.1, fuera del alcance de `docs/plazos.md`, que solo transcribe el 30 y el 31); los plazos de recurso en general no se amplían. **Aviso (SPIKE-04, 2026-11-30): la segunda mitad de esta regla no tiene respaldo en el texto.** Los artículos 30, 31 y 32 leídos en el BOE no contienen ninguna excepción para los plazos de recurso. La CLI devuelve `pending_human_decision` en esos casos (ficha PLZ‑30) hasta que el propietario decida: aportar la norma que lo diga o retirar la regla. Detalle en `docs/plazos.md` §3.1.**
- **Calendario de la Administración General del Estado (confirmado).** Lo publica cada año en el BOE la Secretaría de Estado de Función Pública; el de 2027 salió el 14 de noviembre de 2026, basado en la relación de fiestas laborales de 2027 publicada en el BOE del 13 de octubre de 2026. `administracion.gob.es` lista los calendarios de 2021 a 2027.
- **Calendarios autonómicos (confirmado que existen; formato no).** Cada comunidad publica el suyo en su boletín; `administracion.gob.es` enlaza los de 2026 de las 19. Hay un enlace erróneo (el de Castilla y León apunta a un PDF del BOPA de Asturias): por eso cada dato lleva su fuente comprobada a mano.
- **Formato (confirmado).** PDF y páginas del BOE; **ningún ICS ni CSV**. Por eso los calendarios se transcriben a `data/calendarios/<año>/<ámbito>.yaml`, **con la URL de la resolución oficial en cada día**, revisados por ti, y se compilan en el binario.
- **Fiestas locales.** No hay fuente única: fuera de la v1 salvo como días añadidos por el usuario (`--extra-inhabil`).

### 2.4 Condiciones de reutilización

- **BOE (confirmado).** Reutilización libre con cita: "Fuente de los datos: Agencia Estatal Boletín Oficial del Estado" o, si se transforma, "Basado en datos de la Agencia Estatal Boletín Oficial del Estado". Sin sugerir carácter oficial ni respaldo.
- **`administracion.gob.es` (confirmado).** Su aviso legal prohíbe reproducir los contenidos sin citar su origen o pedir autorización, y dice que la información procede de fuentes públicas. Se cumple citando el origen en cada respuesta.
- **Acceso automatizado al buscador: decidido en H-03 (2026-11-30), `docs/legal.md`.** El aviso legal no lo menciona, pero el `robots.txt` del portal sí y es explícito: abre todo el sitio a cualquier bot y «Se exceptua la URI /buscador». **No está verificado si la exportación CSV/XML se sirve bajo esa ruta o fuera de ella**: es la primera pregunta de SPIKE-01 y una de las que van en la consulta. Mientras no haya respuesta, la ruta se trata como vedada. **Decisión: opción B.** Se redacta y se enviará la consulta escrita a la Dirección General de Gobernanza Pública, y entre tanto el SIA **no se descarga**: entra por `data import <csv>` con el fichero que exporta una persona desde su navegador. La consulta está redactada en `docs/consulta-sia.md`, pendiente de envío.
- **datos.gob.es (confirmado).** Las condiciones generales permiten la reutilización comercial y no comercial, prohíben desnaturalizar la información y obligan a conservar los metadatos de fecha de actualización. H-03 confirma esas condiciones para el catálogo y para los ficheros servidos por el PAe; **la ficha concreta del conjunto DIR3 sigue pendiente de SPIKE-02**, no la ha confirmado H-03.

### 2.5 Cortesía

- La **descarga en bloque** existe solo para DIR3 (y para los calendarios del BOE): `tramites data update` baja **DIR3** a una base SQLite. **El SIA no se descarga** (2.4): entra por `data import <csv>`. Las búsquedas no tocan la red.
- Por defecto, actualización como mucho una vez al día; `data update` respeta ese mínimo salvo `--force`.
- Ritmo máximo de **1 petición por minuto**, dentro de la ventana **01:00-06:45 GMT**, como pide el `robots.txt` del portal: `Crawl-delay: 60`, `Visit-time: 0100-0645`, `Request-rate: 1/1m`. La regla anterior de este documento (1 petición por segundo) era 60 veces más rápida que lo que la fuente declara aceptar y se corrigió en H-03. `User-Agent` honesto (`tramites-cli/<versión> (+URL del repo)`), nunca un correo personal.
- Ante `429`, `403` o un reto: parar y devolver `rate_limited` o `blocked`.

### 2.6 Marca y procedencia

- README, `doctor`, skill, MCP y TUI dicen: **"Proyecto independiente, sin vinculación con ninguna Administración. No es asesoramiento jurídico."**
- **Sin escudos, logos ni colores institucionales.** El banner de la TUI es un dibujo propio.
- Cada respuesta lleva `sources[]` con nombre, URL, fecha de descarga y fecha de actualización de la fuente.

---

## 3. Principios no negociables

| ID | Principio |
|---|---|
| P-01 | **stdout solo datos.** Texto legible por defecto; con `--json`, un único valor JSON. Diagnóstico solo en stderr. |
| P-02 | **Solo lectura.** No se tramita, no se envía, no se usan credenciales. |
| P-03 | **Cortesía** (2.5). Nunca se eluden límites ni bloqueos. |
| P-04 | **Fidelidad.** Los textos del SIA y DIR3 se conservan tal cual; lo que la fuente no trae es `null`. Nada se reescribe ni resume en la CLI. |
| P-05 | **Procedencia visible.** `sources[]` en cada respuesta, con la cita exigida por cada fuente y `not_affiliated: true`. |
| P-06 | **Frescura visible.** `meta.data_as_of` (fecha de la instantánea local) y advertencia si tiene más de 31 días. |
| P-07 | **Plazos explicables.** Todo cálculo devuelve la regla aplicada, el día de inicio, cada día inhábil saltado con su motivo y fuente, y el vencimiento. Sin explicación, no hay resultado. |
| P-08 | **Nunca inventar un calendario.** Si el plazo cruza un año o un ámbito sin calendario transcrito, error `calendar_missing` salvo `--assume-national-only`, que marca el resultado como `assumed`. |
| P-09 | **Sin asesoramiento.** Ningún texto dice "puedes recurrir", "te conviene" ni interpreta un caso concreto. |
| P-10 | **Contrato estable.** JSON con `schema_version`; cambios en PR aparte. El MCP devuelve el mismo JSON que `--json`. |
| P-11 | **Tests sin red.** Fixtures reales recortadas; la red solo en el job nocturno y en `make live`. |
| P-12 | **Portable.** El motor de plazos y sus casos de referencia (`testdata/plazos/*.json`) son independientes del lenguaje, para que un port (por ejemplo a TypeScript en Reforma Digital) los reutilice tal cual. |
| P-13 | **Verificar, no suponer** (AGENTS.md §0). Ninguna tarea se cierra sin ejecutar el binario y adjuntar la evidencia. |

---

## 4. Modelo de datos

### 4.1 Trámite

| Campo | Notas |
|---|---|
| `sia_code` | Código SIA |
| `name`, `description` | Literal de la fuente |
| `scope` | `state`, `regional`, `local`, `university`, `other`; con `scope_raw` |
| `region` | Comunidad, si aplica |
| `department`, `ministry`, `managing_unit` | Literal; `managing_unit_dir3` si se puede enlazar con DIR3 |
| `topics[]` | Materias |
| `initiation`, `silence_effect`, `ends_admin_route` | Literal |
| `e_level` | Nivel de administración electrónica |
| `identification` | Sistemas de identificación |
| `requirements`, `regulations[]` | Literal |
| `url` | Enlace oficial |
| `source` | Fuente y fecha |

### 4.2 Unidad y oficina

Unidad: `dir3`, `name`, `level`, `parent_dir3`, `root_dir3`, `administration`, `status`. Oficina: `dir3`, `name`, `kind` (registro, atención, otra), `address`, `municipality`, `province`, `responsible_unit_dir3`, y `opening_hours` solo si la descarga lo trae (SPIKE-02). Todo institucional: no hay datos de personas.

### 4.3 Cálculo de plazo

```json
{
  "schema_version": 1,
  "input": {"from": "2026-12-18", "amount": 10, "unit": "business_days", "scopes": ["state", "region:CV"], "extra_non_working": []},
  "rule": "Ley 39/2015, art. 30.2 y 30.4",
  "starts_on": "2026-12-21",
  "deadline": "2027-01-05",
  "skipped": [
    {"date": "2026-12-25", "reason": "Natividad del Señor", "source": "BOE-A-2025-23702"},
    {"date": "2027-01-01", "reason": "Año Nuevo", "source": "BOE-A-2026-23826"}
  ],
  "status": "computed",
  "warnings": ["Orientativo. Manda lo que diga la notificación y el órgano."],
  "sources": [ ... ]
}
```

(Fechas y días del ejemplo, ilustrativos: los reales salen de los calendarios transcritos.)

`internal/plazos` es **puro** (sin red, sin disco, sin reloj: la fecha "hoy" entra como argumento) y **de riesgo alto**.

---

## 5. Diseño de la CLI

Binario `tramites` (D-02). Comandos y flags en inglés, salida en español, como trafico-cli.

### 5.1 Comandos

| Comando | Qué hace |
|---|---|
| `search <texto> [--scope] [--region] [--topic] [--e-level] [--limit]` | Busca trámites en la instantánea local (sin red) |
| `show <código SIA>` | Ficha del trámite |
| `office search [--province] [--municipality] [--kind registro] [--unit <dir3>]` | Busca oficinas |
| `office show <dir3>` | Ficha de la oficina |
| `unit show <dir3>` · `unit tree <dir3>` | Unidad y su jerarquía |
| `deadline --from <fecha> --amount <n> --unit business_days\|calendar_days\|months\|years\|hours --scope state[,region:XX] [--extra-inhabil fecha,...]` | Calcula un plazo y explica cada paso |
| `calendar --year 2027 --scope state[,region:XX]` | Días inhábiles de un año y ámbito, con su fuente |
| `data update` · `data status` | Baja la instantánea de **DIR3**; el SIA entra por `data import <csv>` (2.4) |
| `watch ...` | Recordatorios de plazo y cambios en trámites seguidos (v0.2) |
| `mcp` | Servidor MCP por stdio (6.6) |
| (sin argumentos) | TUI si hay terminal; si no, la ayuda (5.4) |
| `schema` · `skills get tramites` · `docs spec` · `doctor` · `version` · `update` | Contrato, skill, referencia, diagnóstico |

Búsqueda: texto completo en SQLite (FTS5 si `modernc.org/sqlite` lo trae; se confirma en CORE-03), sin distinguir mayúsculas ni acentos, con resultados ordenados por relevancia y con el motivo de la coincidencia.

### 5.2 Salida legible bien formateada desde el principio

Se construye en **CORE-01**, antes que ningún comando. Reglas de trafico-cli e iberdrola-cli:

- Tablas con lipgloss, formato es-ES, hora de Madrid, ancho adaptable (por debajo de 60 columnas, diseño vertical), ninguna línea fuera del ancho (test de 40 a 140 columnas medido en celdas), `NO_COLOR`, alternativa ASCII, estados con texto y símbolo, paleta propia, línea final de procedencia.
- **Calendario dibujado** en `deadline` y `calendar`: el mes con el día de inicio, los inhábiles marcados con su símbolo y el vencimiento resaltado.
- Golden a 100 y 60 columnas, con y sin color, UTF-8 y ASCII.

Ejemplo de `deadline` (inventado; los días reales salen de los calendarios):

```
Plazo · 10 días hábiles desde el vie 18 dic 2026 · Estado + Comunitat Valenciana

  Diciembre 2026                 Enero 2027
  lu ma mi ju vi sá do           lu ma mi ju vi sá do
      1  2  3  4  5  6                    1✕ 2· 3·
   7  8  9 10 11 12 13            4● 5◆ 6✕ 7
  14 15 16 17 18○19·20·
  21● 22● 23● 24● 25✕ 26· 27·
  28● 29● 30● 31●

  ○ notificación   ● día hábil contado   ✕ inhábil   · fin de semana   ◆ vencimiento

  Vence: martes 5 de enero de 2027 (hasta las 23:59 en presentación electrónica)
  Se cuenta desde el día siguiente a la notificación (art. 30.3); el primer día hábil es el lun 21 dic.
  Inhábiles saltados dentro del plazo:
    25 dic  Natividad del Señor        Estado   BOE-A-2025-23702
    1 ene   Año Nuevo                  Estado   BOE-A-2026-23826

Orientativo. Manda lo que diga la notificación y el órgano. No es asesoramiento jurídico.
Basado en datos de la Agencia Estatal Boletín Oficial del Estado · calendarios revisados el 28 nov 2026
```

Ejemplo de `show` (inventado):

```
SIA 000000 · Solicitud de ejemplo                                  ● Tramitación electrónica

Organismo      Ministerio de Ejemplo · Dirección General de Ejemplo
Ámbito         Administración del Estado
Inicio         A solicitud del interesado
Silencio       Desestimatorio
Identificación Cl@ve, certificado electrónico
Requisitos     (texto literal de la fuente, con --full si es largo)
Normativa      Real Decreto 000/0000
Enlace         https://...

Fuente: Punto de Acceso General (administracion.gob.es), SIA · datos del 27 nov 2026
Proyecto independiente, sin vinculación con ninguna Administración.
```

### 5.3 Días añadidos por el usuario

`--extra-inhabil 2027-03-19,2027-06-24` añade fiestas locales u otros días. Se guardan con nombre en la config (`[calendarios.alicante]`) y se marcan en la salida como "añadido por el usuario", nunca como oficial.

### 5.4 TUI (como la de trafico-cli)

Misma arquitectura que la Ola 6 de trafico-cli (`odd/tasks/ola-6-tui.md`):

- **Cuándo se abre.** `tramites` sin argumentos con stdin y stdout en terminal; en tubería, CI o agente, la ayuda. Nunca dibuja sin TTY.
- **Apertura.** Banner a color con el `tools/img2blocks.go` de trafico-cli, `TRAMITES-CLI` encima del dibujo, menú de inicio con descripciones. `q`, `esc` y `ctrl+c` salen. **Dibujo original** (por ejemplo, una ventanilla con un sello), sin escudos ni logos institucionales (H-04).
- **Vistas.** `1` Trámites (buscador `/`, filtros por ámbito y comunidad, detalle con `enter`), `2` Oficinas (por provincia y municipio, detalle con `enter`), `3` Plazos (calculadora interactiva: fecha, cantidad, unidad y ámbito; el calendario del mes se redibuja con `←`/`→`), `4` Calendario (inhábiles por año y ámbito), `5` Datos (fecha de cada instantánea y `u` para actualizar), `?` Ayuda. `esc` vuelve al menú.
- **Estilo.** Marco con borde redondeado ensamblado con anchura exacta en celdas, barra de título con vista y filtros activos, barra de atajos que se degrada por prioridad (`q salir` nunca desaparece), recorte nítido del banner en las pantallas de datos, paleta oscura propia.
- **Misma fuente de verdad.** Todo por `internal/app`; ninguna búsqueda ni cálculo propio.
- **Verificación.** Tests del modelo de Bubbletea sin terminal y grabación VHS revisada a ojo. `CGO_ENABLED=0`.

### 5.5 Vigilancias (v0.2)

- `watch deadline add <nombre> --from ... --amount ... --scope ... --remind 3d,1d`: recordatorios antes de que venza un plazo. Solo se guarda el nombre que pongas, sin datos del expediente.
- `watch procedure add <código SIA>`: aviso si la ficha cambia tras un `data update` (requisitos, silencio, enlace).
- `watch calendar`: aviso cuando se transcribe el calendario de un año nuevo.
- Sinks de trafico-cli: `stdout`, `ntfy`, `webhook`, `exec`. Servicio con systemd o launchd.

---

## 6. Contrato para agentes

### 6.1 Salida

Un único valor JSON con `--json`, con `schema_version`, `meta.data_as_of`, `sources[]` y `warnings[]`. Fechas ISO 8601; horas con zona.

### 6.2 `schema`

`tramites schema deadline` imprime el JSON Schema. Esquemas en `schemas/`, embebidos, validados contra la salida real.

### 6.3 Errores y códigos de salida

```json
{"error": {"type": "calendar_missing", "message": "No hay calendario de días inhábiles transcrito para 2028 en region:CV.", "exit_code": 4, "hint": "Usa --assume-national-only o espera a que se publique y se transcriba."}}
```

| Código | Tipos | Significado |
|---|---|---|
| 0 | | Éxito (también con advertencias, incluida una instantánea antigua) |
| 1 | `internal` | Error inesperado |
| 2 | `usage`, `cancelled`, `confirmation_required` | Argumentos inválidos (por ejemplo, horas que superan 24), cancelado, falta `--yes` en un borrado local |
| 4 | `not_found`, `data_missing`, `calendar_missing` | Trámite u oficina inexistente; sin instantánea local (pista: `tramites data update`); sin calendario para ese año o ámbito |
| 5 | `upstream_unavailable`, `rate_limited`, `blocked` | La fuente falla, limita o bloquea durante `data update` |
| 6 | `network` | Sin red en `data update` |
| 7 | `source_changed` | La descarga tiene una forma inesperada. Enlace a issue prellenada |
| 130 | | Interrumpido |

No hay código 3: no hay autenticación.

### 6.4 Skill embebida

```markdown
---
name: tramites
description: Buscar trámites del catálogo oficial (SIA), oficinas y unidades (DIR3) y calcular plazos administrativos con los calendarios oficiales de días inhábiles, con la CLI tramites.
---

# tramites

## Reglas
- Usa --json. Cita siempre la fuente y meta.data_as_of.
- En un plazo, explica la regla, el día de inicio, los días saltados y el vencimiento, tal como vienen en la respuesta. No los recalcules tú.
- Recuerda siempre que es orientativo: manda la notificación y el órgano. No digas si alguien puede o debe recurrir.
- Si el error es calendar_missing, dilo; no supongas festivos.
- Las fiestas locales no están incluidas salvo que el usuario las añada.
- No reescribas los requisitos de un trámite como si fueran oficiales: cítalos y enlaza la ficha.

## Recetas
- Qué trámite: `tramites search "<necesidad>" --json`, luego `tramites show <SIA> --json`
- Dónde: `tramites office search --province <provincia> --kind registro --json`
- Cuándo vence: `tramites deadline --from <AAAA-MM-DD> --amount <n> --unit business_days --scope state,region:<XX> --json`
- Qué días no cuentan: `tramites calendar --year <AAAA> --scope state,region:<XX> --json`
```

### 6.5 Recetas como prompts MCP

`que-tramite`, `donde-presento`, `cuando-vence` y `dias-inhabiles`.

### 6.6 Servidor MCP

Mismo diseño que `trafico mcp`: SDK oficial `github.com/modelcontextprotocol/go-sdk`, stdio, sin puerto ni token, registro con marca `Mutating` y un test que impide exponer escrituras.

| Herramienta | Equivale a |
|---|---|
| `buscar_tramite` | `search --json` |
| `ver_tramite` | `show --json` |
| `buscar_oficina` | `office search --json` |
| `ver_oficina` | `office show --json` |
| `ver_unidad` | `unit show --json` (con `tree` opcional) |
| `calcular_plazo` | `deadline --json` |
| `dias_inhabiles` | `calendar --json` |
| `estado_datos` | `data status --json` |

`data update` **no** se expone por MCP: es una descarga y la decide el usuario. Si no hay instantánea, la herramienta devuelve `isError` con `data_missing` y la pista. Los esquemas van como resources (`tramites://schemas/<nombre>`).

### 6.7 Pensado para que Reforma Digital lo porte

- `docs/port.md` describe el contrato de cada herramienta, el motor de plazos paso a paso y dónde están los casos de referencia.
- `testdata/plazos/*.json` y `data/calendarios/**.yaml` son datos puros, sin nada de Go: un port los reutiliza igual que ellos reutilizaron las fixtures de trafico-cli.
- Licencia MIT y atribución clara en el README para quien porte.
- PORT-01 (Ola 8) abre una propuesta en su repositorio **solo si tú lo decides** (D-08).

---

## 7. Configuración y almacenamiento

| Qué | Dónde | Permisos |
|---|---|---|
| Config (ámbitos por defecto, días añadidos, sinks) | `$XDG_CONFIG_HOME/tramites-cli/config.toml` | `0600` |
| Instantáneas de SIA y DIR3, vigilancias, eventos | `$XDG_DATA_HOME/tramites-cli/tramites.db` | `0600` |
| Descargas en bruto | `$XDG_CACHE_HOME/tramites-cli/` | `0600` |
| Calendarios | Compilados en el binario desde `data/calendarios/` | |

`data status` muestra el tamaño y la fecha de cada instantánea. `cache clear` borra las descargas en bruto.

---

## 8. Arquitectura

### 8.1 Stack (el de trafico-cli)

Go 1.26 · `cobra` · `go-toml/v2` · `modernc.org/sqlite` (sin cgo) · `bubbletea` · `lipgloss` · `charmbracelet/x/ansi` · `modelcontextprotocol/go-sdk` · `gopkg.in/yaml.v3` · GoReleaser · `install.sh` con verificación SHA-256 · MIT. `CGO_ENABLED=0` en todo el árbol.

### 8.2 Capas

```
cmd/tramites/          entrada
internal/cli           cobra y render
internal/mcp           servidor MCP
internal/tui           TUI (Bubbletea y Lipgloss)
internal/app           única puerta de consultas y cálculos: CLI, MCP, TUI y vigilancias
internal/source/sia    descarga y parseo del SIA
internal/source/dir3   descarga y parseo de DIR3
internal/source        cliente HTTP cortés común
internal/store         SQLite: instantáneas, búsqueda, vigilancias
internal/search        normalización (acentos, mayúsculas), consulta y orden por relevancia
internal/calendar      carga y validación de data/calendarios (puro)
internal/plazos        motor de cómputo de plazos (puro, riesgo alto)
internal/model         contrato
internal/output        JSON, errores, códigos, procedencia
internal/watch         vigilancias y sinks
internal/config        XDG y TOML
internal/agentdocs     SKILL.md embebida
```

Reglas (test de arquitectura, ARCH-01): solo `internal/source/...` hace HTTP; `cli`, `mcp` y `tui` pasan por `app`; `tui` no importa `cli`; `plazos`, `calendar` y `model` no importan `net/http` ni `os` ni llaman a `time.Now`.

### 8.3 Estructura del repositorio

```
tramites-cli/
  cmd/tramites/
  internal/...                         (8.2)
  data/calendarios/<año>/<ámbito>.yaml  (cada día con su URL oficial)
  schemas/
  docs/ARRANQUE.md docs/feature-map.md docs/fuentes.md docs/plazos.md docs/legal.md
  docs/port.md docs/mcp.md docs/cli-spec.md docs/adr/
  odd/backlog.md odd/tasks/ odd/reviews/_template.md odd/reviews/README.md
  evals/skills/
  testdata/sia/ testdata/dir3/ testdata/plazos/ testdata/render/
  assets/banner/banner.png assets/demo.tape assets/*.gif
  tools/img2blocks.go
  scripts/check.sh scripts/require_review.sh scripts/test-install.sh scripts/check-calendars.sh
  .github/workflows/ci.yml .github/workflows/release.yml
  .goreleaser.yaml install.sh Makefile AGENTS.md CLAUDE.md LICENSE README.md CHANGELOG.md
```

---

## 9. Calidad y tests

- **Casos de referencia de plazos** en `testdata/plazos/` (SPIKE-04): al menos 30, calculados a mano y revisados por ti (idealmente también por alguien con formación jurídica): días hábiles cruzando Navidad y Semana Santa, naturales, meses con día inexistente (31 de enero más un mes), años bisiestos, último día inhábil, discrepancia entre ámbito del interesado y del órgano, horas, presentación electrónica en día inhábil, cambios de año. **Nunca se edita un caso para que pase un test.**
- **Validación de calendarios** (`scripts/check-calendars.sh` y test): cada día tiene fecha válida, motivo y URL oficial; ningún duplicado; ningún día suelto en sábado o domingo sin razón anotada.
- **Fixtures reales recortadas** de SIA y DIR3 en `testdata/`; los parsers se prueban contra ellas.
- **Búsqueda:** consultas de referencia ("paro", "empadronamiento", "nacimiento") con los resultados esperados en el top 5, sin red.
- **Golden** de texto y JSON; test de ancho de 40 a 140 columnas; tests del modelo de la TUI; paridad MCP con `--json`.
- **Job nocturno** (`TRAMITES_LIVE=1 go test -tags live ./...`): una descarga pequeña de **cada fuente descargable** (DIR3 y las resoluciones del BOE; nunca el buscador del SIA) para detectar cambios de forma; abre issue si algo cambia. Respeta 2.5.

---

## 10. Flujo de trabajo: ODD y RDD en gentle-shell (Pi)

### 10.1 Piezas

- **gentle-ai** configura el agente con Engram, skills, ODD y RDD. **gentle-shell** es el espacio de trabajo de Pi (paquete npm `gentle-pi`).
- **ODD:** Authorize, Explore, Resolve uncertainty, Classify, Track (antes de la primera escritura), Implement, Close. Tareas grandes con `odd/tasks/<id>-<slug>.md` y copia en Engram `odd/<feature>/tasks`.
- **RDD:** activo (`gentle-ai review mode status`); profundidad según el riesgo del cambio congelado.
- **Riesgo alto en este proyecto:** `internal/plazos`, `internal/calendar` y los datos de `data/calendarios/`, `internal/source/...`, `internal/mcp`. Verificador independiente además del review gate.
- El bucle de AGENTS.md (§1) es la forma concreta de Implement y Close.

Versiones en H-01, en `docs/adr/0001-workflow.md`, como el ADR 0002 de trafico-cli.

### 10.2 Plantilla de documento de funcionalidad

La de trafico-cli, con una sección añadida: **"Cómo se verificará en el binario"**.

### 10.3 Review gate

Como trafico-cli: subagente de contexto limpio, solo lectura, informe en `odd/reviews/<ID>.md` con `## Hallazgos` y `## Veredicto`, una ronda de correcciones, refactores a `odd/backlog.md` como `REF-<n>`. Orden:

1. Corrección.
2. **P-07 (plazos explicables), P-08 (nunca inventar un calendario), P-04 (fidelidad), P-05 (procedencia), P-09 (sin asesoramiento).**
3. Contrato JSON, códigos de salida, paridad MCP; salida legible y TUI (ancho, calendario dibujado, ASCII).
4. Fechas y zona horaria.
5. Simplicidad y duplicación.
6. Tests: ¿caso de referencia? ¿fixture real?
7. Evidencia de verificación en el binario.

### 10.4 Git (como trafico-cli, ADR 0002)

| Rama | Quién escribe | Regla |
|---|---|---|
| `main` | solo tú | Protegida. Solo releases |
| `dev` | el agente, vía PR | Rama por defecto e integración |
| `tm/<id>-<slug>` | el agente | Una tarea por rama, desde `dev` |
| `fix/<slug>` | el agente | Corrección sin ID |

Ciclo: `git checkout dev && git pull --ff-only` → rama → commits (Conventional Commits con ID, en inglés) → `git rebase dev` → push → `gh pr create --base dev` → `gh pr merge --rebase --delete-branch` **solo con el CI en verde e informe de review**. Nunca `--force` a ramas compartidas ni `--no-verify`. `dev` a `main`, siempre tú.

---

## 11. AGENTS.md

En archivo aparte, adaptado de tu plantilla de verificación primero y unido a ODD y RDD. `CLAUDE.md` contiene solo `@AGENTS.md`.

---

## 12. CI con GitHub Actions

Copia de `.github/workflows/ci.yml` de trafico-cli con estos cambios:

- **check** (Linux, macOS y Windows): `make check` → `scripts/check.sh` más test de arquitectura, validación de calendarios, casos de referencia de plazos, golden, test de ancho y `docs/cli-spec.md` al día.
- **review-report**: `scripts/require_review.sh` con los prefijos `H|SPIKE|OPS|CORE|ARCH|SRC|CAL|PLZ|SRCH|CMD|MCP|TUI|WATCH|STORE|AGENT|EVAL|PORT|QA|REL|REF|CHORE`. Título del PR por variable de entorno, nunca interpolado.
- **live** nocturno (2.5 y 9).
- **calendar-reminder**: cada 1 de noviembre abre una issue "Transcribir calendarios de <año siguiente>", porque los calendarios salen en otoño (el de la AGE de 2027 salió el 14 de noviembre de 2026).
- **security** semanal: `govulncheck` y revisión de licencias.
- **release.yml**: GoReleaser al etiquetar `v*` en `main`.
- Reglas de protección (H-02): `main` y `dev` exigen PR y `check`; `dev` además `review-report`; sin push directo ni force-push.

---

## 13. Riesgos

| Riesgo | Mitigación |
|---|---|
| Un plazo mal calculado lleva a alguien a presentar tarde | Motor puro, 30 casos de referencia a mano, verificador independiente, explicación paso a paso, aviso de orientativo en cada salida |
| Calendario mal transcrito | Cada día con su URL oficial, revisión tuya por PR, validación automática, enlaces erróneos del portal comprobados a mano |
| Calendario de un año aún no publicado | `calendar_missing`; recordatorio anual en CI |
| Fiestas locales no incluidas | Se dice en cada cálculo; `--extra-inhabil` |
| El buscador de trámites no permite exportar todo o cambia | SPIKE-01; con la importación manual, el usuario parte por ámbito y comunidad; `source_changed`; job nocturno |
| El acceso automatizado al buscador no está permitido | H-03; si es no-go, el SIA se limita a lo que el usuario exporte a mano e importe con `data import <csv>` |
| Ficheros de DIR3 grandes o caídos (hay quejas de enlaces rotos en la ficha) | Descarga incremental si existe, reintento educado, la instantánea anterior sigue valiendo |
| Interpretarse como asesoramiento jurídico | P-09, aviso fijo, review gate |
| Uso de imagen institucional | Sin escudos ni logos; banner propio |

---

## 14. Backlog

Prefijos: H, SPIKE, OPS, CORE, ARCH, SRC, CAL, PLZ, SRCH, CMD, MCP, TUI, WATCH, STORE, AGENT, EVAL, PORT, QA, REL, REF.

### Ola 0: preparación y puerta legal

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| H-01 | Instalar y comprobar gentle-ai y gentle-shell | | `docs/adr/0001-workflow.md` con versiones y avisos |
| H-02 | Repo con `main` y `dev` (por defecto `dev`) y reglas de protección | | Reglas activas y anotadas |
| H-03 | **Puerta legal:** aviso legal de `administracion.gob.es` (cita de origen; acceso automatizado), condiciones de datos.gob.es para DIR3, condiciones del BOE; consulta escrita si hay duda | | `docs/legal.md` con citas y decisión go/no-go por fuente, firmada por ti |
| H-04 | Imagen original para el banner (sin escudos ni logos) | | `assets/banner/banner.png` con su licencia en el README |
| SPIKE-01 | SIA **sin descarga automatizada** (2.4): URL que sirve la exportación y si cae bajo `/buscador`; parámetros de la exportación CSV y XML; cómo parte el usuario el catálogo en exportaciones de menos de 10.000; frecuencia de cambio; si existe descarga completa o API; capturar fixtures de un CSV exportado a mano | H-03 | `docs/fuentes.md#sia`, `testdata/sia/` |
| SPIKE-02 | DIR3: ficheros, formatos (17 XLSX, **sin RDF/XML**), tamaños, campos de oficinas (no vienen), horarios (no vienen), actualización (sin declarar) | H-03 | `docs/fuentes.md#dir3`, `testdata/dir3/` |
| SPIKE-03 | Calendarios: transcribir AGE 2026 y 2027 y las 19 comunidades de 2026 y las que ya tengan 2027, cada día con su URL; comprobar cada enlace a mano | | `data/calendarios/` revisado por ti |
| SPIKE-04 | `docs/plazos.md`: reglas de los artículos 30 y 31 de la Ley 39/2015 con su texto del BOE y 30 casos de referencia a mano | | `docs/plazos.md` y `testdata/plazos/` revisados por ti |

### Ola 1: núcleo

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| OPS-01 | Esqueleto copiado de trafico-cli (Makefile, scripts, CI, GoReleaser, `install.sh`, `odd/`, `AGENTS.md`, `CLAUDE.md`) | H-02 | `make check` verde en los tres SO; PR de prueba mergeado a `dev` por el agente |
| CORE-01 | Salida legible con todas las reglas de 5.2 (incluido el calendario dibujado) y `--json`, sobre de error, códigos, procedencia | OPS-01 | Golden a 100 y 60, color y sin color, UTF-8 y ASCII; test de ancho |
| CORE-02 | Config XDG, permisos, escrituras atómicas | OPS-01 | Tests con HOME temporal |
| CORE-03 | Store SQLite con búsqueda de texto completo pure Go | OPS-01 | `CGO_ENABLED=0`; búsqueda sin acentos ni mayúsculas probada |
| ARCH-01 | Restricciones duras como tests (importaciones, `time.Now` en paquetes puros, stdout solo en `output`) | OPS-01 | Cada regla falla con un ejemplo malo |
| OPS-02 | Review gate en CI, `docs/feature-map.md` inicial, recordatorio anual de calendarios | OPS-01 | PR con ID sin informe falla |

### Ola 2: plazos (lo más útil y lo que no depende de descargas)

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| CAL-01 | Carga y validación de `data/calendarios` (riesgo alto) | SPIKE-03, CORE-01 | Validación en CI; cada día con fuente |
| PLZ-01 | Motor de plazos: días hábiles y naturales, meses, años, horas, último día inhábil, ámbitos combinados (riesgo alto) | SPIKE-04, CAL-01 | Los 30 casos en verde; verificador independiente; `calendar_missing` probado |
| CMD-01 | `deadline` y `calendar` con calendario dibujado y explicación | PLZ-01 | Golden; verificación en el binario con los casos de referencia |

### Ola 3: trámites

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| SRC-01 | **Sin descarga de SIA** (2.4): importación del CSV que exporta el usuario y captura de fixtures a mano. El descargador del buscador queda bloqueado hasta respuesta escrita a la consulta (riesgo alto) | SPIKE-01, CORE-03 | Fixtures reales exportadas a mano; `source_changed` ante forma inesperada |
| SRCH-01 | Normalización y orden por relevancia | SRC-01 | Consultas de referencia en el top 5 |
| CMD-02 | `search`, `show`, `data update/status` | SRCH-01 | Golden; procedencia y `data_as_of` |

### Ola 4: oficinas y unidades

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| SRC-02 | Descarga e importación de DIR3 desde las 17 distribuciones XLSX de la ficha (riesgo alto). Incluye capturar un `.xlsx` recortado real, porque las fixtures actuales son fragmentos de la hoja y no contenedores | SPIKE-02, CORE-03 | Fixtures reales; jerarquía reconstruida |
| CMD-03 | `office search/show`, `unit show/tree`; enlace trámite a unidad gestora cuando se pueda | SRC-02, CMD-02 | Golden |

### Ola 5: agentes y MCP

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| AGENT-01 | `skills get`, `schema`, `doctor`, `docs spec` | Olas 2 a 4 | `docs/cli-spec.md` generado y comprobado en CI |
| MCP-01 | `tramites mcp` por stdio; registro con `Mutating` (riesgo alto) | AGENT-01 | Handshake real; test de que no se exponen escrituras ni `data update` |
| MCP-02 | Herramientas de 6.6 sobre `internal/app` | MCP-01 | Paridad de contrato con `--json` |
| MCP-03 | Prompts, resources y `docs/mcp.md` (Claude Code, Codex, Cursor, Pi) | MCP-02 | Test de sesión de `prompts/list` y `resources/list` |
| EVAL-01 | Eval de la skill y el MCP (AGENTS.md §7) | MCP-03 | Informe en `evals/skills/` con juez de otro modelo |

### Ola 6: TUI

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| TUI-01 | Dependencias, enganche solo con TTY, tema, marco exacto, barra de atajos | CMD-01 | Sin TTY imprime la ayuda; test de marco de 40 a 140 |
| TUI-02 | Banner, nombre, menú de inicio; `q`, `esc` y `ctrl+c` | TUI-01, H-04 | VHS revisado a ojo; sin imagen institucional |
| TUI-03 | Vistas Plazos (calculadora con calendario) y Calendario | TUI-01, CMD-01 | Tests del modelo |
| TUI-04 | Vistas Trámites y Oficinas con buscador `/` y detalle | TUI-01, CMD-02, CMD-03 | Tests del modelo |
| TUI-05 | Vista Datos, ayuda, demo VHS y GIF para el README | TUI-04 | GIF revisado por ti |

### Ola 7: vigilancias

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| STORE-01 | Tablas de vigilancias y eventos | CORE-03 | Migraciones |
| WATCH-01 | Recordatorios de plazo, cambios de trámite, calendario nuevo; sinks | STORE-01, CMD-02 | Un cambio simulado produce exactamente un evento |
| WATCH-02 | `watch service install/uninstall/status` | WATCH-01 | Linux y macOS sin restos |

### Ola 8: publicación y port

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| AGENT-02 | README en inglés con avisos, procedencia y demos | EVAL-01, TUI-05 | Revisado por ti |
| PORT-01 | `docs/port.md` y datos portables (6.7); propuesta a Reforma Digital si decides hacerla | AGENT-02 | Documento revisado por ti |
| REL-01 | GoReleaser, checksums, `install.sh`, `update` | AGENT-02 | `v0.1.0` instalable en una línea desde una release que publicas tú |
| QA-01 | Pase de arquitectura; repetir búsqueda de proyectos existentes | REL-01 | `odd/reviews/QA-01.md` y tareas REF |

**Sugerencia de corte:** `v0.1.0` con las Olas 1 a 5 y la TUI hasta TUI-04. Los plazos (Ola 2) se pueden publicar antes como `v0.0.x` si los spikes del SIA o DIR3 se atascan, porque no dependen de ninguna descarga. Vigilancias en `v0.2.0`.

---

## 15. Decisiones abiertas

| ID | Decisión | Recomendación |
|---|---|---|
| D-01 | Comandos en inglés o español | Inglés, salida en español (como trafico-cli) |
| D-02 | Nombre del binario | `tramites` |
| D-03 | Búsqueda: FTS5 o índice propio | FTS5 si la versión de `modernc.org/sqlite` lo incluye; si no, índice propio sencillo. Decidir en CORE-03 |
| D-04 | Calendarios en el binario o descargables | En el binario (revisados por PR); `watch calendar` avisa cuando sale versión nueva con un año añadido |
| D-05 | Plazos procesales (judiciales) | Fuera de la v1 |
| D-06 | Fiestas locales | Solo como días añadidos por el usuario en la v1 |
| D-07 | ¿Pueden los agentes mergear a `dev`? | Sí, como en trafico-cli, solo con CI verde e informe de review |
| D-08 | Proponer el port a Reforma Digital | Decisión tuya tras la v0.1; PORT-01 deja todo listo |
| D-09 | Modelos de implementador, revisor y verificador | Distintos; el verificador de `plazos` y `calendar`, el más capaz que tengas |

---

## 16. Prompt de arranque para gentle-shell

```
Lee docs/ARRANQUE.md, docs/legal.md, docs/fuentes.md, docs/plazos.md y AGENTS.md.
Confirma que existen data/calendarios/ y testdata/plazos/ revisados. Si no,
para y avísame.

Trabajamos con ODD y RDD: Authorize, Explore, Resolve uncertainty, Classify,
Track, Implement, Close. El bucle de AGENTS.md §1 es obligatorio en cada tarea.

Autorizo la Ola 1 y la Ola 2 (sección 14). Test-first activo.

Orden:
1. OPS-01, copiando y adaptando lo que ya funciona en trafico-cli.
2. En paralelo si las superficies son disjuntas: CORE-01, CORE-02, CORE-03 y ARCH-01.
3. OPS-02.
4. CAL-01 y PLZ-01 (riesgo alto, verificador independiente), después CMD-01.

Reglas:
- Si la tarea es grande, odd/tasks/<id>-<slug>.md antes de escribir código.
- Nunca modifiques testdata/plazos/ ni data/calendarios/ para que pase un test.
- Ninguna tarea se cierra sin verificar en el binario y adjuntar la evidencia.
- make check en verde y review gate con informe en odd/reviews/<ID>.md.
- Ningún test de PR toca la red.
- Git: rama tm/<id>-<slug> desde dev, Conventional Commits con el ID, rebase,
  PR contra dev y merge a dev solo con el CI en verde. Nunca main.
- Para y pregunta ante cualquier punto de "Cuándo parar y preguntar".

Al terminar cada tarea: qué cambió, cómo lo verificaste (comandos y salida),
qué dijo la review y el enlace al PR.
```

---

## 17. Fuentes consultadas

- [Reforma Digital](https://github.com/samuelcorsan/reforma-digital) (`packages/mcp`, `apps/web/lib/mcp/catalog.ts`, port de trafico-cli en `packages/mcp/src/trafico.ts`)
- [trafico-cli](https://github.com/aam9063/trafico-cli) (commit `4e5d19d`)
- [SIA en el Punto de Acceso General](https://administracion.gob.es/espanaadmon/sia) · [Buscador de trámites con exportación](https://administracion.gob.es/tramites-electronicos/resultados-actuaciones)
- [DIR3 en datos.gob.es](https://datos.gob.es/es/catalogo/e05251701-directorio-comun-de-unidades-organicas-y-oficinas-dir3) · [Noticia de DIR3 en RDF/XML](https://datos.gob.es/en/noticias/common-directory-content-dir3-published-open-and-reusable-format-rdf-xml) — **enlace muerto a 2026-11-30**: hoy devuelve la portada genérica de noticias, no el artículo; el RDF/XML que anunciaba ya no se publica (`docs/fuentes.md#dir3`)
- [Calendarios de días inhábiles y reglas de cómputo](https://administracion.gob.es/informacion/calendarios/dias-inhabiles)
- [Calendario de días inhábiles de la AGE para 2027 (BOE, 14-11-2026)](https://www.boe.es/boe/dias/2026/11/14/pdfs/BOE-A-2026-23826.pdf) · [para 2026](https://www.boe.es/boe/dias/2025/11/24/pdfs/BOE-A-2025-23702.pdf)
- [Aviso legal de administracion.gob.es](https://administracion.gob.es/avisolegal) · [Condiciones generales de datos.gob.es](https://datos.gob.es/es/aviso-legal) · [Aviso legal del BOE](https://boe.es/informacion/aviso_legal/index.php?lang=en)
- [gentle-ai](https://github.com/Gentleman-Programming/gentle-ai) · [gentle-shell](https://github.com/Gentleman-Programming/gentle-shell)
