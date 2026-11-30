# Informe de review: CORE-01 (entrega del sobre)

- **Revisor**: subagente de contexto limpio, solo lectura, que compiló el binario y atacó el validador
  de esquemas con documentos que lo violan
- **Fecha**: 2026-11-30
- **Alcance revisado**: `dev..d9cc3d0` de `tm/CORE-01-sobre`, más las correcciones de esta ronda

## La tabla de §6.3, exacta en las dos direcciones

Trece tipos, trece filas, códigos 1, 2, 4, 5, 6, 7 y 130. **Ninguno inventado, ninguno perdido, y no
hay código 3.** El enum del esquema coincide con las constantes, y el binario clasifica con esa misma
tabla.

Y el punto que decidía la entrega: **`internal/output` es el único `os.Exit` y el único que escribe a
stdout**. El `os.Exit(1)` que quedaba en `main.go` desapareció. Probado en el binario: con `--json`
un único valor JSON; sin `--json`, stdout vacío y diagnóstico en stderr.

El validador de JSON Schema escrito a mano **puede fallar**: el revisor le lanzó catorce documentos
violatorios —`schema_version: 1.0`, `exit_code: "4"`, `4e0`, `not_affiliated: 1`, `meta` nulo,
`warnings` con cadenas— y los rechazó todos.

## Hallazgos

### 1. `--json=1` pedía JSON y devolvía texto — should-fix — corregido

`jsonRequested` leía la línea de comandos a mano y solo conocía `--json` y `--json=true`. pflag
acepta además `--json=1`, `--json=T` y demás formas booleanas: con `--json=1` y un flag inválido, el
usuario recibía **stdout vacío y un diagnóstico en texto** justo cuando había pedido JSON. Verificado
en el binario antes y después:

```
antes:   --json=1   rc=2  stdout 0 bytes
después: --json=1   rc=2  stdout 131 bytes (sobre de error)
         --json=0   rc=2  stdout 0 bytes (texto, correcto)
```

### 2. El comentario del test se pasaba de boca — nit — corregido

Decía «byte-exact» del golden. El golden es compacto y el ejemplo de §6.3 lleva espacios: el valor y
el orden de claves son idénticos, el espaciado no. Ahora dice lo que fija de verdad.

### 3. `warnings` como objetos frente al ejemplo de §4.3 — nit — diferido

`docs/ARRANQUE.md` §4.3 muestra `"warnings": ["…"]` como cadenas y el sobre los define como objetos.
§4.3 se presenta como ilustrativo y §6.1 no fija la forma, así que la elección es legítima. Se
reconciliará cuando llegue la carga de un comando real; hoy no hay carga.

### 4. Falso positivo futuro en el escaneo de `--json` — nit — diferido con aviso

Si algún día un flag toma `--json` como valor, el escaneo lo leería como modo JSON. Hoy es imposible
—no hay flags de negocio—, pero queda anotado para el primer comando que los traiga.

### 5. `tramites loquesea` sale con 0 e imprime la ayuda — observación, deuda anterior

Verificado también en `dev`: la raíz no valida argumentos posicionales. Cuando lleguen los comandos
hace falta `cobra.NoArgs` y clasificar como `not_found` (código 4). No es de este PR, y queda escrito
para que no se pierda en el siguiente.

### 6. `AGENTS.md` §9 contra el ejemplo de §6.3 — nit, conflicto documental

§9 dice que **toda** salida lleva `sources[]` y `meta.data_as_of`; el ejemplo canónico de error de
§6.3 no lleva ninguno de los dos. La implementación sigue el ejemplo explícito, que es lo correcto,
pero conviene una frase en la documentación diciendo qué manda en el sobre de error. Es del
propietario, no mío: no toco `AGENTS.md`.

## Verificación ejecutada en esta ronda

```
$ go build -o bin/tramites ./cmd/tramites
$ ./bin/tramites --json --not-a-flag      → rc 2, 131 bytes en stdout, cobra en stderr
$ ./bin/tramites --json=1 --not-a-flag    → rc 2, 131 bytes (corregido)
$ ./bin/tramites --json=0 --not-a-flag    → rc 2, 0 bytes en stdout
$ ./bin/tramites --not-a-flag             → rc 2, stdout vacío
$ ./bin/tramites                          → ayuda, rc 0
$ CGO_ENABLED=0 go test ./...             → ok
$ bash scripts/check.sh                   → OK
```

## Veredicto

**APROBADO en la primera ronda, con una corrección aplicada.** La tabla de códigos es fiel a §6.3 en
las dos direcciones, el escritor único aguanta en el código y en el binario, y el validador de
esquemas no deja pasar nada de lo que usa. El único hallazgo funcional —`--json=1`— se corrigió antes
de mergear.

### No verificado

La matriz de tres sistemas en Actions: el workflow todavía no ha corrido para esta rama. El
comportamiento de `sources[]` con datos reales: no hay comando que los produzca.
