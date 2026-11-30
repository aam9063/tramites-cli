# Consulta escrita sobre el acceso automatizado al SIA

- **Origen**: `docs/legal.md` §3, decisión B firmada el 2026-11-30
- **Estado**: **redactada, pendiente de envío por el propietario**. No se ha enviado nada.
- **A quién va dirigida**: Dirección General de Gobernanza Pública, Secretaría de Estado de Función
  Pública, Ministerio para la Transformación Digital y de la Función Pública. Es el órgano que el
  aviso legal de `administracion.gob.es` identifica como coordinador de los contenidos y la elección
  de enlaces del portal. Dirección postal que figura en ese mismo aviso: c/ Mármol, 2 — 28071 Madrid.
  Teléfono 060. El correo electrónico de contacto **no está verificado**: hay que buscarlo en el
  registro de contacto del portal o usar la sede electrónica antes de enviar.

## Texto propuesto

> Asunto: Consulta sobre reutilización y acceso automatizado al catálogo del SIA
>
> Buenos días:
>
> Escribo en relación con la reutilización de la información del Sistema de Información
> Administrativa (SIA) publicado en el Punto de Acceso General `administracion.gob.es`.
>
> Estoy desarrollando `tramites-cli`, una herramienta de línea de comandos de código abierto
> (licencia MIT, aún en construcción) que consultará **en local** información pública sobre
> procedimientos administrativos: qué trámite es, dónde se presenta y cuándo vence su plazo. El
> proyecto se ha diseñado con estas reglas, que la herramienta cumplirá en todas sus salidas:
>
> - es de **solo lectura**: no inicia, no presenta ni modifica ningún procedimiento, y no usa
>   certificados ni Cl@ve;
> - es un **proyecto independiente**, sin vinculación con ninguna Administración, y así lo declarará
>   en cada respuesta, junto con la advertencia de que no constituye asesoramiento jurídico;
> - **citará el origen** de los contenidos en cada respuesta, con la URL y la fecha de la instantánea;
> - **no usará escudos, logotipos ni colores institucionales**, y no sugerirá carácter oficial.
>
> La consulta es la siguiente:
>
> 1. El buscador de trámites ofrece una descarga de resultados en CSV y XML con un máximo de 10.000
>    resultados. ¿Existe un canal oficial para obtener el catálogo completo, o una API de consulta
>    del SIA? En caso afirmativo, ¿cuáles son sus condiciones de uso?
> 2. El fichero `robots.txt` del portal indica «Permitimos todos los bots. Se exceptua la URI
>    /buscador». ¿Debe entenderse que esa exclusión alcanza también a la URL que sirve la descarga
>    CSV/XML de resultados? ¿Cuál es la ruta de descarga y qué tratamiento prefiere esa Dirección
>    General para ella?
> 3. Si no existe canal oficial ni autorización para la descarga automatizada, ¿sería aceptable que
>    la herramienta se limitara a importar el fichero que un usuario exporte manualmente desde el
>    buscador? Es la alternativa que aplicamos por defecto mientras no haya respuesta.
> 4. En caso de autorizarse el acceso automatizado, ¿alguna condición adicional sobre frecuencia,
>    identificación del cliente o redistribución de los datos en una herramienta de código abierto?
>
> Como compromiso, y aunque la respuesta fuese afirmativa, la herramienta se atendría a lo siguiente:
> una actualización como máximo una vez al día; una petición por minuto dentro de la ventana
> 01:00-06:45 GMT que indica el `robots.txt` del portal; `User-Agent` honesto con la versión y la URL
> del repositorio; y parada inmediata ante un `429`, un `403` o cualquier reto, sin reintentos ni
> elusión de límites.
>
> Quedo a su disposición para aclarar cualquier extremo y agradezco de antemano su tiempo.
>
> Un saludo,

## Antes de enviar

La carta describe el proyecto **por su diseño**, no por lo ejecutado: hoy no hay código, ni `LICENSE`,
ni `README`. Si cuando se envíe ya existe binario, sustituir el tiempo verbal y comprobar cada
afirmación contra el binario antes de firmarla. Lo que **no** se puede enviar es una promesa que el
código no cumpla.

Además, antes de pulsar enviar:

1. Verificar el canal de contacto (el aviso legal solo da la dirección postal `c/ Mármol, 2 — 28071
   Madrid` y el teléfono 060; el correo hay que confirmarlo en la sede).
2. Re-sellar la fecha de la evidencia de `docs/legal.md`: las citas se leyeron el 2026-11-30 y su
   validez es temporal.
3. Guardar el acuse y abrir un PR que actualice el registro de abajo y `docs/legal.md`.

## Registro

| Campo | Valor |
|---|---|
| Fecha de envío | <!-- pendiente --> |
| Canal | <!-- pendiente: sede, correo o registro --> |
| Acuse o número de registro | <!-- pendiente --> |
| Respuesta | <!-- pendiente: pegar literal y fecha, y abrir PR que actualice docs/legal.md --> |

## Qué pasa con cada respuesta

| Respuesta | Efecto |
|---|---|
| No hay canal ni autorización | Se consolida la opción A: SIA solo por `data import`. Se cierra la dependencia de SPIKE-01 sin descarga. |
| Hay canal oficial | Se actualiza `docs/legal.md` §3 y §2.4 de `docs/ARRANQUE.md` **antes** de escribir el descargador, con la URL y las condiciones citadas. |
| Hay autorización con condiciones | Las condiciones entran como restricciones duras: test que las imponga, no una nota. |
| Silencio | No se interpreta como permiso. Sigue rigiendo A. |
