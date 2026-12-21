# Next session

Handover written on 2026-12-21. `main` carries through **v0.87.0** (release PR
#938 merged as `28019aa3`, tag `v0.87.0` pushed, GitHub Release published and
attested), and three features closed after it: 0527, 0528 and 0529, the last one
merged as #943 (`1df97b34`). The installed binary on this machine is **0.87.0**;
it predates those three. No feature branches remain.

total: 526 features · 1323 steps done of 1353 · 0 open questions

## The decision that waits

1. **Who judges, when there is one model.** The default now inherits the
   agent's session model: `~/.odachi/review.toml` and this project's
   `odd/review.toml` name no lens model, and `ResolveLensModel` is
   flag → lens line → reviewer → session. `doctor` still marks the quorum as
   "1 of 4" because one model answers all four lenses: that is honest, not
   broken. A human who wants a real second opinion names another model per lens
   or with one `reviewer = "<model>"` line.
2. **What is measured next**: the probe's precision on the improved clean arm,
   across more than one model and more than one draw. The paid models reached
   their monthly limit this session, so this is a budget decision.
3. **Next release**: owed again - 0527, 0528 and 0529 closed after v0.87.0 and
   `Unreleased` carries them.

## The last three features

- **0529** the verdict has a `canary` field of its own, the schema is 17 and
  `contracts/review/v17` is the published shape: a reviewer no longer has to
  invent a field the strict decoder refuses.
- **0528** the canary section says "in your answer", not "in your notes": the
  review verdict has no notes field, only the verify answer does.
- **0527** every lens inherits the agent's model by default; the project's table
  is empty and the archtest keeps its intent (no lens resolves to nothing).

## Measured this session, worth remembering

- **The reviewer model is the bottleneck, not the prompt.** `subq/subq-savant-1.4`
  timed out at 1200 s and 1800 s exploring without a verdict; the paid
  `opencode-go` models answered "monthly usage limit reached";
  `opencode-go/iceman-contributor-free` answered and finished most reviews. A
  verdict is reusable per tree, and a partial run keeps the lenses it paid.
- **The commit hook checks the staged tree, not the worktree.** A proof covers
  the worktree, so everything the commit will carry - the task document included
  - must be staged before it passes.
- **The undo row is what catches a test that notices nothing.** CI refused 0528
  because reverting the change kept the suite green; the fix was the missing
  assertion, not a waiver.
- **The size ratchet is a pin per file.** Any line added to a pinned file fails
  the suite until its number rises in `size.baseline`, in the same commit.
- **An over-budget PR is accepted with the label and the reason in the body.**
  `size:exception` is the sanctioned path (ADR 0055); the workflow reads the
  label, the reader reads the reason.
- **A strict decoder plus a model that must answer is a field design problem.**
  When the schema had no field for the canary, reviewers wrote `inspection.notes`
  or a top-level array, and each malformed verdict had to be repaired by hand.

## What is left

- The probe's precision has not been re-measured on the improved clean arm.
- Heterogeneous judges depend on the model decision above.
- The 94% approval rate is still unexplained: the review research cannot tell
  "the work arrives filtered" from "the review is a formality".
- The installed binary is 0.87.0; the next install picks up 0527-0529 with the
  next release.
