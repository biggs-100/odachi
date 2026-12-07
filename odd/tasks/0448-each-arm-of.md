# each-arm-of
Base: 93219c250349decb3ce35272a99862375333ddf5

## Requirements (verbatim, from the user)
R1 · "each arm of a skill exam runs under its own temp root, so a run in one arm can never read the other arm's SKILL.md, and the next shape measurement is an effect the arms cannot fake"

## Done when
- two arms of one exam live under different temp roots, and a run in one arm cannot read the other arm's SKILL.md
- a test fails when the arms share one root, naming the arm that could read its sibling
- shape's next measurement is published with isolated arms and reads as an effect or a null, never as contamination
- go test ./... is green and odachi check --run 'go test ./...' is green

## Steps

## History
L1 · "each arm of a skill exam runs under its own temp root, so a run in one arm can never read the other arm's SKILL.md, and the next shape measurement is an effect the arms cannot fake"
