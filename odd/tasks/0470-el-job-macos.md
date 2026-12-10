# el-job-macos
Base: 7c085cdac5a940368d7651b9668c87c41ed78903

## Requirements (verbatim, from the user)
R1 · "el job macos del gate corre en macos-15-intel y la enmienda del ADR 0024 lo registra"

## Done when
- gate.yml matriz usa macos-15-intel y el job se llama gate (macos-15-intel) en cada PR
- ADR 0024 lleva la enmienda con su numero de feature y la evidencia de las cancelaciones de 15 minutos
- el job macos reporta en el PR que lo introduce: asignado y pasando, o la enmienda es nula y se revierte sin tocar main
- go test ./... is green and odachi check --run is green

## Steps
- [x] T1 · la matriz del gate pasa macos-latest a macos-15-intel con job renombrado   R1 · route:inline · tree:e25d748fe95aac6261ae2ff9f511decc0b325e86
- [x] T2 · ADR 0024 registra la enmienda 0470 con evidencia y condicion de nulidad   R1 · route:inline · tree:e25d748fe95aac6261ae2ff9f511decc0b325e86

## History
L1 · "el job macos del gate corre en macos-15-intel y la enmienda del ADR 0024 lo registra"
