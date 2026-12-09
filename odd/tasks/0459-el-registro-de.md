# el-registro-de
Base: 272cdfcbbf3edc2afd0784eecb30bc2c37af36ac

## Requirements (verbatim, from the user)
R1 · "el registro de verificación queda publicado como contrato versionado con schemas y fixtures que la suite verifica contra el parser y el validador reales"

## Done when
- contracts/verify/v2 publica el schema del registro de ambos esquemas, con el recibo del runtime, derivado de los structs del dominio
- fixtures válidos de ambos esquemas decodifican y validan con el parser y Validate reales, y sus claves igualan las properties del schema
- fixtures inválidos fijan esquema futuro y campo desconocido con el mensaje que el binario ya usa
- la política de versionado del registro queda escrita junto al contrato y apunta a la del review
- ningún verbo ni la conducta de verify cambian: el contrato describe el formato que ya se escribe
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Steps
- [x] T1 · el schema v2 del registro y su recibo nacen de los structs con la versión vigente del par 1/2   R1 · route:inline · tree:f8cdb128d6e184fce621df176b57de9385246124
- [x] T2 · fixtures de ambos esquemas decodifican y validan, y sus claves igualan las properties   R1 · route:inline · tree:f8cdb128d6e184fce621df176b57de9385246124
- [x] T3 · fixtures inválidos fijan esquema futuro y campo desconocido   R1 · route:inline · tree:f8cdb128d6e184fce621df176b57de9385246124
- [x] T4 · la política del registro queda escrita y el contrato del review apunta a ella   R1 · route:inline · tree:f8cdb128d6e184fce621df176b57de9385246124
- [x] T5 · ## Unreleased lo nombra y check --run cierra verde   R1 · route:inline · tree:c155d177c27b68c3034af310e71d4df44e6a63b2

## History
L1 · "el registro de verificación queda publicado como contrato versionado con schemas y fixtures que la suite verifica contra el parser y el validador reales"
