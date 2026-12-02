# Fuentes de datos

- **Estado**: se crea en SPIKE-02 (2026-11-30) con la sección DIR3. Para SIA
  (`#sia`) y BOE (`#boe`) la evidencia vive todavía en `docs/legal.md` y en
  `docs/ARRANQUE.md` §2; su sección aquí llega con las tareas correspondientes y
  no se rellena de memoria.
- Cada frase de esta sección sale de una página o fichero descargado el
  **2026-11-30**, con la URL y el resultado observado. Si algo se dejó de
  comprobar se dice al final, con la URL y el motivo.

---

## DIR3 <a id="dir3"></a>

Directorio Común de Unidades Orgánicas y Oficinas. Inventario común de unidades
orgánicas, sus unidades de gestión económico-presupuestaria (UGEP) y el catálogo
de servicios que puede declarar una oficina. **La descarga en bloque actual no
incluye oficinas con su ficha (dirección, contacto u horario)**, ver Ficheros y
Horarios.

### Ficha de catálogo (datos.gob.es)

- **Ficha observada**: `https://datos.gob.es/es/catalogo/e05251701-directorio-comun-de-unidades-organicas-y-oficinas-dir3`
  — HTTP **200**, 637.160 bytes, 2026-11-30 08:22 GMT. La primera petición a esa
  misma URL, minutos antes, se quedó colgada sin responder en absoluto (se
  cortó sin recibir ni cabeceras); el intento repetido a los ~2 min sí respondió
  en el primer segundo.
- **Título**: «Directorio Común de Unidades Orgánicas y Oficinas (DIR3)».
  Tema: `Sector público`. Descripción literal: «El Directorio Común proporciona
  un Inventario unificado y común a toda la Administración de las unidades
  orgánicas / organismos públicos, sus oficinas asociadas y unidades de gestión
  económica - presupuestaria, facilitando el mantenimiento distribuido y
  corresponsable de la información.»
- **Publicador (debe ir en la cita)**: «Ministerio para la Transformación
  Digital y de la Función Pública» (identificador del catálogo: `E05251701`).
- **Licencia**: la ficha no declara ninguna condición especial. En los metadatos
  DCAT-AP-ES (`…/dir3.jsonld`, HTTP 200, 27.617 bytes, 08:24 GMT) el conjunto no
  lleva `dct:license` a su nivel y **las 17 distribuciones llevan todas la
  misma**: `https://administracionelectronica.gob.es/pae_Home/pae_Informacion/pae_AvisoLegal.html`
  (el aviso legal del PAe). La fórmula de citación obligatoria del PAe, ya
  firmada en H-03 (`docs/legal.md` §4):
  «Origen de los datos: Agencia Estatal de Administración Digital del Ministerio
  para la Transformación Digital y de la Función Pública».
- **Frecuencia**: los metadatos **no declaran** ni `dct:accrualPeriodicity` ni
  fecha de actualización del conjunto: solo el registro de catálogo
  (`dcat:CatalogRecord`), con `dct:issued` 2017-02-28 y `dct:modified`
  **2026-03-26** (última edición de la ficha, no de los datos). Cada distribución
  muestra en su icono «Última vez comprobado: 28/11/2026» (comprobación del
  portal, no refresco del fichero). En los comentarios de la ficha,
  Ministerio de Hacienda escribe el 06/09/2023: «el Directorio Común de Unidades
  Orgánicas y Oficinas (DIR3) se actualiza, con una periodicidad mensual
  aproximadamente». Es la única declaración de ritmo vigente y es un comentario,
  no un metadato.

### Página de descargas (PAe / CTT)

- `https://administracionelectronica.gob.es/ctt/dir3/descargas` — HTTP **200**,
  246.350 bytes, 08:15 GMT. La ruta existe pero el servidor devuelve la **misma
  cáscara genérica** que `/ctt/descargas` (título «PAe | Área Descargas»); el
  bloque de contenido dinámico de la solución DIR3 llega vacío: el include
  `/content/pae/es/ctt/dir3/descargas/…/solution_detail.dir3.nocache.html/…`
  devuelve solo el `<section>` sin ficheros (302 bytes) y el endpoint
  `…/solution_detail.json` responde **404**. Es una página de JavaScript; con
  `curl` no se puede leer ninguna lista de ficheros.
- `https://administracionelectronica.gob.es/ctt/dir3` — HTTP **200**, 3.700.069
  bytes, 08:27 GMT. Esta página sí es de la solución DIR3 (`PAe | CTT General`)
  y enlaza a `General`, `Info adicional` y `Descargas`, pero **sin enlaces
  directos a ficheros**. Su historial de noticias conserva dos fechas: «DIR3
  Formato reutilizable (13/10/2016)» y «Actualización de Listados de Unidades
  Orgánicas y Oficinas de Registro (19/12/2016): Disponible la actualización
  semanal de los listados de unidades orgánicas y oficinas de registro vigentes
  del Directorio Común, así como la relación de unidades y oficinas activas en
  la plataforma del Sistema de Interconexión de Registros (SIR)».
- `https://administracionelectronica.gob.es/ctt/dir3/infoadicional` — HTTP 200,
  253.465 bytes, sin enlaces a ficheros ni formato de descarga.
- Conclusión operativa: **la vía fiable hoy son las URLs de fichero**
  `/ctt/resources/Soluciones/238/Descargas/…`, que llegan catalogadas en la
  ficha de datos.gob.es. La página de descargas del CTT por sí sola no deja
  descubrir ficheros sin ejecutar JavaScript.

### Ficheros declarados en la ficha (17 distribuciones, todas XLSX)

Todos bajo `https://administracionelectronica.gob.es/ctt/resources/Soluciones/238/Descargas/…`
(nombres exactos leídos del HTML y del `jsonld` de la ficha; los tres marcados
con * fueron descargados el 2026-11-30 y tienen tamaño y sha256 medidos; los
demás: tamaño sin verificar):

| Fichero | Tamaño |
|---|---|
| `Catalogo-de-Comunidades-Autonomas.xlsx` | sin verificar |
| `Catalogo%20de%20Localidades.xlsx` | sin verificar |
| `Catalogo%20de%20Paises.xlsx?idIniciativa=238&idElemento=425` | sin verificar |
| `Catalogo%20de%20Provincias.xlsx?idIniciativa=238&idElemento=427` | sin verificar |
| `Catalogo%20de%20Tipos%20de%20Entidad%20Publica.xlsx?idIniciativa=238&idElemento=423` | sin verificar |
| `Catalogo%20de%20Tipos%20de%20Unidad%20Organica.xlsx?idIniciativa=238&idElemento=424` | sin verificar |
| `Catalogo-de-Servicios-de-Oficinas.xlsx?idIniciativa=238&idElemento=2835` * | 9.459 bytes |
| `Listado%20Unidades%20AGE.xlsx?idIniciativa=238&idElemento=2741` * | 1.255.373 bytes |
| `Listado%20Unidades%20CCAA.xlsx?idIniciativa=238&idElemento=2742` | sin verificar |
| `Listado%20Unidades%20EELL.xlsx?idIniciativa=238&idElemento=2744` | sin verificar |
| `Listado%20Unidades%20Institucionales.xlsx?idIniciativa=238&idElemento=2810` | sin verificar |
| `Listado%20Unidades%20Universidades.xlsx?idIniciativa=238&idElemento=2808` | sin verificar |
| `Listado%20UGEP%20AGE.xlsx?idIniciativa=238&idElemento=2888` * | 110.471 bytes |
| `Listado%20UGEP%20CCAA.xlsx?idIniciativa=238&idElemento=2870` | sin verificar |
| `Listado-UGEP-EELL.xlsx?idIniciativa=238&idElemento=2916` | sin verificar |
| `Listado%20UGEP%20Institucionles.xlsx?idIniciativa=238&idElemento=3688` | sin verificar |
| `Listado%20UGEP%20Universidades.xlsx?idIniciativa=238&idElemento=3326` | sin verificar |

La ficha enlaza además `Procedimiento-Alta-DIR3.pdf?idIniciativa=238&idElemento=10594`
(documentación, no datos). **La ficha no declara ninguna distribución RDF/XML**;
el listado por niveles (unidades y UGEP de AGE, CCAA, EELL, universidades e
institucionales) encaja con lo que respondía Ministerio de Hacienda en la ficha
el 04/10/2018: «El listado completo de las unidades orgánicas solo está
disponible en estos formatos. También están publicados en formato Excel pero
dividido en un fichero por cada nivel de administración.»

### Estructura de los ficheros descargados

XLSX (OOXML). Servidor sin cabecera `Last-Modified` y con
`Content-Type: application/octet-stream` (no el MIME de XLSX): si un
descargador filtra por MIME las descarta por error.

**`Listado Unidades AGE.xlsx`** (1.255.373 bytes, sha256
`33e0970f…a81b3`, 08:25 GMT; hojas `Unidades AGE V+T`, `Leyenda de campos`,
`Catálogos de clasificación `):

- 19.919 filas de datos (hoja `Unidades AGE V+T`, `xl/worksheets/sheet5.xml`,
  12,1 MB descomprimida).
- Columnas (fila 2, nombres literales de las celdas `B2`…`P2`):
  `C_ID_UD_ORGANICA`, `C_DNM_UD_ORGANICA`, `C_ID_NIVEL_ADMON`,
  `C_ID_TIPO_ENT_PUBLICA`, `N_NIVEL_JERARQUICO`, `C_ID_DEP_UD_SUPERIOR`,
  `C_DNM_UD_ORGANICA` (de la superior), `C_ID_DEP_UD_PRINCIPAL`,
  `C_DNM_UD_ORGANICA` (de la raíz), `B_SW_DEP_EDP_PRINCIPAL`,
  `C_ID_DEP_EDP_PRINCIPAL`, `EDP.C_DNM_UD_ORGANICA`, `C_ID_ESTADO`,
  `D_VIG_ALTA_OFICIAL`, `NIF_CIF`.
- Hoja `Leyenda de campos`: el catálogo del modelo con 17 descriptores: código y
  nombre de la unidad, nivel de administración, tipo de entidad pública,
  **código de Provincia (id 76)** y **descripción de Provincia (id 79)**, nivel
  jerárquico, unidad superior (código y nombre), unidad raíz (código y nombre),
  indicador y unidad raíz de Entidad de Derecho Público, estado, fecha de
  creación oficial y NIF. La hoja de datos de AGE **no lleva** ninguna columna
  de provincia aunque la leyenda la liste; además dos campos del modelo
  (`C_ID_DEP_EDP_PRINCIPAL` y `EDP.C_DNM_UD_ORGANICA`) van vacíos en las filas
  muestreadas.
- Hoja `Catálogos de clasificación`: valores posibles de nivel de
  administración (1 Administración del Estado, 2 Autonómica, 3 Local,
  4 Universidades, 5 Otras Instituciones) y de estado (11 Vigente, 42
  Extinguido, 44 Anulado, 14 Transitorio). El campo `C_ID_TIPO_ENT_PUBLICA`
  del fichero de unidades AGE toma el valor `MN` en las filas muestreadas,
  que no corresponde a ningún código de esa hoja (allí hay 10, 49, 51, 53, 55,
  57, 59, 15, 61, 13, 12, 16): su significado queda sin verificar.

**`Listado UGEP AGE.xlsx`** (110.471 bytes, sha256 `afa4c548…aa16`, 08:32 GMT;
hojas `UGEP AGE V`, `Leyenda de campos`, `Catálogos de clasificación `):

- 2.415 filas de datos (`xl/worksheets/sheet5.xml`).
- Columnas (fila 2): `C_ID_UNIDAD`, `C_DNM_UNIDAD`,
  `C_ID_NIVEL_ADMINISTRACION`, `C_ID_UNIDAD_RESPONSABLE`,
  `C_DNM_UD_ORGANICAC_ID_ESTADO`, `D_VIG_CREACION`, `NIF_CIF`.
- **Defecto del fichero fuente**: la celda de cabecera `F2` y la de datos
  (`F3` = «Autoridad Portuaria de AlicanteV») traen pegados en una sola celda
  la denominación y el código de estado: el nombre real de los campos es
  «C_DNM_UD_ORGANICA» + «C_ID_ESTADO» separados en el modelo, pero el XLSX los
  fusiona. Un parser tiene que partirlos por código (los códigos de estado
  terminan con la letra `V` vigente u otro valor de la lista de estados).
- Los códigos de UGEP empiezan por `GE` (por ejemplo `GE0013742`).

**`Catalogo-de-Servicios-de-Oficinas.xlsx`** (9.459 bytes, sha256
`7419b33a…d3b7176`, 08:33 GMT; hoja única `Catálogo Servicios Oficina`):

- **Forma real de la hoja** (verificada sobre los bytes del fichero el
  2026-12-01, mismo sha256 `7419b33a…d3b7176` que el 2026-11-30): fila 1
  vacía; cabecera `Cod.` / `Servicio` en **B2/C2** (la tabla empieza en la
  columna B, la A está vacía); fila de anchos `A(2)` / `A(50)` en **B3/C3**
  (no es un registro); primer registro `1` → `Oficina de Registro` en
  **B4/C4**. La hoja declara `dimension` `B2:C18` y trae 17 `<row>` (de la 2 a
  la 18): la fila 1 no existe en el XML. La lectura registrada el 2026-11-30
  (cabecera en la fila 1, primer registro en la fila 3) era errónea: fue un
  error nuestro, no un cambio de la fuente, y se corrigió el 2026-12-01
  (SRC-03).
- 15 códigos de servicio con cabecera `Cod.` / `Servicio`: 1 Oficina de
  Registro, 2 Oficina de Información, 3 Oficina de Tramitación, 4 Registro
  Virtual no Presencial, 5 Oficina Integrada en SIR, 6 Oficina Integrada en SIR
  (Envío), 7 Oficina Integrada en SIR (Recepción), 8 Oficina Integrada 060,
  9 Oficina de Correos, 10 Oficina de Extranjería, 11 Oficina de Violencia de
  Género, 12 Oficina Accesible, 13 Cl@ve, 14 REA, 15 Oficina ORD.
- La celda del nombre del código 15 trae **el código repetido y seis espacios
  delante**: `15      Oficina ORD` (19 bytes, medido el 2026-12-01). Las celdas
  se conservan literales (`AGENTS.md` §9), así que el valor publicado es ese,
  con el defecto de la fuente, nunca el nombre limpio.
- Es **la única tabla de oficinas que existe en la descarga**: códigos de
  servicio, no oficinas.

### Campos de oficina: presentes y ausentes

En los ficheros en bloque descargados y en la leyenda del modelo:

- **No aparece en la descarga**: dirección, código postal, localidad,
  provincia (en los listados de unidades; solo definida en la leyenda del
  modelo), teléfono, fax, correo electrónico, coordenadas, horario, ni ninguna
  entidad `oficina` con lista propia.
- **Sí aparecen**: identificador, denominación, nivel de administración, tipo
  de entidad, nivel jerárquico, jerarquía (unidad superior y raíz, con código y
  nombre), indicador de EDP, estado, fechas de alta/creación y NIF
  (ver estructura por fichero).

### Horarios (pregunta abierta del arranque)

**No vienen en la descarga.** Evidencia directa:

- Las 15 columnas del listado de unidades AGE y las 7 de UGEP AGE no contienen
  ningún campo de horario, dirección ni contacto.
- La hoja `Leyenda de campos` (catálogo completo del modelo) lista 17 campos de
  unidad y ninguno de horario.
- En todo el `sharedStrings.xml` del listado de unidades (1.577.065 bytes) no
  existe ningún nombre de campo con `HORAR`, `TELEF`, `EMAIL`, `POSTAL`,
  `LOCALIDAD`, `COORD` ni similar (el único «FAX» que se encuentra es parte del
  nombre de una unidad orgánica).

No se comprobó el buscador web de oficinas de `administracion.gob.es` (su
`robots.txt` veda `/buscador`; `docs/legal.md` §3), así que sigue sin saberse
cómo se sirven los horarios que el buscador muestra: la frase del arranque («los
horarios los actualizan las propias oficinas») no quedó verificada aquí.

### Actualización observada

- Las cabeceras internas (`docProps/core.xml`) del XLSX de unidades AGE dicen
  `dcterms:modified` 2024-08-20 y las de UGEP 2024-07-18, ambos con
  `dcterms:created` 2010-12-13.
- Los datos contenidos en el fichero de unidades AGE incluyen altas de 2026: la
  columna `D_VIG_ALTA_OFICIAL` tiene 118 valores con año `26` y 231 con año
  `25`. El fichero se regenera en el sitio (los datos son actuales) aunque sus
  metadatos internos queden viejos: no fiarse de `docProps`.
- Ritmo efectivo: sin declaración en la ficha, sin cabecera
  `Last-Modified` y con `dcterms:modified` interno de 2024, el ritmo «aproximadamente
  mensual» **no es verificable desde los ficheros**; queda como comentario
  de la ficha (06/09/2023) en contra de la noticia del CTT de 2016
  («actualización semanal»). Marcarlo como pendiente para el job nocturno.

### Calidad y trampas para el parser

- `Content-Type: application/octet-stream`, archivo con nombre solo en
  `Content-Disposition: attachment; filename="…"`.
- Sin `Last-Modified`; el reloj de frescura tiene que salir del contenido
  (fecha máxima de alta) o de un `dcterms:modified` interno no fiable.
- Formato de fechas `%d/%m/%y` de dos dígitos de año, con sufijos de 00 a 99
  (140 filas con año `96`, 118 con `26`: la interpretación de cada sufijo no
  está verificada) y celdas de fecha vacías frecuentes.
- La fusión de «denominación + estado» en una celda en el fichero de UGEP
  (cabecera `C_DNM_UD_ORGANICAC_ID_ESTADO`).
- Comentarios antiguos de la ficha reportan cadenas UTF-8 rota por `?`
  (carácter 0x3F) en los ficheros de catálogo (17/03/2022) y enlaces rotos
  recurrentes (2018-2025; el portal responde que se restauran). Un descargador
  tiene que tratar un enlace roto como `source_changed`, sin reintentar en
  bucle.
- El sufijo de los nombres de hoja ("V+T" en unidades y "V" en UGEP):
  presumiblemente «vigentes» frente a «vigentes + total», no documentado en el
  fichero y sin verificar.
- De este listado de trampas se ocupa el lector `internal/source/dir3`
  (SRC-02a, 2026-11-30): lectura por posición con la cabecera comprobada en la
  fila 2 (fila 1 vacía) y textos literales. Tiene una fixture recortada de verdad
  en `testdata/dir3/unidades-age.xlsx` — filas 1 a 5 del original, mismo
  sha256 de origen que SPIKE-02, `testdata/dir3/README.md` — y sus tests
  fijan las trampas: cabecera en fila 2, tres campos llamados
  `C_DNM_UD_ORGANICA` leídos por posición y celdas vacías como texto vacío.
- El importador (SRC-02b) vive en `internal/source`: catálogo de las 17
  distribuciones en `internal/source/dir3` (las URLs exactas de esta sección,
  sin inventar ninguna), descarga inyectable por una interfaz `Fetcher`,
  cliente HTTP real en `internal/source` con la cortesía de §2.5 (una petición
  cada vez, `User-Agent` honesto, parada ante 429/403/reto) e importación en
  una única transacción del store (upsert por `kind`+`external_id`, borrado de
  lo que ya no está; o entra todo, o no entra nada). Quedan fuera del parseo
  las 6 distribuciones de catálogo (comunidades, localidades, países,
  provincias, tipos): su forma no está observada y no se inventa; se declaran
  en el catálogo con lector `none`. La celda fusionada de UGEP se parte por el
  vocabulario de estados registrado (11/42/44/14 y `V`); una celda sin ningún
  es `source_changed`.

### Lo que NO está verificado (y por qué)

- **El listado completo en RDF/XML**: no aparece hoy ni en las 17 distribuciones
  de la ficha ni en la página de descargas servida (bloque de solución vacío
  sin JavaScript). De él queda solo evidencia histórica (noticias del CTT de
  2016 y comentarios de 2018, ver arriba). Si existiera otra URL no catalogada,
  no se ha encontrado con lo leído hoy.
- **Tamaños de los 14 ficheros** que no se descargaron (la tabla los deja como
  «sin verificar»). Solo se bajaron 3, por cortesía: 1 petición por minuto, con
  una excepción que se declara abajo.
- **Campos de los listados de niveles no AGE** (CCAA, EELL, universidades,
  institucionales): si esos XLSX añaden columnas de provincia u otras no está
  comprobado.
- **El buscador de oficinas de `administracion.gob.es`**: vedado por
  `robots.txt`; sin evidencia de horarios desde ahí.
- **El enlace de `docs/ARRANQUE.md` §17** a la noticia «DIR3 in RDF/XML» de
  datos.gob.es ya no lleva al artículo: la URL de noticia devuelve la portada
  genérica de noticias (115.015 bytes, título «Noticias | datos.gob.es», sin
  H1 del artículo).
- El significado del valor `MN` en `C_ID_TIPO_ENT_PUBLICA` y de los sufijos de
  hoja `V+T` / `V`.

### Conducta de la descarga (incluidos los fallos)

- `User-Agent` de todas las peticiones: `tramites-cli/0.0.0-spike
  (+https://github.com/aam9063/tramites-cli)`.
- Ritmo objetivo: 1 petición por minuto. **Se incumplió una vez**: un re-fetch de
  `/ctt/dir3` salió 6 segundos después de la petición anterior. No hubo `429`,
  `403` ni reto, y el resto de peticiones fueron a 60 s o más. Se deja escrito
  porque el descargador no puede heredar ese comportamiento y porque un
  documento que presume de cortesía y calla el incumplimiento no sirve.
- Una petición a la ficha de `datos.gob.es` se quedó **sin respuesta más de 55 s**
  y hubo que reintentar. Consecuencia para el descargador real: `--max-time`
  obligatorio y reintento acotado, nunca bucle.
- No se rastreó nada bajo `/buscador` de `administracion.gob.es`
  (`docs/legal.md` §3).

### Discrepancias frente a `docs/ARRANQUE.md` (evidencia de `source_changed`)

1. §2.2 dice «El listado completo de unidades está en RDF/XML». **Hoy la ficha
   no declara esa distribución y la página de descargas del CTT no la sirve.**
   Se reporta como evidencia de forma cambiada: no se adapta ningún parser a
   esto; la fuente de verdad actual para un descargador es el Excel por nivel.
2. §2.2 «Excel, pero con un fichero por nivel de administración» — **se
   confirma** (5 listados de unidades + 5 de UGEP por nivel, observado en la
   ficha y compatibles con la respuesta de 2018).
3. §2.2 «Se actualiza aproximadamente cada mes» — la ficha **no lo declara** hoy
   (sin `dct:accrualPeriodicity`); el dato viene de un comentario de Ministerio
   de Hacienda (06/09/2023) que además choca con la noticia del CTT de 2016
   («actualización semanal»). Cadencia a re-verificar, no a dar por buena.
4. §2.2 «+ campos de las oficinas… si los horarios vienen en la descarga» —
   respondido: **no vienen**; la descarga no tiene oficinas ni horarios.
5. §2.5 de `docs/ARRANQUE.md` respalda la descarga en bloque de DIR3
   (`tramites data update` baja DIR3). Sigue en pie, pero hoy los ficheros solo
   son XLSX y la ruta
   `/ctt/dir3/descargas` es servida como cáscara genérica; el descargador debe
   apuntar a las URLs `/ctt/resources/Soluciones/238/Descargas/…` de la ficha.

## Calendarios <a id="calendarios"></a>

Alcance de esta pasada: el anexo estructurado del BOE es la fuente de la
transcripción a `data/calendarios/`. Solo AGE; las 19 comunidades autónomas
están fuera del alcance de esta pasada y van en otra tarea.

Lo verificado y transcrito (2026-11-30), ambos a partir del **XML
estructurado** del BOE (`diario_boe/xml.php`, HTTP 200), no de transcripción a
mano del PDF:

- **AGE 2026** `data/calendarios/2026/state.yaml` — Resolución de 18 de
  noviembre de 2025, de la Secretaría de Estado de Función Pública.
- **AGE 2027** `data/calendarios/2027/state.yaml` — Resolución de 5 de
  noviembre de 2026, de la Secretaría de Estado de Función Pública.

En cada fichero: identificador, fecha de publicación, fecha de transcripción,
cita obligatoria de `docs/legal.md` §5 y en cada día su propia URL a la
resolución que lo declara.

### Nombres de las fiestas: pendiente, y por qué

La resolución de la AGE **no nombra las fiestas**: su anexo dice «Día 25:
Inhábil en todo el territorio nacional», sin decir cuál es. Por eso el campo
`reason` de cada día reproduce ese texto literal y **no** el nombre de la
fiesta. Los nombres están en otra resolución, la de fiestas laborales de la
Dirección General de Trabajo:

- 2026: Resolución de 17 de octubre de 2025, **BOE-A-2025-21667** (BOE de
  28/10/2025), verificada: contiene la tabla por comunidades y con nombres
  («Natividad del Señor», «Fiesta Nacional de España», …).
- 2027: Resolución de 8 de octubre de 2026, **BOE-A-2026-21254** (BOE de
  13/10/2026), verificada: misma tabla por comunidades y con nombres.

Las dos resoluciones de fiestas laborales están localizadas y verificadas. Lo
que falta es el cruce: sacar de su tabla la columna de ámbito nacional y
llevar el nombre a cada día. Mientras no se haga, la salida del motor explica
el día con el texto del anexo, que es cierto pero pobre: dice que es inhábil,
no qué se celebra. Es trabajo aparte y no se rellena de memoria.

### Calendarios autonómicos 2026 — SPIKE-03b, tanda 1 (2026-11-30)

Esta tanda entrega **tres comunidades**: Andalucía, Aragón y Asturias. Canarias y Cantabria están
transcritas y verificadas contra su resolución, pero **no entran todavía**: la condición de reutilización
de sus boletines no está leída (`docs/legal.md` §7). Sus ficheros viven fuera de esta rama hasta que la
puerta se abra.

Tokens de ámbito del campo `scope`: `region:AN` (Andalucía), `region:AR` (Aragón), `region:AS`
(Asturias). Los que faltan, cuando lleguen: `region:CN` (Canarias) y `region:CB` (Cantabria).

Un fichero por comunidad en `data/calendarios/2026/` (`region-AN.yaml`, `region-AR.yaml`,
`region-AS.yaml`), con la misma forma que los ficheros de la AGE.

Verificados contra el boletín oficial de cada comunidad, una petición cada vez, con User-Agent
`tramites-cli/0.0.0-spike`; cada enlace se abrió y la resolución se leyó literalmente antes de transcribir:

- **region-AN.yaml** — Andalucía, 12 días. Orden de 24 de septiembre de 2025, por la que se determina el
  calendario de días inhábiles a efectos de cómputos de plazos administrativos…, BOJA núm. 187, de
  29/09/2025, pág. 26. Enlace verificado: la página del BOJA es esa resolución y los doce días se leen
  literalmente en ella.
- **region-AR.yaml** — Aragón, 12 días. Decreto 70/2025, de 9 de julio, del Gobierno de Aragón (BOA
  núm. 135, de 16/07/2025, csv BOA20250716011). Su artículo segundo fija los días inhábiles a efectos de
  cómputo de plazos (art. 30.7).
- **region-AS.yaml** — Asturias, 12 días. Resolución de 30 de octubre de 2025, calendario de días
  inhábiles a efectos de cómputo de plazos (BOPA núm. 228, de 26/11/2025, cód. 2025-09582).

### Pendiente de la puerta legal

- **Canarias** (11 días) y **Cantabria** (12 días): transcritas y verificadas contra sus resoluciones, sin
  entrar en `dev` hasta leer la condición de reutilización de sus boletines. Canarias tiene 11 días y no 12
  porque su decreto sustituye el descanso del lunes 7 de diciembre por el 30 de mayo, Día de Canarias; está
  comprobado en el fundamento cuarto del decreto.
## No verificado

- La **lista de los 19 calendarios autonómicos de 2026 y 2027**, no está
  revisada ni transcrita aquí: es otra tarea.
- Las fiestas sustituibles y las fiestas autonómicas y locales de los anexos de
  las dos resoluciones no se extraen del calendario estatal.
