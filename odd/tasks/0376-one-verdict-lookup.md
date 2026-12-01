# one-verdict-lookup
Base: ad76498a70603218146b854ce98495bb48244cec

## Requirements (verbatim, from the user)
R1 · "check answers which verdict speaks for a feature without asking git about every verdict in the store: the newest covering verdict decides, and the rest is never resolved"

## Done when
- a feature with 200 stored verdicts pays one ancestry question, not 200, and the verdict line still names the newest verdict whose base covers the feature
- a verdict whose base is a later commit still never speaks for the feature
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · let the newest covering verdict answer without resolving the rest of the store   R1 · route:inline · tree:9fd7463675cb4f4bca1148b6266cfe0b8d09e02b

## History
L1 · "check answers which verdict speaks for a feature without asking git about every verdict in the store: the newest covering verdict decides, and the rest is never resolved"
L2 · PRUEBA · "The lookup was red on the store's own cost first -40 seeded verdicts asked git 126 questions for one answer- and green after it: the newest covering verdict answers, the older one still answers when the newer began inside the feature, and on this repo check went from 60 s to 1.6 s while the suite stayed green; the hook's own 210 s is another path, measured but out of this fence"
