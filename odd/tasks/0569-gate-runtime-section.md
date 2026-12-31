# gate-runtime-section
Base: 86e061842a07c8605cf65302b9276aac2a3ddc0c
Mirror: odd/0569-gate-runtime-section/tasks
Authored: 176

## Requirements (verbatim, from the user)
R1 · "Gate runtime section writes on ProfileState so a symlinked or read-only user-level instruction file is refused"

## Done when
- odachi init and odachi setup inspect a chosen client's user-level runtime instruction file with ProfileState before reading or writing; a symlink, read-only or non-regular file is refused, named with its state in a pending line, and its bytes, mode and backups stay untouched
- a missing or regular runtime instruction file still gets its marked section installed or updated as before, keeping its mode and an idempotent second run
- go test ./... is green, odachi check --run "go test ./..." is green, and CHANGELOG.md ## Unreleased records the change as patch (0569)

## Steps
- [x] T1 · Refuse symlinked or read-only runtime instruction files via ProfileState   R1 · route:inline · tree:76243771061242da1a730a8b0893401091d0406d

## History
L1 · "Gate runtime section writes on ProfileState so a symlinked or read-only user-level instruction file is refused"
L2 · T1 corrected from tree:9850566 to tree:7624377
