# deliver-a-verifier
Base: 732dd617304d4b9cef7aecac2c4c6c2090927742
Slice: 900 - two small contracts with their regressions: the verifier selector and the Slice rule

## Requirements (verbatim, from the user)
R1 · "Deliver a verifier that names the feature it verifies and a Slice that measures the feature's own work, so a back-fill close is not handed the newest document's words or charged for another feature's lines"

## Done when
- `odachi verify --feature NNN` composes the prompt from that feature's requirement, done-when and declared risks, and the prompt names the document it read
- without the flag the verb keeps choosing the newest document and says so in the prompt, so nothing that works today changes its words
- `odachi check --feature NNN --run` measures the Slice over the commits the document records, and a branch that integrated another closed feature reports its own lines
- a regression pins the integrated-feature case: the measured number is the feature's commits plus its uncommitted delta, and the integrated lines are not charged
- a feature whose own commits exceed its Slice still refuses, naming the number and the accepted overage
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · give the verifier a feature selector and name the document it read   R1 · route:inline · tree:5fffb13a797904f45097b4420d35539245844445
- [ ] T2 · measure the Slice over the commits the document records instead of the whole range   R1 · route:inline

## History
L1 · "Deliver a verifier that names the feature it verifies and a Slice that measures the feature's own work, so a back-fill close is not handed the newest document's words or charged for another feature's lines"
