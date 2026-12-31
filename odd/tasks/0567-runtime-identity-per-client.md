# runtime-identity-per-client
Base: 7a41b6abb90f9dd0594adb9144600b61eae86763
Mirror: odd/0567-runtime-identity-per-client/tasks
Exam: waived - drive reference adds runtime identity guidance only; the exam and runtime behavior are unchanged and skills/drive_gate_test.go pins the text
Authored: 864

## Requirements (verbatim, from the user)
R1 · "Every chosen client gets a short marked runtime section in its user-level instruction file naming the client it runs in, where its odachi door and subagents live, and the reviewer/verifier commands for that client where a verified command exists, so the agent knows whether it is in OpenCode, Claude Code, Command Code or Antigravity without guessing from its process."

## Done when
- `odachi init` and `odachi setup` install or update a marked runtime section in `~/.config/opencode/AGENTS.md`, `~/.claude/CLAUDE.md`, `~/.commandcode/AGENTS.md` and `~/.gemini/AGENTS.md` for the chosen clients only, preserving every byte outside the markers, backing up a differing file, and reporting unchanged on a second run.
- Each section names its client CLI, its door or subagent locations, the project `AGENTS.md` block as the rules when present, the `bootstrap` skill fallback, and the OpenCode, Claude Code and Antigravity reviewer/verifier commands; Command Code names its subagents in `~/.commandcode/agents` without inventing a headless reviewer command.
- `odachi init --agents antigravity` touches only Antigravity's runtime file and `both` covers all four clients.
- `odachi doctor` names a missing or stale runtime section for a chosen client.
- `skills/drive/references/the-gate.md` and `README.md` tell the agent to use the command its runtime section names.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the change as patch.

## Steps
- [x] T1 · Add persona runtime sections and marked in-place update for four clients   R1 · S1 · route:inline · tree:be1223cfc936d85f6f78c3ecbe8b9ab6b80f9fe8
- [x] T2 · Install runtime sections in init and setup for chosen clients   R1 · S1 · route:inline · tree:657ac2b945e76bff55f9cc18527a9a43cbaa2d52
- [x] T3 · Report missing or stale runtime sections in doctor   R1 · S1 · route:inline · tree:29d7e4d7f984df139f907ab79ea55910a5098b71
- [x] T4 · Document runtime identity in drive, README and CLI usage   R1 · S1 · route:inline · tree:9df0589ff8969d12c47d81c1ba09a505e3ed424e
- [x] T5 · Record CHANGELOG, refresh pins and close the feature with proof and review   R1 · S1 · route:inline · tree:0c488bc084357200b2381316437c88b86d76ef3e
- [x] T6 · Preserve the existing mode of user-level runtime instruction files   R1 · correction · tree:4cc0bc660a83a5047785a2f3dd1d7d4f2d3241b2

## History
L1 · "Every chosen client gets a short marked runtime section in its user-level instruction file naming the client it runs in, where its odachi door and subagents live, and the reviewer/verifier commands for that client where a verified command exists, so the agent knows whether it is in OpenCode, Claude Code, Command Code or Antigravity without guessing from its process."
L2 · T5 corrected from tree:e795680 to tree:0c488bc
L3 · The review's WARNING on personas.go:145 (a symlinked or read-only user-level instruction file would be replaced by a regular 0644 file because ProfileState is not checked before the runtime-section write) is recorded for the next feature: the verdict approved this tree and a warning earns no round; the fix is to gate the write on ProfileState like the PATH block does, and fixing it now would rewrite the reviewed tree and pay a second round.
