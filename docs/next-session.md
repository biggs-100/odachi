# Next session

Session closed on 2026-11-29 after 0370 T1. Feature 0370 is closed locally at the
authoritative lease-recovery milestone. Feature 0371 is open on
`feat/0371-deliver-managed-leased` with no implementation yet. Nothing in this
handover authorizes push, pull request, merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Branch: `feat/0371-deliver-managed-leased`.
- 0370 T1 commit: `5e4594b`; reviewed/verified tree
  `b786ecd2d88d8b6ec7012cb6e3e15ba69c18fd3a`.
- 0370 close record: `1986627`.
- Current proof: `proof/0370-deliver-recoverable-leased.txt`, tree `b786ecd`.
- 0371 base: `5e4594b`.
- 0371 task document: `odd/tasks/0371-deliver-managed-leased.md`.
- Latest published release remains unchanged; no tag, release or install changed.

## What is closed

### 0368 · durable detached leases

- Derived lease identity binds run and attempt; detached worktrees and strict
  no-replace lease records are created without touching the real index.

### 0369 · code-enforced surfaces

- Exact and descendant mission surfaces are byte/case-sensitive; raw no-rename
  diffs, untracked entries and non-regular modes fail closed.

### 0370 · authoritative lease recovery

- Run-journal settlement is the only stale proof; pending, missing, unknown or
  unreadable evidence preserves the lease. No TTL or age-based deletion exists.
- A strict schema-1 `.recovered` tombstone is published no-replace before cleanup,
  blocks identity reuse and permits crash resumption.
- Worktree and git-registry pruning happen before original-record unlink; vanished
  records are success without skipping worktree cleanup, and changed records are
  preserved.
- Unrecorded worktrees and malformed, foreign or non-regular entries are reported
  and preserved.
- `fsx.RemoveRecord` uses no-follow regular-file checks and distinguishes a
  post-unlink directory-sync failure.

## Decisions taken

- The human chose a fresh feature boundary instead of raising 0370 to 4000 lines.
- 0370 accepted `Slice: 3000`; T1 measured 2698 authored lines.
- 0371 receives managed dispatch and output-tree capture.
- Every implementation, correction, review and verification actor uses a fresh
  session. No worker receives an implicit isolated worktree.
- No lease or dispatch action grants delivery authority.

## Next actions

1. Ask the 0371 slice question again before writing code: estimate ~2000 authored
   lines for dispatch plus output capture; proposed `Slice: 2200`. The question was
   deferred when the human closed the session and must not be treated as accepted.
2. Implement 0371 T1: resolve idempotency before worktree creation, issue one fresh
   grant and session per attempt, and fail the attempt on non-zero exit or candidate
   mismatch.
3. Implement 0371 T2: capture the worker output tree before cleanup and close the
   lease without granting delivery authority.
4. Keep review candidates small enough for the 140 KB reviewer prompt budget; run
   `golangci-lint` on every partial candidate because unused test helpers can block
   an otherwise approved review.

## Verification and limits

- 0370 T1 has approved review, independent verification and green
  `odachi check --run "go test ./..." --timeout 1800` proof.
- Focused fsx, app/lease and domain/lease tests, vet, gofmt and golangci-lint passed.
- The concurrency test uses deterministic no-replace loss plus a real publish; no
  `-race` run was performed. Recover-level non-regular record coverage is by code
  reading rather than a dedicated test.
- 0371 has no source implementation, no slice acceptance and no proof yet.
- No live model call, push, PR, merge, tag, release or install was performed.

The tool counts this line for the tree it describes, copied from `odachi summary`:

total: 369 features · 927 steps done of 958 · 0 open questions
