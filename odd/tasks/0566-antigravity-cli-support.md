# antigravity-cli-support
Base: 9692c9068de319274d59bdb8b111b6e370d324fd
Mirror: odd/0566-antigravity-cli-support/tasks
Exam: waived - drive reference adds Antigravity command examples only; the exam and runtime behavior are unchanged and skills/drive_gate_test.go pins the text
Authored: 682

## Requirements (verbatim, from the user)
R1 · "Antigravity CLI is a supported odachi client: init and setup install the odachi door and its worker, verifier and reviewer subagents for Antigravity, `--agents antigravity` is accepted, pack knows Antigravity's skills directory, and the drive gate reference documents review and verify commands for `agy`."

## Done when
- `odachi init` and `odachi setup` write `~/.gemini/config/agents/odachi.md`, `odachi-worker.md`, `odachi-verify.md` and `odachi-reviewer.md` with Antigravity frontmatter (`mainAgent: true`, explicit tools allowlists; reviewer read-only).
- `odachi init --agents antigravity` and `odachi setup --agents antigravity` select only Antigravity, and `both` includes it.
- `odachi role` writes an Antigravity role agent at `.agents/agents/<slug>.md`.
- `odachi pack --agents antigravity` installs skills into `~/.gemini/config/skills` by default and `.agents/skills` with `--scope project`, and detection finds Antigravity when `~/.gemini/config` exists.
- `skills/drive/references/the-gate.md` gives concrete `odachi review --exec` and `odachi verify --exec` commands for Antigravity (`agy --agent odachi-reviewer --model {model}` and `agy --agent odachi-verify --model {model}`).
- README and CLI help name Antigravity as a client and its destinations.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the change as patch.

## Steps
- [x] T1 · Add Antigravity client, native agents, selection and role support   R1 · S1 · route:inline · tree:93d59cb3a3437af781adb3b06ad2e69029423664
- [x] T2 · Add Antigravity skills destination to pack and detection   R1 · S1 · route:inline · tree:3c0c1b7b978b39f2ca81dfaae72b798115ad1961
- [x] T3 · Wire Antigravity into CLI selection, configure, help and README   R1 · S1 · route:inline · tree:d1f6e40da161add1a2f1a8c3441dfceac3ad7299
- [x] T4 · Document Antigravity review and verify commands in the drive gate reference   R1 · S1 · route:inline · tree:0e1aacb0390636a99287a34a38ada0eff12cdbf5
- [x] T5 · Record CHANGELOG, refresh pins and close the feature with proof and review   R1 · S1 · route:inline · tree:dcc709ce62ebba547967cd13691749c961aefade

## History
L1 · "Antigravity CLI is a supported odachi client: init and setup install the odachi door and its worker, verifier and reviewer subagents for Antigravity, `--agents antigravity` is accepted, pack knows Antigravity's skills directory, and the drive gate reference documents review and verify commands for `agy`."
