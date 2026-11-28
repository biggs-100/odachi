# run-coordinator-runtime
Base: d20b87a842ac41af65bbc0b71419d4f10339df75
Slice: 1400 - T1 and T2 use 997 authored lines and T3 adds the strict delegate CLI plus reachable help and rule pins; later runtime slices remain separately reviewed

## Requirements (verbatim, from the user)
R1 · ""Abrir 0366""

## Done when
- an inline run with a pending human decision cannot reach `Ready`, a pending attempt with a malformed `StartedAt` is refused at dispatch, and `dispatch`, `settle` or `correct` commands carrying an unrecorded reason are refused
- `odachi delegate` refuses an incomplete mission and prints the exact task, requirement, surfaces, commands, skills and return bound for a complete one
- starting one run writes an atomic snapshot and contiguous hash-linked event log that reconstructs the same revision, routing, candidate, attempts and block reason after restart
- dispatching twice with one idempotency key returns the same attempt without a second spawn, and a new key after a terminal attempt is refused
- a lost dispatch response reports `NeedsDecision` with `odachi run status`, never a blind respawn, and a corrupt event names the run and one recovery command
- `odachi run status --json` shows authorization, task digest, candidate identity, policy revision, ODD phase, route reason, state and expected revision
- `odachi run next --json` names exactly one next action and exact command without changing state or spending model tokens
- a managed worker runs in a leased worktree, cannot edit outside its mission, receives one fresh grant/session and fails the attempt on non-zero exit or candidate mismatch
- a managed reviewer and verifier read the same frozen candidate, use distinct fresh grants/sessions, and store no evidence after a snapshot mismatch
- a sealed verifier receipt is refused unless its completed durable grant matches grant, session, runtime, observed model, role and candidate binding
- omitting `--model` records OpenCode's resolved default, passing `--model` records the override, and a planned/observed mismatch remains visible without changing the verdict
- one bounded correction creates a new candidate and fresh attempts; cancel and recover preserve terminal history and never reopen a completed grant
- legacy task documents, verdicts and `--exec` remain readable and explicitly unmanaged, and the suite proves `Ready` does not commit, push, merge, tag, release or install
- `go test ./...` is green and `odachi check --run "go test ./..."` is green

## Steps
- [x] T1 · close the measured run domain authority gaps   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:717debad517e95c940a0369c6f32eef5f46ccbac
- [x] T2 · export route validation and prepare complete delegated missions   R1 · route:delegated/odachi-worker · skills:tests,security,slices · tree:0ecd82f0bd9ca451efa68c735b1ec928de282df6
- [x] T3 · wire strict mission flags and help into odachi delegate   R1 · route:delegated/odachi-worker · skills:tests,security,slices · tree:5ef67db0b440b8bb908480dabd88d619e17dc62b
- [ ] T4 · create and persist run events with atomic CAS and fail-closed recovery   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go
- [ ] T5 · expose read-only run status, next, events and delegation rationale   R1 · route:delegated/odachi-worker · skills:tests,security
- [ ] T6 · execute fresh OpenCode actor prompts and observe model identity   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go
- [ ] T7 · dispatch managed workers in leased worktrees with enforced surfaces and role permissions   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T8 · refuse managed review candidate mutation   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T9 · validate sealed receipts against the durable grant journal   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T10 · wire managed review and verification to the production runtime   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T11 · coordinate ODD phases, terminal recovery, bounded correction and Ready   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T12 · prove the coordinator with opt-in live OpenCode controls   R1 · route:delegated/odachi-worker · skills:tests,ship,security

## History
L1 · ""Abrir 0366""
L2 · OFICIO · "Close the measured 0365 domain gaps and validate delegate missions before runtime wiring" (porque The final 0365 review found an orphaned delegate acceptance item plus pending-decision, StartedAt and dropped-Reason defects; 0366 owns the fixes without reopening the closed domain feature.)
L3 · OFICIO · "Split delegate mission work into T2 application contract and T3 CLI surface" (porque The combined implementation reached about 750 authored lines; the human chose two reviewable steps instead of a size exception.)
L4 · OFICIO · "Accept Slice 1000 for T1 plus the cohesive T2 mission contract" (porque T1 uses 255 authored lines and the human accepted 650 for Route.Validate, PrepareMission and their refusal tests; splitting further would separate tests from the behavior they prove.)
L5 · OFICIO · "Raise the 0366 slice forecast to 1200 for the strict delegate CLI surface" (porque T1 and T2 total 997 authored lines and T3 adds 115 lines of flags, help and CLI tests; later runtime slices remain separate.)
L6 · OFICIO · "Raise the 0366 slice forecast to 1400 after the T3 help corrections" (porque The strict CLI, embedded rule, reachable flag help and measured byte/hash pins add about 305 authored lines; later runtime slices remain separate.)
