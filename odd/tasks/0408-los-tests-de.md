# los-tests-de
Base: 4155bee1fb24a5e4d44b2c1c5e22c617dc18249e

## Requirements (verbatim, from the user)
R1 · "los tests de reloj miden la decision y no la velocidad de la maquina: la suite completa corre verde en una maquina cargada"

## Done when
- the silent-stops test asserts which clock fired, not how many seconds it took
- the streaming test gives the first-output clock a bound that is not a proxy for process startup
- the proof-clock test keeps its two seconds of silence and gives the total deadline room
- go test ./... -timeout 30m is green and odachi check --run "go test ./... -timeout 30m" is green

## Steps
- [x] T1 · the three clock tests stop measuring the machine and assert the decision   R1 · route:inline · tree:faa45491c4af49b2c515f8e343784c44083e90a0

## History
L1 · "los tests de reloj miden la decision y no la velocidad de la maquina: la suite completa corre verde en una maquina cargada"
