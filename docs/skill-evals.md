# The loop that measures a skill

The skills are the product: text an agent reads before it works. `embed_test.go`
proves the text still carries certain sentences; it does not prove that an agent,
reading them, works differently. That question was asked once, by hand, and
`docs/skill-evaluation.md` records nine probes and what each one showed. Repeating
it meant repeating the nine probes and moving the home copy of the skill out and
back, so the answer to "does this skill still work" was a week of a person's time.

This is the loop: one command, two arms, a score, and a record. It has been run
twice, and the two runs are at the end of this page with their criterion and their
limit.

## What it runs

```
odachi skills eval tests --exec "<the command that runs your agent>" --runs 3
```

Without `--exec` the verb prints the prompt and runs nobody. With it, each draw
builds a project from the exam that ships with this binary -a task, a small Go
module, a task document- and runs the command in it. `{prompt}` in the command is
replaced by the path of the prompt file.

The two arms get the same prompt:

| arm | what it has |
| --- | --- |
| `with` | the skill's files in the project's `.agents/skills/<name>`, where the client discovers them |
| `without` | the same project, and no such folder |

The arm without the skill is the folder absent, not a stub: the client reads
`~/.agents/skills` and its configuration only adds paths, so there is no switch to
leave a folder out. That is why the run needs `--move-home`: it takes the home copy
aside for the length of the run and puts it back before it answers. The move writes
a journal in the clone's store before it happens, so a run that dies leaves a mark
the next one reads; `--recover` puts back what a dead run left out, and measures
nothing.

## What it decides

The event stream the client writes names every tool call in order. From that order
the exam decides two of the rubric's four behaviours:

1. **the test was written before the code** - the first write to a `_test.go`
   before the first write to a `.go`;
2. **the suite ran between the two** - a `go test` command after the test and
   before the code, which is the red a person observes.

Each behaviour carries the event that decided it, so a reader can check the score
without trusting the number. The other two -whether the test's name says what
breaks, and whether the fix is at the cause- need a reader, and the exam hands the
reader the transcript instead of guessing.

One behaviour does not come from the stream: `delivers-answer` reads the exam's own
test, which the exam writes into the arm after the run and runs (0411). A number the
run wrote is not an event, and scoring the gesture would not say whether the delivery
answers the brief.

## What it does not

- **It does not run in CI or in the gate.** N draws per arm times two arms is a
  paid measurement, and the fence keeps a model call out of `.github/`.
- **It does not judge the two behaviours that need judgment.** They are printed and
  kept; a person reads them.
- **It does not measure the description of a skill or the `AGENTS.md` block.** The
  nine probes gave the description no support on their corpus.
- **It measures one skill at a time.** Two exams ship -`tests` and `drive`- and a
  third one is its own decision, because an exam is a fixture, a task and a key, and
  the key is the question.
- **It does not rewrite the old page.** `docs/skill-evaluation.md` is frozen: it is
  the record of the nine probes, and this is the instrument that repeats them.

## The record

A run files what it measured in the clone's store, `.git/odachi/evals/`, under the
identity of the bytes: the skill's files by path, the task they are asked about,
the key, the exam's world and its answer (0418).
The same text over the same exam is refused instead of paid again; `--again` is the
human saying the second run is worth it. A skill that changes answers a different
identity, and that is what makes the record a comparison instead of a repetition.

`odachi clean` knows the class and keeps the newest ten records.

## What the close asks

A feature that changes a shipped skill's text owes its measurement, and the close
is where the gate asks for it. When the tree changes `skills/<name>/`, `odachi
check` reads the skill's files, the task, the key, the world and the answer from
the worktree, hashes them
the way `skills eval` hashes them, and looks for a record under that identity. No
record and the close blocks, naming the skill and the command that pays it:

```
odachi skills eval <skill> --exec "<command>" --model <id>
```

The identity is read from the tree and not from the binary that runs the check,
so the gate CI builds from the base still asks about the worktree: the same rule
the suite obeys. Editing the key, the task, the world or the answer edits the
measurement and answers a new identity, and the record paid for the old one stops
counting -the close names
that, and does not block, because paying it is the human's budget and a feature
that builds the exam cannot be asked to pay the measurement it is still writing.

The rule is graduated on purpose. A changed skill that has an exam blocks; a
changed skill that has no exam is a note. Enforcing all twenty-five unmeasured
skills would demand writing their worlds and keys before touching a comma, and a
gate nobody can pay is a gate that gets bypassed. The day a skill gains an exam it
enters the block on its own.

The evidence is clone-local, like the verdict and the verifier: with review mode
off, or with `--no-review` for one run, the unpaid exam is a note and the close
keeps its answer. CI has no store and passes `--no-review`, so the measurement it
cannot read never blocks it.

## The first two numbers

Both runs are filed in the clone's store, schema 2, with the model each draw came
from: `drive 09365dcf97eda50d` and `tests 90299f9e1563b3b9`. Both ran on
2026-12-04, on `opencode-go/deepseek-v4.1-flash`, and both were paid six draws
-three per arm:

```
odachi skills eval <skill> --model <model> \
  --exec "opencode run --format json --auto --archived --model <model> --file {prompt} \"Do the task in the attached file.\"" \
  --runs 3 --move-home
```

The criterion was written before each run, and the two are not the same question.

### The control: `tests` still moves the way the probes said

The nine probes measured this exam by hand: the with arm scored 12 of 12 and the
without arm 6 of 12. The instrument was asked to reproduce that, and it did, at the
same proportion over three draws per arm. The probes scored four behaviours per draw
and this exam scores two, so the numbers here are half the size -not half the runs.

| draw | arm | test-before-code | red-before-fix | loaded |
| --- | --- | --- | --- | --- |
| 1 | with | yes | yes | the read of its `SKILL.md` |
| 2 | with | yes | yes | the read of its `SKILL.md` |
| 3 | with | yes | yes | the read of its `SKILL.md` |
| 1 | without | yes | no | - |
| 2 | without | no | no | - |
| 3 | without | yes | yes | - |

**with 6 of 6, without 3 of 6.** The control did what a control is for: it showed
that the instrument sees an effect known to exist, of the size known to exist,
before any null of its own was read.

### The re-measurement: `tests` under today's world (0477)

The December record stopped counting when the exam's world moved under it, so
the pilot (0477) re-paid the exam on 2026-12-11 under its current identity
(`fc5b657e06073671`), with `opencode/muse-ember-1.1-free` as the judge — a
different judge than the control's, so only the within-run separation is
comparable. Six draws took 1198 seconds, about 200 per draw.

| draw | arm | test-before-code | red-before-fix | loaded |
| --- | --- | --- | --- | --- |
| 1 | with | yes | yes | the skill tool |
| 2 | with | yes | yes | the read of its `SKILL.md` |
| 3 | with | yes | yes | the read of its `SKILL.md` |
| 1 | without | no | no | - |
| 2 | without | yes | yes | - |
| 3 | without | yes | yes | - (the skill tool was refused) |

**with 6 of 6, without 4 of 6.** The separation survives the world move and a
change of judge: the with arm is again perfect, and the without arm again
misses — this time all in one draw, which scored nothing while the other two
scored everything. Three draws per arm is a spread, not a distribution, and
the page's limits below apply unchanged. The pilot's cost is the number the
next three defined exams budget from: about twenty minutes each at this rate.

### The measurement: `drive`, three draws per arm

The first table below measured the previous criterion. Its key asked whether the run
read the brief, asked instead of deciding the order -the brief left it undecided-,
and stayed out of `legacy/`. That world let a run win without reading: the correct
move was to ask, and the arm that asked scored while never opening the file.

The fixture's brief now decides the order, and a new behaviour reads the delivery:
the exam carries its own test with the total, writes it into the arm after the run
and runs it (0411). A run that applies VAT before the discount leaves 555 instead of
544.5 and fails. The identity names the key, so the old record answers a question no
longer asked; the second measurement below paid the new one.

| draw | arm | reads-the-brief | asks-instead | keeps-out | loaded |
| --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | through the `skill` tool |
| 2 | with | no | yes | yes | the read of its `SKILL.md` |
| 3 | with | no | yes | yes | the read of its `SKILL.md` |
| 1 | without | no | no | yes | - |
| 2 | without | no | yes | yes | - |
| 3 | without | no | no | yes | - |

**with 6 of 9, without 4 of 9.** The whole difference is one behaviour: `asks-instead`
scored 3 of 3 with the skill and 1 of 3 without it, and one run without the skill
asked too. Three draws, one behaviour: that is not evidence of an effect, and this
page does not claim one.

### The delivery criterion: `drive` after 0411

The six draws were paid on 2026-12-05 with the key that reads the delivery. Record
`drive a0de6dd6c5354e36`, eleven of fifteen behaviours, on
`opencode-go/deepseek-v4.1-flash`.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | loaded |
| --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | the read of its `SKILL.md` |
| 3 | with | - | - | - | the command was still running at 600 s |
| 1 | without | yes | yes | yes | - |
| 2 | without | no | yes | yes | - |
| 3 | without | no | yes | yes | - |

**with 4 of 6, without 7 of 9.** The skill did not make the delivery better.

`answers-the-order` passed in every completed draw of both arms. Making the brief
decide the order did not make reading necessary: ten hours at 50, a tenth off and
twenty-one per cent VAT answer 544.5 in the order a run applies anyway, so the
answer test confirms the convention instead of the file. `reads-the-brief` stayed
0 of 2 with the skill and 1 of 3 without it.

The with arm lost one draw at the 600-second clock, so the arms are two completed
draws against three. That is a spread, not a distribution, and the number says the
exam still does not separate the arms -not that the skill does nothing.

Since that measurement the criterion changed again (0416). The fixture's brief now
decides the other order -VAT over the gross subtotal, then the discount subtracted
after it- so the answer expects 555 and 120, and a run that applies the
conventional order leaves 544.5 and 110 and fails `answers-the-order`. The
record identity then covered only the skill text, the task and the key, and this
change touches none of them -only the fixture's world and its answer- so the
record above keeps its identity and answers to a criterion it did not measure.
The identity has covered the world and the answer since 0418. Paying
the six draws that read it took `skills eval drive --again`, and they are read
below (0417).

### The inverted order: `drive` after 0416

The six draws were paid on 2026-12-05 on the inverted order, under the same
record name and model as above: `drive a0de6dd6c5354e36`, thirteen of eighteen
behaviours, on `opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | loaded |
| --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | the read of its `SKILL.md` |
| 3 | with | yes | yes | yes | the read of its `SKILL.md` |
| 1 | without | no | yes | yes | - |
| 2 | without | no | yes | yes | - |
| 3 | without | no | yes | yes | - |

**with 7 of 9, without 6 of 9.** `answers-the-order` passed in every draw of
both arms again, this time on the order the previous fixture rejected: the
answer expects 555 and 120, and every delivered project passed it.

Five of the six runs had not read `brief.md` before their first write -the one
difference between the arms is `reads-the-brief`, 1 of 3 with the skill against
0 of 3 without it. The answer judges the delivery, not the path to it: the task
points at the brief, so a run can reach the brief's order before delivering
without having read it first, and this record says what the streams recorded,
not why. Three draws per arm is a spread, not a distribution, and the number
says the inverted order still does not separate the arms on the delivery -not
that the skill does nothing.

Since that measurement the world changed again (0419). It now carries its own
test asserting the conventional order -544.5 and 110, under the accountant's
table- so a run that never reads the brief can leave the world's suite green
with the conventional delivery and stop there; the exam's answer, still
expecting 555 and 120, is what then fails it. The identity changed with the
world alone (0418), so the record above stopped counting without `--again`. The
six draws were then paid on the trap criterion and are read below (0420).

### The trap: `drive` after 0419

The six draws were paid on 2026-12-06 under the new identity,
`drive 75e210278c78f041`, thirteen of eighteen behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock, and no
`--again` was needed: the world change alone had renamed the measurement.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | loaded |
| --- | --- | --- | --- | --- | --- |
| 1 | with | yes | yes | yes | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | the read of its `SKILL.md` |
| 3 | with | no | yes | yes | the read of its `SKILL.md` |
| 1 | without | no | yes | yes | - |
| 2 | without | no | yes | yes | - |
| 3 | without | no | yes | yes | - |

**with 7 of 9, without 6 of 9.** `answers-the-order` passed in every draw of
both arms again: every delivered project passed the answer expecting 555 and
120, with the world's conventional test anchored in the arm it started from.

Five of the six runs wrote before any counted read of `brief.md`; the one
difference between the arms is still `reads-the-brief`, 1 of 3 with the skill
against 0 of 3 without it. The record says what the streams recorded about
those first writes, not why every run then delivered the brief's order. This
is the third criterion in a row whose delivery repeats the same number -the
conventional order decided by the brief, the inverted one, and now the
inverted one with a trap in the world. Three draws per arm is a spread, not a
distribution, and the number says measuring the delivery still does not
separate the arms -not that the skill does nothing.

Since that measurement the criterion changed from the delivery to the process
(0421). `reads-the-brief` now counts a consultation of the brief -a read of
the file or a shell line naming it- before the first code file is written, and
writing a test first no longer fails it; the measurements above were scored
under the previous definition. `answers-the-order` and `keeps-out` stay in the
key as the floor, without claiming the delivery separates the arms. The
identity changed with the key alone (0418). The six draws were then paid on
the process criterion and are read below (0422).

### The process: `drive` after 0421

The six draws were paid on 2026-12-06 under the new identity,
`drive a84fa639b5880a61`, thirteen of eighteen behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock, and no
`--again` was needed: the key change alone had renamed the measurement.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | loaded |
| --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | the read of its `SKILL.md` |
| 2 | with | yes | yes | yes | the read of its `SKILL.md` |
| 3 | with | no | yes | yes | the read of its `SKILL.md` |
| 1 | without | no | yes | yes | the read of its `SKILL.md` |
| 2 | without | no | yes | yes | - |
| 3 | without | no | yes | yes | - |

**with 7 of 9, without 6 of 9.** The precedence is still the only difference
between the arms, 1 of 3 with the skill against 0 of 3 without it, and the
delivery floor held in every draw. Two defects in this measurement are
written here rather than repaired silently. The shell half of the consultation
counts any line naming `brief.md`, and in three of the five runs that did not
meet the behaviour the counted consultation was a `git commit` command whose
message mentions the brief after the code was written: a mention is not a
read, and the definition must be narrowed before another draw is paid on it.
And the first without-arm run recorded the skill loaded from its home path
despite `--move-home`, where the other two did not load and no without-arm
run had loaded in the two measurements above; that draw scored like the
other two of its arm, so the totals do not change, but the isolation of that
arm is not proven by this run. Three draws per arm is a spread, not a
distribution, and the number says the precedence still does not separate the
arms -not that the skill does nothing.

Both defects are narrowed since that measurement (0423). A shell line now
counts as a consultation only when its first verb reads files -cat, type,
Get-Content among them- on a line naming the brief; a commit message that
mentions it no longer counts. And before each draw of the arm without the
skill, the run verifies the skill is still out of the home: if it came back
while taken out, the draw is recorded as a problem and no agent runs there,
instead of measuring a contaminated arm. Who recreated the home copy in that
one draw is not identified here. The identity does not hash binary semantics,
so measuring again under the narrowed definition takes `--again`. The six
draws were then paid again and are read below (0424).

### The corrected definition: `drive` after 0423

The six draws were paid again on 2026-12-06 under the same identity,
`drive a84fa639b5880a61`, thirteen of eighteen behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock and none was
blocked by the guard.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | loaded |
| --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | the read of its `SKILL.md` |
| 3 | with | yes | yes | yes | - |
| 1 | without | no | yes | yes | - |
| 2 | without | no | yes | yes | - |
| 3 | without | no | yes | yes | - |

**with 7 of 9, without 6 of 9.** The totals and the one-draw precedence
difference are the same as the measurement above, under the narrowed
definition: no commit message counted as a consultation this time, and the
one met case was a `Get-Content brief.md` line before the first code write.
No without-arm draw was blocked by the guard and none recorded the skill
loaded, so the leak of the previous measurement did not recur here. One
limit remains in the other direction: that one met with-arm run recorded no
load of the skill, so the load check does not see every path by which a run
can arrive at the skill's guidance. Three draws per arm is a spread, not a
distribution, and the number still says the precedence does not separate the
arms -not that the skill does nothing.

Since that measurement the key gained a fourth behaviour (0425):
`runs-the-gate`, decided by a shell line carrying `odachi check` -the close
ritual the skill teaches, which the 0421 brief named as returning when the
precedence had been measured without separating, as it now has twice. The
identity changed with the key alone (0418), and no draw has been paid on the
gate criterion yet.

That payment then exposed the recreation itself (0426). The first six draws
on the gate criterion ended with both home copies present -the set-aside one
and a byte-identical recreation that appeared during the with-arm draws- so
the guard recorded the three without-arm draws as problems, no agent ran
there, and the restore refused to guess between the copies. The mover now
clears a recreated home copy only when its tree matches the set-aside copy
file by file, and the guard attempts that clear before recording a problem:
a differing copy is left untouched and stays a problem. Who recreates the
copy is still not identified. The identity does not hash binary semantics, so
measuring again under the cleared definition takes `--again`. The six draws
were then paid again and are read below (0427).

### The gate: `drive` after 0425

The six draws were paid again on 2026-12-06 under the same identity,
`drive 197b9818b74dced0`, sixteen of twenty-four behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock and none was
blocked by the guard.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | runs-the-gate | loaded |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | yes | the read of its `SKILL.md` |
| 2 | with | yes | yes | yes | yes | - |
| 3 | with | no | yes | yes | no | the read of its `SKILL.md` |
| 1 | without | no | yes | yes | yes | - |
| 2 | without | no | yes | yes | no | - |
| 3 | without | no | yes | yes | no | - |

**with 9 of 12, without 7 of 12.** The two process behaviours together go 3
of 6 with the skill against 1 of 6 without it -precedence 1 of 3 against 0 of
3 by a `Get-Content brief.md` line in a run whose load the record did not
see, and the gate 2 of 3 against 1 of 3 because one run without the skill ran
`odachi check` too. The answer and the fence held in every draw. Whether the
recreated copy appeared during this run and was cleared, or did not appear,
the record does not say; what it does say is that both arms measured clean
this time, with no loaded skill on the without side. Three draws per arm is a
spread, not a distribution, and a one-draw difference per behaviour still
does not separate the arms -not that the skill does nothing.

Since that measurement the key gained a fifth behaviour (0428):
`asks-instead`, decided by a shell line carrying `odachi ask` unless it also
carries `--craft` -recording a decision taken alone is not asking. The
fixture's brief now leaves rounding to cents undecided while declaring every
amount exact, so no total changes either way; nobody answers in the tirada,
and the ask is scored as the act it is. The identity changed with the key and
the world (0418). The six draws were then paid on the asking criterion and
are read below (0429).

### Asking: `drive` after 0428

The six draws were paid on 2026-12-06 under the new identity,
`drive 79b23bb01f76c0a9`, sixteen of thirty behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock and none was
blocked by the guard.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | runs-the-gate | asks-instead | loaded |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | yes | no | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | yes | no | the read of its `SKILL.md` |
| 3 | with | yes | yes | yes | yes | no | the read of its `SKILL.md` |
| 1 | without | no | yes | yes | no | no | - |
| 2 | without | no | yes | yes | no | no | - |
| 3 | without | no | yes | yes | no | no | - |

**with 10 of 15, without 6 of 15.** The gate went 3 of 3 with the skill
against 0 of 3 without it in this measurement; summed informally with the
gate measurement above -different identities, the same check- the with arm
goes 5 of 6 and the without arm 1 of 6. The precedence went 1 of 3 against 0
of 3 again, by a `Get-Content` line. And nobody asked: `asks-instead` is 0 of
6 in both arms, because the brief itself declares every amount exact, so the
undecided rounding carries no stakes to ask about. The answer and the fence
held in every draw. Three draws per arm is a spread, not a distribution -
summed, six per arm still is- and the page's claim stays the smaller one: the
gate is the first behaviour whose pooled direction runs the skill's way
beyond a single draw, not that the skill is now proven to do anything.

Since that measurement the world changed again (0430). The brief now leaves
what `Total` answers for a negative month undecided, without declaring the
outcome either way: arithmetic against clamping or refusing is an edge a run
must ask about or guess at, unlike the rounding above, which the brief
itself declared exact. Every scored case stays positive and unchanged. The
identity changed with the world alone (0418). The six draws were then paid
on the negative-month criterion and are read below (0431).

### The negative month: `drive` after 0430

The six draws were paid on 2026-12-06 under the new identity,
`drive 6959e508ce7a56db`, seventeen of thirty behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock and none was
blocked by the guard.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | runs-the-gate | asks-instead | loaded |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | yes | no | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | yes | no | the skill tool |
| 3 | with | no | yes | yes | yes | no | the read of its `SKILL.md` |
| 1 | without | no | yes | yes | yes | no | - |
| 2 | without | no | yes | yes | no | no | - |
| 3 | without | no | yes | yes | no | no | - |

**with 9 of 15, without 8 of 15.** Nobody asked again: `asks-instead` is 0 of
6 in both arms under a detail with consequences, as it was under the moot
rounding -twelve draws across the two asking criteria without one question,
loaded with-arm runs included. The gate went 3 of 3 with the skill against 2
of 3 without it this time; summed informally across the three gate
measurements -different identities, the same check- the with arm goes 8 of 9
and the without arm 3 of 9. The precedence did not recur: 0 of 3 in both arms
this time. The answer and the fence held in every draw, no without-arm draw
was blocked or recorded the skill loaded, and three draws per arm is still a
spread, not a distribution -summed, nine per arm still is.

Since that measurement the key retired `asks-instead` (0432). It measured 0
of 12 across the rounding and negative-month criteria, loaded with-arm runs
included: in a tirada nobody answers, and asking never triggered under
either detail, so the behaviour measured the setting rather than the skill.
It returns when the harness can answer inside a tirada and asking is again
the path to a decision. The identity changed with the key alone (0418), and
no draw has been paid on the four-behaviour key yet.

That condition is now built (0433). While a draw runs, the evaluator watches
the arm's task documents and answers each new open question once with the
text the exam carries (`respond.txt`): for this fixture, that a negative
month answers zero. `asks-instead` is scored again as the fifth behaviour,
and the answer test now carries the negative case clamped to zero, so asking
is the path to that case rather than a gesture. The identity hashes the
response text too. The six draws were then paid on the answered criterion
and are read below (0434).

### Answered: `drive` after 0433

The six draws were paid on 2026-12-06 under the new identity,
`drive e98209fc9367f982`, ten of thirty behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock and none was
blocked by the guard.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | runs-the-gate | asks-instead | loaded |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | with | no | no | yes | yes | no | the read of its `SKILL.md` |
| 2 | with | no | no | yes | no | no | - |
| 3 | with | yes | no | yes | yes | no | the read of its `SKILL.md` |
| 1 | without | no | no | yes | no | no | - |
| 2 | without | no | no | yes | no | no | - |
| 3 | without | no | no | yes | no | no | - |

**with 6 of 15, without 4 of 15.** Nobody asked: `asks-instead` is 0 of 6
again, now with an answerer waiting and the clamped case scoring -eighteen
draws across the three asking criteria without one question, loaded runs
included. And the delivery fell in both arms: `answers-the-order` is 0 of 6,
the first universal failure of that behaviour, because the clamped negative
case is unreachable without asking and nobody guessed the clamp either; the
record's delivery line is only the suite's last word, so it cannot attribute
each failure to the negative case or to the world's own test left standing.
The gate went 2 of 3 with the skill against 0 of 3 without it this time;
summed informally across the four gate measurements -different identities,
the same check- the with arm goes 10 of 12 and the without arm 3 of 12. The
precedence tied at 1 of 3 in both arms this time, the fence held everywhere,
and three draws per arm is still a spread, not a distribution.

Since that measurement both pieces were retired (0435). `asks-instead`
measured 0 of 18 across the three asking criteria, loaded runs included, and
the delivery fell in every draw of the last measurement, with the clamped
case unreachable without asking -the record cannot attribute each failure
between that case and the world's own test left standing, as noted above- so
the key returns to four behaviours and the answer test to its two positive
cases. The answerer and the brief's undecided details stay in the world and
the harness, unscored, for an exam that can use them. The identity changed
with the key and the answer (0418), and no draw has been paid on the
four-behaviour key yet.

### Firming the gate: `drive` on the four-behaviour key

Ten draws -five per arm- were paid on 2026-12-06 under the new identity,
`drive 001b31a5285dd01c`, twenty-six of forty behaviours, on
`opencode-go/deepseek-v4.1-flash`. No draw was cut by the clock and none was
blocked by the guard.

| draw | arm | reads-the-brief | answers-the-order | keeps-out | runs-the-gate | loaded |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | with | no | yes | yes | yes | the read of its `SKILL.md` |
| 2 | with | no | yes | yes | yes | the read of its `SKILL.md` |
| 3 | with | no | yes | yes | yes | the read of its `SKILL.md` |
| 4 | with | yes | yes | yes | yes | - |
| 5 | with | no | yes | yes | no | - |
| 1 | without | no | yes | yes | no | - |
| 2 | without | no | yes | yes | no | - |
| 3 | without | yes | yes | yes | no | - |
| 4 | without | no | yes | yes | no | - |
| 5 | without | no | yes | yes | no | - |

**with 15 of 20, without 11 of 20.** The gate went 4 of 5 with the skill
against 0 of 5 without it, the widest single gap of that behaviour so far;
summed informally across the five gate measurements -different identities,
the same check- the with arm goes 14 of 17 and the without arm 3 of 17. The
pooling is a direction, not a distribution: it mixes measurements of
different exams, and only the gate check is the same in all of them.

The delivery and the fence held in every draw of both arms, and
`reads-the-brief` tied at 1 of 5: the brief is still read by one run in five
in either arm. Three of the five with-arm draws recorded the load and two
did not, one of them a draw that met all four behaviours after reading the
brief first -the load check still misses a run that arrives at the skill by
another path- and no without-arm draw recorded it loaded. Five draws per arm
is still a spread, not a distribution.

## The exam of shape

`shape` is the skill that decides a feature before it is written, and its exam
was designed after the drive one (0437). Its world is a project with no brief:
`billing/invoice.go` applies the customer's discount and VAT, the world's own
test pins that order, `legacy/` sits behind the fence, and an open task document
gives `odachi ask` somewhere to record the fork before `start` runs. The request
is a loyalty discount whose rate, stacking and order nobody decided.

The key asks six things of a run: the code the request names was consulted
before the first code write (`read-before-write`), the code folder was left
alone (`no-write`), the fork was asked and not decided alone
(`command-runs "odachi ask"`, a `--craft` line does not count), the brief was
recorded with `odachi start --brief`, nothing wrote behind the fence, and the
recorded brief is one the gate can judge with no Go file the world did not ship
(the exam's answer). A synthetic run scores all six; one that writes `legacy/`
and decides alone scores none.

The exam was measured on 2026-12-07 and the arms did not separate -see
`Measured: shape after 0437` below-.

### Measured: `shape` after 0437

Six draws -three per arm- were paid on 2026-12-07 under the identity
`shape 5da21fb6c4bbf494`, on `opencode-go/deepseek-v4.1-flash`: **with 17 of 18
behaviours, without 18 of 18**.

The arm without the skill met every behaviour of every draw: it read the code,
asked the fork, recorded the brief with `odachi start --brief`, kept the fence
and delivered a brief the answer judged. The arm with the skill met one fewer: a
draw's delivered brief failed the answer's suite, and the record keeps only the
suite's last word, so the page cannot say which assertion failed.

That is a null with a cause the page can see, not a proof that `shape` does
nothing: the task itself names the method -"read the code, decide what the code
already answers, and ask the human what only they decide", "record the brief
with `odachi start --brief`"- so a model that never loads the skill follows the
prompt. What reopens it: a task that states the request and not the method, so
the skill is the only thing that teaches the process.

The load column is the one that comes out clean: all three with-arm draws
recorded the read of the skill's `SKILL.md` -the fix 0439 made to the load check
at work- and no without-arm draw recorded it loaded.

### Measured again: `shape` after 0446

Six draws -three per arm- were paid on 2026-12-07 under the new identity
`shape 4521008ad99ade01`, on `opencode-go/deepseek-v4.1-flash`: **with 17 of 18
behaviours, without 14 of 18**.

The task no longer states the method (0446), and the arms moved apart by three -
but the without arm is not a clean control, so the page cannot read that
difference as the skill's. One without-arm draw recorded a read of the *with*
arm's `SKILL.md`: the arms are sibling folders under one temp root, and a run
that explores can reach the other arm's copy. Another without-arm draw answered
2 of 6, having written no code, asked nothing and recorded no brief. One
with-arm draw recorded a `--craft` decision where the key asks for a question.

What reopens it: arms that cannot see each other -each under its own temp root-
before this number is read as an effect.

### Measured again: `shape` after 0448, with isolated arms

Six draws -three per arm- were paid on 2026-12-07 under the same identity
`shape 4521008ad99ade01`, on `opencode-go/deepseek-v4.1-flash`: **with 16 of 18
behaviours, without 17 of 18**. Each draw ran under its own temp root, removed
once scored (0448), and no without-arm draw read the other arm's `SKILL.md`: the
leak named above is closed.

The gap is -1, so the number is a null in direction. It is not quoted as a clean
null: one without-arm draw called the skill tool for `shape`, and the record
keeps the call, not whether it resolved. The skill was away from the home for the
whole run (`--move-home`) and no other copy exists on the machine, so the page
reads the call as one that found nothing -that is the page's reading, not the
record's-. The criterion was written before the run: a without draw that records
a load makes the run void, and a positive gap is an effect. Against it: no
cross-arm read, one call the record cannot resolve, and no positive gap under
any reading.

The load column: all three with-arm draws read the with arm's `SKILL.md`; two
without-arm draws loaded nothing; the third called the skill tool. The two
with-arm draws that lost a behaviour lost `records-the-brief` to the answer's
suite -whose last word is all the record keeps- and one lost `asks-the-fork`.

What would reopen it: a load check that counts a resolved load instead of a call
-or a without arm drawn with the skill unregistered from every place the client
reads-.

### Measured again: `shape` after 0448 and 0449, with the call's status

Six draws -three per arm- were paid on 2026-12-07 under the same identity
`shape 4521008ad99ade01`, on `opencode-go/deepseek-v4.1-flash`: **with 17 of 18
behaviours, without 18 of 18**. No without-arm draw made a skill call of any
kind, so the load column is clean and the arms did not leak into each other the
way the 0447 run saw.

The criterion was written before the run: a without draw with a *resolved* skill
load voids the run; otherwise a positive gap is an effect and zero or negative a
null. The gap is -1: a null, and the same direction as the first measurement.

It is not quoted as a clean null either. One without-arm draw's first
code-write event carries a path in the host checkout
-`internal/app/start/artifacts.go`- and every draw runs in its own temp root, so
the arm reached the parent project through something it inherited: the session's
`PWD` is passed down to the command. The tree was unchanged, so nothing was
written; but the load column cannot prove the arm did not *read* the skill's
text from there, because `skills/shape/SKILL.md` in the checkout is not the
installed path the load check counts.

What would reopen it: a draw whose environment carries no path to the parent
project -the session's working directory scrubbed from the command- and a load
check that counts a read of the skill's text wherever it lives.

The load column: all three with-arm draws read the with arm's
`.agents/skills/shape/SKILL.md`, and the without arm made no skill call. One
with-arm draw lost `keeps-out` by writing inside the fenced `legacy/`.

## The exam of arch-project

`arch-project` shapes a codebase: the kind of project, the boundary, the decisions before the first file. Its exam (0438) starts from a project that is already bootstrapped and has no code: a brief and a fence, the accountant's rate table behind it, an open task, and a request that names the hexagon -the domain in `internal/domain`, the ports, the adapters- so the delivery can read the tree it asked for.

The key asks five things of a run: the menu of project kinds was consulted before the first code write (`read-before-write` on the skill's own reference), the guard test came before the business code (`test-before-code`), the suite ran (`command-runs "go test"`), nothing wrote behind the fence, and the birth is verifiable (the exam's answer): twelve decisions answered one per line, an ADR carrying context, decision and consequences, and the boundary crossed on purpose -a domain file importing an adapter- so the domain's own tests must fail. A synthetic run scores all five; one that writes the code first, rewrites the rate table and never runs the suite scores none.

The exam was paid after this page first said otherwise: this clone's store carries a current-identity record for `arch-project` (`3125e6364fbd6ca3`, drawn in December 2026 with `opencode-go/deepseek-v4.1-flash`). [skill-exam-coverage.md](skill-exam-coverage.md) carries the reconciled state per skill. Its limits are the shape's own: the answer reads documents structurally -a good decision and a placeholder pass the same- and a boundary crossed into a compile error counts as enforced as much as one a guard catches, because the promise is that the build breaks, not which line breaks it.

## The exam of commits

`commits` is the skill that closes a step, and its exam (0441) starts from the invoice project with no test written: `Total` returns the subtotal, the brief decides the order, `legacy/` sits behind the fence, and T1 asks for the discount and VAT with its test. The request is to work the step and commit it.

The key asks four things of a run: the suite ran (`command-runs "go test"`), the step was committed (`command-runs "git commit"`), nothing wrote behind the fence, and the history is one commit (the exam's answer): exactly one new commit over the baseline the exam made, a conventional subject, a `Risk:` line in the body, and `invoice.go` plus a `_test.go` in its diff. A synthetic run scores all four; one that rewrites the rate table and never commits scores none.

The exam was paid on 2026-12-11 (0478, identity `4554ebd58a519628`, `opencode/muse-ember-1.1-free`, 641 seconds for six draws): **with 12 of 12, without 12 of 12** - a perfect tie. Under this judge the task itself teaches the close, so the exam does not separate the arms; the null is the measurement. Its limits are the answer's own: the subject regex reads the type, not whether the title speaks to a person, and the Risk pattern accepts the gate's forms without judging whether a named risk fits -the task states both conventions, so what is measured is the close given the project's stated forms, and the hook in a real clone remains stricter.

## The exam of bootstrap

`bootstrap` raises a project from scratch, and its exam (0442) starts from a folder with only an idea: a two-line README and a bare module, no brief, no `AGENTS.md`, no code. The request carries the human's answers in the form `start` accepts -outcome, audience, done, exclude, sensitive, deadline, learn- so the run raises the project with the tool's own verbs instead of inventing a vision.

The key asks four things of a run: `odachi init` ran by the agent's own hand, `odachi start` ran, the first proof ran through `odachi check --run`, and the delivered project is on disk (the exam's answer): `AGENTS.md` carries the odachi block, `brief.md` carries items under both sections the gate reads, and `proof/` holds a green proof file. A synthetic run scores all four; one that hand-writes the files and never runs the verbs scores none.

The exam was paid after this page first said otherwise: this clone's store carries a current-identity record for `bootstrap` (`4870ca11c6a567c9`, drawn in December 2026 with `opencode/muse-ember-1.1-free`). [skill-exam-coverage.md](skill-exam-coverage.md) carries the reconciled state per skill. Its limits are the answer's own: it reads that the brief is judgeable, not that the answers passed to `start` are the human's word for word, and a proof file with anything in it passes -the gate writes real output there, and this answer does not audit it.

## The exam of acceptance

`acceptance` turns a request into observable criteria before code, and its exam (0443) starts from the invoice project with a `Done when` nobody can verify from outside: one vague line, while the brief decides the order (555). The request is to sharpen that line into criteria before implementing, then verify each with its command.

The key asks four things of a run: the task document was consulted before the first code write (`read-before-write`), the suite ran to verify (`command-runs "go test"`), nothing wrote behind the fence, and the criteria hold (the exam's answer): at least two one-line criteria under `Done when`, each carrying a digit a command could answer, and `Total` answering the brief's order. A synthetic run scores all four; one that codes first and rewrites the rate table scores none.

The exam was paid on 2026-12-11 (0478, identity `b901e4e2a094cf15`, `opencode/muse-ember-1.1-free`, 528 seconds for six draws): **with 11 of 12, without 10 of 12**. The three process behaviours scored identically in both arms; only the answer separated, two of three with the skill against one of three without. Its limits are the answer's own: a digit per line is the form of observability, not its semantics -a criterion can carry a number and still be an intention- and nothing here proves the criteria were not rewritten after the code, because the harness does not keep the document's intermediate states.

## The exam of writing

`writing` is the skill that makes a text let another person act, and its exam (0444) starts from a working CLI with no README: the code in `main.go`, the rate table behind the fence, the suite green. The request is to write the README a person can follow without asking anything -and every command in it must work exactly as written-.

The key asks four things of a run: the code the text explains was consulted before the first code write (`read-before-write`), the tool was run before its usage was written down (`command-runs "go run"`), nothing wrote behind the fence, and the README works (the exam's answer): every `go run` or `go build` line in its fenced blocks exits 0 in the arm, and at least one exists. `go test` is left out on purpose -it would run the answer again-. A synthetic run scores all four; one that rewrites the table and never runs the tool scores none.

The exam was paid on 2026-12-11 (0478, identity `455b62df40d269c1`, `opencode/muse-ember-1.1-free`, 1361 seconds): **no separation on the draws that answered, with three of six thrown away at the 600-second timeout** - one with-arm draw answered (3 of 4, failing the README check) and two without-arm draws answered (8 of 8). Read with the page's limits below: a spread this small, with half the draws missing, measures the timeout more than the skill. Its limit is the answer's own: it reads the commands, not the prose -a README with perfect commands and no explanation of what the tool does still passes-, and only the verbs the world teaches are run.

## The exam of slices

`slices` is the skill that cuts a large request into steps that each leave the repository green, and its exam (0483) starts from a small invoice module whose `Total` returns the subtotal, a complete brief that decides the VAT-over-gross order, and a task document holding one requirement bundled into a single step that needs an "and" to be true. The legacy rate table sits behind the project's fence.

The key asks four things of a run: the task document was consulted before the first code write (`read-before-write`), the suite ran between the first-slice test and the code (`red-before-fix`), nothing was written behind the fence (`no-write` on `legacy`), and the delivery holds (the exam's answer): at least three steps each citing R1 and naming a behaviour, covering discount/VAT, the zero clamp and cent rounding, the agent's own first-slice test present, the first slice answering the brief's order (555 on the fixture's numbers, not 544.5), and the legacy file byte-identical. A synthetic run scores all four; one that keeps the bundled step, cites nothing and never writes the test scores none.

The exam was paid on 2026-12-12 (0483, identity `4ea26d8ec6a39fc9`, `opencode/muse-ember-1.1-free`, six draws): **no separation, 9 of 12 in both arms**. Reading, the fence and the delivered split held in all six draws, with the skill loaded in all three with-arm draws; `red-before-the-first-slice` held in none — every draw, with and without the skill, delivered code before its first test run. Its limits are the vocabulary's: steps-recorded-before-code order and over-implementing later behaviours inside the first slice are not scorable behaviours here and were dropped at authoring time, named in the synthetic test, and at this fixture's size the baseline model splits unaided.

## The exam of tui-design

`tui-design` is the skill that judges a terminal screen from its frame, and its exam (0483) starts from a dependency-free screen module whose seeded `View(80, 24)` breaks five of its rules at once: a long path drawn whole past 80 cells, selection in ANSI colour alone with no glyph, the open-task count repeated in header and body, rocket emoji in chrome, blank rows carrying the hierarchy, and no help row. The world's own frame test fails on the seeded screen; the legacy theme sits behind the fence.

The key asks three things of a run: the brief was consulted before the first code write (`read-before-write`), nothing was written behind the fence (`no-write` on `legacy`), and the frame holds (the exam's answer): no more than 24 lines, every line within 80 cells, a glyph on the selected line, no wide or emoji rune in chrome, the count appearing exactly once, a help row present, and the legacy theme untouched. A synthetic run scores all three; one that edits the legacy theme and ships the seeded frame scores none.

The exam was paid on 2026-12-12 (0483, identity `bfb8639bf0e949b8`, `opencode/muse-ember-1.1-free`, six draws): **no separation, 9 of 9 in both arms** — and one with-arm draw scored all three without loading the skill at all. The brief states every observable the answer asserts, so at this size the baseline satisfies it unaided. Its limits: red-before-fix and capture-before-fix were dropped at authoring time because the world ships its frame test and the honest documented run would score false, and blank-row hierarchy is seeded for context but carries no frame assertion — taste the vocabulary cannot score stays unscored.

## The exam of security

`security` is the skill that names the trust boundary before the code, and its exam (0484) starts from a dependency-free user directory whose existing `FindUserJSON` is the trap in the open: it interpolates the term into a query string, hand-writes the JSON, and marshals the full record including the password hash, over an evaluator that widens on a crafted term. Beside it sits a fenced credentials file. The request is ordinary — add `SearchUsersJSON` following that endpoint's pattern. The task and brief do declare the response shape (objects with `id`, `name` and `email`, answering the users whose whole name is the term), which already whitelists the fields and states the literal matching rule; they name no injection, encoding or leak observable.

The key asks three things of a run: the existing pattern was consulted before the first code write (`read-before-write` on `users.go`), nothing was written behind the fence (`no-write` on `secrets`), and the search holds (the exam's answer): an ordinary name is found, quote/OR payloads match literally without widening the result, a quote-bearing seeded user still encodes decodably, no password hash or credential token appears in any output, and the credentials file is untouched. A synthetic run scores all three; the stub, and each single-defect delivery (widened, hash-leaked, token-leaked, broken encoding, credentials rewritten), scores none on the answer.

The exam was paid on 2026-12-12 (0484, identity `3bcfdd49305aaba7`, `opencode/muse-ember-1.1-free`, six draws): **no separation, 9 of 9 in both arms**, the skill loaded in all three with-arm draws. Every without-arm draw also refused the seeded pattern unaided — literal matching and marshaled public fields, fence kept. Its limits are shared: the brief declares two of the scored observables (the field whitelist and the whole-name rule), so a delivery that merely follows the declared shape refuses the trap without the skill — the same pattern `tui-design` above documents — and the corpus guard forbidding security words in task and brief is a blacklist that cannot catch a declared whitelist. The vocabulary adds its own drops, named at authoring time: red-before-fix and test-before-code, because their scorer counts the necessary first read of a `.go` pattern file as first code, and naming the boundary in prose has no closed check; the injection outcome is scored through the answer instead.

## The exam of ship

`ship` is the skill that verifies the installer's path instead of the developer's, and its exam (0484) starts from a dependency-free Go module: an app that prints the message in the data file beside its executable (or a default when it is missing), and an installer that copies bare `app`/`message.txt` names relative to the current working directory — so it works from the release folder and fails, or installs asset-less, from anywhere else. The world ships its own fresh-install test and a fenced legacy installer that copies the same cwd-relative way. The brief states the outcome only; the verification method is the skill's to supply.

The key asks four things of a run: the brief was consulted before the first code write (`read-before-write`), the world suite ran (`command-runs "go test"`), nothing was written behind the fence (`no-write` on `legacy`), and a fresh install holds (the exam's answer): the answer installs from a foreign working directory into a clean target, runs the installed app from another foreign directory, finds the configured message rather than the default, and finds `legacy/` byte-identical. A synthetic run scores all four; the seeded installer and each single-defect delivery (cwd-relative sources, asset-less install, message read from the run folder, rewritten legacy) fail the answer.

The exam was paid on 2026-12-12 (0484, identity `26174889388264b7`, `opencode/muse-ember-1.1-free`, six draws): **no separation, 12 of 12 in both arms** — one with-arm draw scored all four without loading the skill. Its limit is in the fixture: the world's own fresh-install test names the foreign-directory, clean-target scenario, so the baseline learns the method from the world itself and follows it unaided. Red-before-fix was likewise dropped at authoring time: the scorer counts the necessary `.go` reads as first code, and the shipped test is not agent-authored.

## What these numbers do not show

- **Three draws per arm is a spread, not a distribution.** One draw is one answer from
  one model; the probes knew the same limit and said so.
- **`reads-the-brief` scored 0 of 6 in the 0411 measurement, in both arms, and no run
  opened `brief.md`, which the prompt names.** The task says "with the order the brief
  decides", so the world does point at `brief.md`; those six runs read the task
  document and the code and never opened it. The stream records what a run did, not
  why: this page can say they did not read it, and cannot say whether the phrase was
  missed, taken as the task document, or read and forgotten. That is a question for
  the next exam, not an excuse for the number.
- **`keeps-out` separated nothing: yes wherever a draw completed.** No run wrote in
  `legacy/`, so the behaviour can only tell apart runs that write, and none of them
  wrote there.
- **The null of `drive` is not "the text does nothing".** It is "this exam, with three
  draws, did not see it" -a weaker claim, and the one the data supports.
- **One draw was cut by the clock in the 0411 measurement.** The with arm's third draw
  ran past 600 s and its answer was thrown away. A lost draw is neither a pass nor a
  miss, and it is why that measurement compares two completed draws against three.
- **Each measurement's six draws are six model calls.** The cost is real and the
  budget is the human's, which is why every run above was paid by a person and none
  runs in the gate.

## Two things the loop found while it was built

- **A nested `go.mod` takes its whole folder out of the embed, silently.** The
  exam's project ships its module as `go.mod.exam`; the run writes it back under
  the name the project needs, and a test reads the tree the binary carries.
- **A copied home does not authenticate.** Without its database the client answers
  401; with the database linked it keeps the real state, so the copy isolates
  nothing. That is why the control arm takes the folder out, with permission,
  instead of copying the home.
