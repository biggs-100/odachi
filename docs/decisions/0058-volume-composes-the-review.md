# 0058 - Volume composes the review, evidence decides the close

Status: accepted - Date: 2026-11-30 - Feature: 0374
Supersedes in part: [ADR 0055](0055-a-close-may-carry-an-accepted-overage.md) (the
acceptance stays readable, but it no longer pays a gate)

## Context

ADR 0055 let a close carry more authored lines than the 400 the method writes for
one task, provided the human wrote `Slice: <lines> - <reason>` in the task
document. The rule came from 0331: a verifier spent on a tree nobody can finish is
a verdict that cannot land. It read honestly on the day it was written, when a
feature's diff was its own work.

It stopped reading honestly when features began integrating each other. 0371
measured 7209 authored lines against a Slice of 7000, and most of the difference
was not its work: 0372's commits, the review base alignment and the 0373 open
record all sat between 0371's base and its tip. The human accepted the overage, so
the close could proceed -and the number that decided it described other people's
commits.

gentle-ai walked the same road and published the conclusion in its own source:
`internal/reviewtransaction/risk.go` says that `RiskReasonLargeChange` *"is never
derived anymore; size stopped selecting a tier"* and that `LargeChangeLines` is *"a
review-composition boundary, not a general tier input... only evidence escalates"*.
Its changed lines stay in `review assess --json` as a fact, and the code that reads
old frozen records keeps the reason for replay, not for judging.

## Decision

A number of authored lines never refuses a close.

- The `Slice` line stays in the task document as the number the plan wrote, and the
  report prints it beside the number the tree authors: *"the candidate is 401
  authored lines; the task doc expects 400"*. It is context a human reads, and it
  moves no gate.
- What can refuse a candidate for its size is what measures the ability to read it:
  the review's `max_prompt_kb`, which refuses before a reviewer is started and names
  the measured size, the limit and the file.
- A verifier that cannot finish is measured by the verifier: its deadline and its
  silence clock answer with `timedOut`, and the gate reads that answer.
- `plan --done` keeps printing the accumulated count, worded as a comparison with
  the method's 400, never as a limit the close carries.

## Consequences

- `gate.ReasonVerifySlice`, `State.VerificationLines`, `State.SliceAccepted` and
  `State.SliceReason` are gone: the gate has no opinion about size, and a reason no
  state can produce would have shipped unjudged.
- `Slice: <lines> - <reason>` is still parsed and printed, so every task document
  already written keeps its meaning; it simply stops paying for anything.
- The row that asks for the verification record no longer carries the size or the
  acceptance: it names the risk and the command, and nothing else.
- A correction budget measured in lines -gentle-ai caps one at 200- is not this
  decision. odachi has no correction budget, and adding one is its own feature.
