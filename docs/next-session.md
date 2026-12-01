# Next session

Session closed on 2026-12-01. Three features merged, one closed locally, and the
release `v0.67.0` prepared and waiting. Nothing here authorizes push, merge, tag,
release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Installed binary: `odachi 0.67.0` at `%LOCALAPPDATA%\odachi\bin\odachi.exe`,
  built from this tree; the folder was already on the user PATH.
- Current branch: `feat/0378-fewer-git-calls`, based on `main` at `94e4886`.
- `main` carries 0374, 0375, 0376 and 0377 (PR #748).
- 0378: opening `3da8081`; T1 `caf8751`, tree
  `9118fc3f4692524ffdf84468f66a583e80a24154`, reviewed and verified; **not pushed**.
- Open pull request: [release/v0.67.0](https://github.com/biggs-100/odachi/pull/749),
  changelog only. The tag `v0.67.0` is not cut.
- The stash from 0364 remains; decide whether to keep or discard it.

## What this session changed, measured

- `odachi check` 60 s -> 1.6 s on this repo (0376: the verdict lookup asked git
  about every record in the store).
- `check --message`, the commit hook, 210 s -> 2.3 s (0377: every artifact read
  rebuilt the staged tree; the tree is answered once per index now, and a listing
  returns its documents from one `cat-file --batch`).
- One check asks git nine times instead of twelve (0378: the remote list comes
  first, so a project without origin answers in one process).
- `--feature` reads the padded number on all five verbs (0375).

## What is still slow, and why it is not a defect

`go test ./...` takes 316-485 s and almost all of it is `cmd/odachi`: 488 tests,
503 in-process runs of the gate, and each run spawns about nine git processes at
~45 ms. Measured: `-parallel 16` changes nothing, so the suite already saturates
the cores; the cost is per-test process spawning, not scheduling. The suite's
design is right (in-process, one git template, no per-test binary). Making it
faster means making a check cheaper, not restructuring the tests.

## What is pending

- Push `feat/0378-fewer-git-calls` and open its PR.
- Merge the release PR #749, then cut the tag `v0.67.0` on the merge commit: the
  release workflow signs the binaries. A tag is the human's decision.
- **Choose the proof by the class of change** (learned from gentle-ai, whose CI
  shards the slow suite instead of running it locally): documents only -
  `go build ./...` and `odachi doctor`; one code step - the packages it touched;
  a feature close - `go test ./...`; CI - the slow package sharded by test name
  (`^Test[A-M]`, `^TestN`, ...) in parallel jobs. Paying eight minutes of suite
  for a handoff is a choice nobody reviewed, not a rule.
- `review waive` still writes the newest document rather than the one an older
  feature base selects (from 0372's close).
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches.

## Lessons this session paid for

- **Measure before accusing.** The first two suspects were innocent: removing
  `proof/` made the gate refuse early (so every timing looked better), and the
  batch listing "lost" subdirectories only according to a review that was right.
  The profiler named the real costs.
- **A cache is only right when its key is the whole input.** The staged tree is
  keyed by the index's own bytes, so a changed index is read again.
- **A flag that takes a number a human copies is text.** `0374` as an int is
  octal 252, and it fails by silently selecting another document.
- **`odachi review --attach` records the base of the invocation.** Without
  `--base` it stores HEAD, and the gate then refuses the verdict as judging
  another diff.
- **`testing.Short()` is the convention for the slow lane** (gentle-ai's
  `go-testing` skill), but here it would save ~46 s of 316: the four PowerShell
  installer tests are the largest single items, not the cause.
- **A close has an order, and reversing it is expensive.** `plan --done` writes the
  tick into the task doc, `check` refuses a proof until the tree's declared risk has
  a verification it can read, and both records are keyed by the tree hash. So:
  `plan --done`, stage, `verify`, the proof, the commit. Today one Markdown tick
  written after the proof cost three full `go test ./...` runs (~15 min).
- **Never kill the wrapper of a running `go test`.** The `go` child survives, holds
  the build cache lock, and the next run waits its whole timeout printing nothing.
  `shellcmd.killTree` already does it right on timeout (`taskkill /T`); a killed
  pwsh wrapper cost 900 s of silence, and the same suite then ran in 331 s.
- **A promise a measurement refutes is changed as words, not built.** 0378's R1
  promised "the common directory and HEAD come from one invocation"; no check asks
  that pair (`repositoryLives` is reached only from `init` and `role new`), and
  gentle-ai -the reference implementation- batches only path facts that always
  resolve (`rev-parse --show-toplevel --git-common-dir --git-dir`,
  `internal/reviewtransaction/repository_locator.go:941`) while a possibly-unborn
  HEAD keeps its own process. The verifier refuted the tree, the human changed R1
  (history L3), and the step reopened instead of the code growing.
- A stray `odachi.exe` in the repo root shadows the installed binary for a shell,
  and `odachi doctor` reports it as a broken PATH. Build artifacts belong in the
  temp folder, never in the tree.

## Verification and limits

- Every closed feature carries its verdict, its independent verification and its
  proof; `go test ./...` is green on each closing tree.
- The proofs live in `proof/`, which is ignored: evidence, not source.
- `--feature` accepts the padded form on every verb now.
