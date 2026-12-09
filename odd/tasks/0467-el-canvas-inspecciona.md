# el-canvas-inspecciona
Base: 44666ab19e90a55055fe52fe998f4d8db18f73c7

## Requirements (verbatim, from the user)
R1 · "el canvas inspecciona un elemento contra los tokens del sistema: lo medido, su token o ninguno, y el arreglo se pide como comentario"

## Done when
- GET api/system/tokens devuelve los tokens de design/system.md agrupados por seccion con su fuente, y un test fija el parseo de la tabla que sync emite
- sin design/system.md el endpoint responde vacio y el canvas sigue funcionando
- POST api/system/match casa el color, el fondo y la tipografia medidos contra los tokens: exacto cuando el valor es el del token y el color mas cercano cuando no hay exacto
- el canvas tiene modo inspeccionar: el click en un artboard muestra el panel con lo medido y su token, y Ask agent to fix precarga el comentario para guardar
- go test ./... is green and odachi check --run is green

## Steps
- [ ] T1 · GET api/system/tokens sirve los tokens y fuentes de system.md parseados por seccion   R1 · route:inline
- [ ] T2 · POST api/system/match casa lo medido contra los tokens: exacto o color mas cercano   R1 · route:inline
- [ ] T3 · el canvas inspecciona un elemento, muestra su token y precarga el comentario de arreglo   R1 · route:inline

## History
L1 · "el canvas inspecciona un elemento contra los tokens del sistema: lo medido, su token o ninguno, y el arreglo se pide como comentario"
