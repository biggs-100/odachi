# a-skill-tool
Base: 3f0753bcd17db5cac7b875df95966b678b0a776a

## Requirements (verbatim, from the user)
R1 · "a skill-tool call the client refused is not a load: the record reads the call's result, so a without draw that tried the skill and found nothing is not mistaken for one that loaded it"

## Done when
- a skill call whose result is an error counts as no load, and the draw names the refused call
- a skill call that resolved still counts as a load
- the stored record of a run says which skill calls resolved, so the next shape number is read without guessing
- go test ./... is green and odachi check --run 'go test ./...' is green

## Steps
- [x] T1 · The load check reads the tool's status: an errored skill call is not a load, and the draw names it   R1 · route:delegated/odachi-worker · skills:tests · tree:86546df3325cdb8fd16172bd42a1e321dc8c94cd

## History
L1 · "a skill-tool call the client refused is not a load: the record reads the call's result, so a without draw that tried the skill and found nothing is not mistaken for one that loaded it"
L2 · OFICIO · "Event carries the tool state's status and error, and a skill call with status error is not a load" (porque the stream emits the call when it finishes, so the status is what separates a resolved load from a refused one)
L3 · OFICIO · "A refused skill call is named in the draw's load line instead of disappearing" (porque a without draw that tried and was refused is evidence about the arm, not noise)
