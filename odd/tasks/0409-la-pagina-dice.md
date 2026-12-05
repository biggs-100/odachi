# la-pagina-dice
Base: 8c810f446f0d74ab437af2ba4c624101440ed113

## Requirements (verbatim, from the user)
R1 · "la pagina dice lo que las corridas mostraron y no una causa que no puede ver, y un registro sin identidad se rechaza por eso"

## Done when
- the page says the prompt names the brief and the six runs never opened it, instead of saying the prompt never points at it
- the page says the scored behaviours halved, not the draws
- a record with a valid schema and no identity is refused naming the identity
- a record from another schema is still refused naming both
- go test ./... -timeout 30m is green and odachi check --run "go test ./... -timeout 30m" is green

## Steps
- [x] T1 · the page says what the six runs showed, not a cause it cannot see   R1 · route:inline · tree:8af75e568daa405504b6823e92f723669ec0d12e
- [x] T2 · a record without an identity is refused for that, after the schema   R1 · route:inline · tree:64cff3aab236fedd30b89151334f525359640abe

## History
L1 · "la pagina dice lo que las corridas mostraron y no una causa que no puede ver, y un registro sin identidad se rechaza por eso"
