# deliver-one-risk
Base: bac7828c1c14df3c85199ce6f7cdbce4e54df071
Slice: 1200 - one shared risk-aware coverage contract, feature-wide correction validation and hook parity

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
- [ ] T2 · align commit-message hook feature selection with interactive check   R1 · route:delegated/odachi-worker · skills:tests,use-modern-go,slices

## History
L1 · "Deliver one risk-aware review coverage contract shared by review and check, feature-wide correction validation, and hook feature-selection parity"
L2 · OFICIO · "Set 0373 Slice to 1200 for review/check coverage and hook parity" (porque The human accepted the estimated two-step root fix so the review loop is removed without weakening named-risk evidence)
L3 · PREGUNTA P1 · "Open 0373 with Slice 1200 for review/check risk-aware coverage parity, feature-wide correction validation and hook feature-selection parity?"
L4 · VOS P1 · "Abrir 0373 (Recommended)"
