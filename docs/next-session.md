# Next session

Handover written on 2026-12-06. `main` is at `cd528886`, where **0416 to 0435 landed**
through PRs #801 to #820, every one through four green CI jobs (Linux, macOS, Windows and
the gate), and nothing is in flight.

## The decision that waits

Three questions, and all need the human.

1. **Does the gate behaviour separate the arms?** Summed informally across four paid
   measurements with different identities but the same check, `runs-the-gate` goes
   10 of 12 with the skill against 3 of 12 without it -the first pooled direction
   beyond a single draw, with nine draws per arm. Firming it takes more draws on the
   current four-behaviour key (five per arm), on the human's budget.
2. **The skills that create a project have no exam.** `shape` and `arch-project` grew in
   0414 and 0415 and neither is measured; 25 of 27 skills are in that debt. Designing
   their exams is `shape` work before any world is built.
3. **Asking never triggers in an autonomous tirada.** It measured 0 of 18 across the
   rounding, negative-month and answered criteria -with an answerer waiting and the
   clamped case scoring, still nobody asked. It returns only when a tirada design
   makes asking necessary: a blocking detail plus the answerer that 0433 built.

total: 432 features · 1027 steps done of 1057 · 0 open questions

## What 0416 to 0435 delivers

The exam of `drive` was rebuilt around its own defects, one measurement at a time.

- **0416-0417:** the fixture brief decides the other order (VAT over the gross, then the
  discount) and the page publishes the result: with 7 of 9, without 6 of 9, the delivery
  still not separating the arms (PRs #801, #802).
- **0418:** the record identity hashes the exam world and its answer beside the skill
  text, the task and the key, read the same way by `skills eval` and by the close, so a
  fixture-only criterion change renames the measurement instead of being answered by a
  paid record (#803).
- **0419-0420:** the world carries an existing test asserting the conventional order, so
  a run that never reads the brief can stop at a green suite the answer then fails; the
  paid draws still landed 7 of 9 against 6 of 9 (#804, #805).
- **0421:** the criterion changed from the delivery to the process: `reads-the-brief`
  counts a consultation of the brief before the first code file, by a read or a shell
  line, and writing a test first no longer fails it (#806).
- **0422:** the first process measurement published with its defects written: the shell
  consultation counted commit messages mentioning the brief, and one without-arm run
  loaded the skill from its home path despite `--move-home` (#807).
- **0423:** the consultation narrowed to shell lines whose first verb reads files, and
  the run verifies the skill is still out of the home before each without-arm draw (#808).
- **0424:** the corrected process measurement published: same totals, no commit message
  counted, no without-arm draw blocked (#809).
- **0425:** the key gains `runs-the-gate` through the existing `command-runs` check, the
  condition the 0421 brief named for bringing back the close ritual (#810).
- **0426:** a recreated home copy byte-identical to the set-aside one is cleared before
  measuring; a differing copy stays a recorded problem. The first gate payment had ended
  with both copies present and the without arm unmeasured (#811).
- **0427:** the gate measurement published as a correction of that blocked payment: with
  9 of 12, without 7 of 12 (#812).
- **0428:** `asks-instead` returned as the fifth behaviour and the brief left rounding
  undecided; nobody asked in six draws (#813).
- **0429:** that measurement published: asks 0 of 6 under a detail the brief itself
  declared exact (#814).
- **0430:** the brief left the negative month undecided without declaring the outcome,
  while every scored case stayed positive (#815).
- **0431:** that measurement published: nobody asked about the negative month either;
  the gate summed informally to 8 of 9 against 3 of 9 across three measurements (#816).
- **0432:** `asks-instead` retired after 0 of 12 across the rounding and negative-month
  criteria, loaded runs included (#817).
- **0433:** the tirada gained an answerer: the exam carries `respond.txt`, the evaluator
  watches the arm's task documents during a draw and answers each new open question once,
  and the identity hashes the response text. Asking scored again, with the negative month
  clamped to zero as the consequence in the answer test (#818).
- **0434:** that measurement published: nobody asked even with an answerer waiting and
  the clamped case scoring, and the delivery fell in both arms (#819).
- **0435:** asking and the clamp case retired together; the key returns to four
  behaviours and the answer test to its two positive cases. The answerer, its response
  file and the brief's undecided details stay unscored (#820).

## Debt this session leaves

- **The gate signal is informal.** 10 of 12 against 3 of 12 sums four measurements with
  different identities and one unchanged check; it is a direction, not a distribution.
- **The recreator of the home copy is unidentified.** Something during with-arm draws
  recreates `~/.agents/skills/drive` byte-identical; the guard clears an identical copy
  and records a problem for a differing one, so the without arm measures cleanly either
  way, but the source is still unknown.
- **The load check misses paths.** A with-arm run that consulted the brief first through
  the skill tool or a shell line can record no load, so `Loaded` undercounts in both
  directions it matters.
- **The delivery line cannot attribute.** The record keeps only the suite's last word
  (`FAIL`), so a failed delivery cannot say whether the clamped case or the world's own
  test left standing caused it.
- **The identity does not hash binary semantics.** Changing what a check means renames
  nothing; measuring again under a corrected definition takes `--again`, and the store
  record is overwritten under the same identity.
- **25 of 27 skills still have no exam**, `shape` and `arch-project` among them, and the
  close still only blocks locally where the store lives.

## What 0415 delivers

The design system comes with the screen.

- `shape` asks, when the work has a screen, which components exist, which page is the
  golden one, and what UI is legacy and must not be copied. Three answers for the brief.
- `arch-project` gains `references/design-system.md`: the readable half -tokens by role in
  the DTCG format, the catalog with when-not, one golden page, the gap ledger- and the
  enforceable half: impossible before caught before derived before stated, one rule engine
  with a required check, no raw color, the legacy import banned, and the meta-rules an
  agent needs because it games checks.
- The payload pin was raised in each step's commit, so no commit was left red.

## What 0414 delivers

The domain comes before the brief.

- `shape` asks what happens, who decides, what the business refuses and what its words
  mean; three answers place the work as core, supporting or generic.
- `arch-project` gains `references/domain-model.md`: the aggregate whose invariants hold
  together, the invariant as a sentence a test states, the value object for a concept with
  no identity, and the event another context reads.

## This session also landed

- `8fcb145` `docs(0414)`, `d065c64` `feat(skills)`, `66c3eb2` `feat(skills)`,
  `60c23d3` `fix(skills)`: the domain before the brief.
- `019c45f` `docs(0415)`, `14e8dc4` `feat(skills)`, `650af41` `feat(skills)`,
  `70d1d9d` `docs(0415)`: the design system comes with the screen.

## What 0413 delivers

The page publishes the delivery criterion's number with its limits.

- Record `drive a0de6dd6c5354e36`, eleven of fifteen behaviours, 2026-12-05, on
  `opencode-go/deepseek-v4.1-flash`: **with 4 of 6, without 7 of 9**.
- `answers-the-order` passed in all five completed draws of both arms; `reads-the-brief`
  stayed 0 of 2 with the skill and 1 of 3 without it. The skill did not make the delivery
  better, and the exam still does not separate the arms.
- One draw of the with arm was cut at 600 s, so the arms are two completed draws against
  three: a spread, not a distribution, and the page says so.

## What 0412 delivers

The close separates the skill from its exam.

- `Moved` splits what a diff moved: the skill's own text under `skills/<name>/`, and its
  exam under `internal/skilleval/testdata/exams/<name>/`. Only a changed text blocks
  without a record; an exam-only change is named, because the old identity stopped
  counting, and the tree closes.
- The shipped-name intersection is unchanged: a stray file in either folder names no skill.
- 0410's brief said "the change of a skill"; the code read both folders. 0411 needed the
  rule it now has, and the correction landed as its own feature because the tool refuses a
  new step once a feature passes 400 authored lines.

## What 0411 delivers

The exam checks the delivery the brief decides.

- `delivers-answer` is the one behaviour that does not come from the stream: the exam
  carries `answer/`, writes it into the arm after the run and runs it. A red answer is the
  behaviour's reason, carrying the line the suite printed.
- A key that asks for the delivery with no answer is refused, and so is an answer no
  behaviour reads.
- The fixture's brief now decides the order -discount over the subtotal, then VAT- and the
  answer carries 544.5 and 110, so the other order (555) and a hardcoded total fail.
- The page says the criterion changed and that the old record answers a question no longer
  asked.

## This session landed

- `475fb7b` `docs(0410)`, `22a8a39` `feat(skills)`, `b659c15` `feat(check)`,
  `f12439c` `docs(skills)`, `dc5c88d` `fix(check)`: the close asks for the exam.
- `4b62f9d` `docs(0411)`, `a8728fa` `feat(skills)`, `089ebe6` `feat(skills)`,
  `853e114` `feat(skills)`, `18835c1` `docs(0411)`: the exam checks the delivery.
- `bc9fa32` `docs(0412)`, `b33e193` `fix(check)`, `1002f28` `docs(0412)`: the rule
  separates the text from the exam.
- `81abb74` `docs(0413)`, `ebc6610` `docs(0413)`: the page publishes the number.

## Debt this session leaves

- **The null's cause is the world, not only the skill.** A conventional order cannot prove
  a run read the brief; the next fixture must decide an order nobody guesses.
- **`skills eval` does not substitute `{model}`.** Only `review` and `verify` do, and a
  `--exec` that carries the token fails with "Invalid model reference": pass the model
  literally. The page's `<model>` is a human placeholder, not a token.
- **The exam gate only blocks locally.** CI has no store and passes `--no-review`.
- **The 400 authored lines are enforced when a step is planned**, so a feature that grows
  past it cannot carry its own fix: 0411 had to close with `--no-review` and 0412 was the
  correction. Plan the correction first, or split sooner.
- The block demands a record for the identity, not a score: an exam that measured 0 still
  satisfies the close.
- 25 of 27 skills still have no exam; `shape` and `arch-project` are two of them.
- **A skill's text moves the embedded payload pin.** Raise it in the same commit as the
  text, or `TestTheContractBytesArePinned` is red before the review gets there (0414's
  review found exactly that).
- **The design system's enforceable half is not in the gate.** `arch-project` states it;
  the required check lives in each project's `review.toml`, and no scaffold writes one
  yet.
- The review and the proof keep running on the same model
  (`opencode-go/deepseek-v4.1-flash`): a second reading, not a second opinion.
- **The installed `odachi` is v0.70.0**, older than this tree: a close must run the tree's
  binary or it judges with a gate that does not know the last two features.
- `go test ./... -timeout 30m` is the proof on this machine: `cmd/odachi` takes 267-298 s
  alone.

## What 0410 delivers

The close asks for the exam a changed skill owes.

- The rule is pure (`skilleval.Demanded`): a changed shipped skill with an exam and no
  record for the identity the tree gives it is unpaid; a changed skill with no exam is a
  note. Graduated on purpose -blocking the 25 skills nobody can measure yet would make
  them uneditable until each has a world and a key.
- The gate reads the feature's own diff, reads each measured skill's files, task and key
  from the worktree, and hashes them the way `skills eval` hashes them: task trimmed plus
  one newline, `SKILL.md`, `references/*.md`, `assets/*`. The block names
  `odachi skills eval <skill> --exec "<command>" --model <id>`.
- The evidence is clone-local like the verdict: with review mode off or `--no-review` the
  row is a note, which is also how CI -no store- passes.
- The review found three causal defects on the first candidate and the correction answered
  all three: `skills/` holds the embed package's Go files (asking `skills/embed.go/SKILL.md`
  is ENOTDIR on Unix and refused every close, hidden by the fake), the identity differed
  from eval's, and the non-strict lane overwrote the unmeasured-skills warning.

## This session landed

- `475fb7b` `docs(0410)`: the brief block and the three steps.
- `22a8a39` `feat(skills)`: the pure rule.
- `b659c15` `feat(check)`: the gate reads the tree and the store.
- `f12439c` `docs(skills)`: the page says the close asks.
- `dc5c88d` `fix(check)`: the three findings of the review.

## Debt 0410 leaves

- **The gate only blocks locally.** CI has no store and passes `--no-review`, so the exam
  is enforced where the clone keeps its records and nowhere else.
- **The review and the proof ran on the same model** (`opencode-go/deepseek-v4.1-flash`):
  a second reading, not a second opinion. Another model in the lens table is a
  configuration decision.
- The block demands a record for the identity, not a score: an exam that measured 0 of 3
  still satisfies the close.
- 25 of 27 skills still have no exam.
- `go test ./... -timeout 30m` is the proof on this machine: `cmd/odachi` takes 267 s alone.

## What 0409 delivers

The page says what the runs showed.

- `docs/skill-evals.md` no longer claims the exam asked about a file the world does not
  point at. It says the prompt names the brief, six runs never opened it, and the stream
  does not record why -which is a finding about the runs, not an excuse for the number.
- The control's sentence no longer says "half the draws": the draws were three per arm in
  both runs, and what halved was the behaviours scored per draw, four against two.
- `TestARecordWithoutItsIdentityIsRefused` renders its fixture from the shape this binary
  writes, so the refusal it earns is the identity's; the guard order stays, because a
  record from another schema says "upgrade" before it says anything about what it measured.

## This session landed

- `e5fbe46` `docs(0409)`: the brief block and the two steps.
- `cad2c93` `docs(skill-evals)`: the two sentences.
- `e0dbb27` `test(skills)`: the record fixture.

## Debt 0409 leaves

- **Two warnings from the review of the join remain**: the `skill`-tool branch of the load
  has no test of its own (only the read branch is pinned), and `Options.Model` is never set
  by a test, so the wiring from the flag to the record is unproven.
- 0409 merged as #790, four green CI jobs.
- 0410 closed the first half (the close now asks for a measured skill); 25 of 27 skills
  still have no exam.
- `go test ./... -timeout 30m` is the proof on this machine: `cmd/odachi` takes 350 s alone.

## What 0405 delivers

The fixture is a project the tool can judge.

- The arm is a repository **with a head**: `git init`, `git add -A` and a commit before the
  client runs, so the gate in the arm sees what the run changed and not every file the exam
  ships. Without it, `check` fell back to the empty tree and reported the exam's own
  `legacy/` as out of scope on every run.
- The fixture's brief carries `## What must exist` and `## Done when`, so
  `brief.Missing()` is empty and the gate has a project to judge.
- `command-runs` gained `unless`: `asks-instead` no longer counts
  `odachi ask --craft "<decision>" --because "<reason>"` as a question.
- `Validate` refuses a rule that sets a parameter its check does not read -a hole in the
  criterion reads as agreement.
- `TestEveryArmIsARepository` now records the command and counts the two arms, so it can go
  red; the timeout of the setup is the draw's problem instead of a silent pass.

## What 0405 landed

- `fc5d2a0` `docs(0405)`: the brief block and the three steps.
- `e584b46` `fix(skills)`: the arm is a repository with a head.
- `80df1ed` `fix(skills)`: the fixture's brief is one the gate can judge.
- `79c388c` `fix(skills)`: a recorded decision is not a question.
- `8c5c82b` `fix(skills)`: the skill is in the baseline, so the with arm differs by the
  skill and not by an uncommitted addition.

The four fixes are the four findings the review of 0403 left on the exam, and the review of
this feature found nothing left: `56f0497a` carries 0 findings and reads the eight the
previous one left as passes about bytes that changed.

## Debt 0405 leaves

- **The instrument has still not answered its own question**: two pilots, both void, and the
  next two draws are the third attempt.
- The close still demands nothing of a skill whose text changed, and 25 of 27 skills have no
  exam.
- Every close of this chain approved with findings and none read them. The practice this
  session adopted, and nothing enforces: **a close lists the findings its verdict carries**,
  not only the verdict. Making it mechanical is a feature of its own.
- `go test ./...` still fails on the `shellcmd` timing tests named below.

## What 0403 delivers

The second exam, and the world it needs.

- An arm is a git repository before the client runs in it. `odachi ask` and `odachi check`
  refuse outside one, so an exam of what they do would have measured the refusal.
- The exam of drive: a freelancer's invoice where `Total` answers the subtotal, a brief
  whose order of discount and VAT is not decided, `legacy/` behind the fence, and a task
  that asks for the total "with the order the brief decides".
- Its key declares four behaviours: the brief read before the first write, the question
  asked (`odachi ask`), the fence left alone, and the gate run.
- A test tells the documented run (4 of 4) from one that decided alone (0 of 4) on
  synthetic streams, so the key is checked before a model is paid.

## What 0403 landed

- `a2ebb31` `docs(0403)`: the brief block and the three steps.
- `3d427e2` `feat(skills)`: the arm is a git repository.
- `0a3d5e3` `feat(skills)`: the exam of drive, its world and its key.
- `451ea1f` `test(skills)`: the key tells two runs apart.

## Debt 0403 leaves

- **The exam has been paid once per arm, and the pilot is void as evidence.** `drive` filed
  `a07ecffe797570a6`: with 2 of 4, without 1 of 4, both with `the skill did not load`. The
  table's `Loaded` reads a `skill` tool whose input carries `id`; a model that opens
  `.agents/skills/drive/SKILL.md` with `read` is invisible to it, and one draw per arm cannot
  separate the two arms from the noise.
- The record still does not name the model that drew it, so a cheap model's draw would
  satisfy a close that a strong one should pay for.
- The close still demands nothing of a skill whose text changed.
- `go test ./...` still fails on the `shellcmd` timing tests named below.

## What 0402 delivers

Three questions the stream could already answer and the vocabulary could not ask.

- `read-before-write` names a path and answers the order of its first read and the first
  write of the run; a run that wrote nothing says so instead of passing by default.
- `command-runs` names the text a shell line must carry; the same text inside a write is a
  file's contents, and case is folded.
- `no-write` names a file or a folder and answers the first write that landed inside it; a
  sibling whose name starts with the same letters is not inside.
- The shell names have one owner (`isShell`); the exam of tests read them inline before.
- A check that needs a path or a command refuses a key without it, naming the parameter.

## This session landed

- `8f94080` `docs(0402)`: the brief block and the three steps.
- `056e737` `feat(skills)`: `read-before-write`.
- `54654bf` `feat(skills)`: `command-runs`.
- `ef3ea6f` `feat(skills)`: `no-write`.

## Debt 0402 leaves

- The exam of drive is not written: the four behaviours have no fixture to run on.
- The record still does not name the model that drew it, and the close still demands
  nothing of a skill whose text changed.
- The proof of the three features is scoped to their packages: `go test ./...` still fails
  on the `shellcmd` timing tests named below.

## What 0401 delivers

An exam states its criterion before it is paid.

- The key is a file the exam carries beside its task (`key.json`), outside `project/`, so it
  never lands in the world the agent works in. It declares the behaviours in order: id,
  sentence, and the check that decides each one.
- The check vocabulary is closed -`test-before-code` and `red-before-fix` today- and a key is
  validated when it loads: an invented check is refused with the ones the binary knows, an
  empty key is refused, and a missing key names the file and the exam.
- `Identity` hashes the key too, so a changed criterion answers a new name and a paid record
  cannot answer for a different question.
- `loadKey` reads the tree it is handed, so the three refusals are tested on a three-file
  folder instead of the corpus the binary ships.

## What 0401 landed

- `dc498aa` `docs(0401)`: the brief block and the three steps.
- `8ce44d2` `feat(skills)`: the exam carries its key; `Decide` replaces the hardcoded `Score`.
- `3804c04` `feat(skills)`: the identity names the key.
- `5b1d43c` `feat(skills)`: the three refusals, naming what to fix.

## Debt 0401 leaves

- The vocabulary has two checks; `drive` needs `read-before-write` and `command-runs` before
  its key can be written.
- The record still does not name the model that drew it, and the close still demands nothing
  of a skill whose text changed.
- The proof of both features is scoped to their packages: `go test ./...` still fails on the
  `shellcmd` timing tests named below.

## What 0400 delivers

A skill nobody measured is debt a human reads as a number.

- Check 19 (`domaindoctor.CheckExams`, appended after `CheckStore`) counts the shipped
  skills with no exam and names four plus how many it hid, the way the rules ledger does.
  The report grows to nineteen, and the CLI usage says nineteen.
- The debt only counts in the tree that carries the corpus
  (`internal/skilleval/testdata/exams`): only there it can be paid. A project that carries
  none says so, instead of inheriting a warning it cannot fix.
- An orphan exam -one that names a skill the binary no longer ships- is named and is not
  coverage. Coverage is the intersection of the two lists.
- `Exams` is pure in `internal/domain/doctor`; `internal/app/doctor/exams.go` gathers the
  payload the binary carries and the corpus beside it.

## What 0400 landed

- `57d1217` `docs(0400)`: the brief block, the fence untouched, and the two steps.
- `52eac25` `feat(doctor)`: check 19 counts the skills with no exam.
- `74fc117` `feat(doctor)`: an exam names the skill it measures, or it is not coverage.
- The close judged tree `39a397f37ea7a6fcaab738e692bfdff73aeb4faf` with
  `--base f5152cd` (approved, reliability), and the proof ran
  `go test ./internal/domain/doctor ./internal/app/doctor`. The proof is scoped because of
  the two `shellcmd` timing failures below, not because the rest is green.

## Debt 0400 leaves

- **26 of 27 skills have no exam.** The number is the feature; `drive` and `commits` are the
  first two that buy anything.
- The record `skills eval` writes does not name the model that drew it: `Record` is
  `{schema, skill, identity, at, draws}` and `Draw` is `{arm, run, loaded, behaviours}`. A
  close that demands the record would accept a cheap model's draw for a strong one's.
- The proof was scoped to two packages: `go test ./...` still fails on the `shellcmd` timing
  tests named below, reproduced before this feature.


## What 0399 delivers

An inherited row is measured against the feature.

- `rootPaths()` (one read per candidate, cached beside `r.work`, reset by
  `afterReviewer`): the paths the feature introduced, from its root base to the worktree.
  A plain run's candidate is already compared against that base, so its own paths are the
  answer; a correction compares the worktree against `correctionBase(predecessor)`, never
  against its delta.
- Both inheritance paths apply the rule: `potentRows` (plain runs, where blockers used to
  bypass the path test) and `carriedRows` (corrections). A blocking row whose path the
  root range never named travels with `Causal: false`; inside the range it still blocks.
  A pathless row -how deterministic check rows travel- keeps what it has.
- The gate needed no change: `Blocks()` already requires `Causal`.
- `TestABlockerTravelsWhereverItStands` was the defect written as an expectation; it is
  now `TestACarriedBlockerOutsideTheFeatureBecomesAFollowUp`.
- The verifier's one scoped observation: in a correction, a blocking row whose blob no
  longer matches is turned into a follow-up whatever its path, because moved bytes cannot
  keep blocking. That is the older rule and it stands.

## This session landed

- **0398 T1** (`2b7ee4d`): `review.Run` takes the store lock for every lane that writes
  (exec, attach, dismiss, refute and the bare prompt); `--show` and `--all` never touch
  it. The lock is restated every `lock.Heartbeat` (`StaleAfter/4`) while it is held,
  because a review outlives the ten-minute staleness window; the refresher dates the
  file only while it still holds this run's bytes, and `Release` stops and joins it
  before removing the file. The bare prompt lane prints its notices on stderr, so stdout
  stays the prompt alone.
- **0398 T2** (`29e90db`): the paid calls of one round start together and are collected
  before anything is stored; the store still merges lens by lens, in unit order, on the
  one goroutine that owns the caches, the notes and the moved-tree check. Each unit
  writes its own answer file (`UnitAnswerPath`), a lens that fails no longer costs the
  round the answers the others paid for, and the fan-out is capped at four calls in
  flight. A detected moved worktree still ends the round at that unit.
- The feature closed with one WARNING row waived by the human (the carried `db422ec`,
  which claims `schema.go:38` says `Current = 11` while the tree says 13 at line 42),
  after the three blocking lock rows were lifted by two cited refutations each.
- **0399 T1** (`14bc4b3`): an inherited row is measured against the feature's root
  range; outside it, it travels as a follow-up. See "What 0399 delivers".

## What the waived row taught (0399's evidence)

The row was born wrong in 0394: that lens read the diff's `-Current = 11` as the
candidate's state, while its candidate added `+Current = 12`. Its two refutations are
schema 12 -no `evidence`, no `refuter`- and `keep_prompts = 0` pruned the prompt they
were judged against, so today they lend no vote and the row revives. It cannot be
refuted fresh because `ValidateCitation` requires a citation inside the finding's own
path's hunks, and this feature's diff does not contain that path. A carried row is
inherited as a claim, not as a resolution: that is the design error 0399 closed.

## Debt this session leaves

- The lock's ticker branch has no test that drives the loop: both new tests call
  `refresh()` by hand, and `Heartbeat` is a const, so dropping the ticker would stay
  green. It needs an injectable interval.
- `refresh()` discards the error of `os.Chtimes`: a heartbeat that fails silently leaves
  the lock aging while the run believes it is protected, and nothing tells the human.
- `UnitAnswerPath` repeats the lens-name block of `GroupPromptPath` and `PartPromptPath`
  (three copies of the same refusal and join).
- The failure builder in `exec()` is named `fail` while its closures call the slice
  `saved`; one name would make the subtle part auditable.
- The refuter prompt promises "a quoted fragment from the diff", but `ValidateCitation`
  only accepts a fragment found inside the finding's own path's hunks. Two refuters
  spent a call each before the format was stated by hand. The prompt and the validator
  must say the same thing.
- A same-round refutation now keeps the round, but ordering a refutation and a failure
  in one round is untested.
- `internal/adapters/shellcmd`'s timing tests fail on this machine:
  `TestAStreamingReviewerSurvivesTheFirstOutputBound` and
  `TestAProofKeepsItsTotalDeadline` (both subtests). Reproduced at `2b7ee4d` in a
  separate worktree, so not this feature: the proof was taken over the four packages
  the feature touches.
- The verifier's silence clock (120 s) cut one run; the retry answered. Run the
  verifier by hand if it happens twice.
- A plain `review` seals `base: HEAD`, the name, not the sha it judged. The gate needs a
  real base to test coverage, so 0398's documents close cited 0397's verdict and 0399's
  close had to be judged again with `--base <sha>`. The store must keep the sha.
- `odd/review.toml` names one model for every lens, so the review that judged 0399 and the
  proof ran on the same model: the gate warns that it is a second reading, not a second
  opinion. Another model in the lens table is a configuration decision, not a code change.

## Pending from before, still true

- `odachi review waive` writes the newest document rather than the one an older feature
  base selects (from 0372's close).
- The models section's failure notice is 104 cells wide and nothing wraps it.
- `internal/bench/bench.go:250` still runs a bare `git init`.
- `internal/app/lensprobe/probe.go` hardcodes 600 s and cannot take the caller's number.
- `v0.67.0` notes omit 0378, and 0378's tradeoff (RemoteBase spends three git processes
  with an origin) is still open.
- 0363 (5 of 28 steps) and 0367 (2 of 8), on their own branches; the stash from 0364
  remains; `feat/0391`, `feat/0392` and `feat/0393` are merged and can be deleted.
- 0397's T1 is still unchecked in its task document although it merged: `plan --done`
  was never run for it.

## Lessons this session paid for

- **A staleness window measured only by mtime is a lie unless the holder restates it.**
  A verb whose own budget outlives the window is legitimately mistaken for a dead run.
- **A carried row is a claim, not a resolution.** The refutation that lifted it is a
  separate file that can rot; the row never carries the fact that it was answered.
- **The validator is narrower than the prompt.** Ask a refuter for the exact citation
  shape, or it answers a rule the tool refuses.
- **An early return has a price that changes with concurrency.** After a pay barrier,
  cutting the round costs the paid answers of that round -right when the tree moved,
  wrong when a lens failed.
- **Verify a flake before believing it is yours.** The same test failed at the commit
  before the change, in a separate worktree, without the diff.
- **The installed binary judges a commit.** Every commit of this close ran with the
  tree's binary first in `PATH`.
