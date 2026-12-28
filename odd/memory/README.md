# Memory

Durable notes for agents that outlive one session and are not derivable from the
current task document. One topic per file under a kind folder:

- `decision/` — durable choices and their reasons
- `lesson/` — measured facts, gotchas and conventions
- `next/` — open questions and work that still waits for a human
- `history/` — handover narratives kept for context, not daily reading

Read them through `odachi recall`: a query searches these notes (and the brief,
tasks and changelog) for compact hits, and `odachi recall --at <path>:<line>`
expands one hit. Never paste a whole note into context when a query answers the
question. The folder travels with git; do not put secrets or private data here.
