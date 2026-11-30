# Next session

Session closed on 2026-11-30 on `feat/0373-review-check-parity`. Feature 0373 is
closed: its two steps and the test-base pin its own review asked for share one
commit with this handoff, and that commit's tree is the one the proof, the verdict
and the verification name. Nothing in this handover authorizes push, pull request,
merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Current branch: `feat/0373-review-check-parity`.
- 0373 T1: `3914eb5`; T1 record: `50831dc`.
- 0373 T2: `b1b772e`.
- 0373 close: the commit that carries this file together with
  `test(review): pin the feature base in correction tests`.
- 0371 close record is in `stash@{0}`: "0371 final close WIP before 0373
  review/check parity fix".
- An older `stash@{1}` from 0364 remains; decide whether to keep or discard it.

## What is closed

### 0372 - durable aborted dispatch

- Closed at `4d41d86`; durable `Abort` event, deterministic attempt identity,
  schema-2 dual read and exact journal-proven lease cleanup.
- Review approved, independent verification verified, full-suite proof green.
- Follow-up: `review waive` still writes the newest document rather than the one
  selected by an older feature base.

### 0373 - review and check parity

- T1 shares one risk-aware coverage contract between `review` and `check`, and
  validates merged feature-wide coverage on the final correction unit.
- T2 aligns the commit-msg hook and plain `check --message` on `feat/NNNN-slug`,
  proves the task document in the staged index, and gives branch selection the
  same precedence as `--feature` over the trailer lane.
- The close answered T1's follow-up: the three correction tests now assert the
  base the feature candidate was read with (`abc1234`), and reading it against the
  empty tree turns all three red.
- The verdict came from `opencode/gpt-6.2-sol`, not from the model that produced
  the proof: the gate rejects a verdict signed by the same model, because that is
  a second reading of the same weights instead of a second opinion.

## What is pending

### 0371 close

1. Switch to `feat/0371-deliver-managed-leased` and restore `stash@{0}`.
2. Run the full-feature review against base `5e4594b`; the 0373 coverage fix now
   makes review and check demand the same rows. Plan the independent judge before
   the proof: whoever runs `odachi check --run` cannot also sign the verdict.
3. Run independent verification, `odachi check --run "go test ./..." --timeout
   1800`, then commit the close - all artifacts for the exact closing tree, in
   one tree, because a verification is bound to the tree it read.

## Next feature

Open 0374 for the review transport bottleneck. `odachi review` still has a fixed
600-second deadline, carries the whole prompt, and DeepSeek can read the frozen
candidate without returning JSON before the deadline. The working fallback used
this session was:

- build the branch binary in the temp folder;
- export the exact tree with `git archive` from the staged tree;
- run the `odachi-reviewer` subagent on the frozen snapshot;
- attach its JSON with `odachi review --attach`.

0374 should decide between a configurable/per-lens deadline, a typed
`inconclusive` transport outcome, and the optional gentle-ai host relay. Do not
raise the limit silently.

It should also name the cost this close discovered: when review mode is on, every
closing tree owes a verdict from a model other than the proof's, and a
verification bound to that same tree. A close that writes its record after the
verdict spends both twice. 0374 should decide whether the record lane can be
exempt from a second verification, or whether the close must always be written
before the judge is paid.

## Verification and limits

- 0373 full-suite proof, independent verification and verdict name one tree: the
  commit that carries this file.
- The previous verdict of tree `4a2f3056` and the one of tree `eb6d2fea` are no
  longer the close's evidence: a verdict describes the bytes it judged.
- 0371 has no final review or proof on this branch; its work is stashed, not lost.
- No push, pull request, merge, tag, release or install was performed.

The tool counts this line for the tree it describes, copied from `odachi summary`:

total: 371 features · 930 steps done of 961 · 0 open questions
