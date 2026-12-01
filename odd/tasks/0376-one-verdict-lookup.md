# one-verdict-lookup
Base: ad76498a70603218146b854ce98495bb48244cec

## Requirements (verbatim, from the user)
R1 · "check answers which verdict speaks for a feature without asking git about every verdict in the store: the newest covering verdict decides, and the rest is never resolved"

## Done when
- a feature with 200 stored verdicts pays one ancestry question, not 200, and the verdict line still names the newest verdict whose base covers the feature
- a verdict whose base is a later commit still never speaks for the feature
- go test ./... and odachi check --run are green

## Steps

## History
L1 · "check answers which verdict speaks for a feature without asking git about every verdict in the store: the newest covering verdict decides, and the rest is never resolved"
