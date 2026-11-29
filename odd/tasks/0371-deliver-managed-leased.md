# deliver-managed-leased
Base: 159c9a22a0400e57716181c809c2b9a7d8e73825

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
