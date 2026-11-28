# deliver-the-managed
Base: 39cb0fa5424f8afbacaece1d195270332e8cbb4f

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
- [ ] T1 · execute fresh OpenCode actor prompts and observe model identity   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go
- [ ] T2 · enforce leased worktrees and edit surfaces   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T3 · dispatch managed workers with fresh grants and failure handling   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T4 · freeze immutable review and verification candidates   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T5 · validate sealed receipts against the durable grant journal   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T6 · wire managed review and verification to the production runtime   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T7 · coordinate bounded correction and cancel   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T8 · implement recover and Ready without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T9 · prove opt-in live OpenCode controls   R1 · route:delegated/odachi-worker · skills:tests,security,ship

## History
L1 · "Deliver the managed run coordinator runtime: production OpenCode transport, leased workers, immutable review and verification, receipt validation, recovery and Ready, plus opt-in live controls"
L2 · OFICIO · "Move managed runtime steps T10-T16 from 0366 to feature 0367 and close 0366 at the read-only milestone" (porque The human accepted Slice 8600 only to close T9 and explicitly moved the remaining transport, worker, review/verify, recovery and live-control scope to 0367)
