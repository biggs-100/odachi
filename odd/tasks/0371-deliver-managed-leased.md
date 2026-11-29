# deliver-managed-leased
Base: 5e4594b

## Requirements (verbatim, from the user)
R1 · "Deliver managed leased worker dispatch and output-tree capture with fresh grants and sessions, idempotency, bounded failure and safe cleanup"

## Done when
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Steps
- [ ] T1 · dispatch managed workers with fresh grants and failure handling   R1 · route:delegated/odachi-worker · skills:tests,security,slices,use-modern-go
- [ ] T2 · capture worker output trees and close leases without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,data,slices,use-modern-go

## History
L1 · "Deliver managed leased worker dispatch and output-tree capture with fresh grants and sessions, idempotency, bounded failure and safe cleanup"
L2 · OFICIO · "0371 receives managed dispatch and output-tree capture from 0370 after authoritative lease recovery closed at 5e4594b" (porque the human chose a fresh feature boundary when T1 measured 2698 authored lines)
L3 · OFICIO · "Session closed before the 0371 slice question was answered; ask Slice 2200 again next session before implementation" (porque the human chose to stop and continue later, so no slice was inferred or accepted)
