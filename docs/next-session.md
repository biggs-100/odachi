# Next session

Handover written on 2026-12-16. `main` carries through **v0.78.0** (PRs
#899-#902 merged this session) and the installed binary on this machine is
**0.78.0**. No feature branches remain, local or remote.

total: 498 features · 1215 steps done of 1245 · 0 open questions

## The decision that waits

1. **Model profile of the machine**: `~/.odachi/review.toml` now points every
   lens and the verifier at `opencode-go/muse-ember-1.1-free` (mode on). Muse
   went unavailable twice mid-session and `subq/subq-savant-1.4` finished the
   work; decide which model the global names before the next long review, since
   the verdict records whoever judged.
2. **Next feature candidate**: phase 2 of "not lite" (provider-bound read-only
   inspection views instead of a temp copy policed by prompt text), or
   linking installed dependencies into the frozen candidate (0492 excluded it
   as its own platform feature), or named model profiles.
3. **Next release**: owed only when `Unreleased` carries a person-visible
   change again; `v0.78.0` shipped everything from this session.

## The last three features

- **0499** the proof ignores untracked files git ignores (pinned with real-git
  tests; `.commandcode/` now in `.gitignore`).
- **0500** one shared dismissal gate across every review lane: a refuted or
  human-retired row resurrects only with novel cited evidence tied to its
  locus and absent from predecessor evidence. Identity is the cited content,
  not lens, severity, blob, line or path. The independent verifier refuted
  nine successive identity holes (role prefix, clipping, whitespace,
  containment floor, generated summaries, rename+shift, pruning, cross-tree
  potent copies, correction/docs-only/top-up lanes) and each was fixed with a
  mutation-proven test.
- **0501** `Discard` waits up to ~61s (20 attempts, 5s cap) for Windows
  grandchildren holding the frozen copy; uncontended path unchanged.

## Measured this session, worth remembering

- Muse unavailability: when the subagent model errors as unavailable, the user
  may authorize another model explicitly (`usa subq`) - never switch on your own.
- Every review/verify in this session ran on `opencode-go/muse-ember-1.1-free`
  until muse went unavailable, then `subq/subq-savant-1.4` by explicit user
  instruction.
- The review identity work (0500) is the place to read before touching
  `matchDismissedRecord`, `NovelCitation` or `AnchorsMatch`: every rule has a
  named regression test with a mutation proof.
- Long suites: `proof_timeout_s` defaults to 1800 now, so `check --run` no
  longer needs `--timeout` by hand.
