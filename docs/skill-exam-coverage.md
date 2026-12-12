# Skill exam coverage

Which shipped skills have an exam, and which of those exams have actually been
measured. Snapshot: 2026-12-11, feature 0476. The map is built by reading the
three sources that answer three different questions; it does not infer one
answer from another.

## Three questions, three counts

**Is the skill shipped?** A skill ships when `skills/<name>/SKILL.md` exists in
the embedded payload (`skills/embed.go` globs `*/SKILL.md`). `SKILLS.md` is the
generated catalogue the gate checks, not the source. Today: 27 skills.

**Does it have an exam?** `odachi doctor` check 19 answers this with directory
names: a skill "has an exam" when `internal/skilleval/testdata/exams/` holds a
folder with its exact name (`corpus.Names()` is a `ReadDir`;
`internal/app/doctor/exams.go`). Loading an exam is stricter — `Load` refuses a
folder without `task.md`, `key.json` and `project/`, and requires `answer/`
unless the key has no `delivers-answer` behaviour (`tests` is the one legal
exception) — but the doctor's count alone would accept a bare folder. Today no
folder is bare. Today: 8 skills have an exam.

**Has it been measured?** `skills eval --exec` pays draws and writes a record
to the clone store at `.git/odachi/evals/<skill>-<identity16>.json`. The
identity hashes the skill files, task, key, world, answer and (for `drive`)
the responder file, so a record pays only while its filename matches the
identity of what is on disk today. A record whose world or key moved stops
matching without being deleted, and the gate treats the skill as unpaid again.
Records live in `.git/odachi/` and never travel: the exam corpus travels with
the repository, the measurement column below is this clone's store.

## The word "journey" names three things

The apparent contradiction — doctor reports 15 skills without an exam, yet the
changelog records exams for `drive`, `bootstrap`, `shape` and others — dissolves
once the three uses of the word are separated:

- The **skilleval exams** (`internal/skilleval/testdata/exams/`) are the scored
  per-skill exams: a world, a key of behaviours, with/without arms, an answer
  the exam writes into the arm. These are what doctor counts, and `drive` is
  counted.
- The **`odachi bench` journeys** (`internal/bench/bench.go`) are Go data:
  name, why, setup and steps with exit-code expectations. They exercise the
  verbs end to end and price a step close. They have no skill, no key, no
  answer and no arms, so they are not skill exams.
- The **`internal/journey` tests** run the built binary with no model at all.

No skill has a scored exam that the doctor fails to count. The class "exam
exists but uncounted" is empty; the 15 below have no exam anywhere.

## The map

| Skill | Exam corpus | Paid record in this clone | State |
| --- | --- | --- | --- |
| acceptance | yes | current `b901e4e2` (0478) | measured |
| arch-project | yes | current `3125e636` | measured |
| arch-tauri | no | none | no exam |
| bootstrap | yes | current `4870ca11` | measured |
| commits | yes | current `4554ebd5` (0478) | measured |
| container-craft | no | none | no exam |
| data | no | none | no exam |
| db-craft | no | none | no exam |
| design | no | none | no exam |
| drive | yes | current `001b31a5`, plus 10 stale | measured |
| go-tests | no | none | no exam |
| measure | no | none | no exam |
| motion-graphics | no | none | no exam |
| office-peru | no | none | no exam |
| pull-request | no | none | no exam |
| role-craft | no | none | no exam |
| security | yes | current `3bcfdd49` (0484) | measured |
| shape | yes | current `4521008a`, plus 1 stale | measured |
| ship | yes | current `26174889` (0484) | measured |
| skill-craft | no | none | no exam |
| skill-improve | no | none | no exam |
| slices | yes | current `4ea26d8e` (0483) | measured |
| tests | yes (no `answer/`; key-exempt) | current `fc5b657e` (0477 pilot) | measured |
| triage | no | none | no exam |
| tui-design | yes | current `bfb8639b` (0483) | measured |
| ui-craft | no | none | no exam |
| writing | yes | current `455b62df` (0478) | measured |

## The real gap list

15 skills have no exam in any source: arch-tauri, container-craft, data,
db-craft, design, go-tests, measure, motion-graphics, office-peru,
pull-request, role-craft, skill-craft, skill-improve, triage and ui-craft.

Closing that gap has two different costs. The 15 need an exam authored first —
task, key, world and answer, with a synthetic run that separates the documented
behaviour from deciding alone. The defined side is closed: `tests` was
re-recorded as the pilot (0477), acceptance, commits and writing were paid
under their current identities on 2026-12-11 (0478), all with
`opencode/muse-ember-1.1-free` — acceptance with 11 of 12 against 10 of 12
(only its answer separated), commits a perfect tie at 12 of 12 in both arms,
and writing with no separation on the three draws that answered while the
other three hit the 600-second timeout and were thrown away. On 2026-12-12
slices and tui-design were authored and paid under their first identities
(0483, same model) — slices with no separation at 9 of 12 in both arms (its
red-before-first-slice behaviour held in no draw), tui-design with no
separation at 9 of 9 in both arms. Security and ship followed on 2026-12-12
(0484, same model), also with no separation — security at 9 of 9 in both
arms (the baseline refused the seeded insecure pattern unaided) and ship at
12 of 12 in both arms (the world's own fresh-install test teaches the method
the exam meant to measure). All 12 defined exams now carry a current
record in this clone; the remaining debt is the authoring of the 15.

One consequence for the queue the handover left: it ordered the exam debt to
start with `drive` and `bootstrap`, the two door skills. Both are already
measured (current records drawn in December 2026, with
`opencode-go/deepseek-v4.1-flash` for `drive` and `opencode/muse-ember-1.1-free`
for `bootstrap`), so the next authoring target is a choice among the 15, not
those two.

## Corrections this map makes

`docs/skill-evals.md` said of `arch-project` and of `bootstrap` that no draw
had been paid. Current-identity records drawn in December 2026 in this clone
say otherwise (`arch-project` with `opencode-go/deepseek-v4.1-flash`,
`bootstrap` with `opencode/muse-ember-1.1-free`); those two sentences are fixed
in the same work unit as this map. The same sentences for `commits`,
`acceptance` and `writing` stand: no record exists for them.

## What this map does not claim

- **Coverage is not quality.** A row says an exam exists and, where marked, was
  paid under its current identity. It says nothing about whether the key still
  asks the right behaviours.
- **The paid column is one clone.** Another clone recounts the same 12 exams
  and finds its own records, or none.
- **The doctor line truncates.** Check 19 names the first four of the 15 in its
  one-line rendering; the full list is the set difference above.
