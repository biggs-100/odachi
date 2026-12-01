# one-staged-tree
Base: d17dced7ce6ec6bda6b60b098c56e3719fde06a1
Slice: 538 - the review of this feature found that the batched listing lost its subdirectories, and the fix with its fixture is 136 lines

## Requirements (verbatim, from the user)
R1 · "the commit hook reads the index once per run instead of rebuilding the staged tree for every artifact: two hundred documents cost one write-tree, and the hook stops paying three and a half minutes per commit"

## Done when
- reading every document of one index asks git for the staged tree once, not once per file
- a second read of the same index answers from the first, and a changed index is read again
- check --message on this repository drops from 210 s to under 20 s
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · read the staged tree once per index and answer every artifact from it   R1 · route:inline · tree:42528b19e0187854e18a4953a990f98bd91a151a

## History
L1 · "the commit hook reads the index once per run instead of rebuilding the staged tree for every artifact: two hundred documents cost one write-tree, and the hook stops paying three and a half minutes per commit"
L2 · PRUEBA · "Red on the count first -three reads of one index asked git for the tree three times- and green after it: one write-tree per index, a changed index read again, and the message lane answering a listed directory with one batch; measured here, check --message went from 210 s to 2.3 s while check stayed under 3 s"
