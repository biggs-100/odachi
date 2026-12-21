# Next session

Handover written on 2026-12-21. `main` carries through **v0.87.0** (release PR
#938 merged as `28019aa3`, tag `v0.87.0` pushed, GitHub Release published and
attested) and the installed binary on this machine is **0.87.0**. No feature
branches remain.

total: 522 features · 1319 steps done of 1349 · 0 open questions

## The decision that waits

1. **Model profile of the machine**: `~/.odachi/review.toml` still names one
   model for every lens and the verifier (mode on), so `doctor` marks the quorum
   as "1 of 4". `reviewer = "<model>"` now fills every lens from one line, and
   `--show` says `one model for N lenses: N readings, not N opinions` instead of
   pretending otherwise. Decide which model(s) the global names before the next
   long review.
2. **What is measured next**: the probe's precision on the improved clean arm,
   across more than one model and more than one draw. The paid models reached
   their monthly limit in this session and the free ones stall on long prompts,
   so this is a budget decision, not a code one.
3. **Next release**: owed when `Unreleased` carries a person-visible change
   again; v0.87.0 shipped everything closed so far.

## The last three features

- **0525** the main `review --exec` lane asks the access canary too, appended to
  every part after the split, and refuses an answer without both lines.
- **0524** a `[[check]]` row may declare `coverage` and `floor`: the changed
  lines are measured against a Go cover profile, and a missing profile fails the
  row closed.
- **0523** the canary rule lives once in `internal/domain/canary`; verify and the
  review fill lane use it.

## Measured this session, worth remembering

- **The reviewer model is the bottleneck, not the prompt.** `subq/subq-savant-1.4`
  timed out at 1200 s and 1800 s exploring without a verdict;
  `opencode-go/deepseek-v4.1-flash` and `glm-5.3-fast` answered "monthly usage
  limit reached"; `iceman-contributor-free` answered and finished the reviews.
  A verdict is reusable per tree, and a partial run keeps the lenses it paid.
- **The commit hook checks the staged tree, not the worktree.** A proof covers
  the worktree, so everything the commit will carry - the task document included
  - must be staged before the commit passes.
- **A task document is paperwork for the proof.** Marking a step done after a
  proof does not invalidate it.
- **The size ratchet is a pin per file.** Any line added to a pinned file fails
  the suite until its number rises in `size.baseline`, in the same commit.
- **An over-budget PR is accepted with the label and the reason in the body.**
  `size:exception` is the sanctioned path (ADR 0055); the workflow reads the
  label, the reader reads the reason.

## What is left

- The canary now covers verify and both review lanes; its measurement does not.
- Heterogeneous judges depend on the model decision above.
- The 94% approval rate is still unexplained: the review research cannot tell
  "the work arrives filtered" from "the review is a formality".
- Engram mirrors for the task documents of 0519-0525 were not written: the
  transport reported degraded during the session.
