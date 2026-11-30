# Plazos · artículos 30 y 31 de la Ley 39/2015

- **Tarea**: SPIKE-04 (línea «SPIKE-04» de `docs/ARRANQUE.md` §14)
- **Fecha de la evidencia del BOE**: 2026-11-30
- **Estado**: texto legal transcrito y reglas redactadas. Los casos de referencia están en
  `testdata/plazos/` y **todos están pendientes de revisión humana**: ninguno está validado
  todavía (ver §5).

> **Aviso de orientativo** (S7): todo cálculo de plazos de `tramites-cli` es orientativo. No
> sustituye la notificación de la Administración ni la indicación del órgano competente, y ningún
> texto de este proyecto aconseja recurrir o no hacerlo. Este documento describe cómo se calcula;
> no asesora.

## 0. Fuente y condiciones de reutilización

- **Cita obligatoria** (`docs/legal.md` §5): «Fuente de los datos: Agencia Estatal Boletín Oficial
  del Estado».
- **URL del texto consultado**: https://www.boe.es/buscar/act.php?id=BOE-A-2015-10565
- **Fecha de consulta**: 2026-11-30.
- **Fecha de consolidación observada en la propia página**, literal: «Texto consolidado: «Última
  actualización publicada el 06/11/2024»».
- **Marca obligatoria del texto consolidado**, literal de la misma página: «Este texto consolidado
  es de carácter informativo y no tiene valor jurídico.» Cada vez que la CLI reproduzca el texto
  de un artículo incluirá esa marca; es condición expresa de `docs/legal.md` §5.
- Los artículos 30 y 31 no llevan en la página ninguna anotación de modificación (no aparece
  «Seleccionar redacción» ni «Se modifica …» justo después de su texto): la redacción transcrita
  en §1 es la original de la norma. Es un **hecho observado** en la página consultada, no una
  conclusión de memoria.
- La página se leyó con una sola petición HTTP `GET`, con el agente de usuario honesto
  «tramites-cli/0.0.0-spike (+https://github.com/aam9063/tramites-cli)», a menos de una petición
  por minuto (cortesía de P-03 y `docs/ARRANQUE.md` §2.5).

## 1. Texto legal, literal (T1)

Lo que sigue es la transcripción literal de los artículos tal como los presenta el texto
consolidado del BOE en la URL y fecha de arriba.

### 1.1 Artículo 30

> **Ley 39/2015, de 1 de octubre, del Procedimiento Administrativo Común de las Administraciones
> Públicas** · Título II, capítulo II «Términos y plazos» · texto consolidado de carácter
> meramente informativo («Este texto consolidado es de carácter informativo y no tiene valor
> jurídico») · Fuente de los datos: Agencia Estatal Boletín Oficial del Estado · «Última
> actualización publicada el 06/11/2024».
>
> **Artículo 30. Cómputo de plazos.**
>
> 1. Salvo que por Ley o en el Derecho de la Unión Europea se disponga otro cómputo, cuando los
> plazos se señalen por horas, se entiende que éstas son hábiles. Son hábiles todas las horas del
> día que formen parte de un día hábil.
>
> Los plazos expresados por horas se contarán de hora en hora y de minuto en minuto desde la hora
> y minuto en que tenga lugar la notificación o publicación del acto de que se trate y no podrán
> tener una duración superior a veinticuatro horas, en cuyo caso se expresarán en días.
>
> 2. Siempre que por Ley o en el Derecho de la Unión Europea no se exprese otro cómputo, cuando los
> plazos se señalen por días, se entiende que éstos son hábiles, excluyéndose del cómputo los
> sábados, los domingos y los declarados festivos.
>
> Cuando los plazos se hayan señalado por días naturales por declararlo así una ley o por el
> Derecho de la Unión Europea, se hará constar esta circunstancia en las correspondientes
> notificaciones.
>
> 3. Los plazos expresados en días se contarán a partir del día siguiente a aquel en que tenga
> lugar la notificación o publicación del acto de que se trate, o desde el siguiente a aquel en
> que se produzca la estimación o la desestimación por silencio administrativo.
>
> 4. Si el plazo se fija en meses o años, éstos se computarán a partir del día siguiente a aquel
> en que tenga lugar la notificación o publicación del acto de que se trate, o desde el siguiente
> a aquel en que se produzca la estimación o desestimación por silencio administrativo.
>
> El plazo concluirá el mismo día en que se produjo la notificación, publicación o silencio
> administrativo en el mes o el año de vencimiento. Si en el mes de vencimiento no hubiera día
> equivalente a aquel en que comienza el cómputo, se entenderá que el plazo expira el último día
> del mes.
>
> 5. Cuando el último día del plazo sea inhábil, se entenderá prorrogado al primer día hábil
> siguiente.
>
> 6. Cuando un día fuese hábil en el municipio o Comunidad Autónoma en que residiese el
> interesado, e inhábil en la sede del órgano administrativo, o a la inversa, se considerará
> inhábil en todo caso.
>
> 7. La Administración General del Estado y las Administraciones de las Comunidades Autónomas, con
> sujeción al calendario laboral oficial, fijarán, en su respectivo ámbito, el calendario de días
> inhábiles a efectos de cómputos de plazos. El calendario aprobado por las Comunidades Autónomas
> comprenderá los días inhábiles de las Entidades Locales correspondientes a su ámbito
> territorial, a las que será de aplicación.
>
> Dicho calendario deberá publicarse antes del comienzo de cada año en el diario oficial que
> corresponda, así como en otros medios de difusión que garanticen su conocimiento generalizado.
>
> 8. La declaración de un día como hábil o inhábil a efectos de cómputo de plazos no determina por
> sí sola el funcionamiento de los centros de trabajo de las Administraciones Públicas, la
> organización del tiempo de trabajo o el régimen de jornada y horarios de las mismas.

### 1.2 Artículo 31

> **Ley 39/2015, de 1 de octubre, del Procedimiento Administrativo Común de las Administraciones
> Públicas** · Título II, capítulo II «Términos y plazos» · texto consolidado de carácter
> meramente informativo («Este texto consolidado es de carácter informativo y no tiene valor
> jurídico») · Fuente de los datos: Agencia Estatal Boletín Oficial del Estado · «Última
> actualización publicada el 06/11/2024».
>
> **Artículo 31. Cómputo de plazos en los registros.**
>
> 1. Cada Administración Pública publicará los días y el horario en el que deban permanecer
> abiertas las oficinas que prestarán asistencia para la presentación electrónica de documentos,
> garantizando el derecho de los interesados a ser asistidos en el uso de medios electrónicos.
>
> 2. El registro electrónico de cada Administración u Organismo se regirá a efectos de cómputo de
> los plazos, por la fecha y hora oficial de la sede electrónica de acceso, que deberá contar con
> las medidas de seguridad necesarias para garantizar su integridad y figurar de modo accesible y
> visible.
>
> El funcionamiento del registro electrónico se regirá por las siguientes reglas:
>
> a) Permitirá la presentación de documentos todos los días del año durante las veinticuatro
> horas.
>
> b) A los efectos del cómputo de plazo fijado en días hábiles, y en lo que se refiere al
> cumplimiento de plazos por los interesados, la presentación en un día inhábil se entenderá
> realizada en la primera hora del primer día hábil siguiente salvo que una norma permita
> expresamente la recepción en día inhábil. Los documentos se considerarán presentados por el
> orden de hora efectiva en el que lo fueron en el día inhábil. Los documentos presentados en el
> día inhábil se reputarán anteriores, según el mismo orden, a los que lo fueran el primer día
> hábil posterior.
>
> c) El inicio del cómputo de los plazos que hayan de cumplir las Administraciones Públicas vendrá
> determinado por la fecha y hora de presentación en el registro electrónico de cada
> Administración u Organismo. En todo caso, la fecha y hora efectiva de inicio del cómputo de
> plazos deberá ser comunicada a quien presentó el documento.
>
> 3. La sede electrónica del registro de cada Administración Pública u Organismo, determinará,
> atendiendo al ámbito territorial en el que ejerce sus competencias el titular de aquélla y al
> calendario previsto en el artículo 30.7, los días que se considerarán inhábiles a los efectos
> previstos en este artículo. Este será el único calendario de días inhábiles que se aplicará a
> efectos del cómputo de plazos en los registros electrónicos, sin que resulte de aplicación a
> los mismos lo dispuesto en el artículo 30.6.

## 2. Reglas (T2)

Cada regla se separa en tres bloques, como exige AGENTS.md §4:

- **El texto dice**: solo lo que consta literalmente en el artículo transcrito.
- **La interpretación añade**: decisiones de diseño que **no son ley**. Están marcadas, pueden
  cambiar con una decisión del propietario y nunca modifican el texto legal.
- **El texto no resuelve**: huecos que exigen parar y preguntar (S6) en lugar de deducir.

### 2.1 Plazos por horas (art. 30.1)

**El texto dice**:

- Las horas de un plazo son hábiles; son hábiles todas las horas de un día hábil.
- Se cuentan de hora en hora y de minuto en minuto desde la hora y minuto de la notificación o
  publicación del acto.
- Un plazo en horas no puede durar más de 24 horas; si de él resulta más, se expresa en días.
- Nota observada: para plazos por horas el inicio es «desde la hora y minuto en que tenga lugar
  la notificación» — no el día siguiente (así lo fija 30.1, frente a 30.3 de los plazos por
  días).

**La interpretación añade** (no ley):

- La ley no fija una banda horaria dentro del día hábil: la CLI tratará como horas hábiles
  todas las del día hábil, de 00:00 a 24:00 del propio día, y si un plazo en horas cruza un
  día inhábil continuará por las horas del primer día hábil siguiente. Se marca como
  interpretación de todos modos y los casos PLZ‑22 y PLZ‑27 la dejan visible en sus fichas.
- Si una entrada de usuario pide un plazo en horas mayor de 24, la CLI responderá con un error
  que cite el 30.1 y pedirá expresarlo en días. Es una decisión de interfaz: el texto dice qué
  pasa con el plazo legal, no con la entrada del motor.

**El texto no resuelve**:

- Precisión mayor que minuto en el instante de notificación (el texto habla de «de hora en hora
  y de minuto en minuto»): la CLI trabajará como máximo con precisión de minuto, decisión de
  implementación marcada, no de derecho.

### 2.2 Días: hábiles por defecto, naturales solo si se declara (art. 30.2)

**El texto dice**:

- Salvo otra cosa, un plazo de días cuenta solo días hábiles: se excluyen del cómputo los
  sábados, los domingos y los días **declarados festivos**.
- Los plazos señalados por días naturales por una ley o por el Derecho de la UE deben llevar
  esa circunstancia indicada en las notificaciones correspondientes.

**La interpretación añade** (no ley):

- La CLI no decide por sí sola qué días son festivos: los toma de los calendarios oficiales
  transcritos en `data/calendarios/` (SPIKE‑03, pendiente) o, si no los hay, lo marca como
  `calendar_missing` (o `status: assumed` si aún se emite un resultado a falta de
  año o ámbito), nunca inventa un festivo. Por eso los festivos de los casos de referencia
  (§5) están declarados dentro de cada ficha con la etiqueta de calendario de prueba
  (`kind: "fixture"`).
- Cada día no contado va con su motivo tal como aparece en `skipped[]`: `weekend` (sábado o
  domingo, por el propio texto del 30.2), `holiday` (festivo del calendario oficial cargado) y
  `fixture_holiday` (día inhábil declarado a mano solo en casos de prueba).

**El texto no resuelve**:

- «los declarados festivos» remite a los calendarios que fija el 30.7: el texto manda su
  publicación y no da el listado de ningún año. Es lo que resolverá SPIKE‑03 con los
  documentos oficiales, no este documento y no este motor.

### 2.3 Inicio del cómputo en días (art. 30.3)

**El texto dice**:

- Los plazos de días se cuentan «a partir del día siguiente» a la notificación o publicación,
  o desde el día siguiente a aquel en que se produce la estimación o desestimación por
  silencio administrativo.

**La interpretación añade** (no ley):

- Según esa frase, el primer día **contado** es el día siguiente a la notificación. La CLI
  tomará eso como `starts_on`. El propio texto lo dice, no es deducción; se marca aquí porque
  fija cómo se numeran todos los demás días de los plazos.

**El texto no resuelve**:

- Nada esencial. Ya resuelto por el texto: arranca el día siguiente, esté hábil o no
  (v. las fichas). Lo único que el texto no dice es de dónde saca la CLI el dato real de la
  fecha efectiva de notificación: eso es tarea de cada procedimiento, no del motor.

### 2.4 Meses y años (art. 30.4)

**El texto dice**:

- Los plazos de meses o años se computan «a partir del día siguiente» a la notificación o
  publicación del acto (o del silencio administrativo).
- El plazo «concluirá el mismo día en que se produjo la notificación, publicación o silencio
  administrativo en el mes o el año de vencimiento»: la referencia del día del mes es la
  **de la notificación**, no la del arranque del cómputo.
- Si ese día no existiera en el mes de vencimiento, el plazo expira el **último día del mes**
  de vencimiento. La redacción del relleno ancla, sin embargo, en «aquel en que comienza el
  cómputo», no dice lo mismo que la frase principal; la tensión está señalada y ejemplificada
  en §3.8 y exigirá decisión del propietario.

**La interpretación añade** (no ley):

- La CLI materializará el anclaje así: vencimiento = el mismo día del mes de la notificación
  (o publicación / silencio), en el mes o año de vencimiento; si no existe, el último día del
  mes de vencimiento. Los casos PLZ‑11 lo ponen de manifiesto frente a una lectura «atada» al
  día de arranque del cómputo, que el texto **no** avala.
- Cuando el vencimiento en meses o años cae en un día inhábil, se aplica después la regla del
  30.5 (véase §2.5). El texto no lo contradice, porque el 30.5 habla del «último día del plazo»
  sin restringirlo a los plazos en días. Es la lectura uniforme adoptada; se marca como tal
  (los casos PLZ‑10, PLZ‑14 y PLZ‑20 la ejercitan).

**El texto no resuelve**:

- La combinación exacta de 30.4 con 30.5 no está redactada; la CLI la usa porque el 30.5 no
  limita su alcance. Si el propietario prefiere otra lectura, será cambio de la interpretación,
  no de la ley.

### 2.5 Prórroga del último día inhábil (art. 30.5)

**El texto dice**:

- Si el último día del plazo es inhábil, el plazo queda prorrogado al primer día hábil
  siguiente.

**La interpretación añade** (no ley):

- La CLI aplicará la prórroga con saltos reales hasta el primer día hábil (puede tener que
  saltar más de un día, p. ej. un vencimiento en sábado que continúa en un domingo inhábil):
  lo dejará visible en `skipped[]` (caso PLZ‑10, con dos saltos seguidos; PLZ‑14 se ve con uno).

**El texto no resuelve**:

- Solo dependerá del calendario que declara inhábil el día — remite a 30.7 / SPIKE‑03, no a
  esta regla.

### 2.6 Discrepancia de ámbito interesado / órgano (art. 30.6)

**El texto dice**:

- Si un día es hábil en el municipio o Comunidad Autónoma de residencia del interesado e
  inhábil en la sede del órgano, o a la inversa, se considera inhábil en todo caso.

**La interpretación añade** (no ley):

- La CLI comparará el calendario de dos perfiles declarados en la entrada — que serán el de
  residencia del interesado y el de la sede del órgano — y descontará el día si sólo uno de
  los dos es hábil (casos PLZ‑18 y PLZ‑19).
- El art. 31.3 excluye expresamente esta regla en los **registros electrónicos** (única
  entrada del cómputo a efectos de presentación); la CLI no aplicará el 30.6 en esos casos.

**El texto no resuelve**:

- Cómo identifica la CLI el calendario de la residencia del interesado (el texto remite al
  30.7: calendarios AGE y CCAA, los de las CCAA incluyen los de sus Entidades Locales), que
  dependerá del dictado real de los calendarios oficiales de SPIKE‑03, no de una decisión
  técnica de este motor.

### 2.7 Quién fija los calendarios de días inhábiles (art. 30.7)

**El texto dice**:

- La Administración General del Estado y las Comunidades Autónomas fijan los calendarios de
  días inhábiles para el cómputo de plazos, con sujeción al calendario laboral oficial.
- El calendario de una Comunidad Autónoma incluye, y se aplica a, las Entidades Locales de su
  ámbito.
- Los calendarios anuales deberán publicarse antes del comienzo de cada año en el diario
  oficial que corresponda y por otros medios que garanticen su conocimiento generalizado.

**La interpretación añade** (no ley):

- `tramites-cli` no inventa calendario ninguno: los transcribe desde esas resoluciones
  oficiales con su URL (tarea de SPIKE‑03) y los persiste en `data/calendarios/`. Hasta que
  esas resoluciones estén transcritas, todo cálculo con festivos queda fuera de este módulo y
  los casos con festivos usan calendarios de prueba declarados (§5).

**El texto no resuelve**:

- Las URLs concretas de publicación de los calendarios anuales de los años que el usuario
  consulte. Es exactamente el objetivo de SPIKE‑03 y aquí solo se deja señalado.

### 2.8 Registros electrónicos: asistencia y sede (arts. 31.1 y 31.2.a)

**El texto dice**:

- Las Administraciones publicarán días y horario de las oficinas de asistencia en la
  presentación electrónica (31.1).
- El registro electrónico se rige por la fecha y hora oficial de la sede electrónica de acceso
  (31.2, preamble), que se mantiene visible y accesible.
- La letra a) del 31.2: el registro permite presentar documentos **todos los días del año,
  durante las veinticuatro horas**.

**La interpretación añade** (no ley):

- No afecta a `tramites-cli`, que no presenta ni tramita nada: es una regla sobre las
  Administraciones. La CLI no publica horarios de oficinas de asistencia.

**El texto no resuelve**:

- Nada aplicable al motor; se mantiene aquí para recordar que la CLI no produce esa
  información.

### 2.9 Registros electrónicos: presentación en día inhábil (art. 31.2.b)

**El texto dice**:

- Para plazos de días hábiles y a efectos del cumplimiento por los interesados, la
  presentación en un día inhábil se entiende hecha a la **primera hora del primer día hábil
  siguiente**, salvo que una norma permita expresamente la recepción en día inhábil.
- Los documentos presentados en el día inhábil se ordenan por su hora efectiva real y se
  reputan anteriores, en ese mismo orden, a los del primer día hábil siguiente.

**La interpretación añade** (no ley):

- El efecto en la CLI es una reubicación del punto de partida del cómputo: si el dato de
  presentación cae en día inhábil, la CLI lo reportará con la referencia 31.2.b
  (casos PLZ‑16 y PLZ‑28).
- La letra b) reserva una excepción para la norma que «permita expresamente la recepción en
  día inhábil»: la CLI no la implementará; si algún trámite la necesitase, sería módulo propio
  de ese procedimiento, no del motor.

**El texto no resuelve**:

- Qué hora es «la primera hora» del primer día hábil en un registro abierto 24 horas
  (letra a del 31.2); la CLI la representará como las 00:00 del primer día hábil y así lo
  marca como `assumed` en los casos PLZ‑16 y PLZ‑28. La letra b) restringe el giro a plazos
  «fijado en días hábiles»: qué pasa con un plazo **de horas** presentado en día inhábil
  queda abierto — ver PLZ‑17 (caso no resuelto).

### 2.10 Plazos de la Administración y calendario único del registro (arts. 31.2.c y 31.3)

**El texto dice**:

- El inicio del cómputo de los plazos que hayan de cumplir las Administraciones Públicas
  parte de la fecha y hora de presentación en el registro electrónico, y esa hora efectiva
  de inicio debe comunicarse a quien presentó (31.2.c).
- La sede electrónica del registro determina, atendiendo al ámbito territorial de su titular
  y al calendario del 30.7, qué días se consideran inhábiles a los efectos de este artículo
  (31.3). Ese es el único calendario de días inhábiles aplicable en los registros
  electrónicos: no se les aplica la regla del 30.6.

**La interpretación añade** (no ley):

- Para los registros, la CLI usará como máximo el calendario asignado al titular del registro
  (no uno por municipio y otro por Comunidad Autónoma como en el 30.6), y no aplicará el 30.6
  a su resultado.

**El texto no resuelve**:

- Qué calendario entra en juego si no hay uno cargado para el titular del registro: la CLI
  marcará `calendar_missing`, y en pantalla no se adivinará ningún festivo (P‑09 y S6).

## 3. Lo que el texto no resuelve y hay que preguntar

Esta lista es la parte más importante del documento (S6): hasta que el propietario decida, el
motor no puede dar por buena ninguna de estas cosas; donde toque se emitirá
`pending_human_decision` o se parará el comando.

1. **Ampliación de plazos.** Está en el **artículo 32**, no en los artículos 30 y 31. La
   regla que recoge `docs/ARRANQUE.md` §2.3 — «los plazos de recurso en general no se
   amplían» — **no está en el texto transcrito**: el art. 32 (leído en la misma página del BOE,
   sin reproducirlo aquí) no contiene ninguna excepción para los plazos de recurso, y el texto
   arriba transcrito no trae regla alguna sobre recursos. Pendiente de la revisión humana: la CLI devolverá `pending_human_decision` en
   esos casos (ficha PLZ‑30) y el caso PLZ‑29, que sí depende del art. 32.1, queda declarado
   como dependencia **externa** a este documento.
2. **Plazos por horas presentados en un registro en día inhábil.** La letra b) del 31.2
   limita el giro a plazos «fijado en días hábiles»; para plazos por horas el texto no
   resuelve si se gira el punto de partida o qué horas son hábiles: ficha PLZ‑17, marcada
   con `pending_human_decision` (§2.9).
3. **Qué hora se acepta como «primera hora»** en un registro abierto las 24 horas del año
   (interpretación a las 00:00, marcada; §2.9).
4. **Procedencia de los calendarios oficiales.** El texto remite a los calendarios que AGE
   y CCAA aprueban y publican anualmente, pero no trae listado alguno de festivos. La
   transcripción de éstos es SPIKE‑03 y no está hecha.
5. **Ámbito territorial de la residencia del interesado** que decide el 30.6: el texto
   remite al 30.7, y qué fichero de calendario ocupa cada localidad o entidad es trabajo
   futuro (SPIKE‑03).
6. **Sede electrónica: calendario que se aplica** si no está cargado para el titular
   (31.3): la CLI no dispondrá de datos para derivarlo y lo dejará marcado
   `calendar_missing`.
7. **Días naturales declarados por la regulación de un procedimiento concreto** (30.2):
   el texto exige indicarlo en las notificaciones; la clasificación de cuándo aplica se
   decide por el procedimiento, no por el motor.
8. **Tensión interna del art. 30.4 entre su frase principal y su regla de relleno.** La frase
   principal manda concluir el plazo «el mismo día en que se produjo la notificación,
   publicación o silencio administrativo en el mes o el año de vencimiento»: el ancla es el
   día de la notificación. El relleno dice otra cosa: «Si en el mes de vencimiento no hubiera
   día equivalente a aquel en que comienza el cómputo», y ese día del cómputo es el siguiente
   al de la notificación, de modo que sus dos textos pueden diferir en un día. El caso
   PLZ-09 (notificación el martes 2030-12-31 más 2 meses) muestra ambas lecturas:
   anclando en la notificación, el 31 de febrero de 2031 no existe y se vence el viernes
   2031-02-28; anclando en el día de arranque del cómputo (2031-01-01), el día equivalente
   (día 1) existe en el mes de vencimiento y se vencería el sábado 2031-03-01, que como
   inhábil saltaría por el 30.5 al lunes 2031-03-03. Preguntas distintas del mismo texto,
   y vencimientos distintos para el mismo caso. El proyecto adopta la lectura de **§2.4 —
   ancla en el día de la notificación**, marcada allí como interpretación, y es la que
   ejercitan los casos; elegir la otra lectura sería cambio de interpretación, no de ley,
   y queda pendiente del propietario (S6). Ningún caso usa silenciosamente una lectura en
   lugar de la otra: se marca en la ficha y aquí la duda.

## 4. Calendarios reales y calendarios de prueba

- Los calendarios oficiales de días inhábiles **no están transcritos todavía** (SPIKE‑03).
- Cada caso de referencia con festivos usa su **calendario de prueba declarado en el propio
  fichero** (`"kind": "fixture"`). Es un calendario **sintético inventado para el ejemplo**: no
  es un calendario real español y no se presentan como tales los días que declara. No se ha
  inventado ningún festivo real; los días elegidos son de años posteriores al arranque del
  proyecto y sin correspondencia con la agenda real.

## 5. Casos de referencia (T3, T4)

Formato de `testdata/plazos/*.json`, en inglés para las claves (S3):

- `id`: identificador único, prefijo `plz`.
- `title_es`: descripción legible en español (una línea).
- `rule_ref`: artículo y apartado exacto que el caso fija, p. ej. «art. 30.4».
- `input`: la entrada del cálculo (fecha y hora de notificación / silencio / presentación,
  cantidad, unidad, y si aplica el calendario del interesado y el del órgano).
- `calendar`: el calendario que el caso declara. Si es de prueba, `kind: "fixture"` con
  nota; si no, calendario simple con sólo semana excluida. Los festivos de cada ficha no
  corresponden a festivos reales españoles (§4).
- `expected`: el resultado esperado, con `rule`, `starts_on`, `skipped[]` (cada día sin cómputo
  con su motivo), `deadline` y el estado conceptual del resultado.
- `reasoning`: razonamiento paso a paso (o día a día) en español, que se puede reproducir a
  mano.
- `covers`: etiqueta(s) de la cobertura exigida en T3.
- `review`: `status: "pending_human_review"`, `validated: false`, `reviewed_by`: null
  (T4: pendiente de revisión humana, sin dar por validada ninguna ficha).
- `sources`: cita del BOE y enlace (misma forma que §0).

Cada ficha dice en su `review.status` que está pendiente de revisión humana. La tabla a
continuación es el índice con la cobertura; la revisión humana la hará con esta ficha y con más
fuente del BOE, y no ficha alguna se marca como validada hasta que el propietario diga otra cosa.

| id | regla | cobertura |
|---|---|---|
| plz01 | art. 30.2 + 30.3 | días hábiles básicos, semana excluida |
| plz02 | art. 30.2 | hábiles cruzando un parón de fin de año y el cambio de año |
| plz03 | art. 30.2 | hábiles cruzando un parón primaveral tipo «Semana Santa» |
| plz04 | art. 30.2 | días naturales cruzando fin de semana |
| plz05 | art. 30.3 | días naturales: el primer día contado es el siguiente a la notificación |
| plz06 | art. 30.2 + 30.3 | naturales cruzando cambio de año |
| plz07 | art. 30.4 | meses con día inexistente: notificación 31 enero + 1 mes |
| plz08 | art. 30.4 | meses con día inexistente: notificación sábado 31 mayo + 1 mes |
| plz09 | art. 30.4 | meses cruzando cambio de año (31 dic + 2 meses): el 31 de febrero no existe, vence el 28 de febrero, no el de marzo |
| plz10 | art. 30.4 + 30.5 | meses que caen en día inhábil (sábado): saltos encadenados |
| plz11 | art. 30.4 | meses: el vencimiento va atado al día de la notificación, no al de arranque |
| plz12 | art. 30.4 | años: básicos |
| plz13 | art. 30.4 | años viniendo de un año bisiesto: 29 feb no existe al año siguiente |
| plz14 | art. 30.4 + 30.5 | años cuyo vencimiento cae en domingo: prórroga de un día |
| plz15 | art. 30.3 | inicio por silencio administrativo (desestimación) |
| plz16 | art. 31.2.b | presentación electrónica en día inhábil (plazo de días) |
| plz17 | art. 31.2.b + 30.1 | presentación electrónica en día inhábil, plazo de horas: **sin resolver**, `pending_human_decision` |
| plz18 | art. 30.6 + 30.2 | discrepancia de ámbito en plena cuenta (órgano inhábil en el medio) |
| plz19 | art. 30.6 y 30.3 | discrepancia de ámbito en el día de vencimiento (interesado inhábil) |
| plz20 | art. 30.2 + 30.5 | naturales que vencen en domingo: prórroga al día hábil siguiente |
| plz21 | art. 30.1 | horas dentro del mismo día hábil |
| plz22 | art. 30.1 | horas cruzando un fin de semana (interpretación marcada) |
| plz23 | art. 30.1 | horas exactamente 24 h (día siguiente a la misma hora) |
| plz24 | art. 30.1 | horas: más de 24 h — la entrada se deniega, se expresa en días |
| plz25 | art. 30.4 | meses: notificación el 29 de enero + 1 mes, no existe día 29 en febrero |
| plz26 | art. 30.1 | horas cruzando cambio de año (31 dic 22:00 + 2 h) |
| plz27 | art. 30.1 | horas cruzando la medianoche entre dos días hábiles (interpretación marcada) |
| plz28 | art. 31.2.b | presentación electrónica el último día del año inhábil y salto a enero |
| plz29 | art. 32.1 (fuera de los arts. 30 y 31) | ampliación de la mitad, declarada como dependencia externa |
| plz30 | — | plazos de recurso y ampliación: **sin resolver**, `pending_human_decision` |

La interpretación marcada en cada ficha queda descrita en el propio JSON y en §2 de este
documento; la revisión humana la confirmará o la corregirá. Nada de esto es asesoramiento
jurídico (S7).

## 6. Separación hechas / hipótesis

- **Hechas (visto en el BOE)**: transcripción literal del contenido de §1, la fecha de
  consolidación «06/11/2024», la marca de texto informativo y la inexistencia de anotaciones
  de modificación en los arts. 30 y 31 en la página consultada.
- **Hipótesis**: cada lectura añadida en §2 está marcada como interpretación, y puede revisarse
  por el propietario sin tocar la ley.
- **Preguntas abiertas**: la lista de §3, que la revisión humana debe cerrar antes de codear
  cualquier regla que dependa de ellas.
