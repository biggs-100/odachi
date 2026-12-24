# review-and-plan-guidance
Base: c7f93d355b6540849f91dcc3df59889713fb8dea
Mirror: odd/0547-review-and-plan-guidance/tasks
Exam: waived - the drive change is one documentation rule for the existing 120-character step limit; no behavior the drive exam measures changed, and the full suite covers it
Authored: 621

## Requirements (verbatim, from the user)
R1 · "the review correction prompt and the attach gate agree on the inspection declaration, and both a moved-paths declaration and a whole-candidate declaration are accepted"

## Done when
- the correction prompt tells the reviewer to declare every path it read: the moved paths are the minimum and the whole candidate is accepted; attach accepts both a moved-paths declaration and a whole-candidate declaration
- the correction declaration refusal names a runnable fill command that keeps --since instead of re-attaching the incomplete answer file
- odachi plan --done on a light feature prints the re-record lane instead of odachi plan --correction; odachi plan --correction on a light feature explains the one-step correction lane; the feature-is-closed refusal says to review the staged tree before committing
- odachi start with an existing brief names --force as an append with a backup and never suggests deleting brief.md; the help says the same
- odachi start --help and odachi plan --help say the step text is at most 120 characters, and drive states the same limit
- odachi review --show on an accepted complete verdict labels an extra draw as optional, never as next
- go test ./... -timeout 30m is green and odachi check --run "go test ./... -timeout 30m" is green

## Steps
- [x] T1 · Correction prompt and attach gate agree on inspection paths   R1 · S1 · route:inline · tree:e1f34ba6741ff08af9d8b1264ce053628f564988
- [x] T2 · Light-feature correction lane and staged-tree refusal guidance   R1 · S2 · route:inline · tree:53b839b83b66aaf4d7761a490f1b0a716952dd30
- [x] T3 · start --force appends a new brief block and says so   R1 · S3 · route:inline · tree:81317b717f0328f2595020581ce156a84a01291c
- [x] T4 · Document the 120-character step limit in help and drive   R1 · S4 · route:inline · tree:0b58cc3973b33727bbb714bf8885219d8b1b8cff
- [x] T5 · review --show labels an extra draw optional, not next   R1 · S5 · route:inline · tree:3be833f570b0ccd00ebddc12c11226678be52d4d
- [x] T6 · Fix the correction inspection allowed set and fill continuations   R1 · correction · tree:817f18c6b92bd615223622c284b53322d3d2d2a7
- [x] T7 · Fix stoppedWith continuation commands to keep the correction context   R1 · correction · tree:30d82ca69171d94167047574598dca79f0f8e3e9
- [x] T8 · Propagate the correction root-range error and pin the union tests   R1 · correction · tree:b0015e431ee015bd55b8b309649b6d2ed55608b1
- [x] T9 · Keep --since in every fill-lane continuation and refusal   R1 · correction · tree:cf3e1d04a45e3d7680155c50539b985d98ca908a

## History
L1 · "the review correction prompt and the attach gate agree on the inspection declaration, and both a moved-paths declaration and a whole-candidate declaration are accepted"
Correction T8: the independent review found a causal warning in the correction fill path and a test gap in the union pin
Correction T9: the independent review found the remaining fill-lane continuations still dropped --since; the fix is mechanical and its tests are added
