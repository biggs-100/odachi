# one-check-fewer-git-calls
Base: d1aaed7f9dbab0a342285a8a09e4545d4e775827

## Requirements (verbatim, from the user)
R1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call, and the common directory and HEAD come from one invocation"

## Done when
- a check in a project without origin spends one git process asking for remotes, not four
- the common directory and HEAD are read in one git invocation
- go test ./... and odachi check --run are green, and cmd/odachi runs faster than it did on the same machine

## Steps

## History
L1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call, and the common directory and HEAD come from one invocation"
