# el-formato-del
Base: f62ec640c45c19c1c5ea1c8e2de37e3ed1d7273e

## Requirements (verbatim, from the user)
R1 · "el formato del veredicto y la refutación queda publicado como contrato versionado con schemas y fixtures que la suite verifica contra el parser real"

## Done when
- contracts/review/v13 publica los schemas del veredicto y la refutación derivados de los structs del dominio, con la versión del directorio igual a schema.Current
- fixtures válidos decodifican con el parser real y sus claves coinciden con las properties de cada schema, en el documento y en findings, passes, inspection y refutaciones
- fixtures inválidos fijan los dos rechazos del contrato: esquema más nuevo que el binario y campo desconocido
- la política de versionado queda escrita en contracts/review: qué es aditivo, qué rompe y qué hace un binario viejo
- ningún verbo ni la conducta del review cambian: el contrato describe el formato que ya se escribe
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Steps
- [x] T1 · los schemas v13 del veredicto y la refutación nacen de los structs y el directorio lleva la versión vigente   R1 · route:inline · tree:154f1ae7fbca6289f48501076bbb729812ada382
- [x] T2 · fixtures válidos decodifican con el parser real y sus claves igualan las properties en cada nivel   R1 · route:inline · tree:154f1ae7fbca6289f48501076bbb729812ada382
- [x] T3 · fixtures inválidos fijan esquema futuro y campo desconocido   R1 · route:inline · tree:154f1ae7fbca6289f48501076bbb729812ada382
- [x] T4 · la política de versionado queda escrita junto al contrato   R1 · route:inline · tree:154f1ae7fbca6289f48501076bbb729812ada382
- [x] T5 · ## Unreleased lo nombra y check --run cierra verde   R1 · route:inline · tree:31480b9e61650fc83dc93c4906974a8948dc1281

## History
L1 · "el formato del veredicto y la refutación queda publicado como contrato versionado con schemas y fixtures que la suite verifica contra el parser real"
