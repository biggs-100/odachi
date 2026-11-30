# deliver-one-risk
Base: bac7828c1c14df3c85199ce6f7cdbce4e54df071
Slice: 1400 - final handoff measured 1299 authored lines after the full review and next-session record

## Requirements (verbatim, from the user)
R1 · "Deliver one risk-aware review coverage contract shared by review and check, feature-wide correction validation, and hook feature-selection parity"

## Done when
- a verdict written by review for a candidate and base is accepted by check without another paid review when commits declare risks
- a correction validates merged feature-wide coverage and names any missing unchanged path and lens before storing a verdict
- the commit-message hook selects the same feature document as interactive check for the staged candidate
- a regression reproduces the 0371 run_test resilience gap and proves the shared rule closes it
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · share risk-aware coverage between review and check and validate corrections feature-wide   R1 · route:delegated/odachi-worker · skills:tests,use-modern-go,slices · tree:3f28f8de522a3e6df5285c8ae15671ccfdf2afd4
- [x] T2 · align commit-message hook feature selection with interactive check   R1 · route:delegated/odachi-worker · skills:tests,use-modern-go,slices · tree:350d118e20954dd1d642d0a08bc08e85cee55759

## History
L1 · "Deliver one risk-aware review coverage contract shared by review and check, feature-wide correction validation, and hook feature-selection parity"
L2 · OFICIO · "Set 0373 Slice to 1200 for review/check coverage and hook parity" (porque The human accepted the estimated two-step root fix so the review loop is removed without weakening named-risk evidence)
L3 · PREGUNTA P1 · "Open 0373 with Slice 1200 for review/check risk-aware coverage parity, feature-wide correction validation and hook feature-selection parity?"
L4 · VOS P1 · "Abrir 0373 (Recommended)"
L5 · COMMIT · "T1 closed at 3914eb5 with one NamedRisks read, risk-aware review selection/stamping, and feature-wide correction coverage validated on the final unit"
L6 · PRUEBA · "DeepSeek approved T1 tree 3f28f8de522a3e6df5285c8ae15671ccfdf2afd4; one non-blocking follow-up remains: the feature candidate test double does not assert the base it was asked for"
L7 · COMMIT · "T2 closed at b1b772e with feat/NNNN branch selection shared by the hook and check --message, staged-index proof, and trailer precedence parity"
L8 · PRUEBA · "DeepSeek approved T2 tree 350d118e20954dd1d642d0a08bc08e85cee55759 with no findings; independent verification reproduced the same feature question in hook and plain check across staged, removed and default-branch cases"
L9 · PREGUNTA P2 · "The final 0373 handoff measures 1299 authored lines after the task record and next-session update. Raise Slice from 1200 to 1400 or leave the handoff uncommitted?"
L10 · VOS P2 · "Subir a 1400 (Recommended)"
L11 · OFICIO · "Raise 0373 Slice from 1200 to 1400 so the session handoff is committed instead of left dirty" (porque the feature measured 1299 after the approved review and the human chose to preserve the handoff)
L12 · PRUEBA · "DeepSeek approved the full-feature review of tree 4a2f3056f726dc5811ad73443d0e4b1bbb866558 against base bac7828 with no findings; next-session changed after that snapshot, so the delta still needs attach/revalidation before final proof"
L13 · PREGUNTA P3 · "The 0373 verdict carries a causal WARNING: the feature-candidate test double returns the feature for every base and the three correction tests never assert which base was asked. Correct it before closing, or close as-is and record it as 0374 debt?" · ["Correct and close (Recommended)" | "Close as-is"]
L14 · VOS P3 · "Correct and close (Recommended)"
L15 · OFICIO · "Pin the feature base in the three correction tests before closing 0373" (porque the merged verdict is measured against the feature base, and a double that answers every base hides a regression that would read the whole repository against the empty tree and refuse every correction)
L16 · PRUEBA · "The three correction tests now assert the feature candidate was read with base abc1234; replacing work.base with the empty tree turned all three red, and the revert returned them green"
L17 · PRUEBA · "The first independent verdict of tree cd7b3d41 found the handoff quoting the totals with '-' separators while doctor compares that line literally; the punctuation and the count were restored and odachi doctor reports check 14 ok"
