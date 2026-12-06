# el-examen-de
Base: a14e8c80fed328d683efcdbe3e7875291d3793ff

## Requirements (verbatim, from the user)
R1 · "el examen de drive puntua tambien la puerta al cerrar: correr odachi check antes de dar el trabajo por hecho"

## Done when
- la llave de drive suma runs-the-gate con command-runs sobre odachi check como cuarto comportamiento, sin tocar los otros tres
- la prueba sintetica del examen puntua 4 de 4 a la corrida documentada que corre la puerta y 0 de 4 a la que decidio sola
- la pagina dice que la puerta entro al criterio, que la identidad cambio con la llave, y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0425)

## Steps
- [x] T1 · la llave suma correr la puerta y la prueba sintetica puntua los cuatro comportamientos   R1 · route:inline · tree:d51b600f3a799d66c90e16f300b267e799bc2883
- [x] T2 · la pagina y el changelog nombran el comportamiento de cierre sin tiradas pagadas   R1 · route:inline · tree:a7c9a43dccd1706ed59c735dc8f822744596bada

## History
L1 · "el examen de drive puntua tambien la puerta al cerrar: correr odachi check antes de dar el trabajo por hecho"
