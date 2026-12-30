# session-friction-fixes
Base: 261b6097538fac993c9c648378e3b51f30f38a2f
Mirror: odd/0565-session-friction-fixes/tasks
Exam: waived - drive reference adds reviewer command examples only; the exam and runtime behavior are unchanged and skills/drive_gate_test.go pins the text
Authored: 879

## Requirements (verbatim, from the user)
R1 · "Los ocho roces reportados al trabajar con odachi 0.88.6 quedan corregidos: start --brief conserva no-goals y decisiones del borrador, docs/next-session.md no ensucia el árbol y los errores nombran el archivo culpable, la skill drive documenta el comando reviewer por runtime, review --show agrupa hallazgos duplicados por ubicación con sus lentes, las notas no bloqueantes en el task doc no tumban proof ni veredicto, review imprime un solo token de ack vigente, y plan --done advierte o rechaza un --commit que no contiene el trabajo del paso."

## Done when
- `odachi start --brief <file>` reads a draft with `## Not included` and `## Decisions` headings and copies those bullets into the canonical block; a draft with a near-miss brief heading is either understood or refused, never silently emptied.
- `odachi init` adds `/docs/next-session.md` to the odachi `.gitignore` block so a written handover no longer dirty the worktree, and existing tracked copies stay untouched.
- `odachi plan --done` refuses a worktree that is not a commit naming the paths that differ from HEAD, and a commit-msg hook refusal names the stale path it already reports.
- `skills/drive/references/the-gate.md` gives one concrete `odachi review --exec` example for OpenCode, Claude Code and Codex, naming `odachi-reviewer` where the runtime has that subagent.
- `odachi review --show` prints one line per location when several active findings share path and line, naming every lens that cited it and the highest severity, while the verdict keeps every row.
- Adding a WARNING or SUGGESTION note to the task document after proof and verdict does not invalidate either: a documents-only delta from the proof's closed tree stays paperwork through the closing commit.
- `odachi review --exec` on a multi-unit run prints exactly one `ack: pending` token, the one the final stored verdict carries, and never tokens from intermediate merges.
- `odachi plan --done T2 --commit <sha>` refuses a commit whose tree is already recorded by another done step and warns, naming the changed paths, when the named commit does not carry the worktree's uncommitted changes.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the fix as patch (0565).

## Steps
- [x] T1 · Read Not included and Decisions draft headings in start --brief   R1 · S1 · route:inline · tree:9701834c048c033c10697dd7627e420cd47d2db1
- [x] T2 · Ignore docs/next-session.md in the odachi init gitignore block   R1 · S1 · route:inline · tree:d446ed632af8c5e8d8b2a7ec954afff31490661b
- [x] T3 · Name the dirty paths in the plan --done worktree refusal   R1 · S1 · route:inline · tree:437b42c0ea931a2f7a17c2b7929c907692d1ed11
- [x] T4 · Document reviewer --exec commands for OpenCode, Claude and Codex   R1 · S1 · route:inline · tree:299a6ee1c4825e7fe0ece3a5c0f3e599d9497bf9
- [x] T5 · Group duplicate active findings by location in review --show   R1 · S1 · route:inline · tree:e668a4f5df4fd14142babe8e9b7c3fc3e3393da7
- [x] T6 · Keep task-doc notes after proof and verdict as paperwork   R1 · S1 · route:inline · tree:4f66fad60ee0d97431d84499a8eb9684e1845e31
- [x] T7 · Print one valid ack token in multi-unit review runs   R1 · S1 · route:inline · tree:be0935f06a333916e71d29add7a190db5213680a
- [x] T8 · Refuse duplicate-tree --commit and warn on uncommitted work   R1 · S1 · route:inline · tree:7e5479b64ea6c20fc7be1008e2b0d60ebf047636
- [x] T9 · Record CHANGELOG and close the feature with proof and review   R1 · S1 · route:inline · tree:1b0b27aa6e24c78820dcc46975ef6d6ef8ddb17e
- [x] T10 · Fix plan commit warning order, repair guard and line-zero grouping   R1 · correction · tree:286bb9a72eb75b2d95beeb585dad9a8fd0f06ca4

## History
L1 · "Los ocho roces reportados al trabajar con odachi 0.88.6 quedan corregidos: start --brief conserva no-goals y decisiones del borrador, docs/next-session.md no ensucia el árbol y los errores nombran el archivo culpable, la skill drive documenta el comando reviewer por runtime, review --show agrupa hallazgos duplicados por ubicación con sus lentes, las notas no bloqueantes en el task doc no tumban proof ni veredicto, review imprime un solo token de ack vigente, y plan --done advierte o rechaza un --commit que no contiene el trabajo del paso."
