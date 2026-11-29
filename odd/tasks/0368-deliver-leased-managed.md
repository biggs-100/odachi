# deliver-leased-managed
Base: 9b7c22c22da43dea0806f5a98568298d85494a9c
Slice: 2200 - T1 lease foundation uses 1973 authored lines; surface enforcement, recovery and dispatch move to 0369

## Requirements (verbatim, from the user)
R1 · "Deliver leased managed worker dispatch with code-enforced edit surfaces, fresh grants and sessions, bounded failure, output-tree capture and recoverable cleanup"

## Done when
- each managed worker runs in a detached leased worktree at the authorized base with a durable no-replace lease record binding run, attempt, owner, base tree and surfaces
- edits outside mission surfaces are refused before and after execution, including untracked files, deletions, renames and non-regular entries
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- managed dispatch uses one fresh grant and session per attempt, resolves idempotency before worktree creation, and fails the attempt on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · create and bind durable detached worktree leases   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:2e55d6462e0db84369e6e332340ed1fcb7e9ae92
- [x] T2 · move surface enforcement, recovery and dispatch scope to 0369   R1 · route:inline · tree:a4596b85fff909d0e77350174373d798d9cb01b5

## History
L1 · "Deliver leased managed worker dispatch with code-enforced edit surfaces, fresh grants and sessions, bounded failure, output-tree capture and recoverable cleanup"
L2 · OFICIO · "Move lease and worker-dispatch scope from 0367 to 0368; 0367 keeps immutable review/verify, receipts, recovery and live controls" (porque 0367 measured 1545 of 1600 lines while leases plus dispatch require roughly 800-1000, so a fresh feature is the clean review boundary)
L3 · PREGUNTA P1 · "0368 estima ~1580 lineas en cinco pasos: leases, superficies, recovery, dispatch y captura de output. ¿Aceptas Slice: 1800 para evitar otro ajuste a mitad de feature?"
L4 · VOS P1 · "Aceptar Slice 1800 - five independently reviewed leased-worker steps"
L5 · PREGUNTA P2 · "T1 de 0368 midio 1973 lineas y la feature va en 2043. ¿Aceptamos Slice: 2200 para cerrar 0368 solo en leases y abrir 0369 para superficies, recovery y dispatch, o subimos 0368 a Slice: 3400?"
L6 · VOS P2 · "Cerrar 0368 en leases con Slice 2200 y abrir 0369 para superficies, recovery y dispatch"
L7 · OFICIO · "Close 0368 at the durable lease foundation and move surface enforcement, recovery, dispatch and output capture to 0369" (porque T1 measured 1973 authored lines and the human chose a fresh feature boundary instead of raising 0368 to 3400)
