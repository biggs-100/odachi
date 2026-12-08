# a-close-with
Base: 6622fdf2f851d1ab5772b25214e2bc3f17e86de6

## Requirements (verbatim, from the user)
R1 · "a close with no first commit says what is missing -the commit the undo row reads- and the next it names creates it, instead of sending the person back to check --run"

## Done when
- in a repository with no HEAD, the close refuses naming the missing first commit, and its next is not check --run
- the same close over a repository with one commit prepares the row as today
- go test ./... is green and odachi check --run 'go test ./...' is green

## Steps
- [x] T1 · A close without HEAD names the missing first commit and a next that makes it   R1 · route:delegated/odachi-worker · skills:tests · tree:edb9ac5d7f9930b3c6baf96609cc8ad763d1ff93

## History
L1 · "a close with no first commit says what is missing -the commit the undo row reads- and the next it names creates it, instead of sending the person back to check --run"
L2 · OFICIO · "The undo row's preparation failure carries its cause to the gate, and a repository without HEAD gets a next that creates the first commit" (porque a next that cannot clear the block is the dead end the project already forbids)
