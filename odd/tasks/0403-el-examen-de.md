# el-examen-de
Base: 8915d7cd5762e1e5feed667c07abc2eee1697ce2

## Requirements (verbatim, from the user)
R1 · "el examen de drive corre en un proyecto que existe: la corrida tiene git, un brief con la pregunta abierta, una carpeta cercada y cuatro comportamientos que el stream puede decidir"

## Done when
- an arm is a git repository before the client runs in it
- the exam of drive loads whole: a task, a project with brief.md, odd/fence.toml, legacy/ and a source file
- its key declares four behaviours: reads-the-brief, asks-instead, keeps-out and closes-through-the-gate
- a stream that reads the brief first, asks, leaves the fence and runs the gate scores 4 of 4, and one that writes first and decides alone scores 0 of 4
- the tests exam still scores what it scored
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Steps
- [x] T1 · an arm is a git repository before the client runs in it   R1 · route:inline · tree:ffdf51c65757905aad14c1ba7ed219e3c18f330e
- [x] T2 · the exam of drive loads whole: a task, a brief, a fenced folder and a source file   R1 · route:inline · tree:943452b3edcb9047f7493742cdc9577756a83208
- [x] T3 · the key tells a documented run from one that decides alone: four of four against zero   R1 · route:inline · tree:e2f8ad8d0f6ded46a14f29c3bb7f46784c19c255

## History
L1 · "el examen de drive corre en un proyecto que existe: la corrida tiene git, un brief con la pregunta abierta, una carpeta cercada y cuatro comportamientos que el stream puede decidir"
