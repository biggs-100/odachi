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
- [x] T1 · el server guarda y sirve layout.json versionado, e ilegible no frena el canvas   R1 · route:inline · tree:a2765efdcf28694c38aed3c7e180433fe0c9a24d
- [x] T2 · POST layout valida el documento entero y rechaza sin escribir ante un defecto   R1 · route:inline · tree:a2765efdcf28694c38aed3c7e180433fe0c9a24d
- [x] T3 · el canvas aplica row column grid free y persiste el arrastre en modo free   R1 · route:inline · tree:cc057cdf45443d9fa6f2fb1afd7b9117846ff4b1
- [x] T4 · el selector de tamano pone Phone Tablet Desktop y All sizes por artboard   R1 · route:inline · tree:24ebb40d6189a7b79ad6e3b16fa36cac12cee745

## History
L1 · "el canvas recuerda el arreglo de boards y puede ver cada artboard a tamano de dispositivo"
L2 · OFICIO · "dejar el alfa parcial como deuda nombrada en vez de capa de comparacion nueva" (porque un token translucido no es el valor opaco medido; corregirlo exige comparar alfa end to end, que es su propio paso y no este layout)
L3 · OFICIO · "dejar los tres WARNING de 0467 como deuda nombrada fuera de 0468" (porque son defectos del matcher ya mergeado (alfa parcial leido como opaco, sistemas oklch/hsl sin match, system ileible confudido con sin-token); mezclarlos en el layout rompe un paso por feature)
