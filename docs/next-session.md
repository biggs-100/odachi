# Next session

Session closed on 2026-12-02. Five features merged, one waiting in a pull request,
`main` green, and the local gate now runs the code that was merged. Nothing here
authorizes push, merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`, on `main` at
  `c61622d`.
- Installed binary: `odachi dev` at `%LOCALAPPDATA%\odachi\bin\odachi.exe`, **built
  from `feat/0382` before 0383 landed**. Rebuild it from `main` before trusting it:
  `go build -o "$env:LOCALAPPDATA\odachi\bin\odachi.exe" ./cmd/odachi`.
- `main` carries 0374-0378 (release `v0.67.0`), then 0379, 0380, 0381 and 0382
  (PRs #751, #752, #753, #754, merged in that order), then this session's close
  (#755).
- **0383 sits in pull request #756 with every check green and is not merged**: a
  refusal names the fix instead of itself, and ADR 0060 records the rule. Merge it
  before starting anything else, so 0384 builds on it.
- Release `v0.67.0` is published: tag on `9ab444e`, binaries signed, SBOM and
  `install.ps1`/`install.sh` attached.
- The stash from 0364 remains; decide whether to keep or discard it.

## What this session changed, measured

- `odachi verify` asks the requirement as it stands: `ask --change` keeps R1 and
  writes the human's new words to the history, and `firstRequirement` now reads the
  newest change. Before this, a changed requirement was judged by its superseded
  sentence and the close was refused for a promise nobody wanted (0379).
- A verdict written by the model that produced the proof is a **warning**, not a
  refusal: `odd/review.toml` names the judge, and the configuration is the maximum
  authority. `review_self` is retired and ADR 0059 supersedes 0048 and 0056 in part
  (0380).
- `plan --done` refuses to close a step whose worktree is not HEAD. That removes the
  deadlock this session paid for: a closed feature with uncommitted work cannot be
  proven (`check --run` wants a committing `Risk:`), cannot use the message lane
  (`--message` and `--run` refuse each other) and cannot be committed (the hook wants
  the proof) (0381).
- A tree that differs from a verified one only by documents reuses that verification,
  so a close pays one verifier instead of two. The lookup walks the feature's commit
  trees, one `git log --format=%T`, and a refuted record still blocks (0382).

## The closing chain, as the tool now requires it

1. `odachi verify --exec "<command>"` while the work is staged.
2. `odachi review --base <feature base> --model <another model> --exec "<command>"`.
   Without `--base` the verdict records HEAD and does not cover the feature's diff.
3. `git commit` the work, with the `Risk:` line in the message.
4. `odachi plan --done T1` (it refuses while the worktree is not HEAD).
5. `odachi check --run "<the packages this change touched>"`.
6. `git commit` the step's mark as a documents commit.

Measured cost of getting it wrong: three full `go test ./...` runs, one deadlock paid
with `--no-verify`, and roughly half an hour of wall clock.

## What is pending

- **0384 — the named command must resolve.** ADR 0060 closes the rule at "a refusal
  names a command"; nothing yet measures whether that command changes the state, and
  the invariant's negative side is untested -`gate_test.go` asks only for a non-empty
  `Next`, so a future block naming only its own invocation would pass-. The
  requirement, in one line: `a block names a command that changes the state, and the
  suite fails when a refusal names only the invocation that refused`. Two leftovers
  from 0383 belong here too: the now-dead `nextCheck` in
  `internal/domain/gate/gate.go`, and the `git commit --amend` continuation that no
  unit test exercises end to end.
- **Rebuild the installed binary from `main`** (see Current locations). The one on
  PATH is a branch build.
- **The flaky TUI golden:** `TestTUIFooterFramesAcrossNestedStates/models_editor`
  failed on Ubuntu for #754 and passed on rerun of the same commit. A gate that says
  "retry" trains people to retry instead of read. It deserves its own feature.
- **The tradeoff 0378 left open:** with an origin, `RemoteBase` spends three git
  processes where it spent two, because `git remote` runs before the symref probe.
  Every cloned repository pays one process per check, and this suite runs the gate
  about five hundred times. Asking `git remote` only after the symref probe fails
  gives two and two.
- **`review waive` still writes the newest document** rather than the one an older
  feature base selects (from 0372's close).
- **The changelog gap:** `v0.67.0`'s notes list 0374-0377; 0378 merged into the same
  tree after the release PR was written and is not mentioned. A release note is
  written before its tag, and a feature that merges after it is omitted.
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches.

## Lessons this session paid for

- **A close has an order, and reversing it costs a suite per step.** Both records are
  keyed by the tree hash, so anything that writes a document after the proof moves the
  tree and voids it. `plan --done` writes a line; write it before the proof.
- **`plan --done` after a commit, never before.** Before 0381 the verb allowed the
  opposite and left a state the tool could not finish.
- **Killing the wrapper of a running `go test` keeps the build cache lock alive.** The
  next run then waits its whole timeout in silence; `shellcmd.killTree` already does
  `taskkill /T` on timeout. One killed wrapper cost 900 s.
- **The gate you run is the binary you installed.** All of this session's CLI closes
  ran `odachi 0.67.0` from before the session, so three of the four features could not
  act on their own repositories until the binary was rebuilt.
- **A strict JSON reader rejects what the prompt did not forbid.** The verifier added
  a fifth key once; the prompt asked for one object but not for exactly four keys.
- **A test that cannot fail is worse than no test.** The first version of the 0380
  accept test seeded a verdict without receipts, so the run blocked on coverage before
  reaching the note and the assertion passed by vacuity. The independent reviewer
  caught it.
- **A bound is a hidden condition.** The first version of 0382 scanned the store's
  newest eight records; the verifier built eight newer ones and the judged record was
  never visited. Commit trees removed the failure mode instead of widening the bound.

## Verification and limits

- Every closed feature carries its verdict, its independent verification and its
  proof; `go test ./...` is green on each closing tree.
- The proofs live in `proof/`, which is ignored: evidence, not source.
- `cmd/odachi` is 250-330 s of `go test ./...`; `-parallel` changes nothing, so the
  cost is per-test process spawning. Making the suite faster means making a check
  cheaper, not restructuring the tests.
