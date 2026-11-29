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
- [x] T1 · enforce mission surfaces before and after worker execution   R1 · route:delegated/odachi-worker · skills:tests,security,slices · tree:a17307383e479d3cf251b37d5e95ce70ae7a2c63
- [x] T2 · move recovery, dispatch and output capture scope to 0370   R1 · route:inline · tree:16224ac11284ebbe58ae56d77d592b8ae29ddd96

## History
L1 · "Deliver code-enforced leased worker execution: surface enforcement, stale and orphan recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"
L2 · PREGUNTA P1 · "0369 estima ~1200 lineas en cuatro pasos: superficies, recovery, dispatch y captura de output. ¿Aceptas Slice: 1400 para evitar ajustes a mitad de feature?"
L3 · VOS P1 · "Aceptar Slice 1400 - four independently reviewed enforced-worker steps"
L4 · PREGUNTA P2 · "T1 de 0369 cerro en 9409365 con 1250 lineas y la feature va en 1304/1400. ¿Cerramos 0369 en superficies y abrimos 0370 para recovery, dispatch y captura de output, o subimos 0369 a Slice: 3400?"
L5 · VOS P2 · "Cerrar 0369 en superficies y abrir 0370 para recovery, dispatch y captura de output"
L6 · OFICIO · "Close 0369 at surface enforcement and move lease recovery, managed dispatch and output-tree capture to 0370" (porque T1 measured 1250 authored lines and 0369 reached 1304 of Slice 1400; the human chose a fresh feature boundary)
L7 · PRUEBA · "T1 closed at commit 9409365 and tree a17307383e479d3cf251b37d5e95ce70ae7a2c63 with approved four-lens review, independent verification and proof/0369-deliver-code-enforced.txt"
