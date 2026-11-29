# deliver-leased-managed
Base: 9b7c22c22da43dea0806f5a98568298d85494a9c
Slice: 1800 - five independently reviewed steps cover leases, surfaces, recovery, dispatch and output capture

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
- [ ] T1 · create and bind durable detached worktree leases   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go
- [ ] T2 · enforce mission surfaces before and after execution   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T3 · recover stale and orphan leases and clean up safely   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T4 · dispatch managed workers with fresh grants and failure handling   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T5 · capture worker output trees and close leases without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,slices

## History
L1 · "Deliver leased managed worker dispatch with code-enforced edit surfaces, fresh grants and sessions, bounded failure, output-tree capture and recoverable cleanup"
L2 · OFICIO · "Move lease and worker-dispatch scope from 0367 to 0368; 0367 keeps immutable review/verify, receipts, recovery and live controls" (porque 0367 measured 1545 of 1600 lines while leases plus dispatch require roughly 800-1000, so a fresh feature is the clean review boundary)
L3 · PREGUNTA P1 · "0368 estima ~1580 lineas en cinco pasos: leases, superficies, recovery, dispatch y captura de output. ¿Aceptas Slice: 1800 para evitar otro ajuste a mitad de feature?"
L4 · VOS P1 · "Aceptar Slice 1800 - five independently reviewed leased-worker steps"
