# Informe de review: CMD-02a (`data update` y `data status`)

- **Revisor**: subagente de contexto limpio que construyó el binario desde un `git archive` y probó
  **trece comandos sin tocar la red**, con un proxy muerto y directorios de datos falsos
- **Fecha**: 2026-11-30
- **Alcance**: `origin/dev...` la rama `tm/CMD-02a-data`, más las correcciones de esta ronda

## Hallazgos

### 1. El gate de una vez al día se creía un sello sin base de datos — should-fix — corregido

El peor de la ronda, y de los que engañan: con el sello de hoy pero **sin `tramites.db`**, el gate
respondía «ya se actualizó hoy», **no descargaba**, y acto seguido creaba una base **vacía** que
presentaba como la descarga del día: once ficheros, **cero unidades**, fecha de hoy. El usuario no podía
recuperarse hasta el día siguiente o con `--force`.

**Corrección**: el gate solo cuenta si la otra mitad del registro está ahí. Un sello suelto no es una
instantánea. Con test, comprobado en rojo quitando la comprobación: «nothing was fetched» y «zero units».

### 2. Un sello ilegible hacía decir «nunca se ha descargado nada» — nit — corregido

Con base de datos en disco y el sello corrupto, el mensaje afirmaba que no se había descargado nada.
Mentira: la base estaba. Ahora dice que la instantánea existe y su sello no se puede leer, con la pista
del update que lo reescribe.

### 3. El par base + sello no es atómico en una muerte abrupta — nit — diferido a `REF-03`

La importación confirma su transacción y después se escribe el sello. Un `kill -9` entre las dos deja
base nueva con sello viejo: `data status` informa de una fecha anterior a los datos. No hay pérdida y se
cura solo, pero el comentario prometía más de lo que garantiza. Va al backlog con el arreglo apuntado
—llevar el sello dentro de la transacción— porque toca el contrato entre `app` y `store`.

### 4. Un sello con fecha futura producía edad negativa — nit — corregido

`age_days: -5` salía del binario, violando el `minimum: 0` del esquema, y la página imprimía «hace -5
días». Ahora la edad se recorta a cero y se avisa de que el reloj se movió.

## Lo que se comprobó y estaba bien

- **El sobre no se movió**: los goldens de `deadline` y `calendar` son byte a byte los de `dev`, y el
  tercer payload es aditivo y sin dialecto propio.
- **Códigos de salida**: los trece comandos con el código de §6.3, incluido `network` (6) con el proxy
  muerto y `data_missing` (4) sin instantánea.
- **La regla de una vez al día**, medida en días civiles de Madrid: sello de las 23:59 y ejecución a las
  00:01 descarga, como debe.
- **P-06**: instantánea de 40 días → aviso, salida 0, nunca bloqueo.
- **Pureza**: `internal/cli` no importa `internal/source` ni el store; el analizador de arquitectura en
  verde.

## Verificación ejecutada

```
$ ./bin/tramites.exe data status            → data_missing, exit 4
$ ./bin/tramites.exe --json data status     → sobre de error, exit 4
$ data update (proxy muerto)                → network, exit 6, nada escrito
$ go test ./internal/app/                   → ok (tres tests nuevos)
$ make check                                → OK
```

## Veredicto

**CAMBIOS en la primera ronda; aprobado tras corregir.** El comando se comporta como dice el documento
en los trece casos probados, y el defecto que importaba —servir una base vacía como la descarga del
día— está cerrado con test. Los otros tres eran honestidad del mensaje, atomicidad declarada y un
número imposible.

### No verificado

La descarga real contra la fuente: el revisor usó un proxy muerto a propósito, y `make live` sigue
siendo el camino para ejercitarla.
