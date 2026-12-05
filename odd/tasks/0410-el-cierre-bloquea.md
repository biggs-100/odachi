# el-cierre-bloquea
Base: bae6f3b75276dccef701cb7b9815280c19c331ee

## Requirements (verbatim, from the user)
R1 · "el cierre bloquea el cambio de una skill que ya tiene examen y no tiene record para su identidad actual, y deja las otras skills sin examen como advertencia"

## Done when
- un arbol que cambia el texto de drive sin record para su identidad actual falla el check, nombrando la skill y el comando que la paga
- un arbol que cambia el texto de drive con un record para su identidad actual pasa esa compuerta
- un arbol que cambia una skill sin examen advierte y no bloquea

## Steps
- [x] T1 · la regla es pura: nombra las skills cambiadas cuyo examen esta sin pagar, y advierte del resto   R1 · route:inline · tree:508e712f37606842d76edaa4700b2d9b82dd2c95
- [x] T2 · el cierre lee el arbol y el store y bloquea o advierte por esa regla   R1 · route:inline · tree:17b412cbe7f5132ddeaf481bd95da76d4abf1224
- [x] T3 · la pagina dice que el cierre pide el examen cuando una skill medida cambio   R1 · route:inline · tree:4d8bdfa138e5c2fbbe8cb7a6b8d5e77da1b4bb7b

## History
L1 · "el cierre bloquea el cambio de una skill que ya tiene examen y no tiene record para su identidad actual, y deja las otras skills sin examen como advertencia"
