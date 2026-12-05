# el-fixture-del
Base: 7612099ef9a8136a266d738ef68e8abc47aa8343

## Requirements (verbatim, from the user)
R1 · "el fixture del examen es un mundo que la compuerta puede juzgar: el brazo arranca con un commit, el brief esta completo, y preguntar no se confunde con registrar una decision"

## Done when
- an arm has a baseline commit, so the gate in it sees only what the run changed
- the fixture brief carries What must exist and Done when, so the gate has a project to judge
- a line carrying odachi ask --craft does not count as asking, and a line that asks does
- the test that pins the init records the command and compares the two arms, and fails when the init is missing
- the tests exam still scores what it scored
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Steps
- [x] T1 · an arm has a baseline commit, so the gate in it sees only what the run changed   R1 · route:inline · tree:27789810f11ca211eadf91173eb91c7f6568dc30
- [x] T2 · the fixture brief carries What must exist and Done when, so the gate has a project to judge   R1 · route:inline · tree:c27d3b5767820d1aebc838ee9f0a2cf2e45c416f
- [x] T3 · a line carrying odachi ask --craft does not count as asking, and a line that asks does   R1 · route:inline · tree:90a0949ad42883bb0049b726b6d41e1bfcaae99a
- [x] T4 · the skill is in the baseline, so the with arm has no uncommitted addition   R1 · route:inline · tree:eefb63bac0a0dce6b0cab2706db924c7f83d22d3

## History
L1 · "el fixture del examen es un mundo que la compuerta puede juzgar: el brazo arranca con un commit, el brief esta completo, y preguntar no se confunde con registrar una decision"
