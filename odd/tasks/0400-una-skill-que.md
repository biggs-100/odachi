# una-skill-que
Base: f5152cd010c67590a3ec358d36eeba39c9351fca

## Requirements (verbatim, from the user)
R1 · "una skill que no se puede medir se cuenta como deuda: doctor nombra las skills que embarca el binario y no tienen examen, y las cuenta"

## Done when
- odachi doctor prints how many of the skills it ships have no exam, names four of them and how many it hid
- an exam written for a skill takes it out of the count, and the number drops by one
- a name the binary does not ship is not counted, and doctor says why it is not
- go test ./... is green and odachi check --run "go test ./..." is green

## Steps
- [x] T1 · doctor prints how many shipped skills have no exam, names four of them and how many it hid, and the report grows to 19 checks   R1 · route:inline · tree:ed9bf92e6518c9d21248e9cabb764c623d65a3e3
- [x] T2 · an exam that names a skill the binary does not ship is named in the same line, and it does not count as coverage   R1 · route:inline · tree:4c76520b8c71c699923ccd1414e07b880d7f26b4

## History
L1 · "una skill que no se puede medir se cuenta como deuda: doctor nombra las skills que embarca el binario y no tienen examen, y las cuenta"
