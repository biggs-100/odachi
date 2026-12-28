---
name: drive
description: Trigger: when you work inside an odachi project: which verb goes at each moment, what each block means and how a feature closes. To start from zero, use bootstrap.
---

## When

You are inside an odachi project: there is `brief.md`, `odd/tasks/` and the odachi block in `AGENTS.md`. Before the first action, run `odachi recall` for the bounded memory card (current brief block, state, newest changelog, memory notes and resume facts). `odachi progress --brief` prints only the current feature block, `odachi changelog` one release section, `odachi resume` the next-session facts, and `odachi recall <query>` searches the brief, tasks, changelog and `odd/memory/`. Never read `brief.md`, `CHANGELOG.md` or `docs/next-session.md` whole; older brief blocks are read only through `odachi recall --at <path>:<line>` or when a decision needs them. If the folder is empty, the right skill is `bootstrap`, not this one.

## Rules

- **Craft, not a gate check**: a question is answered, not implemented; an answer is not a proposal, and work starts when the human asks for it or approves one.
- **Craft, not a gate check**: an irreversible action names its exact target and waits for a yes - push, pull request, merge, tag, release, `init`, another folder.
- **A fence rule protects a file the feature must not touch**, never a reason (ADR 0027).
- `brief.md` is the vision and the fence: the human writes it, you do not rewrite it.
- `odd/` is the plan and the rules: `odd/tasks/` plus `fence.toml`, `profile.toml`, `review.toml` and `roles/`, and it travels with the repository.
- `proof/` is the evidence: real command output tied to the tree, written by `check --run`.
- **Memory is queried, never read whole**: use `odachi recall` for the current card and search, `odachi changelog` for one release section and `odachi resume` for next-session; do not open `brief.md`, `CHANGELOG.md` or `docs/next-session.md` whole.
- **`odd/memory/` is durable knowledge**: one topic per file under `decision/`, `lesson/`, `next/` or `history/`; search it with `odachi recall <query>` and add a note only for what outlives the session.
- `.git/odachi/` is the clone's store: verdicts, versions, the lock and the client choice; it never travels, and `store move` adopts an older `.odachi/`.
- **No brief, no build**: `odachi start`, answering; without a terminal, with `--outcome`, `--audience`, `--done`, `--exclude`, `--sensitive`, `--deadline` and `--learn`, or `--brief` when `shape` drafted it.
- `odachi plan "<step>" --req R1 --route inline`: one step per deliverable behavior, and the step says who runs it, `--route delegated --agent <name>` included.
- **Commit what start wrote** -brief, fence, profile and task doc, steps included- before you branch; apart, the next change is judged by the last feature's fence.
- **Mirror the task doc**: after `start`, `plan` adds and `plan --done` closes, save the full doc to its `Mirror:` topic (`odd/<slug>/tasks`: `mem_save`, that `topic_key`, `capture_prompt: false`); on resume, read it back first.
- Work the step. A vision decision is `odachi ask "<question>"` and a wait; a requirement the human changes is `odachi ask --change "<words>" --req R1`, whose steps reopen and `brief.md` does not move.
- **Close in order**: one commit per step, then `odachi plan --done T1` records the tree the step produced (a rebase cannot rewrite it; pass `--commit <sha>` when the worktree is dirty) and stages the task doc.
- With the task doc staged run `odachi check --run "<command>"`; when review mode is on follow with `odachi review --show`, `odachi review --exec "<command>" --model <session model> --timeout <diff-sized seconds>`, `odachi review --ack <token>` and required `odachi verify --exec "<command>"`.
- Before amending a code commit for a review finding, unstage the task doc with `git restore --staged odd/tasks/<feature>.md` so it never enters the amend; `odachi plan --done T1 --commit <sha>` re-records a closed step's tree idempotently.
- Review and verify read an immutable read-only view materialized from Git objects; verify and declared checks use a scratch with read-only linked dependency directories and a receipt beside the candidate, so a missing prerequisite is `unverified` rather than measured on the live tree.
- Only then commit that staged doc as the expected second commit: `docs(NNNN): record T1 done` with `Risk: none - task document only; no behavior changes.` Mode off leaves review and verification optional; `odachi check --no-review` bypasses one run.
- At the end, `odachi summary`, regenerate `docs/next-session.md` with `odachi resume --write` when the session closes, and three lines on what the human decided.
- If the request does not fit in one reading, load `shape` before `start`: it ends in `odachi start --brief`.
- Once the work is understood, load `slices` before splitting: a writer only for real parallelism or a long session, never for size.
- A change that fits one line opens with `odachi start --light "<requirement>"`: one quoted requirement, one step with the same words, no brief, and the fence and voice untouched.
- `odachi start --light` and `odachi plan` take one line of at most 120 characters: summarize longer text; a step past the limit is refused.
- A change whose diff is the whole record writes `Odachi-Change: <line>` in its commit instead: `check` and `review` read it from the merge-base, the proof is named after the line, and no document is written.
- That lane lives on a branch and reads the remote's default branch, or the `--base` the human names; a second step, a vision decision, or anything the fence protects means you left it.

## Specs, test-first and risk

- Requirements quoted **verbatim** and "Done when" observable; if missing, `ask`. Before a step, load `tests` and observe RED; `check --run` only with GREEN.
- A delegated step declares it when it is written (`--route delegated --agent <name>`): the task doc keeps the route, and a chat is not the record.
- Close the commit with `Risk: none - <written reason>` or a named risk from `commits`. On non-passive code,
  missing, unknown or bare `none` is invalid; a named risk requires independent verification when mode is on.
  Review approval never authorizes delivery.

The verbs: `start` interviews · `ask` asks or records a craft decision (`--craft`) · `plan` opens and closes steps · `check` gates and proof · `review` verdict per tree · `verify` the record of an independent verifier · `doctor` health without writing · `level` profile · `summary` state · `undo` undoes the last write · `init`, `skills`, `skill new` and `pack` are installation; `--version` touches nothing.
`docs/releases.md`: a release is a tag for a person's change, never for a test alone.

## Output

The next verb and why: the command that moves the feature, the block it read and the file it changes. When the work is blocked, the question only the human can answer.

## References

- `references/the-gate.md` — what a block means, and when a review applies: `--show`, `--exec`, a blocker and a warning.

## Never

- Write the proof by hand or reuse an old one: the proof is the real output of this tree.
- Say "done" with `check` red, or without running it.
- Change `brief.md` or the fence without the human asking.
- Retry an exit 2, or invent the missing file or flag.
- Add work outside the scope because "it was easy": ask, do not decide.
- Read, run odachi in, or touch another folder or repository: another clone is another project, with its own brief, fence, store and memory. The human asks for that; never decide it.
