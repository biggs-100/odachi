# deliver-recoverable-leased
Base: 9409365aa630abf7fb6990d5175e4a17a42aef13

## Requirements (verbatim, from the user)
R1 · "Deliver recoverable leased worker execution: stale and orphan lease recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"

## Done when
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Steps
- [ ] T1 · recover stale and orphan leases and clean up safely   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go
- [ ] T2 · dispatch managed workers with fresh grants and failure handling   R1 · route:delegated/odachi-worker · skills:tests,security,slices,use-modern-go
- [ ] T3 · capture worker output trees and close leases without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,slices,use-modern-go

## History
L1 · "Deliver recoverable leased worker execution: stale and orphan lease recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"
