# Plazos · artículos 30 y 31 de la Ley 39/2015

- **Tarea**: SPIKE-04 (línea «SPIKE-04» de `docs/ARRANQUE.md` §14)
- **Fecha de la evidencia del BOE**: 2026-11-30
- **Estado**: texto legal transcrito y **contrastado con el BOE el 2026-11-30**, reglas redactadas y
  preguntas abiertas de la §3 respondidas (propuesta pendiente de tu confirmación). Los casos de referencia están en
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
- **Contraste del 2026-11-30.** Los arts. 30 y 31 se releyeron en la API de datos abiertos del BOE
  (`/datosabiertos/api/legislacion-consolidada/id/BOE-A-2015-10565/texto/bloque/a30` y `a31`): el texto
  coincide palabra por palabra con §1 y cada artículo tiene **una sola versión** (vigente desde el
  2016-10-02), es decir, ninguna modificación. El art. 32 sí tiene dos versiones (apartado 5 añadido por
  el Real Decreto-ley 6/2022).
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
  la notificación», no el día siguiente (así lo fija 30.1, frente a 30.3 de los plazos por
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
  `calendar_missing`; con la salida explícita `--assume-no-holidays`, `provisional` con su aviso
  (REF-08, §3.6). Nunca inventa un festivo. Por eso los festivos de los casos de referencia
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
  cómputo», no dice lo mismo que la frase principal; la tensión se resuelve en §3.8:
  manda la frase principal.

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

- Solo dependerá del calendario que declara inhábil el día: remite a 30.7 / SPIKE‑03, no a
  esta regla.

### 2.6 Discrepancia de ámbito interesado / órgano (art. 30.6)

**El texto dice**:

- Si un día es hábil en el municipio o Comunidad Autónoma de residencia del interesado e
  inhábil en la sede del órgano, o a la inversa, se considera inhábil en todo caso.

**La interpretación añade** (no ley):

- La CLI comparará el calendario de dos perfiles declarados en la entrada (el de
  residencia del interesado y el de la sede del órgano) y descontará el día si sólo uno de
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
  no lo dice el texto; §3.2 fija abajo su comportamiento en el motor y PLZ‑17 lo ejercita
  (el motor se niega a computar).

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

## 3. Preguntas abiertas: resoluciones (2026-11-30)

### 3.0 Decisiones del propietario (2026-11-30, cierran la ronda)

Resueltas por el propietario, y a partir de aquí **decisiones del proyecto**, no propuestas:

1. **Desde qué día corren los días de ampliación concedidos**: desde el **día siguiente al vencimiento
   original**, por coherencia con el 30.3. Se mantiene marcado como **interpretación** en la salida;
   el texto del 32 no lo dice.
2. **Petición de ampliación que excede la mitad del plazo**: se **rechaza** con tipo `usage` y código
   de salida 2, y la pista dice el máximo permitido. No se recorta en silencio: recortar le daría al
   usuario una fecha que no pidió.
3. **Tope de la ampliación cuando el plazo es de meses o años**: el texto no permite partir la mitad
   de un mes, así que el motor devuelve `pending_human_decision` y no calcula.

Estas tres respuestas sustituyen a las propuestas que seguían abiertas más abajo; el resto del
apartado se conserva como registro de lo ya resuelto.


Cada pregunta de la versión anterior de esta sección queda respondida abajo con su estado:

- **Resuelta por el texto.** El BOE lo dice; no hay decisión que tomar.
- **Resuelta por interpretación.** El texto no lo dice del todo; se fija una lectura apoyada en las fuentes
  citadas. Es una decisión de diseño, no ley, y queda marcada para tu confirmación.
- **Abierta con comportamiento definido.** El texto no lo resuelve y no se puede deducir; el motor se
  niega a calcular y lo dice, en vez de elegir una lectura.

Todo texto legal se contrastó el 2026-11-30 con la API de datos abiertos del BOE
(`https://www.boe.es/datosabiertos/api/legislacion-consolidada/id/BOE-A-2015-10565/texto/bloque/a<N>`),
que devuelve el texto por versiones. Ninguna ficha pasa a validada por esto: siguen todas en
`pending_human_review`.

### 3.1 Ampliación y plazos de recurso (era la pregunta 1) · resuelta por interpretación

**Qué dice el texto** (art. 32, con sus versiones):

- 32.1: la Administración, "salvo precepto en contrario", puede ampliar un plazo de oficio o a petición,
  sin exceder la mitad del plazo, si las circunstancias lo aconsejan y no se perjudican derechos de tercero;
  el acuerdo se notifica.
- 32.3: petición y decisión deben producirse antes del vencimiento; un plazo vencido no se amplía; el
  acuerdo de ampliar o de denegar no es recurrible por separado.
- 32.4: si una incidencia técnica impide el funcionamiento ordinario del sistema, la Administración puede
  ampliar los plazos no vencidos y debe publicarlo en la sede electrónica.
- 32.5: ampliación general de plazos tras un ciberincidente grave. **Lo añadió el Real Decreto-ley 6/2022,
  de 29 de marzo (en vigor desde el 2022-03-31)**; hay por tanto dos versiones del art. 32.
- Arts. 122.1 y 124.1: el recurso de alzada y el de reposición tienen un mes si el acto es expreso. Si no lo
  es, se puede recurrir "en cualquier momento" desde el día siguiente a los efectos del silencio. **No hay
  plazo de tres meses para el acto presunto** en la redacción vigente.

**Qué no dice.** Ningún precepto de los leídos excluye de ampliación a los plazos de recurso. La frase de
`docs/ARRANQUE.md` §2.3, "los plazos de recurso en general no se amplían", **no está en el texto legal**.
Se corrige (ver §7).

**Qué se sabe de la práctica.** Un comentario publicado el 31 de marzo de 2026 recoge la sentencia del
Tribunal Supremo, Sala Tercera, de 11 de marzo de 2026 (recurso 130/2025), que sostiene que no existe un
derecho incondicional a la ampliación, que pedirla no suspende el plazo ni se entiende concedida, y que el
art. 32 la configura como potestativa. Fuente: https://delajusticia.com/2026/03/31/el-plazo-para-formular-recursos-administrativos-es-improrrogable-supremo-dixit/
**No se ha leído la sentencia**, solo el comentario; antes de citarla en la CLI hay que localizarla en el
CENDOJ y comprobar número y fecha.

**Resolución.**

1. El motor **nunca aplica una ampliación por su cuenta**. Una ampliación es una entrada explícita con la
   fecha de concesión y el acuerdo notificado; sin ella el cálculo es el del plazo original.
2. La cuantía máxima es la mitad del plazo, **redondeada hacia abajo** (interpretación: "no exceda" fija un
   tope; un plazo de 5 días hábiles admite como máximo 2). En plazos por meses o años el texto no dice cómo
   se parte la mitad: el motor devuelve `pending_human_decision`.
3. Si la fecha de concesión es igual o posterior al vencimiento, error `extension_after_deadline` con
   referencia al 32.3.
4. Para plazos de recurso, el motor calcula el plazo base de 122.1 o 124.1 y añade siempre el aviso
   `extension_not_assumed`: "una solicitud de ampliación no suspende el plazo ni se entiende concedida".
   El aviso se redacta como hecho de la ley (32.1 y 32.3), no como consejo. La cita de la sentencia entra
   solo cuando esté verificada en el CENDOJ.
5. Para un acto presunto el motor no devuelve vencimiento: devuelve `no_deadline` con referencia a 122.1 o
   124.1 ("en cualquier momento").
6. Los recursos de la jurisdicción contencioso-administrativa tienen su propio régimen de cómputo en otra
   ley, que **este documento no ha verificado**: la v1 no los calcula y lo declara (`out_of_scope`).

**Efecto en las fichas.**

- **plz29** (ampliación de la mitad): sigue como dependencia externa de los arts. 30 y 31, pero ya tiene
  regla (puntos 1 a 3).
- **plz30** (recursos): deja de ser "sin resolver". Pasa a "comportamiento definido" (punto 4) y sigue
  pendiente de revisión humana.
- Fichas nuevas: plz31 (acto presunto, `no_deadline`), plz32 (ampliación pedida después del vencimiento,
  error) y plz33 (tope redondeado hacia abajo en plazo de 5 días). Están creadas en `testdata/plazos/`
  con esa resolución aplicada; todas quedan en `pending_human_review` y ninguna validada.

### 3.2 Plazo por horas presentado en un registro en día inhábil (era la 2) · abierta con comportamiento definido

**Qué dice el texto.** La letra b) del 31.2 mueve la presentación en día inhábil a la primera hora del
primer día hábil siguiente solo "a los efectos del cómputo de plazo fijado en días hábiles". El 30.1 dice
que las horas hábiles son las de los días hábiles. Ninguno dice qué pasa con un plazo en horas.

**Resolución.** No hay lectura que se pueda deducir sin inventar derecho. El motor **se niega a calcular**
y devuelve `pending_human_decision` con el texto de 31.2.b y 30.1 y el motivo ("el 31.2.b se limita a
plazos en días hábiles"). Es un comportamiento de producto, no una interpretación jurídica.
**plz17** pasa a tener como resultado esperado ese error.

**Pregunta añadida el 2026-11-30 (verificación de la entrega C), con respuesta basada en el texto y en fuentes.**
La pregunta es qué pasa con un plazo de horas cuando la presentación cae en día **hábil**, no inhábil.

Lo que dice el texto (leído en la API de datos abiertos del BOE el 2026-11-30):

- 31.2, primer párrafo: el registro electrónico se rige, a efectos de cómputo, por la fecha y hora oficial
  de la sede electrónica de acceso.
- 31.2.b: el traslado a la primera hora del primer día hábil solo opera "a los efectos del cómputo de plazo
  fijado en días hábiles" y para el cumplimiento de plazos por los interesados. En día hábil no hay nada que
  trasladar.
- 31.2.c: para los plazos que han de cumplir las Administraciones, el cómputo empieza en la fecha y hora de
  presentación en el registro, y esa hora efectiva debe comunicarse a quien presentó. Este apartado no lleva
  la limitación a días hábiles de la letra b.
- 30.1: las horas hábiles son las de los días hábiles y se cuentan desde la hora y minuto de la notificación.

De ahí se deduce una tabla por casos. Solo la fila 3 sigue sin respuesta en el texto:

| Plazo del que cumple | Unidad | Presentación | Qué dice el texto | Motor (propuesta) |
|---|---|---|---|---|
| 1. Interesado | días hábiles | día inhábil | 31.2.b: se entiende hecha a la primera hora del primer día hábil siguiente | Traslada (plz16, plz28) |
| 2. Interesado | horas | día hábil | 31.2 y 30.1: el vencimiento sale de la hora y minuto de la notificación y la presentación se mide por la hora oficial de la sede | **Calcula**: compara el instante de presentación con el vencimiento |
| 3. Interesado | horas | día inhábil | Nada: 31.2.b se limita a días hábiles | Se niega, `pending_human_decision` (plz17) |
| 4. Administración | días u horas | cualquiera | 31.2.c: el cómputo empieza en la fecha y hora efectiva de presentación | **Calcula** desde ese instante; las horas solo cuentan dentro de días hábiles (30.1) |

La fila 4 con presentación en día inhábil y plazo en horas añade una lectura propia: la primera hora contada
es la primera de un día hábil, como ya hacen plz22 y plz27. Se marca como interpretación.

Qué dicen las fuentes consultadas, todas **doctrina o comentario, no fuente legal**:

- Un artículo de Economist & Jurist sobre el nuevo régimen sostiene que la regla de presentación en día
  inhábil funciona "al igual que ocurre en los plazos por horas". La frase es breve y no desarrolla el caso,
  así que apunta a que se aplicaría el mismo traslado a las horas, pero no lo prueba
  (https://www.economistjurist.es/articulos-juridicos-destacados/nuevo-regimen-de-computo-de-plazos-administrativos-en-la-ley-392015).
  Es el único apoyo hallado para decidir la fila 3 y por eso no se usa para cerrarla.
- Un comentario de la fase de anteproyecto entiende que las horas hábiles van de las 0:00 a las 23:59 de un
  día que no sea inhábil, lo que coincide con la interpretación de §2.1
  (https://www.legaltoday.com/practica-juridica/derecho-publico/derecho-administrativo/el-computo-de-plazos-en-el-anteproyecto-de-lpacap-2015-04-15/).
  Se refiere a un texto previo a la ley, no a su redacción final.
- El mismo artículo de Economist & Jurist subraya que la ley no excluye las horas de descanso, a diferencia
  de la Ley de Enjuiciamiento Civil, que excluye las de 20:00 a 8:00
  (https://www.economistjurist.es/?p=49698).
- Sobre la precisión: un comentario de derecholocal.es explica que el cómputo llega al minuto y no a los
  segundos (https://derecholocal.es/?p=15661). Coincide con la decisión de §2.1 de trabajar a precisión de
  minuto.

**Recomendación.** Cambiar el motor de "se niega en los dos casos" a "se niega solo en la fila 3". Es un
cambio acotado y trae tres fichas nuevas **propuestas, no creadas**: plz34 (interesado, plazo de horas,
presentación en día hábil dentro de plazo), plz35 (igual, un minuto después del vencimiento) y plz36
(plazo de la Administración con presentación en día hábil, desde la hora efectiva). La fila 3 sigue en tus
manos: ninguna fuente legal la resuelve y no se ha encontrado jurisprudencia.

**Cabo suelto en la decisión 1 de §3.0.** Dice que los días ampliados corren desde el día siguiente al
**vencimiento original**. Si ese vencimiento cae en día inhábil y el 30.5 lo prorroga, hay dos días
candidatos. La propuesta es contar desde el día siguiente al vencimiento **ya prorrogado por el 30.5**,
porque es el día en que el plazo vence de verdad según la ley y el 32.3 compara la petición con "el
vencimiento del plazo". No se ha encontrado fuente que lo resuelva: es una interpretación, a confirmar por
el propietario, y necesita una ficha propia (plz37 propuesta, no creada).

### 3.3 "Primera hora" en un registro abierto 24 horas (era la 3) · resuelta por interpretación

**Qué dice el texto.** 31.2.b habla de "la primera hora del primer día hábil siguiente"; 31.2.a dice que el
registro admite documentos todos los días del año, las 24 horas.

**Resolución.** Se representa como las **00:00** del primer día hábil, marcado `assumed`. Impacto:
**ninguno en plazos de días**, porque el cómputo cuenta días enteros; solo afecta al orden relativo de
documentos del mismo día, que el propio 31.2.b ya fija por hora efectiva. La salida lleva
`effective_at` con la marca `assumed`. **plz16 y plz28** no cambian.

### 3.4 Procedencia de los calendarios oficiales (era la 4) · resuelta por el texto

**Qué dice el texto.** El 30.7 manda a la AGE y a cada Comunidad Autónoma fijar su calendario de días
inhábiles, con sujeción al calendario laboral oficial, y publicarlo antes de cada año en el diario oficial
que corresponda.

**Verificado.** El calendario de la AGE para 2027 existe: Resolución de 5 de noviembre de 2026, de la
Secretaría de Estado de Función Pública, publicada en el BOE núm. 284 de 14 de noviembre de 2026
(BOE-A-2026-23826, páginas 153406 a 153408, ELI `https://www.boe.es/eli/es/res/2026/11/05/(2)`). Se basa
en la relación de fiestas laborales de 2027 de la Resolución de 8 de octubre de 2026, de la Dirección
General de Trabajo (BOE del 13 de octubre de 2026). Su anexo especifica los días por meses y por
Comunidades Autónomas.

**Lo que queda por hacer** sigue siendo SPIKE-03: transcribir cada calendario con la URL de su
resolución. Novedad útil: la página del documento ofrece, además de PDF, **EPUB y XML**; SPIKE-03 debe
comprobar si el anexo viene estructurado en el XML, lo que evitaría transcribir a mano el calendario de la
AGE. Los autonómicos se publican cada uno en su boletín.

### 3.5 Calendario de la residencia del interesado (era la 5) · resuelta por interpretación

**Qué dice el texto.** El 30.7 dice que el calendario de una Comunidad Autónoma comprende los días
inhábiles de las Entidades Locales de su ámbito. La resolución de la AGE de 2027 lo repite: para las
entidades locales valen los días que fijen las Comunidades Autónomas, y para la AGE en cada comunidad valen
los que esa comunidad declara festivos.

**Resolución.** El perfil de residencia es **una entrada explícita**: la Comunidad Autónoma
(`--residence ES-VC`, con el código ISO 3166-2 de la comunidad). **La CLI nunca lo infiere** de una
dirección, una IP ni un municipio. Una fiesta local que no esté en el calendario autonómico se añade a mano
(`--extra-inhabil AAAA-MM-DD`), como ya prevé `docs/ARRANQUE.md` §2.3, y la salida la marca como
`user_declared`. El perfil del órgano es igual de explícito (`--organ ES-AGE` o una comunidad).

### 3.6 Registro sin calendario cargado (era la 6) · resuelta por interpretación

**Qué dice el texto.** 31.3: la sede electrónica del registro fija sus días inhábiles según el ámbito
territorial de su titular y el calendario del 30.7; es el único calendario que se aplica en los registros,
sin el 30.6.

**Resolución.** Si falta el calendario del titular del registro, el motor devuelve **`calendar_missing` y no
calcula**. Hay una salida explícita, no silenciosa: con `--assume-no-holidays` calcula solo con sábados y
domingos y marca el resultado `provisional`, con aviso visible en texto, JSON y MCP. Nunca se inventa un
festivo (P-09).

**Caso de referencia.** `plz38` (§5) graba la salida: notificación el 2031-12-10 + 17 días hábiles
con `--assume-no-holidays`, con 2031 transcrito y 2032 sin calendario — vence el viernes 2032-01-02,
con los seis sábados y domingos de diciembre saltados y ningún festivo (el motor no consultó ningún
`calendario`), `status: provisional` y el aviso `calendar_assumed` nombrando 2032 y el ámbito sin
transcripción (REF-08 §3.6, S4 y S5). Sin el flag, la misma entrada es `calendar_missing`.

### 3.7 Plazos en días naturales (era la 7) · resuelta por interpretación

**Qué dice el texto.** 30.2: los plazos en días son hábiles salvo que una ley o el Derecho de la Unión
Europea disponga otro cómputo; los naturales deben hacerse constar en la notificación.

**Resolución.** El tipo de día es una **entrada**, nunca una deducción. Por defecto, hábiles. Para
naturales hace falta `--naturales --base-legal "<norma>"`; sin base legal el motor calcula como hábiles y
añade el aviso `natural_days_not_declared`: "si su notificación dice días naturales, repita el cálculo con
`--naturales`". Para los datos del catálogo, el campo de tipo de día se toma del procedimiento solo cuando
la fuente lo trae de forma expresa.

### 3.8 Tensión interna del art. 30.4 (era la 8) · resuelta por interpretación, con fuentes

**Contraste con el BOE.** El texto transcrito es exacto: la frase principal ancla el vencimiento en "el
mismo día en que se produjo la notificación, publicación o silencio" y la regla de relleno dice "día
equivalente a aquel en que comienza el cómputo".

**Qué dicen las fuentes.**

- La doctrina y la jurisprudencia entienden que el cómputo es **de fecha a fecha**, empieza el día
  siguiente a la notificación y termina en el día coincidente del mes o año de vencimiento (comentario con
  base en el art. 30.4: https://vlex.es/vid/computa-plazo-recurrir-resolucion-698019857).
- El día final es siempre el que, en el mes de vencimiento, tiene el mismo número que el día de la
  notificación, con la excepción del último día del mes cuando ese número no existe
  (https://www.civil-mercantil.com/node/5803, sobre la regla equivalente del art. 48.2 de la ley anterior).
- Tras la Ley 39/2015 sigue aplicándose esa doctrina unánime
  (https://www.civil-mercantil.com/node/3663).

**Resolución.** Manda la **frase principal**: el ancla es el día de la notificación. La regla de relleno solo
actúa cuando ese número de día no existe en el mes de vencimiento, y entonces el plazo termina el último día
del mes. **La segunda lectura de la versión anterior (ancla en el primer día contado, vencimiento el
sábado 2031-03-01 y prórroga al lunes 2031-03-03) no la apoya ninguna fuente consultada y se retira**.

**Comprobación de las fechas del ejemplo.** 2030-12-31 es martes; el vencimiento por la lectura adoptada es
el viernes 2031-02-28 (31 de febrero no existe), día hábil si ningún calendario lo declara inhábil. **plz09
no cambia.** El resto de fichas de meses y años (plz07, 08, 10 a 14 y 25) ya usaban esa lectura.

### 3.9 Resumen

| Pregunta | Estado | Qué hace el motor |
|---|---|---|
| 1. Ampliación y recursos | Interpretación | Nunca amplía solo; tope = mitad redondeada hacia abajo; aviso `extension_not_assumed` en recursos; acto presunto sin vencimiento |
| 2. Horas en registro, día inhábil | Abierta | Se niega: `pending_human_decision` |
| 3. "Primera hora" | Interpretación | 00:00 marcado `assumed`; sin efecto en plazos de días |
| 4. Procedencia de calendarios | Texto | Calendario AGE 2027 verificado; el resto, SPIKE-03 |
| 5. Calendario de residencia | Interpretación | Entrada explícita; nunca se infiere |
| 6. Registro sin calendario | Interpretación | `calendar_missing`; `--assume-no-holidays` da resultado `provisional` |
| 7. Días naturales | Interpretación | Entrada explícita con base legal; por defecto hábiles con aviso |
| 8. Tensión del 30.4 | Interpretación | Ancla en el día de la notificación |

**Qué te toca confirmar a ti**: las seis filas marcadas "Interpretación" y la fila "Abierta". Ninguna
cambia el texto de la ley; son decisiones sobre qué hace el motor.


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
| plz17 | art. 31.2.b + 30.1 | presentación electrónica en día inhábil, plazo de horas: el motor se niega, `pending_human_decision` (§3.2) |
| plz18 | art. 30.6 + 30.2 | discrepancia de ámbito en plena cuenta (órgano inhábil en el medio) |
| plz19 | art. 30.6 y 30.3 | discrepancia de ámbito en el día de vencimiento (interesado inhábil) |
| plz20 | art. 30.2 + 30.5 | naturales que vencen en domingo: prórroga al día hábil siguiente |
| plz21 | art. 30.1 | horas dentro del mismo día hábil |
| plz22 | art. 30.1 | horas cruzando un fin de semana (interpretación marcada) |
| plz23 | art. 30.1 | horas exactamente 24 h (día siguiente a la misma hora) |
| plz24 | art. 30.1 | horas: más de 24 h: la entrada se deniega, se expresa en días |
| plz25 | art. 30.4 | meses: notificación el 29 de enero + 1 mes, no existe día 29 en febrero |
| plz26 | art. 30.1 | horas cruzando cambio de año (31 dic 22:00 + 2 h) |
| plz27 | art. 30.1 | horas cruzando la medianoche entre dos días hábiles (interpretación marcada) |
| plz28 | art. 31.2.b | presentación electrónica el último día del año inhábil y salto a enero |
| plz29 | art. 32.1 (fuera de los arts. 30 y 31) | ampliación de la mitad, declarada como dependencia externa; con regla en §3.1 (puntos 1 a 3) |
| plz30 | arts. 122.1 y 124.1 (fuera de los arts. 30 y 31) | plazos de recurso sobre acto expreso: plazo base de un mes más aviso `extension_not_assumed` (§3.1); pendiente de revisión |
| plz31 | arts. 122.1 y 124.1 (fuera de los arts. 30 y 31) | recurso contra acto presunto: sin vencimiento, `no_deadline` (§3.1) |
| plz32 | art. 32.3 (fuera de los arts. 30 y 31) | ampliación pedida **y concedida** después del vencimiento: error `extension_after_deadline` (§3.1 puntos 1 y 3) |
| plz33 | art. 32.1 (fuera de los arts. 30 y 31) | tope de ampliación: la mitad de 5 días hábiles redondeada hacia abajo, máximo 2 (§3.1) |
| plz34 | arts. 31.2 y 30.1 | **fila 2**: plazo de horas del interesado presentado en día hábil, dentro de plazo: calcula y marca `on_time` (§3.2) |
| plz35 | arts. 31.2 y 30.1 | **fila 2**: el mismo caso un minuto después del vencimiento: calcula y marca `on_time` falso |
| plz36 | art. 31.2.c | **fila 4**: plazo de la Administración de 24 horas presentado en viernes: cuenta desde la hora efectiva, con el fin de semana saltado e interpretación marcada |
| plz37 | arts. 30.4 y 32.1 | el ancla del art. 32.3 es el vencimiento **real**, ya prorrogado por el 30.5: una concesión anterior a ese día no dispara el error |
| plz38 | art. 30.2 y 30.3 (REF-08 §3.6) | salida de emergencia: 2031-12-10 + 17 días hábiles con `--assume-no-holidays` cruzando a un año sin calendario (2032): vence el 2032-01-02, `status: provisional` y aviso `calendar_assumed`; sin el flag es `calendar_missing` (pendiente de revisión) |
| plz39 | art. 30.2 y 30.3 (REF-08 §3.6) | S4 sin mezclas: el mismo flag sobre un cómputo con calendario completo (2031-03-03 + 5 días hábiles, un festivo declarado): el festivo cuenta, vence el 2031-03-10, `provisional` entero (pendiente de revisión) |

La interpretación marcada en cada ficha queda descrita en el propio JSON y en §2 de este
documento; la revisión humana la confirmará o la corregirá. Nada de esto es asesoramiento
jurídico (S7).

## 6. Separación hechas / hipótesis

- **Hechas (visto en el BOE)**: transcripción literal del contenido de §1, la fecha de
  consolidación «06/11/2024», la marca de texto informativo y la inexistencia de anotaciones
  de modificación en los arts. 30 y 31 en la página consultada.
- **Hipótesis**: cada lectura añadida en §2 está marcada como interpretación, y puede revisarse
  por el propietario sin tocar la ley.
- **Preguntas abiertas**: las de §3, respondidas el 2026-11-30. La fila "Abierta" (§3.2) y las
  interpretaciones de §3.9 requieren tu confirmación antes de codear la regla que dependa de ellas.

## 7. Cambios que esta revisión exige en otros documentos

1. `docs/ARRANQUE.md` §2.3, viñeta de ampliación: sustituir "los plazos de recurso en general no se amplían"
   por el texto de §3.1 (la ampliación es potestativa, no se presume y la petición no suspende el plazo).
   **Ya aplicado** en `tramites-cli-arranque.md`.
2. `docs/ARRANQUE.md` §2.3, formato de los calendarios: el BOE ofrece también XML del documento; SPIKE-03
   comprueba si el anexo viene estructurado. **Ya aplicado**.
3. Motor de plazos (`internal/plazos`): añadir los resultados `no_deadline`, `extension_after_deadline`,
   `out_of_scope`, `provisional`, y los avisos `extension_not_assumed` y `natural_days_not_declared` al
   contrato y a los esquemas.
4. Fichas: plz17 (resultado esperado: error), plz30 (nuevo comportamiento) y las tres fichas nuevas
   plz31 a plz33, ya creadas. Ninguna se marca como validada.
5. Fuentes de §3: BOE (API de datos abiertos) para el texto legal; el resto son comentarios y doctrina,
   **no fuente legal**, y se citan como tales.
6. Tabla de §3.2 **aplicada** el 2026-11-30: el motor distingue las filas 1 a 4, el mensaje de
   `pending_human_decision` cita la fila 3, y plz34 a plz37 existen en `testdata/plazos/`. Los 37 casos
   están en verde y ninguno se salta.
