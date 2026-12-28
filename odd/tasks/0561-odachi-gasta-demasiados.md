# odachi-gasta-demasiados
Base: 1ea971e56ecb6dcd2cb2a54d63839b1a64fc6040
Mirror: odd/0561-odachi-gasta-demasiados/tasks
Exam: waived - the drive change is one documentation rule pointing agents at odachi progress --brief instead of reading the whole accumulated brief; no behaviour the drive exam measures changed, and the full suite covers the CLI flag and briefing path
Authored: 1161

## Requirements (verbatim, from the user)
R1 · "odachi gasta demasiados tokens; reduce el gasto sin perder calidad con un summary compacto por defecto, el bloque actual del brief, un prompt de review sin contexto repetido y ayuda por verbo con review --all acotado"

## Done when
- odachi summary without flags prints totals plus only the newest five features and any feature with unfinished steps or open questions, with a pointer to --all/--feature/--limit; --all prints every feature, --feature N prints one, --limit N sets the window
- odachi progress --brief prints only the current feature's brief.md block (or says a light feature has no brief block and shows its requirement), and drive and AGENTS.md direct agents to it instead of reading the whole accumulated brief.md
- the review prompt drops historical check findings, clips carried finding Why to 240 runes with a marker, groups carried clean passes by path, and keeps the common prefix identical across lens prompts; tests pin the carried section size and prompt ordering
- odachi review --all prints a bounded newest window by default (20; --limit N changes it, --limit 0 prints every verdict) and says when it truncated; odachi <verb> -h prints concise verb help under 4KB with that verb's synopsis and flags while odachi -h keeps the full manual
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0561)

## Steps
- [x] T1 · Compact summary by default with --all, --feature and --limit   R1 · route:inline · tree:a83ce48ad0f8e89236ad1d082f6155ff4df268cf
- [x] T2 · Add progress --brief and point drive and AGENTS at the feature block   R1 · route:inline · tree:30a4e39a98f3ba481eda733c8ad453d13eb18087
- [x] T3 · Diet the review prompt with bounded carried rows and lens-stable prefix   R1 · route:inline · tree:c2e2b15a82bb4df0815f865b94b9faa26ebdea68
- [x] T4 · Bound review --all with a limit and a truncated note   R1 · route:inline · tree:6a9f777f65ad60fc4159e3992ee22b934c362bc3
- [x] T5 · Print concise per-verb help while odachi -h keeps the manual   R1 · route:inline · tree:349337a081cc4bcb43c0e92ab61c0614673ce778
- [x] T6 · Cover the token diet in CHANGELOG and pin output budgets   R1 · route:inline · tree:bd0e6ad7e948c78a5b4ef6f564160bfe3427d2b6
- [x] T7 · Fix review warnings: design help, padded feature test and brief read error   R1 · route:inline · correction · tree:cefed17ffdc47022a086fb999d0ea0ce2fd50dda

## History
L1 · "odachi gasta demasiados tokens; reduce el gasto sin perder calidad con un summary compacto por defecto, el bloque actual del brief, un prompt de review sin contexto repetido y ayuda por verbo con review --all acotado"
L2 · T6 corrected from tree:13fbde3 to tree:6455a43
L3 · T6 corrected from tree:6455a43 to tree:bd0e6ad
