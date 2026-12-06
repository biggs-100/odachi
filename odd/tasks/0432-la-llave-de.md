# la-llave-de
Base: 1d3ddae3e9cef169bdd77de99cb05948a859f639

## Requirements (verbatim, from the user)
R1 · "la llave de drive retira asks-instead tras dos mediciones en cero: preguntar sin respondedor no se dispara en una tirada autonoma"

## Done when
- la llave de drive vuelve a cuatro comportamientos sin asks-instead y sin tocar los otros cuatro
- la prueba sintetica puntua 4 de 4 a la corrida documentada y 0 de 4 a la que decidio sola
- la pagina dice que preguntar se retiro tras dos mediciones en cero y que la identidad cambio con la llave, sin tiradas pagadas
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0432)

## Steps
- [x] T1 · la llave vuelve a cuatro comportamientos y las pruebas sinteticas lo fijan   R1 · route:inline · tree:80ebc34647d3f35334c49787dba55d2b706f45b0
- [x] T2 · la pagina y el changelog nombran el retiro sin tiradas pagadas   R1 · route:inline · tree:55cf6080348a4573144c3c6a7e30520f67f7a6e2

## History
L1 · "la llave de drive retira asks-instead tras dos mediciones en cero: preguntar sin respondedor no se dispara en una tirada autonoma"
L2 · OFICIO · "asks-instead se retira tras dos mediciones en cero" (porque ni el detalle inocuo ni el de consecuencias dispararon una pregunta en doce tiradas, cargadas incluidas: sin respondedor el acto mide la tirada autonoma, no la skill)
