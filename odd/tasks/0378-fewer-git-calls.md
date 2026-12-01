# one-check-fewer-git-calls
Base: d1aaed7f9dbab0a342285a8a09e4545d4e775827

## Requirements (verbatim, from the user)
R1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call; the common directory and HEAD stay two invocations because no check asks that pair and joining them only serves init"

## Done when
- a check in a project without origin spends one git process asking for remotes, not four
- the common directory and HEAD stay two invocations: no check asks that pair - repositoryLives is reached only from init and role new - so joining them would serve init alone (measured)
- go test ./... and odachi check --run are green, and cmd/odachi runs faster than it did on the same machine

## Steps
- [x] T1 · ask for the remotes once and leave the common directory and HEAD as two calls   R1 · route:inline · tree:7a60ea44d00f7305d22cc8900adde7a640cb7938

## History
L1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call, and the common directory and HEAD come from one invocation"
L2 · PRUEBA · "A check in a project without origin asked git twelve times and asks nine: the remote question is answered once instead of after four ref probes, and the trivial check in the probe repository went from 579 ms to 526 ms; the second promise of this document -one invocation for the common directory and HEAD- was measured and dropped, because the two are asked by different callers and joining them saves no process"
L3 · CAMBIO R1 · "one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call; the common directory and HEAD stay two invocations because no check asks that pair and joining them only serves init"
L4 · OFICIO · "a step closes in this order: plan --done, stage, verify, proof, commit - plan --done writes the tick into the task doc, and check refuses a proof until the tree's declared risk has a verification it can read" (porque reversing the order moves the tree after the proof; today that cost three full go test ./... runs, about 15 minutes, for one Markdown tick)
L5 · OFICIO · "never kill the wrapper of a running go test: the go child survives, holds the build cache lock, and the next run waits its whole timeout printing nothing; kill the process tree, which shellcmd.killTree already does on timeout" (porque a killed pwsh wrapper cost 900 s of silence, and the same suite ran in 331 s once the orphan was gone)
L6 · OFICIO · "verify feeds the verifier R1's literal sentence (cmd/odachi/verify.go:136), not the newest CAMBIO, so a changed requirement reaches the verifier as its superseded words; R1 now carries the human's current words and L3 keeps the change record" (porque otherwise the verifier judges the clause the human already dropped and refutes a tree nobody disputes; teaching verify to read the newest CAMBIO is a new feature, not this one)
