# Next session

Handover written on 2026-12-19. `main` carries through **v0.86.0** (release PR
#924 merged as `a2474add`, tag `v0.86.0` pushed, GitHub Release published and
attested) and the installed binary on this machine is **0.86.0**. No feature
branches remain.

total: 512 features · 1307 steps done of 1337 · 0 open questions

## The decision that waits

1. **Model profile of the machine**: `~/.odachi/review.toml` names one model for
   every lens and the verifier (mode on). Doctor marks the quorum as "1 of 4":
   one opinion in four costumes. Decide which model the global names before the
   next long review, since the verdict records whoever judged.
2. **Next feature candidate**: phase 2 of "not lite" (provider-bound read-only
   inspection views instead of a temp copy policed by prompt text), linking
   installed dependencies into the frozen candidate, or named model profiles.
3. **Next release**: owed only when `Unreleased` carries a person-visible change
   again; `v0.86.0` shipped everything closed so far and `Unreleased` is empty.

## The last three features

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
- **0513** verify reads the change kind and the baseline: the candidate is
  classified as `prompt-contract`, `external-tool`, `user-fix` or `code`, and a
  task document with a declared base gives the verifier the changed paths and
  the redacted diff.

## Measured this session, worth remembering

- The release flow is: merge the release PR, then push an annotated tag on the
  merge commit. The tag is what publishes: `release.yml` runs on `v*` and builds,
  signs and attests. A version heading with no tag is not a release.
- Install from the release, never from a local build: `scripts/install.ps1`
  fetches the published asset, verifies its sha256 and installs to
  `%LOCALAPPDATA%\odachi\bin`.
- One full local `go test ./...` run exited 1 with every visible line `ok`, and a
  second run passed with no `FAIL` line. The failing package was not captured
  because the output was filtered to its tail: when hunting a red, keep the
  lines that name it, not the last fifteen. CI's gate passed on ubuntu, macOS
  and Windows for the same tree, so the suspicion is a flaky test, unproven.
- Long suites: `proof_timeout_s` defaults to 1800 now, so `check --run` no
  longer needs `--timeout` by hand.
