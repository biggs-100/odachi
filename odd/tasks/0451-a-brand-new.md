# a-brand-new
Base: 5ff918fa0de80b398d0e0e0541a48cfd1e6d38e1

## Requirements (verbatim, from the user)
R1 · "a brand-new project with no commit is not refused for a Risk line it could not have written: the risk question waits until a commit exists"

## Done when
- a repo with no commit, a closed step and review on returns no risk problem, and check moves on to what else the close owes
- a repo with one commit that lacks a Risk line still refuses with today's message and next
- bench's proyecto-nuevo-hasta-proof no longer reports a risk surprise
- go test ./... is green and odachi check --run 'go test ./...' is green

## Steps
- [x] T1 · The risk question waits for a commit: an empty range returns no problem, and a test pins it   R1 · route:delegated/odachi-worker · skills:tests · tree:31675c4b9f249aa927ebd4aad3b3c48b5489aef1

## History
L1 · "a brand-new project with no commit is not refused for a Risk line it could not have written: the risk question waits until a commit exists"
L2 · OFICIO · "riskProblem returns no problem when the range holds no commit message" (porque there is no commit to declare a risk, and amending one that does not exist is a next that cannot run)
