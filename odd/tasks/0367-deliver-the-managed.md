# deliver-the-managed
Base: 39cb0fa5424f8afbacaece1d195270332e8cbb4f
Slice: 1600 - T1 uses 1260 authored lines; T2 model overrides remain within the same reviewed storage boundary

## Requirements (verbatim, from the user)
R1 · "Deliver the managed run coordinator runtime: production OpenCode transport, leased workers, immutable review and verification, receipt validation, recovery and Ready, plus opt-in live controls"

## Done when
- production OpenCode transport sends one prompt to one fresh session, records the resolved default or override and observed model, and keeps mismatch non-blocking
- managed workers run in leased worktrees with enforced surfaces and role permissions, one fresh grant and session per attempt, bounded timeout, and non-zero or candidate-mismatch failure
- managed review and verification read one immutable candidate with distinct fresh grants and sessions, refuse candidate mutation, and validate sealed receipts against the durable grant journal
- bounded correction, cancel, recover and Ready preserve existing proof, review, verification and check gates without delivery authority
- legacy task documents, verdicts and --exec remain readable and explicitly unmanaged
- opt-in live OpenCode controls prove one spawn per grant, replay refusal, distinct actor sessions, resume rejection and candidate-mutation refusal without live model calls in ordinary CI
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · submit fresh actor prompts, wait and extract answers with observed model   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:c797666a4c3175fe386eabfcd0bd311334981ce5
- [x] T2 · resolve optional session model overrides and defaults   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:7da39826377ae3efa786770d820bc83218ec2615
- [ ] T3 · freeze immutable review and verification candidates   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T4 · validate sealed receipts against the durable grant journal   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T5 · wire managed review and verification to the production runtime   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T6 · coordinate bounded correction and cancel   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T7 · implement recover and Ready without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T8 · prove opt-in live OpenCode controls   R1 · route:delegated/odachi-worker · skills:tests,ship,security

## History
L1 · "Deliver the managed run coordinator runtime: production OpenCode transport, leased workers, immutable review and verification, receipt validation, recovery and Ready, plus opt-in live controls"
L2 · OFICIO · "Move managed runtime steps T10-T16 from 0366 to feature 0367 and close 0366 at the read-only milestone" (porque The human accepted Slice 8600 only to close T9 and explicitly moved the remaining transport, worker, review/verify, recovery and live-control scope to 0367)
L3 · OFICIO · "Split 0367 T1 into prompt transport and model identity; bind session location at creation and interrupt timed-out actor sessions" (porque Exploration estimated 745 lines, leased worktrees require location at session creation, and timeout cleanup prevents an orphaned paid run)
L4 · OFICIO · "Return resolved session and observed assistant models from T1, keep optional model override in T2, and bound the encoded prompt body for argv safety" (porque Four-lens review found the observed model was discarded and the declared 1 MiB prompt could not cross OS argv limits; a local OpenCode probe confirmed stdin and @file are not body transports)
L5 · PREGUNTA P1 · "T1 de 0367 midio 1260 lineas y ya tiene review y verificacion. ¿Aceptas Slice: 1600 para cerrar T1-T2, o prefieres rebaneear T1 antes de commitear y refrescar su evidencia?"
L6 · VOS P1 · "Aceptar Slice 1600 - close T1-T2 in 0367 and re-slice from T3"
L7 · PREGUNTA P2 · "0367 esta en 1545/1600 y T3-T4 suman ~800-1000 lineas. ¿Abrimos 0368 para leases y dispatch, dejando 0367 con review/verify/recovery, o subimos 0367 a Slice: 3000?"
L8 · VOS P2 · "Abrir feature 0368 para leases y dispatch; 0367 conserva review/verify/recovery"
L9 · OFICIO · "Move lease and worker-dispatch scope from 0367 to 0368; 0367 keeps immutable review/verify, receipts, recovery and live controls" (porque 0367 measured 1545 of 1600 lines while leases plus dispatch require roughly 800-1000, so a fresh feature is the clean review boundary)
