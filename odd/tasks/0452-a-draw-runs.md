# a-draw-runs
Base: 6622fdf2f851d1ab5772b25214e2bc3f17e86de6

## Requirements (verbatim, from the user)
R1 · "a draw runs with no path to the parent project in its environment: PWD names the draw's own root, and no inherited session id points at the host"

## Done when
- the command of a draw runs with PWD set to its own root, never the session's
- the parent's OPENCODE_SESSION_ID does not reach the draw
- a test pins the environment the arm runs with
- go test ./... is green and odachi check --run 'go test ./...' is green

## Steps
- [x] T1 · The child shell gets PWD at its own dir and no inherited session id, with a test   R1 · route:delegated/odachi-worker · skills:tests · tree:4b80feeabc50c187bebbc0fb5eb1f913fe2f051f

## History
L1 · "a draw runs with no path to the parent project in its environment: PWD names the draw's own root, and no inherited session id points at the host"
L2 · OFICIO · "The child environment is built in one place: PWD is the command's dir and the parent OPENCODE_SESSION_ID is removed" (porque every subprocess inherited the session's working directory, and that is the path a draw used to reach the host checkout)
