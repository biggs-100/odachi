# run-coordinator
Base: f5001bd79f5d9ce441603dfe4cda535a2656b596
Slice: 5000 - the pure run authority contract and its security/concurrency tests form one invariant; T2-T10 moved to feature 0366 after T1 reached 4226 authored lines

## Requirements (verbatim, from the user)
R1 · ""vamos a hacer que nuestro agente odachi tambien tenga un sistema de orquestacion como gentle-ai""

## Done when
- `odachi run start --task <path> --step T1` creates one run and `odachi run status --json` shows its authorization, task digest, candidate identity, policy revision, state and expected revision
- `odachi run next --json` names exactly one next action and the exact command that performs it, without starting a model or changing the run
- dispatching twice with the same idempotency key returns the same attempt, and a new key after a terminal attempt is refused without a second spawn
- killing and restarting the process reconstructs the run, and an ambiguous dispatch reports `NeedsDecision` with `odachi run status` instead of respawning blindly
- a truncated, foreign or hash-mismatched event fails closed, names the run and gives one recovery command
- one managed worker attempt runs in a leased worktree with code-enforced edit surfaces, a fresh grant and session, and a non-zero exit or candidate mismatch fails the attempt
- one managed review and one managed verifier run read the same immutable candidate, use distinct fresh grants and sessions per unit, draw or run, and store no evidence after a snapshot mismatch
- a sealed verifier receipt is refused unless the durable grant is completed and its grant, session, runtime, observed model, role and candidate binding match the receipt
- omitting `--model` records OpenCode's resolved default, passing `--model` records the override, and a planned/observed mismatch remains visible in the receipt without changing the verdict
- one bounded correction creates a new candidate and fresh attempts, while cancel and recover preserve terminal history and never reopen a completed grant
- the run records change versus read-only authorization, any pending human decision, evidence-budget use, understanding and resumability, named risks, and the inline or delegated route with its trigger evidence
- small understood, contained and resumable work stays inline; a writer is delegated only for independent parallel units with disjoint surfaces or the long-session context backstop, never for file count, size or price alone
- `odachi delegate` refuses a mission without a named delegation reason, exact repository-relative surfaces, verification commands and resolved skill paths, and the suite proves workers cannot delegate while parent-owned git and one seam check remain enforced
- a run reaches `Ready` only when its required attempts and existing odachi proof, verification and review gates are green; `Ready` never authorizes delivery
- legacy task documents, verdicts and `--exec` remain readable and explicitly unmanaged, and the suite proves `Ready` does not commit, push, merge, tag, release or install
- `go test ./...` is green and `odachi check --run "go test ./..."` is green

## Steps
- [x] T1 · define the run authorization, organic delegation and state machine   R1 · route:delegated/odachi-worker · skills:tests,security · tree:1d7c846489e3a148a51d2f7e44086c8b73ff3380

## History
L1 · ""vamos a hacer que nuestro agente odachi tambien tenga un sistema de orquestacion como gentle-ai""
L2 · OFICIO · "Use a thin sidecar Run/Step/Attempt coordinator with expected-revision CAS and hash-linked events" (porque It makes attempts and recovery enforceable while reusing the existing grant, proof, verdict and check authorities.)
L3 · OFICIO · "Absorb T12 and land the run contract, event store and read-only status before model spend" (porque The first observable slice proves state and recovery without paying for a runtime call.)
L4 · OFICIO · "Lease worker worktrees and freeze immutable review and verification candidates" (porque No actor should be able to mutate the bytes another actor is judging.)
L5 · OFICIO · "Follow gentle-ai model defaults and record planned/observed mismatches without blocking" (porque The human explicitly chose gentle-ai behavior; variant remains effort metadata rather than identity.)
L6 · OFICIO · "Supersede ADR 0007 and ADR 0032 in the first slice" (porque Both accepted a no-orchestrator core, and this feature deliberately reverses that product decision.)
L7 · CAMBIO R1 · "el orquestador tambien tiene que ser organic delegation igual que gentle-ai"
L8 · OFICIO · "Keep semantic ODD routing in prompt policy and mechanize mission validation, role permissions and route evidence" (porque gentle-ai delegates by named evidence and context triggers; its code enforces mission surfaces, role permissions and canonical routing facts, never a file-count router.)
L9 · OFICIO · "Use a fresh subagent session for every implementation attempt, correction, review unit and verifier run" (porque The human caught session reuse; 0364 requires distinct authority and freshness for every paid attempt, including corrections.)
L10 · OFICIO · "Move T2-T10 from feature 0365 to feature 0366 run-coordinator-runtime" (porque T1 reached 4226 authored lines after three authorized corrections; the human chose a new feature boundary for storage, CLI, runtime, evidence and recovery.)
L11 · OFICIO · "Record the 0365 closing review against feature base f5001bd after an attach defaulted to HEAD" (porque A verdict must judge the feature diff, not only the closing document; the store is immutable and the corrected candidate carries the explicit base.)
L12 · OFICIO · "Create feature 0366 with T1-T9 before closing the 0365 re-slice" (porque The verifier found that moving T2-T10 without a receiving task document lost their titles, routes and skills; 0366 now carries the complete decomposition.)
L13 · OFICIO · "Move the delegate-mission acceptance item to 0366 T2 and the measured domain review findings to 0366 T1" (porque The final review found the delegate refusal orphaned and three non-blocking domain defects; the receiving feature now names each owner explicitly.)
