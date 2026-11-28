# run-coordinator-runtime
Base: d20b87a842ac41af65bbc0b71419d4f10339df75
Slice: 8600 - T1-T8 use 7536 authored lines and T9 adds 929; T10-T16 move to feature 0367 after this close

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
- [x] T4 · publish durable no-replace records and bounded reads   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:bddb89fb19645c146a048d1d81aa78116370dc81
- [x] T5 · persist versioned run snapshots and hash-linked events with CAS and idempotency   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:f7c9651c740b157be4e3e5ddd78e9c72c2db7329
- [x] T6 · refuse unprovable journals and name one recovery command   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:dafd8fbbc02fae5c032ff7b9e5f17679c6e5459c
- [x] T7 · reconstruct run state by replaying every proven event   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:4a047575109fc682e630f9b6350753958947cbea
- [x] T8 · project read-only run status, next and events views   R1 · route:delegated/odachi-worker · skills:tests,security · tree:39f857bb4bf4b7d5f2352940076ac8fbb4c2ec05
- [x] T9 · expose odachi run status, next and events CLI   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go · tree:84f5f65ccc8678b89bbfb226e81d1cb70528a0bc
- [ ] T10 · execute fresh OpenCode actor prompts and observe model identity   R1 · route:delegated/odachi-worker · skills:tests,security,use-modern-go
- [ ] T11 · dispatch managed workers in leased worktrees with enforced surfaces and role permissions   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T12 · refuse managed review candidate mutation   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T13 · validate sealed receipts against the durable grant journal   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T14 · wire managed review and verification to the production runtime   R1 · route:delegated/odachi-worker · skills:tests,security,rdd-defect-workflow
- [ ] T15 · coordinate ODD phases, terminal recovery, bounded correction and Ready   R1 · route:delegated/odachi-worker · skills:tests,security,slices
- [ ] T16 · prove the coordinator with opt-in live OpenCode controls   R1 · route:delegated/odachi-worker · skills:tests,ship,security

## History
L1 · ""Abrir 0366""
L2 · OFICIO · "Close the measured 0365 domain gaps and validate delegate missions before runtime wiring" (porque The final 0365 review found an orphaned delegate acceptance item plus pending-decision, StartedAt and dropped-Reason defects; 0366 owns the fixes without reopening the closed domain feature.)
L3 · OFICIO · "Split delegate mission work into T2 application contract and T3 CLI surface" (porque The combined implementation reached about 750 authored lines; the human chose two reviewable steps instead of a size exception.)
L4 · OFICIO · "Accept Slice 1000 for T1 plus the cohesive T2 mission contract" (porque T1 uses 255 authored lines and the human accepted 650 for Route.Validate, PrepareMission and their refusal tests; splitting further would separate tests from the behavior they prove.)
L5 · OFICIO · "Raise the 0366 slice forecast to 1200 for the strict delegate CLI surface" (porque T1 and T2 total 997 authored lines and T3 adds 115 lines of flags, help and CLI tests; later runtime slices remain separate.)
L6 · OFICIO · "Raise the 0366 slice forecast to 1400 after the T3 help corrections" (porque The strict CLI, embedded rule, reachable flag help and measured byte/hash pins add about 305 authored lines; later runtime slices remain separate.)
L7 · PREGUNTA P1 · "0366 ya consumio Slice: 1400 en T1-T3. Propongo T4 publicacion durable no-replace y lecturas acotadas; T5 snapshots versionados y eventos hash-linked con CAS e idempotencia; T6 reconstruccion y validacion tras reinicio. El estimado agregado queda entre 2800 y 3200 lineas autoradas, con review y verificacion independientes por paso. ¿Aceptas Slice: 3200 - tres pasos de storage independientemente revisados, o prefieres mover T4-T6 a una feature nueva para mantener 0366 en 1400?"
L8 · VOS P1 · "Aceptar Slice 3200 - T4-T6 remain in 0366 as independently reviewed and verified storage steps"
L9 · OFICIO · "Split old T4 into T4 durable no-replace publication, T5 versioned snapshot and event writes with CAS and idempotency, and T6 fail-closed reconstruction; renumber later steps" (porque The handover required a re-slice and exploration estimated 420-580 lines for publication primitives plus 950-1250 for the combined journal; separating write and read behavior keeps each review bounded without changing the fenced 0365 domain contract)
L10 · PREGUNTA P2 · "El review de T4 mide 125 KB y odd/review.toml permite 120 KB. ¿Subes max_prompt_kb a 140 en un commit de configuracion separado para revisar el candidato completo, o mantienes 120 y divides T4 en archivos y pruebas por comportamiento para que el review los parta?"
L11 · VOS P2 · "Subir max_prompt_kb a 140 - full T4 candidate review"
L12 · OFICIO · "Raise max_prompt_kb to 140 in a separate configuration commit before reviewing T4" (porque The complete T4 candidate measured 125 KB against the 120 KB limit, and the human chose a larger full-candidate review instead of reorganizing code and tests around prompt overhead)
L13 · OFICIO · "Refuse empty record publication before staging and pin the symmetry with ReadRecord" (porque The approved T4 review warned that an empty payload could create a permanent no-replace name that ReadRecord would always reject)
L14 · OFICIO · "Decode records into a fresh destination and refuse JSON null so failed reads never mutate callers" (porque Independent T4 verification found that null was accepted as a zero value and a later type error could partially fill the caller destination)
L15 · PREGUNTA P3 · "T5 estima unas 860 lineas y T6 otras 400-500; con T1-T4 ya en 2486, Slice 3200 no alcanza. ¿Aceptas Slice: 4000 para mantener T5-T6 en 0366 con review y verificacion independientes, o prefieres mover ese journal a una feature nueva?"
L16 · VOS P3 · "Aceptar Slice 4000 - T5 and T6 remain independently reviewed and verified in 0366"
L17 · OFICIO · "Fix the schema-1 run journal wire contract with timeout_ns, a genesis previous hash from the revision-1 snapshot, and fail-closed partial tails" (porque The no-replace journal needs one canonical durable encoding: nanoseconds preserve time.Duration exactly, hashing the authorized genesis snapshot binds every later link to it, and Latest must never present a partial tail as healthy)
L18 · OFICIO · "Bind snapshot hashes and genesis identity to exact published bytes through fsx.ReadRecordWithBytes" (porque T5 review preparation found that re-encoding a decoded snapshot could normalize hand-edited whitespace and let snapshot_hash or Start accept bytes that were never published)
L19 · OFICIO · "Ignore only validated writer staging leftovers, refuse negative correction counts, and pin link self-hash plus chain-fork refusals" (porque The four-lens T5 review found that killed publishers could block status, link tampering lacked direct tests, and a negative genesis correction count could reopen bounded correction budget)
L20 · PREGUNTA P4 · "T5 midio 2622 lineas, no las ~860 estimadas; la feature va en 5073 y T6 sumara ~400-500. ¿Aceptas Slice: 5600 para cerrar T5-T6 en 0366, o prefieres mover T5-T6 a una feature nueva y reiniciar el contador?"
L21 · VOS P4 · "Aceptar Slice 5600 - close T5-T6 in 0366 as a local gate stopgap; PR delivery remains separately sliced"
L22 · OFICIO · "Split T6 into structural fail-closed reconstruction with one recover command and genesis event replay; renumber later steps" (porque Exploration estimated 515-545 lines with only about 500 lines of slice headroom, and the approved brief already names odachi run recover as the recovery verb while status is read-only diagnosis)
L23 · PREGUNTA P5 · "0366 quedo en 5578 lineas y solo quedan 22 bajo Slice 5600. Propongo cerrar 0366 en T6 y abrir 0367 para T7 replay y T8 CLI read-only, reiniciando el contador. ¿Lo hacemos o prefieres subir Slice a 6600 para seguir en 0366?"
L24 · VOS P5 · "Subir Slice a 6600 - continue T7 replay and T8 read-only CLI in 0366"
L25 · OFICIO · "Split T8 into a pure runview projection and CLI wiring; keep next commands runnable and use status for ambiguous attempts instead of guessing outcomes or candidates" (porque Exploration estimated 780-800 lines with only 539 lines of slice headroom, while the brief requires an exact next command and read-only status for ambiguous dispatch)
L26 · PREGUNTA P6 · "T8 midio 1291 lineas, no ~400; el acumulado seria 7352. ¿Aceptas Slice: 7600 para cerrar T8 en 0366, o movemos T8 vistas y T9 CLI a la feature 0367 para reiniciar el contador?"
L27 · VOS P6 · "Aceptar Slice 7600 - close T8 run views in 0366"
L28 · PREGUNTA P7 · "T8 cerro en 7536 lineas y solo quedan 64. T9 CLI estima ~420. ¿Subimos Slice a 8200 para seguir en 0366, o abrimos 0367 para el CLI read-only y reiniciamos el contador?"
L29 · VOS P7 · "Subir Slice a 8200 - continue T9 read-only CLI in 0366"
L30 · PREGUNTA P8 · "T9 midio 929 lineas y el acumulado es 8467. ¿Aceptas Slice: 8600 solo para cerrar T9 y abrir 0367 despues, o prefieres mover T9 a 0367 y refrescar su evidencia?"
L31 · VOS P8 · "Aceptar Slice 8600 - close T9 in 0366 and move T10-T16 to feature 0367"
