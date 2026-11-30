# Review gate — SPIKE-02

- **PR**: #4, `tm/SPIKE-02-dir3` → `dev`
- **Alcance revisado**: commits `794d8cb` (documento de tarea) y `fe82efd` (trabajo), más las
  correcciones de esta ronda
- **Revisor**: subagente de contexto limpio, solo lectura, con petición propia a la ficha de
  `datos.gob.es` para verificar el hallazgo central
- **Fecha**: 2026-11-30
- **Rondas**: 1

## Lo primero: la afirmación que reescribe el arranque resistió

El PR corrige `docs/ARRANQUE.md` §2.2 porque decía que el listado de unidades se publica en
RDF/XML. El revisor volvió a bajarse la ficha por su cuenta (HTTP 200, 637.160 bytes) y confirmó:
**17 enlaces XLSX y 1 PDF, ninguna distribución RDF/XML**. El único `.rdf` de la página es el botón
de exportación de metadatos del portal, que no es una distribución. También comprobó que
`/ctt/dir3/descargas` hoy devuelve la carcasa genérica («PAe | Área Descargas», 249.762 bytes, cero
enlaces a `Soluciones/238`).

Es decir: el documento que justifica el cambio no se apoya en lo que dijo un agente, sino en una
página que cualquiera puede volver a mirar.

## Hallazgos

### 1. El documento presumía de cortesía y callaba el incumplimiento — should-fix — corregido

`docs/fuentes.md` afirmaba que las tres descargas se hicieron «por cortesía de 1 petición por
minuto». Durante el spike hubo un re-fetch 6 segundos después de la petición anterior. Estaba
declarado en el PR y en el informe al propietario, y **en ningún documento del repositorio**. Peor:
el encabezado del propio fichero promete registrar las desviaciones.

**Corrección**: nueva sección «Conducta de la descarga (incluidos los fallos)» con el `User-Agent`,
el ritmo objetivo, el incumplimiento puntual, la petición que se quedó colgada más de 55 s y las dos
consecuencias para el descargador real (`--max-time` obligatorio, reintento acotado, nunca bucle).
Un documento de trazabilidad que esconde su propio fallo no es trazable.

### 2. Dos hashes abreviados no cuadraban — should-fix — corregido

`33e0970f…8b3` y `7419b33a…b176` no coincidían con los hashes completos de
`testdata/dir3/README.md` (`…a81b3` y `…d3b7176`). El de UGEP sí. Los buenos eran los del README y
las fixtures; lo que estaba mal eran las abreviaturas del documento.

### 3. Enlace muerto en el arranque sin anotar — should-fix — corregido

§17 seguía presentando la noticia «DIR3 en RDF/XML» como fuente consultada, cuando el mismo PR
documentaba que esa URL ya devuelve la portada genérica de noticias. Ahora la entrada lleva la
anotación de enlace muerto y remite a `docs/fuentes.md#dir3`.

### 4. Cita a `§15` en vez de `§17` — nit — corregido

### 5. La fixture real de `.xlsx` apuntaba a `SRC-03`, que no existe — nit — corregido

Es `SRC-02`. Un identificador equivocado manda el trabajo pendiente a un sitio que no está.

### 6. «Fragmentos de `sheet1.xml`» era inexacto — nit — corregido

En los dos listados AGE la hoja observada vive en `xl/worksheets/sheet5.xml`; solo el catálogo de
servicios, de hoja única, es `sheet1.xml`. Ahora se dice «fragmentos de la hoja» y el detalle exacto
donde consta.

### 7. El documento de tarea quedó desactualizado — nit — corregido, con un matiz

Se le reprochaba seguir «abierta», con T1-T5 sin marcar y sin registrar que el plan cambió. Se
corrige: estado cerrado, commit por tarea y una entrada L3 que documenta el giro.

**Lo que no acepto**: reescribir las citas de S1 y S2 para que coincidan con el arranque ya
corregido. Un documento de tarea registra lo que se especificó **cuando se especificó**; reescribir
la premisa original borra justo la evidencia de que la premisa era falsa. Se conserva la cita vieja y
se añade arriba el cambio de plan.

### 8. Faltaba este informe — should-fix — corregido

`AGENTS.md` §5.1 exige `odd/reviews/<ID>.md` en todo PR con ID. `scripts/require_review.sh` todavía
no existe (llega con OPS-02), así que la regla no la impone nadie: se cumple o no se cumple. Este es
el informe.

### Comprobado sin hallazgo

- Las tres fixtures son XML bien formado, sus bloques `provenance` están completos (URL, hoja, filas,
  sha256, fecha) y coinciden con la tabla del README: tamaños, hashes completos, nombres de hoja,
  filas de cabecera y datos, y los identificadores `E03168302`, `GE0013742` y `Oficina de Registro`.
- El límite «no son `.xlsx`» está declarado sin ambigüedad en el README y propagado al arranque.
- Las columnas de los fragmentos son coherentes con la lista de 15 campos del documento.
- Nada promete un comportamiento que el repositorio no tenga.

### Fuera del alcance de este PR, anotado

- `docs/ARRANQUE.md:284`: el ejemplo de `watch procedure add` tras un `data update` convive mal con
  «el SIA no se descarga». Deuda de diseño anterior a H-03, no una regresión de este PR.
- `docs/legal.md:40` estaba en presente al citar el ritmo viejo de §2.5. Corregido de paso.

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El núcleo factual sobrevivió a una
verificación independiente contra la fuente viva; lo que faltaba era que el spike contara su propio
incumplimiento de cortesía y que cuadraran dos abreviaturas de hash. El hallazgo 1 es el que
justificaba esta ronda: un documento de trazabilidad que oculta su propio fallo enseña al siguiente
agente a hacer lo mismo.
