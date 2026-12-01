# Legal: condiciones de reutilización y decisión go/no-go por fuente

- **Tarea**: H-03 (`docs/ARRANQUE.md` §14, Ola 0)
- **Fecha de la evidencia**: 2026-11-30
- **Estado**: **decidido y firmado el 2026-11-30** salvo donde se diga lo contrario. La firma del
  SIA es la opción B (consulta escrita) con el respaldo de la importación manual mientras tanto. Las
  tres fuentes restantes quedan en **GO** con sus condiciones de atribución.
- **Alcance**: condiciones de reutilización y de acceso automatizado de las tres fuentes que usa
  `tramites-cli`. No es un informe jurídico y no sustituye una consulta formal.

## 1. Método

Cada afirmación de este documento va con su URL y una **cita literal** entre comillas. Lo que no
está escrito en la fuente se marca como **no encontrado**, y no se interpreta como permiso. No se
cita legislación de memoria: cuando se menciona una norma es porque la página consultada la enlaza.

Lo verificado el 2026-11-30:

| Fuente | Página | Estado |
|---|---|---|
| `administracion.gob.es` | `/avisolegal` | leída |
| `administracion.gob.es` | `/robots.txt` | leída |
| `datos.gob.es` | `/es/aviso-legal` | leída |
| `datos.gob.es` | `/robots.txt` | leída |
| `administracionelectronica.gob.es` | `/pae_Home/pae_Informacion/pae_AvisoLegal.html` | leída |
| `boe.es` | `/informacion/aviso_legal/` | leída |

No verificado todavía y por tanto **fuera de esta decisión**: la ficha concreta del conjunto DIR3 en
`datos.gob.es`, el estado real de los enlaces de descarga de DIR3 y la URL exacta que sirve la
exportación CSV/XML del SIA. Las tres cosas son trabajo de SPIKE-01 y SPIKE-02, que siguen
bloqueados por este documento.

## 2. Conflicto con el arranque que hay que resolver antes de firmar

La evidencia contradice `docs/ARRANQUE.md` en dos puntos. Manda la evidencia, y el arranque se
corrige cuando la decisión esté firmada.

### 2.1 El ritmo del arranque viola el `robots.txt` del PAG

`docs/ARRANQUE.md` §2.5 fijaba «ritmo máximo de 1 petición por segundo». El `robots.txt` del Punto de
Acceso General pide **una petición por minuto** en una ventana horaria concreta:

> «# Un minuto entre peticiones»
> «Crawl-delay: 60»
> «# Acceso de 1 am a 6:45 am (hora GMT)»
> «Visit-time: 0100-0645»
> «# Un documento al minuto»
> «Request-rate: 1/1m»
> — https://administracion.gob.es/robots.txt

Una petición por segundo es **60 veces** más rápida que lo que la propia fuente declara aceptar.
Mantener la regla del arranque obligaría a incumplir la cortesía de P-03 desde el primer día.

### 2.2 El aviso legal del PAG no habla del acceso automatizado, pero su `robots.txt` sí

`docs/ARRANQUE.md` §2.4 dice que el aviso legal «No dice nada del acceso automatizado al buscador».
Eso es cierto para el aviso legal, y falso como afirmación sobre el sitio, porque el `robots.txt`
decide justo eso:

> «# Permitimos todos los bots. Se exceptua la URI /buscador»
> «Disallow: /buscador»
> «Disallow: /content/pag-home/»
> «Disallow: *.pdf$»
> — https://administracion.gob.es/robots.txt

La excepción es explícita y no es un descuido: el resto del sitio queda abierto a todos los agentes
y `/buscador` —donde vive el buscador de trámites— queda cerrado. Que la exportación CSV/XML se
sirva bajo esa ruta o fuera de ella es justo lo que **no está verificado** (§3): mientras no se
verifique, se trata como vedada, porque la carga de la prueba no está de nuestro lado.

## 3. `administracion.gob.es` (SIA: catálogo de trámites)

### Citas

> «Se prohíbe la reproducción total o parcial de los contenidos de esta web sin citar su origen o
> solicitar autorización.»
> — https://administracion.gob.es/avisolegal

> «La información contenida en esta web procede, en su totalidad, de fuentes públicas.»
> — https://administracion.gob.es/avisolegal

> «El Ministerio para la Transformación Digital y de la Función Pública no se hace responsable de
> los daños y perjuicios que pudiera ocasionar la utilización de las herramientas e informaciones
> contenidas en la web en relación con la adopción de decisiones sobre el inicio, desarrollo o
> resultado de procedimientos administrativos. Tales decisiones deben ser contrastadas en los
> centros, organismos o dependencias competentes.»
> — https://administracion.gob.es/avisolegal

### Lectura

- **Reutilización de contenidos**: permitida solo con cita de origen, o pidiendo autorización. No es
  una licencia de reutilización con condiciones detalladas como la del BOE o `datos.gob.es`: es una
  prohibición con dos salidas. **La cita de origen es obligatoria en cada respuesta.**
- **Acceso automatizado**: el aviso legal no lo menciona (**no encontrado**). El `robots.txt` sí, y
  excluye `/buscador`. **No encontrado** también un anuncio de exportación del catálogo SIA completo
  o de una API abierta del catálogo.
- **La descarga CSV/XML del buscador**: existe y tiene tope de 10.000 resultados por búsqueda (dato
  de `docs/ARRANQUE.md` §2.1, observado en el buscador). Que esa exportación se sirva bajo
  `/buscador` o fuera de esa ruta **no está verificado**: es lo primero que debe responder SPIKE-01,
  porque cambia la decisión de abajo.

### Propuesta de decisión

| Punto | Propuesta |
|---|---|
| Citar origen del SIA en cada respuesta | **GO**, obligatorio |
| Uso de la información | **GO** con la advertencia de §3: la información del portal es informativa y las decisiones deben contrastarse en el órgano competente, que es exactamente el aviso que la CLI ya da |
| Descarga automatizada del catálogo | **CONDICIONADA** al punto siguiente |
| `robots.txt` | **GO a cumplirlo literalmente**: nada bajo `/buscador`, `Crawl-delay: 60`, ventana `0100-0645` GMT, `Request-rate: 1/1m` |
| Si la exportación vive bajo `/buscador` | **NO-GO** mientras no haya autorización escrita o vía oficial. Salidas: (a) pedir por escrito autorización o canal de descarga completa a la Dirección General de Gobernanza Pública, que es quien coordina los contenidos según su aviso legal; (b) quedarse en la vía que el arranque ya contempla como respaldo: que el usuario exporte a mano e importe con `data import <csv>` |
| Si la exportación vive fuera de `/buscador` | **GO** con los límites del `robots.txt` |

**Decisión pendiente de firma.** Es la única de las tres fuentes que no puedo proponer como go
incondicional con la evidencia actual.

## 4. `datos.gob.es` y `administracionelectronica.gob.es` (DIR3)

Los ficheros DIR3 no se sirven desde `datos.gob.es`: se catalogan allí y se descargan desde
`administracionelectronica.gob.es`, el Punto de Acceso a la Administración Electrónica (PAe), que
tiene su propio aviso legal. Se aplican las dos condiciones.

### Citas — `datos.gob.es`

> «Las presentes condiciones generales permiten la reutilización de los documentos sometidos a ellas
> para fines comerciales y no comerciales.»
> — https://datos.gob.es/es/aviso-legal

> «2. Debe citarse la fuente de los documentos objeto de la reutilización. Esta cita podrá realizarse
> de la siguiente manera: "Origen de los datos: Secretaría de Estado de Digitalización e Inteligencia
> Artificial del Ministerio para la Transformación Digital y de la Función Pública".»
> — https://datos.gob.es/es/aviso-legal

> «1. Está prohibido desnaturalizar el sentido de la información. […] 3. Debe mencionarse la fecha de
> la última actualización de los documentos objeto de la reutilización, siempre cuando estuviera
> incluida en el documento original. […] 5. Deben conservarse, no alterarse ni suprimirse los
> metadatos sobre la fecha de actualización y las condiciones de reutilización aplicables incluidos,
> en su caso, en el documento puesto a disposición para su reutilización.»
> — https://datos.gob.es/es/aviso-legal

### Citas — `administracionelectronica.gob.es` (PAe, donde están los ficheros)

> «Las presentes condiciones generales permiten la reutilización de los documentos sometidos a ellas
> para fines comerciales y no comerciales. Se entiende por reutilización el uso de documentos que
> obran en poder de los órganos de la Administración General del Estado y los demás organismos y
> entidades del sector público estatal referidos en el artículo 1.2 del Real Decreto 1495/2011, de 24
> de octubre […]»
> — https://administracionelectronica.gob.es/pae_Home/pae_Informacion/pae_AvisoLegal.html

> «2. Debe citarse la fuente de los documentos objeto de la reutilización. Esta cita podrá realizarse
> de la siguiente manera: "Origen de los datos: Agencia Estatal de Administración Digital del
> Ministerio para la Transformación Digital y de la Función Pública".»
> — https://administracionelectronica.gob.es/pae_Home/pae_Informacion/pae_AvisoLegal.html

### Lectura

- Reutilización comercial y no comercial **autorizada** y cesión no exclusiva de derechos, al amparo
  del Real Decreto 1495/2011 y de la Ley 37/2007, en ambas sedes.
- **Atribución obligatoria**, con dos fórmulas distintas según la sede: la de `datos.gob.es` para su
  catálogo y la de la Agencia Estatal de Administración Digital para los documentos del PAe. Como
  los ficheros se descargan del PAe, la cita que corresponde al dato DIR3 es la del PAe.
- **Fecha de última actualización** y conservación de metadatos: obligatorias. Encaja con
  `meta.data_as_of` (P-06).
- **Acceso automatizado**: ninguna de las dos páginas lo menciona (**no encontrado** en ambas, tanto
  el término «acceso automatizado» como «robots»). El `robots.txt` del PAe no veda las rutas de
  descarga de DIR3 (`/ctt/...`); sí veda idiomas distintos del castellano y `/resultado-de-busqueda`.
  El `robots.txt` de `datos.gob.es` veda `/api/`: el catálogo se consulta con su web pública, no por
  la API.
- **Los enlaces de descarga de DIR3 han estado rotos** según comentarios de usuarios en la ficha del
  conjunto. Eso no es un problema legal, es operativo: el descargador debe tratar un enlace roto como
  `source_changed`, no reintentar en bucle.

### Propuesta de decisión

| Punto | Propuesta |
|---|---|
| Reutilización de los datos DIR3 | **GO** |
| Atribución | **GO**, obligatoria, con la fórmula de la AEAD (PAe) y enlace |
| Fecha de actualización y metadatos | **GO**, obligatorio; ya previsto por P-06 |
| Descarga automatizada de los ficheros | **GO** respetando la cortesía y sin eludir bloqueos |
| Ficha `datos.gob.es` del conjunto DIR3 | **Pendiente de SPIKE-02**: confirmar que no declara condiciones especiales que sustituyan a estas |

## 5. `boe.es` (textos legales y calendarios)

### Citas

> «Las condiciones de reutilización de la información disponible en la sede electrónica de la Agencia
> Estatal Boletín Oficial del Estado son las siguientes, conforme a la licencia tipo aprobada por
> Resolución de la Agencia de fecha 27 de junio de 2024.»
> — https://www.boe.es/informacion/aviso_legal/

> «Las presentes condiciones permiten la reutilización de los documentos sometidos a ellas para fines
> comerciales y no comerciales, siempre que dicho uso no constituya una actividad administrativa
> pública y que se realice una utilización diligente de los contenidos […]»
> — https://www.boe.es/informacion/aviso_legal/

> «La autorización de reutilización incluye: 1. La copia, reproducción, distribución y difusión
> pública de la información. 2. La modificación, adaptación, extracción, reordenación y combinación
> de la información en orden a crear obras derivadas o productos o servicios de valor añadido.»
> — https://www.boe.es/informacion/aviso_legal/

> «En el caso de la copia, reproducción, distribución y difusión pública o equivalente, la cita se
> realizará de la siguiente manera: "Fuente de los datos: Agencia Estatal Boletín Oficial del
> Estado". […] En el caso de la modificación, adaptación, extracción, reordenación o combinación de
> la información […] la cita se realizará de la siguiente manera: "Basado en datos de la Agencia
> Estatal Boletín Oficial del Estado".»
> — https://www.boe.es/informacion/aviso_legal/

> «3. No se podrá reutilizar la información de un modo que sugiera que tiene carácter oficial. En
> particular, en el caso de la legislación consolidada, en cada texto que sea objeto de reutilización
> deberá indicarse expresamente que se trata de un texto consolidado de carácter meramente
> informativo.»
> — https://www.boe.es/informacion/aviso_legal/

> «5. Debe mencionarse la fecha de la última actualización de los documentos objeto de la
> reutilización, siempre y cuando estuviera incluida en el documento original.»
> — https://www.boe.es/informacion/aviso_legal/

> «La Agencia Estatal Boletín Oficial del Estado prohibe expresamente la realización de "framings" o
> la utilización por parte de terceros de cualesquiera otros mecanismos que alteren el diseño,
> configuración original o contenidos de su sede electrónica.»
> — https://www.boe.es/informacion/aviso_legal/

### Lectura

- Reutilización **autorizada** con fines comerciales y no comerciales, incluida la extracción y la
  creación de obras derivadas. Es la fuente con condiciones más explícitas y más favorables.
- **Dos fórmulas de cita**, según se copie o se transforme. La CLI cita y no transforma los textos
  legales: corresponde «Fuente de los datos: Agencia Estatal Boletín Oficial del Estado», con enlace
  a `https://www.boe.es`. Se cumple con `sources[]` (P-05).
- **La legislación consolidada debe marcarse como informativa.** Si la CLI muestra el texto de los
  artículos 30 y 31, tiene que decir que es texto consolidado de carácter informativo. Es
  exactamente lo que ya pide P-09 y el aviso de orientativo, y ahora además es una condición legal.
- **Nada autoriza ni prohíbe explícitamente la descarga masiva** (**no encontrado**). La ausencia de
  prohibición no es permiso: se aplica la autorización de copia, con cita, y la cortesía de P-03.
- El `robots.txt` del BOE no veda `/buscar/act.php?id=…` de forma general, sí `/datos/pdfs/` y los
  resultados de búsqueda parametrizados con idioma. Descargar el texto consolidado de un artículo no
  entra en ninguna de las exclusiones.
- Los **calendarios** se publican como resolución anual del BOE, un documento por año y ámbito. Cada
  día transcrito en `data/calendarios/` lleva la URL de esa resolución (SPIKE-03).

### Propuesta de decisión

| Punto | Propuesta |
|---|---|
| Reutilización de textos legales y calendarios | **GO** |
| Cita | **GO**, obligatoria, con enlace; dos fórmulas según copia o derivado |
| Legislación consolidada | **GO** con la marca de «texto consolidado de carácter meramente informativo» en cada aparición |
| Fecha de última actualización | **GO**, obligatorio cuando el documento la traiga |
| Descarga automatizada | **GO** dentro de la autorización de copia y de la cortesía; sin rastrear `/datos/pdfs/` ni resultados de búsqueda |
| Framing o alteración del diseño del BOE | **NO-GO**; la CLI no lo hace y no debe hacerlo |

## 6. Resumen para firma

| Fuente | Reutilización | Atribución | Acceso automatizado |
|---|---|---|---|
| `boe.es` | **GO** | «Fuente de los datos: AEBOE» + enlace; «Basado en datos de la AEBOE» si se transforma | **GO** con cortesía y sin `/datos/pdfs/` ni búsquedas parametrizadas |
| `datos.gob.es` (catálogo) | **GO** | «Origen de los datos: Secretaría de Estado de Digitalización e Inteligencia Artificial del Ministerio para la Transformación Digital y de la Función Pública» | **GO** sin rastrear `/api/` (`robots.txt` de `datos.gob.es`: «Disallow: /api/») |
| `administracionelectronica.gob.es` (DIR3) | **GO** | «Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública» | **GO** en `/ctt/...` |
| `administracion.gob.es` (SIA) | **GO** con cita de origen | Obligatoria en cada respuesta | **CONDICIONADA**: nada bajo `/buscador`; ver §3 |

### Firma

Decisión del propietario del proyecto sobre el SIA (`administracion.gob.es`): **B — pedir
autorización escrita y, entre tanto, A**.

Instrucción del propietario el 2026-11-30, literal: «No sé, quiero que esté como lo planificado».
Se aplica la rama que el propio plan previó para este caso, sin interpretarla a favor de la descarga:
H-03 exige «consulta escrita si hay duda» y §13 del arranque ya decía que «si es no-go, el SIA se
limita a lo que el usuario exporte a mano e importe con `data import <csv>`». Hay duda, luego se
consulta por escrito y rige el respaldo desde hoy.

- [ ] A. Cumplir el `robots.txt` y limitar el SIA a la importación manual (`data import <csv>`)
  hasta que exista autorización escrita.
- [x] **B. Pedir autorización escrita** a la Dirección General de Gobernanza Pública antes de
  implementar la descarga, y entre tanto aplicar A.
- [ ] C. Otra decisión, descrita aquí: <!-- -->

Firmado: propietario del proyecto · Fecha: 2026-11-30

Consecuencias inmediatas de B:

1. `tramites data update` **no descarga SIA**. La descarga de SIA no se implementa hasta que haya
   respuesta escrita, y esa respuesta se archiva en `docs/consulta-sia.md`.
2. El SIA entra por `data import <csv>` con el fichero que el usuario exporta a mano desde el
   buscador. Ese camino no lo toca el `robots.txt`: lo decide una persona desde su navegador.
3. SPIKE-01 se reescribe: documenta la exportación manual (campos, tope de 10.000, particiones) y
   captura fixtures de un fichero exportado a mano, no de una descarga.
4. La consulta escrita está redactada y lista para enviar en `docs/consulta-sia.md`.

Ninguna de estas condiciones permite eludir un bloqueo, un `429` o un reto: P-03 no se negocia. Si
la respuesta escrita autoriza un canal, se abre un PR que cambie este documento antes que el código.

## 7. Boletines autonómicos: estado de la puerta

Los calendarios de las comunidades se transcriben de su boletín oficial. Estado real, a 2026-11-30,
leído en la fuente:

**En GO con atribución (leídos y verificados)**

| Boletín | Condición | Cita que exige |
|---|---|---|
| BOJA (Andalucía) | «Se autoriza la fiel reproducción de los contenidos de la edición del BOJA para uso particular y para la comunicación pública y gratuita de los mismos, citando la fuente.» — https://www.juntadeandalucia.es/eboja/sobre-boja/aviso-juridico.html | «Información obtenida del Portal de la Junta de Andalucía» |
| BOA (Aragón) | Licencia **Creative Commons-Reconocimiento (CC-by 4.0)**: «Que se cite la fuente. Que se mencione la fecha de la última actualización.» — https://opendata.aragon.es/informacion/terminos-de-uso-licencias | «Fuente de los datos: Gobierno de Aragón» |
| BOPA (Asturias) | Licencia **CC-by 4.0**: «la obligación de reconocer la autoría y citar a la Administración del Principado de Asturias como la fuente», más «mencionar la fecha de la última actualización». — https://transparencia.asturias.es/licencias-y-terminos-de-uso | «Origen de los datos: Administración del Principado de Asturias» + enlace |

**Sin resolver (no se mergean sus datos)**

- **BOC Canarias**: no se ha leído su aviso. El fichero cita la resolución del BOC canario; la condición
  de reutilización de ese boletín sigue pendiente.
- **BOC Cantabria**: su aviso legal dice, literalmente, «La reproducción total o parcial de los contenidos
  publicados en el sitio web corresponderá al tipo de licencia que se indique en el mismo.»
  (https://www.cantabria.es/aviso-legal). Es una remisión: la licencia aplicable es la que declare cada
  contenido, y la del anuncio del BOC no se ha podido leer.

Lo que eso significa, sin adornos: de las cinco comunidades de la primera tanda, **tres tienen la puerta
abierta y dos no**. Sus datos están transcritos y verificados contra sus resoluciones, y cada día lleva su
URL; lo que falta es la puerta legal, que no es lo mismo.

Nadie debe interpretar este hueco como permiso.
