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

## History
L1 · "a skill-tool call the client refused is not a load: the record reads the call's result, so a without draw that tried the skill and found nothing is not mistaken for one that loaded it"
