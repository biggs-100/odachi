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

## History
L1 · "a draw runs with no path to the parent project in its environment: PWD names the draw's own root, and no inherited session id points at the host"
