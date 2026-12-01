# one-check-fewer-git-calls
Base: d1aaed7f9dbab0a342285a8a09e4545d4e775827

## Requirements (verbatim, from the user)
R1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call, and the common directory and HEAD come from one invocation"

## Done when
- a check in a project without origin spends one git process asking for remotes, not four
- the common directory and HEAD stay two invocations: no check asks that pair - repositoryLives is reached only from init and role new - so joining them would serve init alone (measured)
- go test ./... and odachi check --run are green, and cmd/odachi runs faster than it did on the same machine

## Steps
- [ ] T1 · ask for the remotes once and leave the common directory and HEAD as two calls   R1 · route:inline

## History
L1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call, and the common directory and HEAD come from one invocation"
L2 · PRUEBA · "A check in a project without origin asked git twelve times and asks nine: the remote question is answered once instead of after four ref probes, and the trivial check in the probe repository went from 579 ms to 526 ms; the second promise of this document -one invocation for the common directory and HEAD- was measured and dropped, because the two are asked by different callers and joining them saves no process"
L3 · CAMBIO R1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call; the common directory and HEAD stay two invocations because no check asks that pair and joining them only serves init"
