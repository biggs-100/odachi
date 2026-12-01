# Next session

Session closed on 2026-11-30, after 0375 landed locally. 0375 is closed: the five
verbs that take `--feature` read the padded number a human copies through one
parser. Nothing here authorizes push, pull request, merge, tag, release or
install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`.
- Installed binary: `odachi 0.66.0` at `%LOCALAPPDATA%\odachi\bin\odachi.exe`. It
  still reads `--feature` as an int on four verbs; the tree that behaves like 0375
  is built with `go build ./cmd/odachi`.
- Current branch: `feat/0377-one-staged-tree`, on top of
  `feat/0376-one-verdict-lookup`, `feat/0375-one-feature-number` and
  `feat/0374-verify-and-slice` (`main` at `732dd61`).
- `main` and the tag `v0.66.0` name `732dd61`.
- 0377: opening `74a58d3`; T1 `3782efd`, tree
  `42528b1`; the close commit carries this file and the task record.
- 0376: opening `460a290`; T1 `255731d`, tree `9fd7463`; closed at `d17dced`.
- 0375: opening `5153dbd`; T1 `d38cc89`, tree
  `879d2b120d622b40f37c31ddfac2232b1965eb2b`; closed at `ad76498`.
- The stash from 0364 (`stash@{3}`) remains; decide whether to keep or discard it.

## What is closed

### 0377 - one staged tree

- The commit-msg hook read every artifact through `StagedFile`, and each read
  copied the index and asked git for its tree again: two processes per document,
  two hundred documents, 210 s per commit.
- The tree is answered once per index now, keyed by the index's own bytes, so a
  changed index is read again; a listing returns its documents from one
  `cat-file --batch`, and the reads that follow are answered from that listing.
- Measured on this repo: `check --message` 210 s -> 2.3 s, `check` 3.5 s -> 2.3 s.
  The hook stopped being the cost of a commit.

### 0376 - one verdict lookup

- `lastVerdictTree` read every record in the review store and asked git about
  each one: up to three processes per verdict, 24.6 s of a 29 s check on a 206
  record store. It reads the store newest first now and stops at the first
  verdict whose base covers the feature.
- Measured on this repo: `check` 60 s -> 1.6 s, `check --no-review` 35 s -> 1.8 s.
- The guard is a pair: 40 seeded verdicts must cost at most six git questions for
  one answer, and an older covering verdict still answers when the newer one began
  inside the feature.
- The commit hook did not get faster: its 210 s is `StagedFile` rebuilding the
  staged tree on every artifact read, which is 0377's subject, not this fence's.

### 0375 - one feature number

- `cmd/odachi/feature.go` owns the parser: it trims the text, strips the leading
  zeros and refuses what is not a number by naming it. `verify` reads through the
  same function, so its behaviour did not change.
- `check`, `plan`, `ask` and `progress` read the flag as text and convert it once,
  after the flags are parsed: `--feature 0374` is 374 and `--feature 08` is
  accepted, instead of octal 252 and a refused flag.
- The fixture pairs `0252` and `0374`, and writes `0008` as `08`: the octal
  reading fails it by naming the wrong document, not by luck.

## What is pending

### Open features

- 0363 (workflow hardening, 5 of 28 steps) and 0367 (managed, 2 of 8), on their
  own branches, already excluded from the release notes.

### Follow-ups this close named

- The suite is the only cost left: `go test ./...` takes about 5 minutes, almost
  all of it in `cmd/odachi` (312 s of 316 s). Splitting that package, or teaching
  the slow installer and doctor tests to skip under `-short`, is the next lever;
  nothing else in the loop is above ten seconds.
- `review waive` still writes the newest document rather than the one selected by
  an older feature base (from 0372's close). It was left out of 0375's fence on
  purpose.
- No verb reads the number as octal anymore: the caveat 0374's close carried ends
  here.

## Lessons this session paid for

- A flag that takes a number a human copies from a file name is text, not an int.
  The int spelling fails silently towards another document -0252 instead of
  0374-, which is worse than a refusal.
- `odachi start --force` appends a block to `brief.md`; it does not replace the
  accumulated brief. The refusal without `--force` reads like a dead end.
- The suite's installer tests take ten to fifteen seconds each: the close's
  `check --run "go test ./..."` needs `--timeout 2400`, not the 900 default. A
  timeout there is not a slow tree, it is the wrong budget.
- A test file name is not a new file: `cmd/odachi/feature_test.go` already existed,
  and writing it as if it were new destroys other tests. Read before writing.

## Verification and limits

- The closing tree carries its verdict, its independent verification (the commit
  declares `Risk: contract`) and its proof; `go test ./...` is green on it.
- Nothing was pushed: `feat/0374-verify-and-slice` and
  `feat/0375-one-feature-number` stay local until a pull request asks for them.
- `--feature` on every verb now accepts the padded form; the number without
  leading zeros keeps working.
