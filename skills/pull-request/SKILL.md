---
name: pull-request
description: Trigger: when a change goes to a PR or the diff passes 400 lines. Split the delivery into reviewable work units and pick one chain strategy.
---

## When

When the change is ready for review, when a PR passes 400 changed lines, when
several PRs have to be stacked, or when the reviewer cannot understand the diff
in one sitting.

## Rules

- A PR is **one work unit**: a behavior, a fix or a migration that can be
  reverted alone. If the title needs "and", they are two PRs.
- A branch is named for what it delivers, lowercase and dashes: `feat/`, `fix/`, `docs/`,
  `chore/` and `refactor/`, plus the project's own lanes (`plan/`, `release/`). The prefix and the slug read as the PR title will.
- Budget: **400 changed lines** (additions + deletions). If you pass it, split
  before opening; do not ask for an exception without saying why.
- Measure it, do not guess: `gh pr view <PR> --json additions,deletions,changedFiles`.
- Ownership: this skill is the sole owner of the PR cut in the shipped payload; `branch-pr`,
  `chained-pr` and `work-unit-commits` are home copies only, not shipped or promised.
- Pick **one** strategy and do not mix them: stacked to main if each slice can
  land alone; feature branch chain with a tracker PR if the feature has to
  integrate before main.
- Every PR says what problem it solves, how it is tested, what was left out and
  which PR it depends on. The first one in a chain depends on nobody.
- Every PR names what it adds and what it reuses: the new files, the dependencies
  and the abstractions, each with its reason, and the existing code it extends. A
  reviewer asks what to delete, what was reused and which requirement each line
  serves.
- Tests and docs travel in the PR of the behavior they verify; there is no later
  "tests" or "docs" PR.
- Required checks are read from the repo, not guessed: if you do not know whether
  a check is required, the PR is not ready.
- If the repo uses issues, reference the approved issue with
  `Closes/Fixes/Resolves #N`; otherwise use `Refs #N`. Do not invent an approval.
- A create command is not done at the URL. Read the result back with
  `gh pr view <url> --json title,body,baseRefName,headRefName` and compare it with
  the file you posted: an empty body, a wrong base or a title that lost its point
  is a publish failure, fixed before you ask for review.
- `commits` decides the message; this skill decides the cut. The PR reads in order.
- Close with `odachi check --run "<command>"` green and the saved output: the PR
  does not replace the tree's proof.

## A chain says where it stands

A child PR names the chain: the tracker PR, its position, the base and what it
depends on, the next PR and what it leaves out. A feature-branch chain opens its
tracker as a draft and merges it last. The body carries a small diagram with `📍`
on this PR. A diff that shows another PR's work is a branching bug: retarget or
rebase until only this unit shows.

## Output

The cut: the work units and the one strategy that carries them, each with what it solves, how it is tested, what it leaves out and which PR it depends on. A diff over 400 changed lines returns the split, not an exception.

## Never

- Open an 800-line PR "so the work is not split".
- Mix stacked and feature branch chain in the same delivery.
- A PR that does not say what was left out.
- Ask for review without the required checks green.
- Rewrite a protected branch or force-push to main.
- Invent an issue or an approval to satisfy issue-first.
