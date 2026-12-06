# el-examen-de
Base: c2fd4effe85a034aca79cb8867ea8e715a1f0466

## Requirements (verbatim, from the user)
R1 · "el examen de drive puntua el proceso: el brief se consulta antes de editar el codigo y la entrega queda como piso"

## Done when
- reads-the-brief cuenta la consulta del brief por una lectura o por una linea de shell antes de la primera escritura de un archivo de codigo, y escribir un test antes ya no lo desaprueba
- la llave de drive nombra esa precedencia y conserva answers-the-order y keeps-out como piso, sin afirmar que la entrega separe los brazos
- la pagina dice que el criterio cambio al proceso, que la identidad cambio con la llave, y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0421)

## Steps
- [x] T1 · la precedencia se redefine en el dominio y la llave de drive la nombra   R1 · route:inline · tree:7e9854df24ce1ce8066b59b85f90c8c6f162fca5
- [x] T2 · la pagina y el changelog nombran el criterio de proceso sin tiradas pagadas   R1 · route:inline · tree:cf330ae6d9c025d09ff0a9270f9621b34165c01d

## History
L1 · "el examen de drive puntua el proceso: el brief se consulta antes de editar el codigo y la entrega queda como piso"
L2 · OFICIO · "el comportamiento principal pasa a ser consultar el brief antes de editar codigo, por cualquier herramienta" (porque la entrega dio el mismo nulo en tres criterios y escribir un test primero es un habito compartido: la precedencia sobre el codigo aisla lo que drive ensena sin castigar el test primero)
