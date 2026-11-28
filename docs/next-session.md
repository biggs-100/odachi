# Next session

Session closed on 2026-11-28 after 0366 T3. Feature 0365 is closed locally at the
pure run-domain contract. Feature 0366 is open on
`feat/0366-run-coordinator-runtime` with T1-T3 complete. Nothing in this handover
authorizes push, pull request, merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Branch: `feat/0366-run-coordinator-runtime`.
- 0365 code commit: `ccab57b`; reviewed/verified tree
  `1d7c846489e3a148a51d2f7e44086c8b73ff3380`.
- 0365 close / 0366 open commit: `d2df8ba`; final split review and verification
  used tree `bce0bc48c1cead61df5fb52d4eb86c7997df4d11`.
- 0366 T1 commit: `4d43789`; task record `f6dd98c`; tree
  `717debad517e95c940a0369c6f32eef5f46ccbac`.
- 0366 T2 commit: `9da98c5`; task record `bc7ac69`; tree
  `0ecd82f0bd9ca451efa68c735b1ec928de282df6`.
- 0366 T3 commit: `6b23934`; task record `3cd225b`; reviewed/verified tree
  `5ef67db0b440b8bb908480dabd88d619e17dc62b`.
- Current proof: `proof/0366-run-coordinator-runtime.txt`.
- Latest published release remains `v0.65.0`; no tag, release or install changed.

## What is closed

### 0365 · run-coordinator

- Pure Run/Step/Attempt domain with authorization, ODD routing facts, CAS commands,
  candidate provenance, role-derived missions, correction bounds, inline completion
  and no delivery authority.
- ADR 0057 supersedes the no-orchestrator part of ADR 0007/0032 while keeping PDD.
- T1 reached 4226 authored lines after three authorized corrections; the human moved
  the remaining runtime scope to 0366 and accepted `Slice: 5000` for 0365.

### 0366 T1-T3 · run-coordinator-runtime

- T1 closes pending-decision, pending `StartedAt` and dropped-`Reason` domain gaps.
- T2 exports `run.Route.Validate` and adds strict `delegate.PrepareMission` with
  owned mission data; only exact `odachi-worker` agents are accepted.
- T3 makes `--reason`, `--trigger`, `--return-bound`, `--surface` and `--command`
  mandatory, exposes reachable help, and aligns AGENTS.md, embedded rules, usage,
  verb examples and byte/hash pins.
- 0366 currently carries `Slice: 1400`; T1+T2 used 997 authored lines and T3 adds
  about 305.

## Decisions taken

- Every implementation attempt, correction, review unit and verifier run uses a
  fresh subagent session. Reuse was explicitly rejected by the human.
- DeepSeek V4.1 Flash is the worker/reviewer/verifier model.
- Managed model policy follows gentle-ai: `--model` is optional, OpenCode resolves
  its default, observed identity is recorded, mismatch is non-blocking, and variant
  is effort metadata.
- The coordinator is a thin local sidecar, not a daemon or autonomous planner.
- No release should be cut before the coordinator can manage review/verify and
  recovery end to end; T1-T3 alone do not fix the throughput bottleneck.

## Next actions

1. Re-slice 0366 T4 before implementation: T4 should add durable no-replace
   publication primitives; T5 should add the run snapshot/event journal with CAS,
   idempotency and fail-closed reconstruction. This avoids another oversized slice.
2. Then implement read-only `odachi run status|next|events` before model spend.
3. Continue with production OpenCode transport, leased workers, immutable
   review/verify, receipt journal checks, managed review/verify wiring, ODD
   recovery/Ready and opt-in live controls.
4. The first operational bottleneck benefit is expected at status/next; the core
   ceremony reduction is expected at managed review/verify plus recovery.

## Verification and limits

- T1-T3 each have approved review, independent verification and green
  `odachi check --run "go test ./..."` proof.
- T3 verification used a fresh `go test -count=1 ./...` run with exit 0. One earlier
  concurrent run failed without a retained package name and did not reproduce; it
  is disclosed in the verification record as unattributed machine-load noise.
- No live model call, push, PR, merge, tag, release or install was performed.
- The event store, production transport, managed review/verify and live E2E are not
  implemented yet.

The tool counts this line for the tree it describes, copied from `odachi summary`:

total: 364 features · 912 steps done of 944 · 0 open questions
