# Next session

Handover written on 2026-12-20. `main` carries through **v0.86.1** (release PR
#927 merged as `5d300391`, tag `v0.86.1` pushed, GitHub Release published and
attested) and the installed binary on this machine is **0.86.1**. No feature
branches remain.

total: 513 features · 1310 steps done of 1340 · 0 open questions

## The decision that waits

1. **Model profile of the machine**: `~/.odachi/review.toml` names one model for
   every lens and the verifier (mode on). Doctor marks the quorum as "1 of 4":
   one opinion in four costumes, and a review written by the model that produced
   the proof is a second reading, not a second opinion. Decide which model the
   global names before the next long review, since the verdict records whoever
   judged.
2. **Next feature candidate**: phase 2 of "not lite" (provider-bound read-only
   inspection views instead of a temp copy policed by prompt text), linking
   installed dependencies into the frozen candidate, or named model profiles.
3. **Next release**: owed only when `Unreleased` carries a person-visible change
   again; `v0.86.1` shipped everything closed so far and `Unreleased` is empty.

## The last three features

- **0516** a Windows junction is a link in the verifier snapshot: `verify` links
  dependency directories read-only into its scratch and Windows falls back to a
  junction when it refuses a symlink; Go reports a junction as `ModeIrregular`,
  so the snapshot refused the entry and the verifier never started. The entry is
  now named by its readable target through `snapshotEntry(readlink)`, and an
  entry with no readable target is still refused.
- **0515** continuity and run status survive the chat: `odachi resume` renders a
  truthful next-session note and `--write` stores it; `doctor` marks it stale
  when the feature, proof, verdict, verification, totals or installed version
  moves. Long `check --run`, `review --exec` and `verify --exec` runs write a
  private atomic status file that `doctor` reports as live, stuck, orphaned or
  corrupt.
- **0514** corrections are bounded and validation is targeted:
  `plan --correction` weighs the feature's correction against
  `min(200, ceil(original/2))` authored lines and refuses over-budget work until
  a human records a reason with `--because`; `review --since` selects only the
  lenses the moved paths need plus the predecessor's open findings and carries
  untouched prior passes into the new verdict.

## Measured this session, worth remembering

- **A test that skips proves nothing where it skips.** The junction test only
  runs on Windows, so the ubuntu gate's undo row saw a green suite without the
  fix and blocked the PR: a platform-only test needs a portable sibling that
  pins the decision (here, an injected `readlink`) or CI on the other platform
  has nothing to measure.
- The `cmd/odachi` proof-timeout test is timing-sensitive under a loaded
  machine: it passed alone in 19s but exceeded Go's 10m per-package timeout in
  one full run. Rerun the proof with `-timeout 30m` (the gate's own command)
  instead of reading the timeout as a hang.
- A review killed by an outer timeout leaves `.git/odachi/lock` naming a dead
  pid; odachi takes it over after 5m or it can be removed by hand once the
  writer is known dead.
- The release flow: merge the release PR, then push an annotated tag on the
  merge commit. The tag is what publishes: `release.yml` runs on `v*` and
  builds, signs and attests. A version heading with no tag is not a release.
- Install from the release, never from a local build: `scripts/install.ps1`
  fetches the published asset, verifies its sha256 and installs to
  `%LOCALAPPDATA%\odachi\bin`.
- Long suites: `proof_timeout_s` defaults to 1800, so `check --run` no longer
  needs `--timeout` by hand.
