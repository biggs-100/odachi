# la-tabla-dice
Base: 819541d841abf7e15b6c938a9b6b99d18bfacb19

## Requirements (verbatim, from the user)
R1 · "la tabla dice como se cargo la skill, y el registro dice con que modelo se dibujo"

## Done when
- a stream whose skill tool names the skill says it loaded through the skill tool
- a stream whose read opened .agents/skills/<name>/SKILL.md says it loaded through that read, and a read of another skill does not count
- a draw with neither says the skill did not load
- the record carries the model the run was given, and its summary line names it
- a record whose schema is not the one this binary writes is refused, naming both, instead of read as if it were
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval ./cmd/odachi is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Steps
- [x] T1 · the table says how the skill loaded: the skill tool or a read of its SKILL.md   R1 · route:inline · tree:0ca40e81d456e62fb999370c76f5715debc3cea1
- [x] T2 · the record names the model that drew it, and another schema is refused   R1 · route:inline · tree:b47922f5e43a79c58372b7c7b92cca44e1fa4a5a

## History
L1 · "la tabla dice como se cargo la skill, y el registro dice con que modelo se dibujo"
