# el-examen-lleva
Base: fb971fc31cd4210537272d447d7db6d5d1722423

## Requirements (verbatim, from the user)
R1 · "el examen lleva su llave: la clave que decide los comportamientos vive con el fixture, y cada examen declara los suyos"

## Done when
- an exam without key.json is refused, naming the file and the exam
- a key that names a check the binary does not know is refused, naming the check
- the tests exam scores the same two behaviours it scored before, read from its key
- changing the key changes the record identity, so a paid record cannot answer a new criterion
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Steps
- [x] T1 · the exam carries its key and the tests exam ships the one that decides its two behaviours   R1 · route:inline · tree:de58ae2c9eaa7c4e1980010f34ef59b6557bef1d
- [x] T2 · the identity names the key, so a changed criterion answers a new identity   R1 · route:inline · tree:963f15d8eb13ee56d5d24a41dfcef85f3aea8869
- [x] T3 · an exam with no key, or a check the binary does not know, is refused naming which   R1 · route:inline · tree:771172cab4001628cc0cdb126827e971ffa3efce

## History
L1 · "el examen lleva su llave: la clave que decide los comportamientos vive con el fixture, y cada examen declara los suyos"
