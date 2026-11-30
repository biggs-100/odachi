# deliver-managed-leased
Base: 5e4594b
Slice: 7400 - final integration measured 7209 authored lines: the feature's own work, the lock takeover notice this close fixes, and the 0373 open record committed on this branch

## Requirements (verbatim, from the user)
R1 · "Deliver managed leased worker dispatch and output-tree capture with fresh grants and sessions, idempotency, bounded failure and safe cleanup"

## Done when
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · dispatch managed workers with fresh grants and failure handling   R1 · route:delegated/odachi-worker · skills:tests,security,slices,use-modern-go · tree:f7995288d2e67c8d6318c86c7045d9beec0a36f2
- [x] T2 · capture worker output trees and close leases without delivery authority   R1 · route:delegated/odachi-worker · skills:tests,security,data,slices,use-modern-go · tree:0dbca89c9937a1e3267d242133309346f9da178f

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
L27 · OFICIO · "Complete T2 output capture, settlement and lease cleanup inside run dispatch without a new resume command" (porque The narrowest 0371 scope uses the existing fresh actor handle and preserves pending attempts on crash; resumable actor results would require new durable storage outside this feature)
L28 · OFICIO · "Capture the worker output with gitx.TreeHash after surface enforcement and before grant completion or settlement; Git-ignored files remain outside the candidate" (porque TreeHash snapshots non-ignored worktree bytes through a temporary index without committing or mutating the real index)
L29 · OFICIO · "Close the exact lease only after durable success or failure settlement, retry incomplete cleanup on replay, and report post-settlement cleanup failure as blocked partial success" (porque The run journal is the only stale proof, and deleting before settlement would destroy output or diagnostic evidence that the pending attempt still needs)
L30 · OFICIO · "T2 edit surfaces are internal/app/delegate/leased.go, leased_test.go, leased_integration_test.go, internal/app/lease/close.go, close_test.go, cmd/odachi/run.go, run_dispatch_test.go and main.go" (porque the read-only map identified the existing dispatch, settlement and CLI seams plus one narrow durable lease-close wrapper)
L31 · OFICIO · "T2 uses a delegated odachi-worker route because capture, settlement, replay and cleanup span delegate, lease and CLI beyond the inline evidence budget; the writer runs focused tests, vet, formatting, scoped lint and govulncheck while the parent owns full-suite proof and review" (porque preparation reading and multi-package composition require one bounded writer without parallel edits)
L32 · OFICIO · "The output tree is an immutable Git object referenced by the run journal for the run lifetime; no new record schema is introduced, and the lease tombstone remains the durable cleanup claim" (porque Git already owns the bytes and 0370 already owns tombstone retention, so T2 only adds the reference and ordering)
L33 · OFICIO · "Raise 0371 Slice from 2200 to 3600 after T2 measured 3238 authored lines from the feature base" (porque The human accepted the measured overrun so dispatch and output capture remain in 0371 instead of moving implemented T2 into another feature)
L34 · PREGUNTA P4 · "0371 measured 3238 authored lines from its base after T2. Raise Slice from 2200 to 3600 to close T2 in 0371, or keep 2200 and move T2 to a new feature?"
L35 · VOS P4 · "Subir a 3600 (Recommended)"
L36 · COMMIT · "T2 work-unit commit 4d13e36 captures non-ignored worker output, completes grants, settles success or failure, closes exact leases and retries cleanup on replay"
L37 · PRUEBA · "T2 review tree 181cab2f9a27e630d6f7a65098e21d1387acd218 was approved by reliability with one causal warning about failed cleanup binding the candidate tree instead of the durable lease base"
L38 · OFICIO · "Apply one bounded T2 correction so initial cleanup uses the exact creation record and journal-only replay trusts the durable record or tombstone base while preserving identity, commit, owner and surface checks" (porque the approved review showed a legitimate candidate/base mismatch could settle Failed and then leak its lease on every replay)
L39 · COMMIT · "T2 bounded correction c778b0b fixes durable lease-base binding and adds real-close mismatch and idempotent-replay regressions"
L40 · PRUEBA · "Correction tree 0dbca89c9937a1e3267d242133309346f9da178f was approved with no findings; focused delegate and lease regressions passed"
L41 · PRUEBA · "The first full check run passed every package except internal/archtest TestThisRepositoryPinsThePromptLimit, which still required 140 KB while the accepted project policy was 240 KB; lint, govulncheck, formatting and diff checks passed"
L42 · COMMIT · "Architecture policy pin 188a47f updates the expected review prompt limit from 140 KB to the human-approved 240 KB"
L43 · PRUEBA · "The full go test ./... rerun passed every package after the policy pin update, and the worktree stayed clean"
L44 · PREGUNTA P5 · "The independent verifier stopped after 120 seconds without output. Retry once with the same DeepSeek Flash V4.1 verifier, change model, or leave T2 blocked?"
L45 · VOS P5 · "Reintentar una vez (Recommended)"
L46 · PREGUNTA P6 · "Choose Beam Free, MiMo-V2.6-Flash, or leave verification blocked after the second silence?"
L47 · VOS P6 · "vuelve a intentar con deepseek flash v4.1"
L48 · PRUEBA · "All three authorized DeepSeek Flash V4.1 verification attempts stopped at the 120-second silence clock; no verification record was created, so the feature cannot close"
L49 · PENDIENTE · "T1 and T2 remain unchecked until an independent verification record exists for the complete feature and odachi check --run writes green proof"
L50 · PRUEBA · "Independent verification tree fa0a1af6b95abaab4f05d2bc504ea1ac40ef29b5 was refuted: Grant.Issue, StartFresh, session validation, BindSession and initial Apply failures can create a lease without a journal attempt, return no cleanup, and make the same-key retry create another lease while Close and Recover preserve the orphan"
L51 · PENDIENTE · "0371 is blocked on durable pre-append failure cleanup; T1 and T2 remain unchecked and no final proof may be written until the refutation is resolved"
L52 · PREGUNTA P7 · "The final 0371 diff measures 6380 authored lines after integrating 0372. Raise Slice from 3600 to 7000 or keep 3600 and block the close?"
L53 · VOS P7 · "Subir a 7000 (Recommended)"
L54 · OFICIO · "Integrate 0372 durable abort cleanup and the scoped-brief review fix into 0371 before final verification" (porque the independent refutation proved pre-append leases could leak, and 0372 now supplies the durable abort authority that resolves it)
L55 · COMMIT · "Fast-forward integration 4d41d86 brings 0372 T1, its review infrastructure fix and close record into 0371 without conflicts"
L56 · COMMIT · "Review infrastructure alignment bac7828 shares exact and unique-prefix base selection between review and check so 0371 is judged against its own task document"
L57 · PRUEBA · "DeepSeek approved and independently verified the aligned 0372 tree d2f96615ac79e3215ce12eccba948f4bed8effd1 with full-suite proof; its warning about review waive on older features remains a follow-up outside the 0371 close path"
L58 · PREGUNTA P8 · "The final 0371 review prompt measures 365.9 KiB. Raise max_prompt_kb from 320 to 400 or keep 320 and split the close?"
L59 · VOS P8 · "Subir a 400 (Recommended)"
L60 · OFICIO · "Raise odd/review.toml max_prompt_kb from 320 to 400 for the final 0371 integration" (porque The human accepted the measured four-lens prompt so dispatch, output capture, durable abort cleanup and review alignment are judged together)
L61 · PREGUNTA P9 · "The 0371 close measures 7209 authored lines and the task doc accepts 7000: 207 are the lock takeover notice and 194 the 0373 open record this branch carries. Raise Slice to 7400 or take the lock fix out of this close?" · ["Accept 7209 (Recommended)" | "Take the lock fix out"]
L62 · VOS P9 · "Accept 7209 (Recommended)"
L63 · OFICIO · "Raise 0371 Slice from 7000 to 7400 for the final close" (porque the measured candidate is 7209 authored lines: the feature's own work, the lock takeover notice this close fixes, and the 0373 open record that was committed on this branch)
L64 · OFICIO · "Keep the lock takeover notice on every dispatch return path" (porque a dispatch that blocks after taking an abandoned lock still owes the human the fact that the lock was not ours, and a deferred release is the only place every return passes)
L65 · COMMIT · "The lock takeover notice lands at 9e43535: Dispatch copies the abandoned-lock notice on its deferred release and the CLI prints it before its own answer, early refusals included"
L66 · COMMIT · "The 400 KB prompt budget and its archtest pin land at b9cf3c5 for the final 0371 integration"
L67 · PRUEBA · "Focused delegate and CLI dispatch tests passed on the lock notice tree: go test ./internal/app/delegate -run Dispatch|Lock|Notice|Lease and go test ./cmd/odachi -run Dispatch|Notice|Lock"
