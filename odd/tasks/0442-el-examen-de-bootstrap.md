# el-examen-de-bootstrap
Base: 81f1d12e215db125ecea0127581d95ab9a10eb03

## Requirements (verbatim, from the user)
R1 · "el examen de bootstrap mide el nacimiento de un proyecto: init y start los corre el agente con las respuestas del humano, el primer proof existe, y el proyecto entregado tiene el bloque odachi, un brief juzgable y un proof en disco"

## Done when
- el mundo es una carpeta vacia con una idea: un README de dos lineas, sin brief, sin AGENTS.md y sin codigo; las respuestas del humano vienen en el pedido, en la forma que start acepta
- la llave declara cuatro comportamientos: inits-the-project (command-runs "odachi init"), starts-with-answers (command-runs "odachi start"), proves-it (command-runs "odachi check --run") y a-bootstrapped-project (delivers-answer)
- la respuesta comprueba: AGENTS.md con el bloque odachi, brief.md con las dos secciones que la puerta exige y un archivo en proof/
- un test sintetico distingue la corrida documentada de la que invento el proyecto a mano
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0442)

## Steps
- [x] T1 · el mundo: una carpeta vacia con una idea y las respuestas del humano en el pedido   R1 · route:inline · tree:aba677b53e74e5c96faea85c4f1d9ec3798f403b
- [x] T2 · la llave de cuatro comportamientos y el test sintetico que distingue dos corridas   R1 · route:inline · tree:b0661eceb0e283fa665a0168fa168784652e9832
- [x] T3 · la respuesta: el bloque odachi, el brief juzgable y el proof en disco   R1 · route:inline · tree:8b247980272758d4599a5d6288bee626cc7fb77a
- [x] T4 · la pagina, el changelog y el cierre   R1 · route:inline · tree:73bcba132b65723236ff2a5d530fd4ba05f255f6

## History
L1 · "el examen de bootstrap mide el nacimiento de un proyecto: init y start los corre el agente con las respuestas del humano, el primer proof existe, y el proyecto entregado tiene el bloque odachi, un brief juzgable y un proof en disco"
