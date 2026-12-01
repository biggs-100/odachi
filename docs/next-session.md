# Next session

Session closed on 2026-11-30, after `v0.66.0` went out. 0374 is closed: the
verifier reads the feature it is told, and a close no longer refuses for a count
of lines. Nothing here authorizes push, pull request, merge, tag, release or
install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Installed binary: `odachi 0.66.0` at `%LOCALAPPDATA%\odachi\bin\odachi.exe`. It
  still carries the old rule; the tree that behaves like 0374 is built with
  `go build ./cmd/odachi`.
- Current branch: `feat/0374-verify-and-slice`, based on `main` at `732dd61`.
- `main` and the tag `v0.66.0` name `732dd61`.
- 0374: opening `3a5b355`; T1 `59217cf`; T1 record `4f8d1f9`; T2 `32e9d00`; the
  close commit carries this file and the task record.
- `stash@{1}` from 0364 remains; decide whether to keep or discard it.

## What is closed

### v0.66.0

- Published through PR [#747](https://github.com/biggs-100/odachi/pull/747) and the
  tag on `732dd61`; ten features, 0362 to 0373, signed binaries with provenance.
- The trunk rejects direct pushes: branch, pull request, four checks, merge, tag.

### 0374 - the verifier's feature and the measured prompt

- T1: `odachi verify --feature NNN` reads that document through the shared
  resolver, and the prompt names the file it read. The default still reads the
  newest document.
- T2: the gate lost `ReasonVerifySlice`, `VerificationLines` and `SliceAccepted`.
  A number of lines prints as context -"the candidate is N authored lines; the
  task doc expects M"- and what refuses for size is the review's measured prompt
  against `max_prompt_kb`. ADR 0058 records it, superseding ADR 0055 in part.
- The close's own review found that the new gate test repeated one state three
  times; the fix is in the closing tree.

## What is pending

### Open features

- 0363 (workflow hardening, 5 of 28 steps) and 0367 (managed, 2 of 8), on their
  own branches, already excluded from the release notes.

### Follow-ups this close named

- **The other `--feature` flags still read their number as Go's octal**:
  `check --feature 0374`, `plan --feature 0374`, `ask --feature 0374` and
  `progress --feature 0374` are 252, and `--feature 08` or `--feature 09` are
  rejected outright. `verify` strips the padding now (its own review found it), and
  the hook already converts the padded branch number to decimal. One shared parser
  for the rest is a feature of its own.
- `review waive` still writes the newest document rather than the one selected by
  an older feature base (from 0372's close).

## Lessons this session paid for

- Path identity is not path spelling: macOS resolves `/var` to `/private/var` and a
  Windows runner's `%TEMP%` can be `RUNNER~1`; `gitx.SamePath` decides by identity
  on the longest existing prefix, in one place.
- `odachi start --brief brief.md` reads the whole accumulated brief and unites
  every feature's promises. A new block comes from `--outcome`, `--done`,
  `--exclude`.
- Volume composes the review, evidence decides the close (ADR 0058). A line count
  that integrates another feature's work says nothing about reviewability.
- A test that rebuilds one state in a loop asserts nothing: the reviewer caught it
  in this feature's own close.

## Verification and limits

- The closing tree carries its verdict, its independent verification and its proof;
  `go test ./...` is green on it.
- Nothing was pushed beyond `main` and the tag: `feat/0374-verify-and-slice` stays
  local until a pull request asks for it.
- `--feature` on `verify` accepts the padded form; on the other verbs, pass the
  number without leading zeros until the shared parser lands.

The tool counts this line for the tree it describes, copied from `odachi summary`:

total: 372 features · 934 steps done of 963 · 0 open questions
