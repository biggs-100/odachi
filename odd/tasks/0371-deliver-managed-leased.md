# deliver-managed-leased
Base: 5e4594b
Slice: 2200 - managed dispatch and output-tree capture stay in 0371; each step remains separately reviewed and committed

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
L4 · OFICIO · "Keep 0371 at Slice 2200 for managed dispatch and output-tree capture" (porque The human accepted the proposed accumulated-line budget so T1 and T2 stay in one feature while each step remains separately reviewed and committed)
L5 · PREGUNTA P1 · "0371 estimates ~2000 authored lines for managed dispatch plus output-tree capture. Accept Slice: 2200 to keep T1 and T2 in this feature, or split output capture into a new feature after T1?"
L6 · VOS P1 · "Aceptar Slice 2200 (Recommended)"
L7 · OFICIO · "Dispatch only existing Planned run journals in 0371 T1; production run start remains out of scope" (porque 0371 R1 and ADR 0057 define dispatch from Planned state but no run-start command, so adding creation would expand the authorized feature)
L8 · OFICIO · "Treat lease base commit/tree mismatch as a pre-dispatch refusal and authorized-surface violations as attempt failures; allow worker output trees to differ" (porque ADR 0057 makes successful worker output the next candidate, while lease binding and surface enforcement are separate existing contracts)
L9 · OFICIO · "Add a handle-based StartFresh actor API that binds one fresh session before Run submits a prompt" (porque Dispatch must durably record grant and session before execution, and an arbitrary submit-to-session API would weaken the no-resume boundary)
L10 · OFICIO · "Forecast ~2000 authored lines under accepted Slice 2200; use ask-on-risk delivery and authorize no push, pull request, merge, tag, release or install" (porque the human accepted the accumulated-line budget while delivery remains a separate human decision)
L11 · OFICIO · "T1 and T2 use delegated odachi-worker routes; T1 spans identity, transport, app coordination and CLI beyond the inline evidence budget, while T2 surfaces must be mapped before output capture starts" (porque preparation reading and multi-package composition require bounded workers without parallel writers)
L12 · OFICIO · "T1 edit surfaces are internal/app/delegate/leased.go, leased_test.go, leased_integration_test.go, internal/domain/run/identity.go, identity_test.go, internal/adapters/opencode/worker.go, worker_test.go, cmd/odachi/run.go, run_dispatch_test.go, run_test.go, run_usage_test.go, main.go and verbs.go" (porque the read-only map derived the exact dispatch, transport, identity and CLI files before delegation)
L13 · OFICIO · "T1 excludes run creation, output-tree capture, success settlement, worktree removal, lease closure and delivery authority; lease base binding is checked before execution and worker output may differ inside authorized surfaces" (porque ADR 0057 and the 0371 boundary keep dispatch separate from T2 capture and cleanup)
L14 · PREGUNTA P2 · "0371 T1 measures a 208 KiB review prompt and leased.go alone would measure about 146 KiB with the accumulated brief. Raise max_prompt_kb from 140 to 240 to review T1 whole, or keep 140 and split the work into smaller reviewed slices?"
L15 · VOS P2 · "Subir a 240 (Recommended)"
L16 · OFICIO · "Raise odd/review.toml max_prompt_kb from 140 to 240 for 0371 T1" (porque The human accepted the measured 208 KiB candidate and the 146 KiB coordinator-only prompt so T1 can be reviewed whole instead of fragmented)
L17 · OFICIO · "Apply one bounded T1 correction for pending-decision preflight, actor interruption error preservation, run usage text and worker-only dispatch coverage" (porque The approved 4-lens review named two causal warnings that can spend or strand authority and two CLI/test gaps in the same T1 contract)
L18 · COMMIT · "T1 work-unit commit 291510d contains managed dispatch, fresh actor handles, CLI wiring, tests and the accepted review limit; T1 remains unchecked pending correction and feature-level verification"
L19 · PRUEBA · "Review tree 942bc0c9da9c3b856d72d67d5aa90eec3e69fad3 was approved by risk, readability, reliability and resilience; its two causal warnings and two CLI/test suggestions are the bounded correction scope"
L20 · PRUEBA · "Independent verification of tree 942bc0c9da9c3b856d72d67d5aa90eec3e69fad3 was refuted only because T2 output-tree capture is absent; odachi verify is feature-level, so final verification remains owed after T2"
L21 · PREGUNTA P3 · "The T1 correction needs cmd/odachi/usage_test.go to update the exact synopsis expectation that still omits dispatch. Authorize this one additional edit surface?"
L22 · VOS P3 · "Autorizar usage_test.go (Recommended)"
L23 · PRUEBA · "The correction regressions and the full cmd/odachi package passed independently; the writer's exact combined multi-package go test stalled before launching cmd/odachi, so the parent reruns the packages separately and preserves that environmental limitation"
L24 · COMMIT · "T1 bounded correction 26b8d05 refuses pending routing decisions before authority spend, preserves joined actor-exit and interrupt failures, and pins dispatch usage plus worker-only refusal coverage"
L25 · PRUEBA · "Correction tree f7995288d2e67c8d6318c86c7045d9beec0a36f2 was approved with no findings; library packages and focused CLI regressions passed separately, while the writer's combined multi-package command stalled before launching cmd/odachi"
L26 · PENDIENTE · "T1 remains unchecked until T2 output-tree capture exists and feature-level independent verification can cover the complete 0371 requirement"
