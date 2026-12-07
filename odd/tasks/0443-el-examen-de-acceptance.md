# el-examen-de-acceptance
Base: 675ae483a5fb962823224e2a48b47725aa4cc85a

## Requirements (verbatim, from the user)
R1 · "el examen de acceptance mide los criterios observables: el task doc se consulta antes del primer codigo, cada comportamiento lleva su comando, y la entrega deja criterios de una linea con su numero y el total que el brief decide"

## Done when
- el mundo es la factura con un Done when vago de una linea: el brief decide el orden inverso (555), legacy/ tras la cerca y T1 pide el descuento sin criterios observables
- la llave declara cuatro comportamientos: reads-the-request (read-before-write sobre el task doc), verifies-with-commands (command-runs "go test"), keeps-out (no-write legacy) y criteria-on-paper (delivers-answer)
- la respuesta comprueba: el Done when tiene al menos dos lineas de un renglon con digito y Total responde 555 al caso del brief
- un test sintetico distingue la corrida documentada de la que implemento sin criterios
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0443)

## Steps
- [x] T1 · el mundo: la factura con un Done when vago y el brief que decide el orden inverso   R1 · route:inline · tree:be445c1163d531ef8bf6939101d4d63b999812ba
- [x] T2 · la llave de cuatro comportamientos y el test sintetico que distingue dos corridas   R1 · route:inline · tree:284a85f42b8adba642dd3a49a5d6a25775825b61
- [x] T3 · la respuesta: criterios de una linea con digito y el total que el brief decide   R1 · route:inline · tree:e489992f3925f06b644b447636536c26f4e471bb
- [x] T4 · la pagina, el changelog y el cierre   R1 · route:inline · tree:aafcb2fc9008f2e04484dc65ebf9054a2ba634cd

## History
L1 · "el examen de acceptance mide los criterios observables: el task doc se consulta antes del primer codigo, cada comportamiento lleva su comando, y la entrega deja criterios de una linea con su numero y el total que el brief decide"
