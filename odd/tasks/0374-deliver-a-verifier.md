# deliver-a-verifier
Base: 732dd617304d4b9cef7aecac2c4c6c2090927742
Slice: 900 - two small contracts with their regressions: the verifier selector and the reviewability rule

## Requirements (verbatim, from the user)
R1 · "Deliver a verifier that names the feature it verifies and a close that refuses what cannot be reviewed whole, so a back-fill close is not handed the newest document's words and a feature's line count composes the review instead of blocking the close"

## Done when
- `odachi verify --feature NNN` composes the prompt from that feature's requirement, done-when and declared risks, and the prompt names the document it read
- without the flag the verb keeps choosing the newest document and says so in the prompt, so nothing that works today changes its words
- `odachi check --feature NNN --run` stops refusing a close for the 400-line verifier slice and for a Slice overage: the number is printed as context, and the accepted-overage line stops being a gate
- a candidate whose review prompt does not fit is the one that refuses, and the line names the measured size against `max_prompt_kb` and how to split
- a candidate that fits closes whatever its line count, and the report carries the number and the limit it was measured against
- a regression pins both sides: a tree over its Slice closes when the prompt fits, and a tree under it refuses when the prompt does not
- an ADR records why volume stopped deciding the close and what replaced it
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · give the verifier a feature selector and name the document it read   R1 · route:inline · tree:5fffb13a797904f45097b4420d35539245844445
- [ ] T2 · let the measured review prompt decide and keep the Slice as context   R1 · route:inline

## History
L1 · "Deliver a verifier that names the feature it verifies and a Slice that measures the feature's own work, so a back-fill close is not handed the newest document's words or charged for another feature's lines"
L2 · OFICIO · "Let the measured review prompt decide a close and keep the Slice as context" (porque gentle-ai removed volume from its tier decision for the same reason: a five-line authorization edit outranks a five-thousand-line rename, and a line count that integrates another feature's work says nothing about whether this one is reviewable)
