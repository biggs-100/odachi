# policy-branch-hook
Base: 68ac7ec10a85180318b2ff8712b19021e129a6b1
Mirror: odd/0553-policy-branch-hook/tasks
Authored: 163

## Requirements (verbatim, from the user)
R1 · "a commit on a branch that names no feature (policy, release, docs) is judged as its own candidate: the commit-msg hook no longer demands the verdict of the last closed feature at that feature's base"

## Done when
- in the message lane, `odachi check --message` on a branch that names no feature and with no --feature, when the newest document is closed and not waived, judges the staged candidate on its own diff: a policy change with no verdict is asked for a review of this tree, with no --base of the previous feature; an open or waived newest document keeps its existing answer
- the commit-msg hook no longer needs an open task document on a policy branch to commit a policy change
- the existing closing-commit message test names its feat branch and still owes the feature verdict at the base
- a feat/NNNN branch with its document in the index still selects that document and owes its verdict at the base
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0553)

## Steps
- [x] T1 · Judge a message-lane commit on a branch that names no feature as its own candidate   R1 · route:inline · tree:85b902d0cc67312fd1677bd40ccaec18742eb7fd
- [x] T2 · Keep feat branches on the closed feature verdict and update tests and docs   R1 · route:inline · tree:43a2503cda1a69034069b3fa217bf0baa7635610
- [x] T3 · Name the change in the changelog and close with tests and proof   R1 · route:inline · tree:bd05a85e3fe6ecca785707fe00a5a1241b66dc28

## History
L1 · "a commit on a branch that names no feature (policy, release, docs) is judged as its own candidate: the commit-msg hook no longer demands the verdict of the last closed feature at that feature's base"
