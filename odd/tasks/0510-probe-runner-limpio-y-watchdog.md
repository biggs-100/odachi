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
- [x] T1 · Interfaz de probe runner limpio con allowlist de ambiente y receipt   R1 · S1 · route:inline · tree:48c7653fe9a949e7a713a70262793c4030dc6d63
- [x] T2 · Watchdog de salida y CPU del arbol de procesos con un reintento acotado   R1 · S2 · route:inline · tree:48c7653fe9a949e7a713a70262793c4030dc6d63
- [x] T3 · Verify y declared checks ejecutan probes por el runner y citan receipt   R1 · S3 · route:inline · tree:48c7653fe9a949e7a713a70262793c4030dc6d63
- [x] T4 · Pruebas de ambiente limpio, stall, CPU, arbol de procesos, reintento y receipt   R1 · S1,S2,S3 · route:inline · tree:48c7653fe9a949e7a713a70262793c4030dc6d63
- [x] T5 · Docs, prompts y changelog registran el probe runner como minor (0510)   R1 · S3 · route:inline · tree:48c7653fe9a949e7a713a70262793c4030dc6d63
- [x] T6 · actualizar el pin de tamano de cli/files.go   R1 · tree:8bc9fcdb846f43aa410eb6ffc6d1c3e476977937
- [x] T7 · corregir receipt en Windows y preservar caches de herramientas   R1 · tree:f6bc37d1c0aa58ee24df33c99233ba7cffb68d4b
- [x] T8 · hacer que solo la salida reinicie el stall del probe   R1 · tree:6a14b7f0784205b29cafc05dcc2fd9d2fd0e247a

## History
L1 · "`odachi verify` and declared review checks run probes through one shared probe runner that builds a clean environment from an allowlist (scratch `HOME`/`TMPDIR`, `PATH`, toolchain and Windows system roots, plus explicitly passed environment names) instead of inheriting the parent process environment, so credentials and unrelated variables never reach a probe"
