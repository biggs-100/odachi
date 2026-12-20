# verify-s-scratch
Base: a2474add6dd8640583a3723cfd2c400f20d20a19
Mirror: odd/verify-s-scratch/tasks

## Requirements (verbatim, from the user)
R1 · "verify's scratch materializes on Windows when a dependency directory is linked into it as a junction"

## Done when
- a Windows junction inside the scratch is snapshotted as a link instead of refused, and a test fails without the fix
- go test ./... is green and odachi check --run is green

## Steps
- [x] T1 · Snapshot a reparse point it can Readlink as a link, with a Windows junction test   R1 · tree:0f45a6ce92504759170612c3db19f80446ebd6b1
- [ ] T2 · Name it in the changelog and close with the full proof   R1

## History
L1 · "verify's scratch materializes on Windows when a dependency directory is linked into it as a junction"
