# deliver-durable-aborted
Base: e2ecc0b3be2fb181debc7d06d7a073aa419ca3c9
Slice: 4000 - review/check base alignment brought the feature to 3567 authored lines; durable abort and shared document selection remain one reviewed infrastructure boundary

## Requirements (verbatim, from the user)
R1 · "Deliver durable aborted managed-dispatch records so pre-append failures are journaled before exact lease cleanup and same-key retries cannot leak another lease"

## Done when
- grant, session, binding and initial dispatch-append failures leave a durable aborted-attempt record with the failure reason before cleanup
- a same-key retry returns the recorded abort without creating another lease, grant, session or prompt
- status exposes the blocked or failed run outcome and the abort reason without inventing an attempt that never had authority
- cleanup runs only after durable abort evidence and still preserves foreign or changed lease records
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · record durable aborted dispatches before exact lease cleanup   R1 · route:delegated/odachi-worker · skills:tests,security,data,slices,use-modern-go · tree:7f73bf5eed72c00e758bde0ef3b030f254728533

## History
L1 · "Deliver durable aborted managed-dispatch records so pre-append failures are journaled before exact lease cleanup and same-key retries cannot leak another lease"
L2 · OFICIO · "Model pre-append failure as a dedicated Abort event stored in Run.Abort, with deterministic attempt identity and Planned to Blocked transition" (porque A separate abort preserves the invariant that every Attempt has authority while giving replay, status and cleanup one durable record)
L3 · OFICIO · "Preserve the deterministic lease when abort evidence cannot be written; do not add a pre-spend outbox in 0372" (porque The human chose fail-closed recovery over a new storage protocol, and deterministic identity prevents same-key retry from allocating another lease)
L4 · OFICIO · "Write run journal schema 2 while reading schemas 1 and 2 without migrating or rewriting existing records" (porque The human accepted dual-read compatibility so existing journals remain valid and old binaries refuse schema 2 explicitly)
L5 · PREGUNTA P1 · "If the journal cannot write an abort, preserve the deterministic lease for recovery or add a pre-spend outbox?"
L6 · VOS P1 · "Conservar lease determinista (Recommended)"
L7 · PREGUNTA P2 · "Write schema 2 with dual-read of schemas 1 and 2 and no migration, or read schema 2 only?"
L8 · VOS P2 · "Dual-read 1 y 2 (Recommended)"
L9 · OFICIO · "T1 edit surfaces are internal/domain/run/abort.go, identity.go, state.go, run.go, internal/app/runstore/wire.go, wire_decode.go, read.go, replay.go, internal/app/delegate/abort.go, leased.go, internal/app/lease/close.go, recover.go, recover_cleanup.go, internal/app/runview/view.go, cmd/odachi/run.go, docs/decisions/0057-the-run-coordinator.md and the focused abort, identity, run, wire, read, replay, reconstruct, apply, concurrency, leased, close, recover, status, events, next, view and CLI tests identified by the read-only map" (porque the durable abort crosses domain, journal, dispatch, lease proof, views and CLI and cannot be implemented coherently inside one package)
L10 · OFICIO · "T1 uses a delegated odachi-worker route because the schema and failure-order change exceeds the inline evidence budget; the writer runs focused tests and vet while the parent owns lint, vulnerabilities, full-suite proof, review and independent verification" (porque one bounded writer must carry the complete contract without parallel edits)
L11 · OFICIO · "Abort evidence is owned by the run journal for the run lifetime, participates in snapshot and link hashes, and is the only new authority lease cleanup may read; existing records are not migrated" (porque the journal remains the source of truth and schema 2 preserves schema 1 history without rewriting bytes)
L12 · OFICIO · "Set 0372 Slice to 2000 for the durable abort contract" (porque The human accepted the estimated 1800 authored lines so schema, domain, journal, cleanup, views and tests remain one coherent feature)
L13 · PREGUNTA P3 · "0372 estimates ~1800 authored lines across schema, domain, journal, cleanup, views and CLI. Accept Slice: 2000 or keep 400 and split across features?"
L14 · VOS P3 · "Aceptar Slice 2000 (Recommended)"
L15 · PREGUNTA P4 · "The worker changed internal/app/lease/close.go to call settlementOf for exact abort proof, but that path was outside its surfaces. Authorize close.go?"
L16 · VOS P4 · "Autorizar close.go (Recommended)"
L17 · OFICIO · "Raise 0372 Slice from 2000 to 3000 after T1 measured 2689 authored lines" (porque The human accepted the measured schema, domain, journal, cleanup and test cost so the durable abort contract remains one coherent feature)
L18 · PREGUNTA P5 · "0372 T1 measured 2689 authored lines. Raise Slice from 2000 to 3000 or keep 2000 and split the implementation?"
L19 · VOS P5 · "Subir a 3000 (Recommended)"
L20 · OFICIO · "Raise odd/review.toml max_prompt_kb from 240 to 320 for 0372 T1" (porque The human accepted the measured 272.4 KiB durable-abort candidate so schema, domain, journal, cleanup and views are reviewed together)
L21 · PREGUNTA P6 · "0372 T1 measures a 272.4 KiB review prompt. Raise max_prompt_kb from 240 to 320 or keep 240 and split the candidate?"
L22 · VOS P6 · "Subir a 320 (Recommended)"
L23 · PREGUNTA P7 · "Two DeepSeek review attempts timed out at 600 seconds because odachi attached the whole accumulated brief. Authorize a small fix so review carries only the current feature block?"
L24 · VOS P7 · "Autorizar fix de brief (Recommended)"
L25 · OFICIO · "Scope odachi review prompts to the current feature's numbered brief block, preserve whole-brief fallback and select the predecessor block for corrections" (porque the accumulated brief made the 0372 prompt 275.4 KiB while the current feature block is enough to judge the candidate)
L26 · COMMIT · "Review infrastructure fix d638af2 threads the gate document into brief selection and adds multi-block, correction and fallback regressions"
L27 · PRUEBA · "The local odachi binary reduced the review-fix prompt to 17.3 KiB and DeepSeek approved tree a403ff864f5ef2f325eb153633d37ce3f416342f with no findings"
L28 · COMMIT · "T1 closed at 58ebef0 with durable Abort events, deterministic attempt identity, schema 2 dual-read, exact journal-proven lease cleanup and blocked status views"
L29 · PRUEBA · "DeepSeek approved tree 7f73bf5eed72c00e758bde0ef3b030f254728533 with no findings and independently verified the same tree against all four 0372 done-when promises"
L30 · OFICIO · "Raise 0372 Slice from 3000 to 4000 after review/check base alignment measured 3567 authored lines" (porque The human accepted the infrastructure overage so review and check can select the same older feature document when 0371 closes)
L31 · PREGUNTA P8 · "The review/check base-alignment fix brings 0372 to 3567 authored lines. Raise Slice from 3000 to 4000 or revert the fix?"
L32 · VOS P8 · "Subir a 4000 (Recommended)"
