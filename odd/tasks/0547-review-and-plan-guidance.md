# review-and-plan-guidance
Base: c7f93d355b6540849f91dcc3df59889713fb8dea
Mirror: odd/0547-review-and-plan-guidance/tasks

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

## History
L1 · "the review correction prompt and the attach gate agree on the inspection declaration, and both a moved-paths declaration and a whole-candidate declaration are accepted"
