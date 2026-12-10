# 0024 - main only takes a gate that passed

Status: accepted · Date: 2026-10 · Session: after v0.11.9

## Context

The gate ran in CI, but it was advice. A change could push to `main` directly
and never meet the fence, the suite or the proof, and a red pull request could be
merged by the person who opened it. Feature 0024 in `odd/tasks` gave the gate a
pull request trigger; nothing required the result.

The repository has one maintainer. That single fact rules out the obvious
configuration: GitHub does not let you approve your own pull request, so
"require one approval" would deadlock every change.

## Decision

- **A ruleset on the default branch.** Pull request required, the four check runs
  required (`gate (ubuntu-latest)`, `gate (macos-latest)`,
  `gate (windows-latest)`, `checks (linux)`), no force push, no deletion.
- **Zero approving reviews.** A solo maintainer cannot approve their own pull
  request; requiring one would block the only person who can merge. The gate, not
  a second person, is what protects `main` for now.
- **The policy is a file, not a click.** `.github/main-ruleset.json` holds the
  rules; `scripts/protect-main.ps1` applies it by name, so a second run updates
  the same ruleset instead of adding another. A settings change that is not in
  the repository is a settings change nobody can review.
- **The check names are the job names.** Renaming a job in `gate.yml` without
  renaming it in the ruleset leaves a required check that never reports, and
  every pull request stays blocked. Both files say so.
- **No bypass list.** An admin bypass would turn the protection back into advice.

## Alternatives rejected

- **Legacy branch protection.** The same rules through an older API, with no
  single document to review and no dry name for the policy.
- **One approving review.** Deadlocks a solo repository; it becomes real the day
  a second maintainer or a review app exists.
- **Require branches to be up to date (`strict`).** More rebases for one writer,
  and it does not close the hole below.
- **A GitHub App that approves.** The right answer for enforced review without a
  human; out of scope until there is a published app to point at.

## What still does not hold

The workflow file travels with the pull request: GitHub runs the version from the
head, so a change can weaken the jobs that judge it. `.github/CODEOWNERS` asks
for an owner review of `.github/` and `.odachi/`, but with zero required
approvals that request is not enforced. Closing it needs one of: a second
reviewer, a review app, or a ruleset with a bypass list used deliberately by the
owner. Until then, the protection is against mistakes and haste, not against the
owner or a hostile contributor with push access.

## Consequences

- Every change lands through a pull request, including the ones that change the
  workflow: the feature branch is the candidate, and the gate runs on it.
- A red job on one OS blocks the merge. That is the point: the three-OS promise
  is now a condition, not a report.
- A direct push to `main` is rejected by the remote; the local `main` has to be
  synced after a merge instead of being pushed.
- GitHub's default extra approval for changes from people without write access is
  turned off. Without that, an outside contribution could never merge in a
  one-person repository; the gate, not an approval, is the requirement.
- Renaming a job in `gate.yml` breaks every pull request until
  `.github/main-ruleset.json` follows. The script prints the required checks
  after applying them, so the drift is one run away from being seen.
- The owner can still edit the ruleset. The protection is a habit with a
  receipt, and the receipt is the JSON file.

## Amendment - the macOS gate runs on an Intel image (0192, 2026-11-04)

GitHub's hosted macOS arm64 pool could not acquire a runner: `gate (macos-latest)`
was never assigned and was cancelled after 15 minutes on every attempt, so the
required check never reported and every pull request stayed blocked. A check that
never starts is not a gate. The macOS job now runs on `macos-15-intel`, a standard
x64 image, and the required check is `gate (macos-15-intel)`. The workflow and
`.github/main-ruleset.json` were renamed together, which is the rule this decision
already carried; the four checks and the pull request requirement did not change.

## Amendment - the macOS gate returns to macos-latest (0347, 2026-11-22)

The human decided that CI uses `macos-latest` again. This supersedes the 0192 amendment
above; the rest of ADR 0024 stands, including the rule that the workflow job name and the
required check in `.github/main-ruleset.json` are renamed together.

The 0192 reason was not a preference for x64: GitHub's arm64 pool did not assign a runner,
so the required check never reported and every pull request stayed blocked. A gate that
never starts is not a gate, and the same test applies to this reversal. The macOS job and
the required check move to `macos-latest` only after a pull request shows the job being
assigned and passing; the ruleset is reapplied after that proof, not before. If no runner
is assigned, this amendment is void, 0192 stands, and the change is reverted without
touching main.

## Amendment - the macOS gate becomes advisory (0456, 2026-12-08)

The 0192 failure recurred. In the forty gate runs before this amendment the
macOS job passed 36 times in under four minutes; the four cancellations - two
on main on 2026-12-07, one on 0455's base branch, and the repeated attempts on
pull requests 841 and 842 - carry one annotation: the job was not acquired by
a hosted runner after multiple attempts, cancelled at fifteen minutes with no
runner assigned and no step executed, while the same suite passed on the other
three jobs every time. The same signature was reported across GitHub from
November 2026: the hosted macOS arm64 pool was short, and no workflow setting
acquires a runner the pool does not have. A required check that never starts
blocked two merges for hours without a single test executing - the 0192
reason, returned on the image 0347 chose.

The human decided macOS becomes advisory. `gate (macos-latest)` keeps running
on every pull request and push and keeps reporting: a real macOS failure stays
visible on the pull request and, after the merge, on main's own run, where it
is a defect to fix rather than a queue to wait in. It leaves
`required_status_checks` in `.github/main-ruleset.json`, so a merge waits for
ubuntu, windows and the linux checks. The rest of this decision stands: main
only takes a gate that passed, and three of its four jobs still prove that
before the merge. The workflow file does not change - the job name and the
matrix stay, so nothing that reports today stops reporting, and the rename
rule above has nothing to rename. The ruleset is reapplied from
`.github/main-ruleset.json` after this amendment merges, and the receipt is
the applied ruleset read back showing three required checks.

## Amendment - the macOS gate runs on the Intel image again (0470, 2026-12-10)

The 0192 failure recurred on the image 0347 chose, returned to by 0456 as
advisory. In pull request 857 (2026-12-10) the `gate (macos-latest)` job was
cancelled three times at exactly fifteen minutes with no runner assigned and
no step executed, while ubuntu, windows and the linux checks passed on the
same tree every time. `macos-latest` has resolved to the macos-26 ARM64 image
since June 2026. The shortage is intermittent, not permanent: the 0456
measurement above recorded 36 passes in under four minutes out of forty runs
to 2026-12-08, and PR 856's macOS job passed in two minutes that same morning.
What changed by 2026-12-10 is the window: three consecutive fifteen-minute
cancellations, none reaching a step, the same signature reported across
GitHub through November 2026. The human decided the macOS job moves to the
Intel image, where 0192 already proved acquisition.

The macOS job now runs on `macos-15-intel`, the standard x64 image 0192
proved acquires a runner. Advisory status does not change: `gate
(macos-15-intel)` keeps running and reporting on every pull request and
push, and stays out of `required_status_checks`, so a capacity cancel blocks
nothing a required check already approved. The job name and the matrix move
together in this change, per the rename rule above; nothing that reports
today stops reporting, under its new name. This amendment is void if the
amended job is not shown assigned and passing on the pull request that
carries it, as 0347 required; the change is then reverted without touching
main.

## Sources

- Feature 0026 and ADR 0023: the single workflow, the base ref and the four jobs.
- GitHub rulesets API (`POST/PUT /repos/{owner}/{repo}/rulesets`), and the check
  run names the API reports for a merged commit.
