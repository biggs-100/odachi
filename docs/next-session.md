# Next session

Handover written on 2026-12-08. `main` carries 0448 to 0459 (PRs #841 to #846 and the 0456
policy in #843) and nothing is in flight.

total: 456 features · 1095 steps done of 1125 · 0 open questions

## The decision that waits

1. **Choose the next feature.** Candidates, in the order this session left them:
   - split the head of the size baseline, `internal/app/review/review.go` (5193 lines, pinned):
     one feature per file, as the TUI split in 0454;
   - the multi-agent registry from the comparison that opened this session, only when a real
     demand appears - until then it is speculation;
   - the `shape` exam's arm isolation from the previous handover, before its next measurement.
2. **Asking** is still unmeasured as useful: 0 of 18 in autonomous tiradas. It returns only when a
   tirada design makes asking necessary -a blocking detail plus the answerer 0433 built-.
3. **19 of 27 skills have no exam** (doctor check 19 says the same today): `drive`, `tests`,
   `shape`, `arch-project`, `commits`, `bootstrap`, `acceptance` and `writing` do.

## What this session delivers (0454 to 0459)

- **0454:** `cmd/odachi` split into `internal/cli` and `internal/cli/tui`; `main.go` went from
  2366 lines to entrypoint and dispatch. An archtest pins every Go file's line count (cap 800,
  baseline for the debt), so growth needs a deliberate commit.
- **0455:** prose stopped counting what the tree answers: numberless README, usage and doctor
  comments, a skill table that enumerates the payload, and an archtest measuring both counts.
- **0456 (policy):** `gate (macos-latest)` left the ruleset's required checks; it still runs and
  reports on every PR and push. ADR 0024 gained its third amendment, and the ruleset was
  reapplied and read back (three required checks).
- **0457:** journeys in `go test ./...`: a test-only harness runs the built binary through
  adoption, a full close through its own hook, and the three first refusals, in throwaway git
  repositories with a controlled HOME.
- **0458:** the review verdict and refutation published as `contracts/review/v13`, with fixtures
  the real strict parsers must accept or refuse and the versioning policy in writing.
- **0459:** the verification record published as `contracts/verify/v2` under its own counter
  (schema 1 unmanaged, 2 with the runtime receipt), validated in full by its fixtures.

0448 to 0453 landed before this session's work began (merged early on 2026-12-08 UTC).

## What was measured, and what it said

- **odachi vs gentle-ai**, the comparison that opened the session: odachi is better built inside
  (archtest-enforced hexagonal boundary, a gate a candidate cannot loosen, base-ref CI trust,
  60 ADRs), gentle-ai better connected outside (18 agent adapters, contracts, a bench corpus).
  The gaps taken from it, in order, were the size ratchet, the docs counts, the journeys and
  the contract; the multi-agent registry was left for real demand.
- **macOS CI:** in the 40 gate runs sampled, the macOS job passed 36 times in 1.5-3.7 minutes
  and was cancelled 4 times - every cancellation with GitHub's "not acquired by a hosted
  runner" annotation at fifteen minutes, no runner, no steps (the same signature was reported
  across GitHub from November 2026). PRs #841 and #842 each needed repeated reruns; #843 to
  #846 passed macOS on the first attempt. No test ever failed on macOS in the sample.
- **Gate time:** Windows, the slowest required gate, ran 9m55s on #842 against the proof
  timeout of 900s, then 5m41s on #844 with the journeys inside - the margin holds, and the
  dial if it ever crosses is `--timeout`, not trimming journeys.

## Debt this session leaves

- About 30 files over the 800-line cap stay pinned in `internal/archtest/size.baseline`
  (`review.go` 5193, `check.go` 4033, `doctor.go` 1791 at the head): frozen against growth,
  split one feature at a time when their turn comes.
- macOS is advisory now: a real macOS failure no longer blocks a merge. It stays visible on
  the pull request and on main's push run, where fixing it is the next change's job.
- The installed `odachi` on PATH (0.70.0) is older than the tree and cannot read today's
  `review.toml`. This session built the tree's binary into a temp folder and put it first on
  PATH for every gate and hook run; a fresh session must rebuild it until an install newer
  than 0.70.0 lands.
- A review can still be the same model that produced the proof: the gate warns once
  ("a second reading, not a second opinion") when the lens model in `odd/review.toml` matches
  the session's. Naming a second model buys independence; today it is one model in four
  costumes (doctor check 17).

## Lessons this session paid for

- PowerShell compares strings case-insensitively: `-ne` called a casing rename "no change"
  and skipped the write, three times. `-cne` is the comparison renames need.
- Git's hook shell does not apply PATHEXT: over a commit-msg hook the binary must be
  extensionless on PATH, or git finds another odachi - or none - and the gate judges with
  the wrong rules.
- A temp path can already be a directory: `$TEMP\opencode\odachi` was one, and three copies
  of the binary landed inside it while the PATH kept resolving the old install.
- A console painting `�` proves nothing about bytes: verify codepoints before calling a
  file double-encoded.
- A rename that renames a flag's string breaks the user's command, not the identifier:
  `"outcome"` became `"Outcome"` by word-boundary sweep, and doctor's tests caught what the
  compiler could not.
- A required CI check that never starts is infrastructure, not a red tree: retry the job,
  and when the pool is the cause, change the policy - not the tests.
