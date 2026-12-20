# verify-s-scratch
Base: a2474add6dd8640583a3723cfd2c400f20d20a19
Mirror: odd/verify-s-scratch/tasks

## Requirements (verbatim, from the user)
R1 · "verify's scratch materializes on Windows when a dependency directory is linked into it as a junction"

## Done when
- a Windows junction inside the scratch is snapshotted as a link instead of refused, and a test fails without the fix
- go test ./... is green and odachi check --run is green

## Steps

## History
L1 · "verify's scratch materializes on Windows when a dependency directory is linked into it as a junction"
