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
- [x] T1 · Each draw gets its own temp root from the disk, removed after scoring; a test pins it   R1 · route:delegated/odachi-worker · skills:tests · tree:76b63c5e70e5c2f7ff1a571974381d8962ef03ea
- [x] T2 · Measure shape again with isolated arms and publish the number as effect or null   R1 · route:inline · tree:690c25552218f7a739911e03052a7d6c5c115f18

## History
L1 · "each arm of a skill exam runs under its own temp root, so a run in one arm can never read the other arm's SKILL.md, and the next shape measurement is an effect the arms cannot fake"
L2 · OFICIO · "Files gains MkdirTemp and RemoveTree; drawOnce asks for one root per draw and removes it after scoring" (porque the shared parent is what lets one arm read the other; a root per draw has no sibling arm to reach)
L3 · OFICIO · "Options.Scratch is deleted, and the cmd stops making a scratch" (porque the disk that builds the arm owns its root; the caller no longer owns the layout)
