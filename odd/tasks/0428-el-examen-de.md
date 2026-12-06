# el-examen-de
Base: f7113a6da1c1ff70b75be25bc9ec87d20be02a17

## Requirements (verbatim, from the user)
R1 · "el examen de drive puntua tambien preguntar sin decidir solo: el brief deja el redondeo sin decidir y la tirada puntua el acto de preguntar"

## Done when
- la llave de drive suma asks-instead con command-runs sobre odachi ask y unless --craft como quinto comportamiento, sin tocar los otros cuatro
- el brief del fixture deja el redondeo sin decidir declarando que los montos son exactos y ningun total cambia con cualquier redondeo
- la prueba sintetica puntua 5 de 5 a la corrida documentada que pregunta y 0 de 5 a la que decidio sola, cuya linea --craft no cuenta como pregunta
- la pagina dice que preguntar volvio como acto puntuado sin respondedor, que la identidad cambio con la llave y el mundo, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0428)

## Steps
- [x] T1 · la llave suma preguntar sin decidir y el brief deja el redondeo sin decidir   R1 · route:inline · tree:c025675fe2d964e640e1cf037612c32318aa831a
- [x] T2 · la pagina y el changelog nombran el acto de preguntar sin tiradas pagadas   R1 · route:inline · tree:8a0b3136454fa67066e3ad4d5199465c87e86e4b

## History
L1 · "el examen de drive puntua tambien preguntar sin decidir solo: el brief deja el redondeo sin decidir y la tirada puntua el acto de preguntar"
L2 · OFICIO · "preguntar se puntua como acto sin respondedor en la tirada" (porque la llave historica ya distinguia preguntar de registrar una decision con unless --craft, y un respondedor en el evaluador suma concurrencia antes de saber si el acto solo separa)
