# 0059 - The configuration decides

Status: accepted - Date: 2026-12 - Session: after v0.67.0

## Context

A close refused a verdict written by the model that produced the proof, and 0048
kept that refusal under `--require-review`. The refusal assumes two things: that
the project has a second model worth naming, and that a human running odachi wants
that independence enforced on them. Neither holds in this repository.
`odd/review.toml` names one model per lens and one for the verifier, and a project
that names one model has said so on purpose: blocking there turns the human's own
configuration into a defect the gate reports back at them.

The work it cost is the evidence. A close paid a second reviewer draw, a reverted
commit and a manual `--model` choice to get past a rule the same file had already
answered, and nothing in that detour made the tree safer: `a second reading is not
a second opinion` was already the sentence 0048 wrote for the mode-on case.

## Decision

- **The same model reviewing and proving is named, never refused.** The ready
  report carries `warning: the review of <lens> was written by the model that
  produced the proof ... a second reading, not a second opinion`, and the close
  goes through with its exit code.
- **`--require-review` asks for a verdict, not for two models.** It keeps refusing
  a verdict that names no judge (`review_unattributed`), because there the gate has
  nothing to compare and a silence would be the cheapest way past it.
- **The `review_self` reason is retired.** A contract that prints a state nothing
  produces is a promise nobody can keep; the constant and its contract row are
  gone with the refusal.
- **The configuration is the maximum authority.** Adding another model to a lens
  row in `odd/review.toml` buys independence. Nothing else forces it, and no gate
  reads that file to invent an expectation the human did not write.

Supersedes in part: [ADR 0048](0048-a-second-reading-is-not-a-second-opinion.md)
(the refusal under `--require-review`) and
[ADR 0056](0056-review-mode-blocks-locally.md) (the same sentence).
