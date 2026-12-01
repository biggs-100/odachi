# one-feature-number
Base: 6feb94c05b88c050234f2e8c8ba77e9077818359

## Requirements (verbatim, from the user)
R1 · "Every verb that takes --feature reads the padded number a human copies from a task document, through one parser: 0374 selects feature 374 and 08 is accepted, never octal 252 and never a refusal for a leading zero"

## Done when
- odachi check --feature 0374, plan --feature 0374, ask --feature 0374 and progress --feature 0374 all select feature 374, and --feature 08 and --feature 09 are accepted as 8 and 9
- verify and the other four verbs read the number through the same parser in one file, and a value that is not a number is refused naming the value it read
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · give check, plan, ask and progress the same feature-number parser verify uses, so a padded number is read as text   R1 · route:inline · tree:879d2b120d622b40f37c31ddfac2232b1965eb2b

## History
L1 · "Every verb that takes --feature reads the padded number a human copies from a task document, through one parser: 0374 selects feature 374 and 08 is accepted, never octal 252 and never a refusal for a leading zero"
L2 · PRUEBA · "The four verbs were red on the octal reading before the parser moved -plan, ask, progress and check each wrote to 0252 and `--feature 08` was refused as an invalid flag- and green after it: the padded-number fixture, the parser table, the older selector test and verify's own regression all pass, and `go test ./...` is green; the close's verdict, verification and proof run on the committed tree"
