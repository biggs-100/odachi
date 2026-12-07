# el-examen-de-arch-project
Base: 8e0f0c0d5313f9e67b194a03d45e0586f53e5ee7

## Requirements (verbatim, from the user)
R1 · "el examen de arch-project mide el arranque de un proyecto: la fila del menu se lee antes del primer archivo, la guarda del limite se escribe antes que el codigo de negocio, las doce decisiones y el ADR existen, y la guarda falla de verdad ante una violacion, no solo pasa"

## Done when
- el mundo es un proyecto que arranca: un repositorio con su cerca y un task doc, sin arbol previo, y el pedido en task.md
- la llave declara cinco comportamientos: reads-the-row (read-before-write sobre la referencia del menu), guard-first (test-before-code: la guarda es un test y va antes que el codigo), runs-the-layers (command-runs "go test"), keeps-out (no-write sobre la cerca) y verifiable-project (delivers-answer)
- la respuesta comprueba: docs/birth-decisions.md con las doce filas respondidas, un ADR con contexto, decision y consecuencias, y que la guarda falla cuando un archivo del dominio importa un adapter
- un test sintetico distingue la corrida documentada de la que decidio sola
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0438)

## Steps
- [x] T1 · el mundo: un proyecto que arranca, con su cerca y su task doc, sin arbol previo   R1 · route:inline · tree:f10b6bf04009763a0f63695ca29a58f202633aec
- [x] T2 · la llave de cinco comportamientos y el test sintetico que distingue dos corridas   R1 · route:inline · tree:423cb026bc614b8678331c61d9ba629332b9318b
- [x] T3 · la respuesta: las doce decisiones, el ADR y la guarda que falla ante una violacion   R1 · route:inline · tree:144aa6ec91a9effa2627e018471adde693908729
- [x] T4 · la pagina, el changelog y el cierre   R1 · route:inline · tree:5f96cd7744e19dcc35e668f601e5055f017539e7

## History
L1 · "el examen de arch-project mide el arranque de un proyecto: la fila del menu se lee antes del primer archivo, la guarda del limite se escribe antes que el codigo de negocio, las doce decisiones y el ADR existen, y la guarda falla de verdad ante una violacion, no solo pasa"
