# deliver-code-enforced
Base: 51ef24548c546c7fffa8e2a0f31c46cd09ac22a5
Slice: 1400 - four independently reviewed steps cover surfaces, recovery, dispatch and output capture

## Requirements (verbatim, from the user)
R1 · "Deliver code-enforced leased worker execution: surface enforcement, stale and orphan recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"

## Done when
- edits outside mission surfaces are refused before and after execution, including untracked files, deletions, renames and non-regular entries
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Steps
- [ ] T1 · enforce mission surfaces before and after worker execution   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T2 · recover stale and orphan leases and clean up safely   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T3 · dispatch managed workers with fresh grants and failure handling   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T4 · capture worker output trees and close leases without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,slices

## History
L1 · "Deliver code-enforced leased worker execution: surface enforcement, stale and orphan recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"
L2 · PREGUNTA P1 · "0369 estima ~1200 lineas en cuatro pasos: superficies, recovery, dispatch y captura de output. ¿Aceptas Slice: 1400 para evitar ajustes a mitad de feature?"
L3 · VOS P1 · "Aceptar Slice 1400 - four independently reviewed enforced-worker steps"
