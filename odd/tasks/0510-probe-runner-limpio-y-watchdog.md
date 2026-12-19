# probe-runner-limpio-y-watchdog
Base: 9f499b55f1a9dcf78ea5017d714fa56204461309
Mirror: odd/probe-runner-limpio-y-watchdog/tasks

## Requirements (verbatim, from the user)
R1 · "`odachi verify` and declared review checks run probes through one shared probe runner that builds a clean environment from an allowlist (scratch `HOME`/`TMPDIR`, `PATH`, toolchain and Windows system roots, plus explicitly passed environment names) instead of inheriting the parent process environment, so credentials and unrelated variables never reach a probe"

## Done when
- a probe that reads a non-allowlisted parent environment variable sees it absent; a toolchain path or explicitly passed variable named by the runner resolves; the parent process environment is unchanged after the run
- a synthetic command that sleeps or spins forever with no output makes no progress past the configured stall window, is killed with all descendants, returns the stall/unverified result naming its exact command, and a command that recovers on the bounded second attempt is measured without looping
- the probe receipt names the command, exit code, cause, clean-environment flag, linked roots and missing prerequisites; verify notes cite it, and missing prerequisites produce `unverified` with the command
- the probe runs only in the frozen scratch, the live worktree is untouched, no model/network call is added, and the full test suite plus `odachi check --run` are green
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0510)

## Steps

## History
L1 · "`odachi verify` and declared review checks run probes through one shared probe runner that builds a clean environment from an allowlist (scratch `HOME`/`TMPDIR`, `PATH`, toolchain and Windows system roots, plus explicitly passed environment names) instead of inheriting the parent process environment, so credentials and unrelated variables never reach a probe"
