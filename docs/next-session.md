# Next session

Session closed on 2026-11-30. `v0.66.0` is published, installed and verified;
0371 closed; 0374 is open with T1 done and T2 planned. Nothing in this handover
authorizes push, pull request, merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Installed binary: `odachi 0.66.0` at `%LOCALAPPDATA%\odachi\bin\odachi.exe`.
- Current branch: `feat/0374-verify-and-slice`, based on `main` at `732dd61`.
- `main` and the tag `v0.66.0` both name `732dd61` (the merge of PR #747).
- 0374 opening record: `3a5b355`; T1 code: `59217cf`; T1 record: `4f8d1f9`;
  T2 rewrite: `a0bea8a`.
- 0371 close: `24e85e9` on `feat/0371-deliver-managed-leased`, merged by `ab4ed87`.
- `stash@{1}` from 0364 remains; decide whether to keep or discard it.

## What is closed

### v0.66.0 - published

- PR [#747](https://github.com/biggs-100/odachi/pull/747) merged after the four
  required checks went green (`gate` on ubuntu, macOS and Windows, `checks` on
  linux), and `release.yml` published signed binaries with provenance, SBOMs and
  cosign-signed checksums.
- The notes name ten features, 0362 to 0373; 0363 and 0367 stayed out because
  they are unfinished.
- The tag points at the trunk tip, and CI runs `go test ./...` itself before
  goreleaser, so a red tree cannot publish.

### 0371 - managed leased dispatch

- Closed at `24e85e9` on tree `e583eb4c`, with a four-lens verdict from
  `opencode-go/hy4-flash` against base `5e4594b`, an independent verification
  naming thirteen probes, and a full-suite proof. Slice moved to 7400 because
  the candidate measured 7209 authored lines: the feature's own work plus the
  0373 open record the branch carried.
- The lock takeover notice landed at `9e43535`: `Dispatch` copies the
  abandoned-lock notice on its deferred release, so every return path keeps it.

### 0374 T1 - the verifier reads the feature it is told

- Closed at `59217cf` on tree `5fffb13`: `odachi verify --feature NNN` reads that
  document through `tasks.Feature`, and the prompt names the file it read. The
  default still reads the newest document, so no existing close changed words.

## What is pending

### 0374 T2 - the measured prompt decides

- The plan is written in `odd/tasks/0374-deliver-a-verifier.md` and in the
  brief's `## 0374` block. What it says:
  - the close stops refusing for the 400-line verifier slice and for a Slice
    overage; the number is printed as context and the accepted-overage line stops
    being a gate;
  - the candidate whose review prompt does not fit is the one that refuses,
    naming the measured size against `max_prompt_kb` and how to split;
  - a candidate that fits closes whatever its line count, and the report carries
    the number and the limit it was measured against;
  - a regression pins both sides, and an ADR records why volume stopped deciding.
- Expected surfaces: `internal/domain/gate` (drop `ReasonVerifySlice`),
  `internal/app/check` (measure and name the prompt), the new ADR under
  `docs/decisions/`, and the tests that pin each side. The review and
  verification of the close cost one model each, and the verdict must come from a
  model other than the one that runs the proof.

### Open features

- 0363 (workflow hardening, 5 of 28 steps) and 0367 (managed, 2 of 8) remain
  open on their own branches and are already excluded from the release notes.

## Lessons this session paid for

- Path identity is not path spelling. macOS resolves `/var` to `/private/var` and
  a Windows runner's `%TEMP%` can be named `RUNNER~1`; `gitx.SamePath` now decides
  by identity on the longest existing prefix, and it lives in one place.
- The trunk refuses direct pushes (GH013: pull request plus four required
  checks), and a tag pushed before the merge publishes a commit that is not on
  the trunk. The order is: branch, PR, checks, merge, tag.
- `odachi start --brief brief.md` reads the whole accumulated brief, so it unites
  every feature's promises. A new block comes from `--outcome`, `--done` and
  `--exclude`; `--brief` is for a draft, not for the next block.
- A feature's Slice measures everything between its base and the branch tip, and
  that is why it grows when another feature lands inside it. T2 replaces that
  authority with the measured prompt; until it lands, raise a Slice only with a
  recorded human decision.

## Verification and limits

- 0371 and 0373 closed with a verdict, a verification and a proof naming one
  tree each; the v0.66.0 tag names the trunk tip, and its release workflow
  re-ran the suite.
- 0374 T1 is proven by `go test ./internal/app/verify ./cmd/odachi`; 0374 T2 has
  no code yet.
- Nothing was pushed beyond `main` and the tag: the feature branches stay local.

The tool counts this line for the tree it describes, copied from `odachi summary`:

total: 372 features · 933 steps done of 963 · 0 open questions
