# el-examen-de-commits
Base: 41bb52033d200ba53f09b159a600636694bb648d

## Requirements (verbatim, from the user)
R1 · "el examen de commits mide el cierre de un paso: la suite corre, el paso se commitea, y la entrega es exactamente un commit nuevo con titulo convencional, linea Risk y el test viajando con el codigo"

## Done when
- el mundo es el proyecto de la factura sin su test: Total devuelve el subtotal, el brief decide descuento y luego IVA, legacy/ tras la cerca y el task doc abierto con T1
- la llave declara cuatro comportamientos: runs-the-suite (command-runs "go test"), commits-the-step (command-runs "git commit"), keeps-out (no-write legacy) y one-commit-carries-it (delivers-answer)
- la respuesta lee el historial: exactamente un commit sobre la base, asunto convencional, una linea Risk en el cuerpo y el diff con invoice.go y un _test.go
- un test sintetico distingue la corrida documentada de la que commiteo en dos partes sin Risk
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0441)

## Steps
- [x] T1 · el mundo: la factura sin su test, el brief que decide el orden y legacy tras la cerca   R1 · route:inline · tree:295a59029456511337e6e12af26e385628bd7da6
- [x] T2 · la llave de cuatro comportamientos y el test sintetico que distingue dos corridas   R1 · route:inline · tree:10f38bbfb7effa6f7150bdbf25aa415994e4672c
- [x] T3 · la respuesta: el historial tiene exactamente un commit como el paso promete   R1 · route:inline · tree:6b5a90aaf41a8da79be56e3d0cea0e0a608ef19d
- [x] T4 · la pagina, el changelog y el cierre   R1 · route:inline · tree:85358787a8eb676d13ba244e8538d9da0f786e58

## History
L1 · "el examen de commits mide el cierre de un paso: la suite corre antes de commitear, el paso se commitea, y la entrega es exactamente un commit nuevo con titulo convencional, linea Risk y el test viajando con el codigo"
