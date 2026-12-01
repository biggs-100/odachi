# one-staged-tree
Base: d17dced7ce6ec6bda6b60b098c56e3719fde06a1

## Requirements (verbatim, from the user)
R1 · "the commit hook reads the index once per run instead of rebuilding the staged tree for every artifact: two hundred documents cost one write-tree, and the hook stops paying three and a half minutes per commit"

## Done when
- reading every document of one index asks git for the staged tree once, not once per file
- a second read of the same index answers from the first, and a changed index is read again
- check --message on this repository drops from 210 s to under 20 s
- go test ./... and odachi check --run are green

## Steps

## History
L1 · "the commit hook reads the index once per run instead of rebuilding the staged tree for every artifact: two hundred documents cost one write-tree, and the hook stops paying three and a half minutes per commit"
