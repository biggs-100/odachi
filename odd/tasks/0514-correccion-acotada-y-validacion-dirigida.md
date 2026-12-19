# correccion-acotada-y-validacion-dirigida
Base: c80b7caf4ed0ddb2d96da79bcdf6ee631614f4f1
Mirror: odd/correccion-acotada-y-validacion-dirigida/tasks

## Requirements (verbatim, from the user)
R1 · "una correccion abierta despues de cerrar todos los pasos tiene un presupuesto de lineas autoradas de `min(200, ceil(original/2))`, donde original es el total de lineas autoradas de la feature en su primer cierre; pasarse del presupuesto se rechaza nombrando el numero y la salida posible"

## Done when
- `odachi plan --correction` calcula `min(200, ceil(original/2))` sobre las lineas autoradas de la feature y rechaza una correccion sobre el presupuesto sin `--because`, mientras con `--because "<razon>"` la acepta y deja la razon en la task doc
- un fixture de `review --since` con un hallazgo activo en una ruta corregida re-ejecuta solo las lentes que ese hallazgo o las rutas movidas piden, conserva las demas lentes del veredicto previo y las lista como preservadas
- un fixture sin rutas movidas ni hallazgos activos no paga lentes nuevas y conserva el veredicto previo explicado
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0514)

## Steps
- [x] T1 · Metadatos de correccion en taskdoc y lineas originales   R1 · S1 · route:inline · tree:6a2df4dd34b51db394f2af6ce6c7d6770cff57e4
- [x] T2 · Presupuesto proporcional y because en plan correction   R1 · S2 · route:inline · tree:6a2df4dd34b51db394f2af6ce6c7d6770cff57e4
- [x] T3 · Seleccion dirigida de lentes y prompt con hallazgos activos y pases preservados   R1 · S3,S4 · route:inline · tree:6a2df4dd34b51db394f2af6ce6c7d6770cff57e4
- [x] T4 · Pruebas, docs y changelog minor de 0514   R1 · S5,S6 · route:inline · tree:6a2df4dd34b51db394f2af6ce6c7d6770cff57e4
- [x] T5 · re-verificar hallazgos activos en correcciones de codigo sin lente inicial   R1 · correction · tree:6ea083bbda7699b5c699258072d5407940479801
- [x] T6 · re-verificar hallazgos activos tambien en deltas docs-only   R1 · correction · tree:16730050c66d7ca8ee1ac645aa48805131ab4045

## History
L1 · "una correccion abierta despues de cerrar todos los pasos tiene un presupuesto de lineas autoradas de `min(200, ceil(original/2))`, donde original es el total de lineas autoradas de la feature en su primer cierre; pasarse del presupuesto se rechaza nombrando el numero y la salida posible"
