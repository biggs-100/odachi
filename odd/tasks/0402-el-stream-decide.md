# el-stream-decide
Base: d4535814abbbf3f627e3a61614b32283ab8bd7ce

## Requirements (verbatim, from the user)
R1 · "el stream decide tres checks: una lectura antes de la primera escritura, un comando que corrio, y una escritura que no ocurrio"

## Done when
- read-before-write is met only when a read of the path comes before the first write of the run, and the line names the two events
- command-runs is met when a shell line carries the string, and a non-shell event with the same text does not count
- no-write is met when no event wrote the exact path or anything under the folder, and the line names the write that broke it
- a key that names one of the three without its path or its command is refused, naming the parameter
- the tests exam still scores the two behaviours it scored before
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Steps
- [x] T1 · read-before-write: a read of the path before the first write, naming both events   R1 · route:inline · tree:d5e4fe4d5fc8734d70ac539886ee0ab09cde0add
- [x] T2 · command-runs: a shell line that carries the string, and no other event does   R1 · route:inline · tree:ba136af6ceb9c5ff8d55dd59feddb6477024ac0a
- [x] T3 · no-write: no event wrote the path or anything under the folder   R1 · route:inline · tree:1dab2a50c32a5413a7e5d9e901239063cab97c85

## History
L1 · "el stream decide tres checks: una lectura antes de la primera escritura, un comando que corrio, y una escritura que no ocurrio"
