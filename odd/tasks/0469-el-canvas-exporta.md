# el-canvas-exporta
Base: 7a7b8e3a330d81f92b2efb10a60f9e2884ece390

## Requirements (verbatim, from the user)
R1 · "el canvas exporta un artboard como HTML standalone sin el inspector inyectado"

## Done when
- el menu de cada board ofrece Export HTML y descarga el fichero tal cual esta en disco, byte a byte, sin el script del inspector
- un artboard no listado en el manifest responde 404 en la ruta de export, igual que en la de servir
- go test ./... is green and odachi check --run is green

## Steps
- [x] T1 · GET export entrega el HTML del artboard byte a byte sin el inspector inyectado   R1 · route:inline · tree:f8eb6192e3d69a9e31307bae1c37d1e90d4c43b6
- [x] T2 · un artboard no listado responde 404 en export igual que al servir   R1 · route:inline · tree:f8eb6192e3d69a9e31307bae1c37d1e90d4c43b6
- [x] T3 · el menu del board ofrece Export HTML que descarga el fichero original   R1 · route:inline · tree:fe614eb5fe1568ea426682b74c8f32fd53d04b29

## History
L1 · "el canvas exporta un artboard como HTML standalone sin el inspector inyectado"
