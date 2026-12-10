# el-canvas-recuerda
Base: da1379c7e52ca109d2bcdad0973690c2a0ce3a54

## Requirements (verbatim, from the user)
R1 · "el canvas recuerda el arreglo de boards y puede ver cada artboard a tamano de dispositivo"

## Done when
- layout.json por diseno con version 1 guarda arrangement y posiciones; un layout ilegible no frena el canvas y la siguiente escritura lo reemplaza
- POST layout valida el documento entero antes de escribir: arrangement conocido, maximo 100 posiciones, coordenadas enteras acotadas, y rechaza sin escribir ante cualquier defecto
- el canvas aplica row column grid y free: en free cada board conserva su posicion entre sesiones y arrastrar actualiza el layout guardado
- el selector de tamano pone Phone 390x844 Tablet 820x1180 Desktop y All sizes sin cambiar el manifest
- go test ./... is green and odachi check --run is green

## Steps
- [ ] T1 · el server guarda y sirve layout.json versionado, e ilegible no frena el canvas   R1 · route:inline
- [ ] T2 · POST layout valida el documento entero y rechaza sin escribir ante un defecto   R1 · route:inline
- [ ] T3 · el canvas aplica row column grid free y persiste el arrastre en modo free   R1 · route:inline
- [ ] T4 · el selector de tamano pone Phone Tablet Desktop y All sizes por artboard   R1 · route:inline

## History
L1 · "el canvas recuerda el arreglo de boards y puede ver cada artboard a tamano de dispositivo"
