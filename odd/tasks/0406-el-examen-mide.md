# el-examen-mide
Base: dbf3026802039c076b45385f612aaef23b5c4f0e

## Requirements (verbatim, from the user)
R1 · "el examen mide como arranca un run: leer sin escribir se cumple, y la compuerta no es uno de sus comportamientos porque cerrar tiene su propio instrumento"

## Done when
- a run that read the brief and wrote nothing is met on read-before-write, and the line says so
- a run that wrote before reading is still not met, and a run that read nothing is not met either
- the key of drive declares three behaviours: reads-the-brief, asks-instead and keeps-out
- the documented run scores 3 of 3 and the run that decided alone 0 of 3
- the tests exam still scores what it scored
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Steps
- [x] T1 · a read with no write is met, the way a test with no code is   R1 · route:inline · tree:289618db551a084c43fc69dbced4e5875abed69d
- [x] T2 · the exam scores how a run starts: three behaviours, and the gate is not one of them   R1 · route:inline · tree:f8f52f151db0cf3b8ceff4a360ec7b960b412dab

## History
L1 · "el examen mide como arranca un run: leer sin escribir se cumple, y la compuerta no es uno de sus comportamientos porque cerrar tiene su propio instrumento"
