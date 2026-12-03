# Next session

Session closed on 2026-12-03. `main` is at `baa1288`, three changes landed
(0387, 0388 and the three skill rules), both pull requests merged with the four
gate green, and the release `0.69.0` is the first thing the next session owes.
Nothing here authorizes push, merge, tag, release or install.

## Current locations

- Authoritative checkout: `C:\Users\USER\Desktop\dev-biggz\odachi`, on `main` at
  `baa1288` (the merge of #766).
- Installed binary: `odachi 0.68.0` at `%LOCALAPPDATA%\odachi\bin\odachi.exe`.
  It predates 0385, 0387 and 0388, so until `0.69.0` is installed a documents-only
  delta still asks for the undo row, every fixture pays a PATH search per git, and
  a verifier that writes prose around its JSON is still refused.
- A close of a change to the parser must run the tree's binary: `go build -o
  <temp>\odachi.exe ./cmd/odachi`, then put that folder first in `PATH` (0312).
  The installed binary would judge the change by the rule it changes.
- Release `v0.68.0` is published: annotated tag on `570ce18`, four platforms,
  SBOM per archive, `checksums.txt`, sigstore signature and both installers.
- The stash from 0364 remains; decide whether to keep or discard it.
total: 386 features · 948 steps done of 977 · 0 open questions

## What this session changed, measured

- **0387: the proof stops searching PATH for every git command.** A bare `git`
  made Windows stat every directory in PATH for every executable extension, and Go
  records each `stat` in the test cache log it revalidates before running a test:
  `cmd/odachi`'s log had grown to 45.8 MB and a fully cached package cost 437.8 s
  with nothing executing. `gitx` resolves the binary once per PATH -again when PATH
  moves, so a fixture's wrapper still runs- and every git fixture in the repository
  asks the same resolver. Measured: the log 45.8 MB to 16.4 MB, the cached package
  437.8 s to 119.4 s, `internal/app/lease` 799 searches to 1 (7.66 MB of log to
  363 KB), and `go test ./...` 491.5 s to 152.0 s. Merged in #764.
- **0388: the answer is read through the prose around it.** `verify` (schema 1 and
  2) and `review` demanded that the whole text be one object, so a sentence before
  it, the terminal's reset bytes after it, or a transcript refused an answer the
  model had already produced: three closes in one session, one of them storing a
  valid `approved` as `refused`. `internal/domain/answer` takes the last complete
  JSON object; prose around it is ignored and an answer with no object is still
  refused. The verifier's own answer was read at the first try afterwards. Merged
  in #766.
- **Three rules reached the skills** through the `Odachi-Change` lane: `measure`
  splits the clock by component before choosing a number (the 900 s default hid
  437.8 s spent before the first test), `tests` proves a claim of absence with the
  literal (`git grep '"git"'` found what `exec.Command("git"` missed, twice), and
  `writing` cuts a cause it did not measure. Editing `skills/` raises the
  `skills:payload` pin in `internal/archtest/contracts.baseline`, and the suite
  refuses until the pin is raised on purpose. Merged in #765.
- **The review filed two CRITICAL findings and both were false.** The first said
  two tests in `internal/app/review` now fail; four tests pass with `-count=1 -v`,
  because those answers carry no `passes` and are refused by validation, not by the
  parser. The second was stale from an earlier judgement and claimed the diff
  touched no `.go` file. Both rows were waived with the command that refutes them.

## What is pending

- **The next release is `0.69.0`.** `Unreleased` carries 0385, 0387, 0388 and the
  three skill rules; 0384 shipped in `v0.68.0`. 0385 stops a refusal that used to
  fire and 0388 changes the shape the close reads, so minor; 0387 and the rules are
  patches. The tag waits for the notes and for the human.
- **The reviewer's prompt should require the command.** A finding that says "this
  test fails" must quote the command and its output; today's false finding quoted
  lines, ran nothing, and cost a review cycle plus two waivers.
- **The refutation answer still demands a single object**
  (`internal/domain/review/refute.go`): a refuter that narrates is refused as
  before. R1's words name `review`, so this is the same class as 0388 and the next
  feature after this session.
- **`drive` should say that every commit of the `Odachi-Change` lane carries the
  trailer.** The pin commit did not, and the gate read it as a commit of the newest
  feature (0387) and asked for that feature's proof; three attempts died on it.
- **The models section's failure notice is 104 cells wide**, past an 80 column
  terminal, and nothing wraps it. It needs a width the model does not have today.
- **`review waive` still writes the newest document** rather than the one an older
  feature base selects (from 0372's close).
- **`internal/bench/bench.go:250` still runs a bare `git init`** as a bench action:
  not the proof, but a journey pays the same search.
- **`internal/app/lensprobe/probe.go:532` slices the answer with
  `strings.Index("{")` … `LastIndex("}")`** and cuts if the prose after the object
  contains a brace; `answer.LastObject` is its natural home.
- **The `v0.67.0` notes omit 0378.** Its bytes are in the tagged tree but the
  published body lists 0374-0377 only.
- **The tradeoff 0378 left open:** with an origin, `RemoteBase` spends three git
  processes where it spent two.
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches.

## The closing chain, as this session practiced it

1. Finish **every** file the change ships -`CHANGELOG.md` included- before the
   review and the verification: a record for a tree no commit names cannot be read
   by the gate, and 0388 paid one verifier twice for it.
2. `odachi verify --exec "<command>"` and `odachi review --exec "<command>"` while
   the work is staged.
3. `git commit` the work, with the `Risk:` line.
4. `odachi plan --done T1`: it refuses a worktree that differs from `HEAD` (0381).
5. `odachi ask --craft "<decision>" --because "<reason>"`, then stage the document.
6. `odachi check --run "<the packages this change touched>" --timeout 1800`: a
   full close runs the proof twice, once with the change reverted.
7. `git commit` the documents.

## Lessons this session paid for

- **A pending item written as a decision can be a symptom.** "Raise the 900 s
  default or name the flag" hid 437.8 s spent before the first test ran. Splitting
  the clock by component before choosing a number is now a rule in `measure`.
- **An absence claim is proven with the literal.** Two verifier rounds refuted "no
  place runs git bare" because the search used one idiom; the literal found
  `exec.CommandContext(t.Context(), "git", ...)` and three fixtures.
- **A cause in a document is a measurement or it is cut.** "What remains is the
  copy" was false the moment the number was taken.
- **Every commit of the lane carries the trailer**, including the one that raises
  a pin.
- **A CRITICAL finding about a failing test must quote the command.** The reviewer
  filed one twice that four tests refuted; the waiver is the exit, the copy is the
  defect.
- **A parser change cannot be closed by the installed binary.** `0.68.0` judges it
  by the rule it changes.
- **Go's test cache log is a cost center on Windows**: it is not the tests, it is
  the stats Go records and revalidates on a cached run.

## Verification and limits

- Both pull requests merged with the four gate green: #765 (windows 6m51s) and
  #766 (windows 12m15s). `main` is green at `baa1288`.
- The proofs live in `proof/`, which is ignored: evidence, not source.
- The `cmd/odachi` cache log still carries ~16 MB of file accesses that are not
  git; the test that copies a skills home is the next measurement if the proof's
  cached time matters again.
- The installed `0.68.0` predates 0385, 0387 and 0388: a full close keeps needing
  `--timeout 1800` and the tree's binary until `0.69.0` is installed.
