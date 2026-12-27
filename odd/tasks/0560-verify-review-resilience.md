# verify-review-resilience
Base: 14472e19592bc896b8c354f783e912ad9bfc0a89
Mirror: odd/0560-verify-review-resilience/tasks
Exam: waived - the drive change is one documentation rule for unstaging the task doc before an amend and re-recording a closed step; no behaviour the drive exam measures changed, and the full suite covers it
Authored: 656

## Requirements (verbatim, from the user)
R1 · "odachi verify and the review close loop keep working in a real agent session: the verifier keeps its client configuration and survives silent work, a partial review is plainly resumable and never final, the gate refuses a verdict missing a required lens, a closed step's recorded tree can be corrected, prompts name the frozen candidate relatively, and review --ack explains a final approval"

## Done when
- odachi verify -h lists --pass-env <names> and --silence-seconds <n> in its flags block
- a verify probe with --pass-env HOME reads the parent's HOME, while an unnamed parent secret and an unnamed temp stay in the private scratch; XDG_CONFIG_HOME and XDG_DATA_HOME reach the verifier without --pass-env
- a probe whose child burns CPU silently past the silence budget is not stopped by the silence clock, and a probe with no output and no CPU progress still stops with the silence message; --silence-seconds n sets both silence budgets and 0 disables the silence clock
- the review stop message for a timed-out or failed lens says "partial" and "not final", names the missing lens, and its next line is a runnable odachi review --lens <missing> --exec "<your reviewer command>" command
- running that resume command against a tree holding a partial verdict merges the new lens into the stored verdict without re-asking the lenses already answered, and the stored partial remains without an ack token
- odachi check --require-review on a tree with a stored partial approved verdict that misses reliability refuses with the missing-lens reason and names odachi review --lens reliability; the same tree with all four lenses passes
- odachi plan --done T1 --commit <sha> on a T1 already done with an older tree records the new tree and appends an old-to-new history line; repeating the same --commit is a no-op; the plan close output names git restore --staged for the amend case and drive says the same
- odachi undo --artifact <task document> restores the document (or says there is no backup) and prints no git revert hint
- the review prompt and the verify prompt contain no absolute path of the frozen run directory, and both still run with the frozen candidate as the working directory
- odachi review --ack on a final approval says it is already final and needs no acknowledgement and does not point to --show for a token; a wrong token still names odachi review --show
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0560)

## Steps
- [x] T1 · Verify probe passes XDG config and data roots; verify help lists --pass-env   R1 · S2 · route:inline · tree:fa7d269c3918a2e40ae3de31e6bbf57eb49fc091
- [x] T2 · Add verify --silence-seconds and reset its silence clock on CPU progress   R1 · S3 · route:inline · tree:1be39ff089c53690a6a2ec41969ad646b07266b1
- [x] T3 · Say partial not final and resume missing lenses from the stored verdict   R1 · S4 · route:inline · tree:597fdd141ded70635c7707346854be3cf2f85ab7
- [x] T4 · Block a stored partial verdict in check --require-review against feature lenses   R1 · S5 · route:inline · tree:849dab525075de63197e56e91317f1fcbec164d9
- [x] T5 · Make plan --done --commit update an already done step's tree idempotently   R1 · S6 · route:inline · tree:4b3dae289ce3a2b8b926029e0f8858ffab87b19f
- [x] T6 · Guide unstaging the task doc before an amend and drop undo's git revert hint   R1 · S6 · route:inline · tree:1153b349b3c83e03de8bf150e4ba08de3162cdac
- [x] T7 · Name the frozen candidate by relative path in review and verify prompts   R1 · S7 · route:inline · tree:34bd19ac9cefc18364af5550084600f6ad23b276
- [x] T8 · Explain final approval in review --ack; point to --show only for a token   R1 · S8 · route:inline · tree:7e7aa3169d90366484ae2ff22129ce10177e483b
- [x] T9 · Cover verify and review resilience with tests, changelog and proof   R1 · route:inline · tree:15a072057477e2d069c8c731feace1cd834f4efa

## History
L1 · "odachi verify and the review close loop keep working in a real agent session: the verifier keeps its client configuration and survives silent work, a partial review is plainly resumable and never final, the gate refuses a verdict missing a required lens, a closed step's recorded tree can be corrected, prompts name the frozen candidate relatively, and review --ack explains a final approval"
L2 · OFICIO · "the POSIX configuration roots cross the verify probe allowlist by default because Windows AppData and LocalAppData already do" (porque the probe clean boundary still hides secrets and HOME stays private until --pass-env HOME names it, while clients find their agents and credentials through the configuration roots)
L3 · OFICIO · "the silence clock resets on process-tree CPU progress as well as output" (porque a model that thinks or a compiler that works is alive even when it prints nothing, and the total timeout remains the hard stop)
L4 · OFICIO · "a partial verdict is completed lens by lens and never acknowledged" (porque an approval that covers only part of the required lenses is not authority, and resuming merges the missing lens into the stored record)
L5 · OFICIO · "the frozen candidate is addressed relative to the command working directory" (porque the command already starts in the candidate and a client permission boundary denies absolute external paths)
L6 · OFICIO · "an already done step recorded tree is repaired idempotently with --commit and keeps the old tree in history" (porque a rebase or a review fix amends the code commit and the task document must not carry a tree the work left behind)
L7 · OFICIO · "check --require-review validates a stored partial verdict against the feature required lenses even on a documents-only tree" (porque the partial verdict is visible in the store and a clean worktree must not turn the gate silent)
L8 · T9 corrected from tree:64e26d1 to tree:73c4a5e
L9 · T9 corrected from tree:73c4a5e to tree:25352f8
L10 · T9 corrected from tree:25352f8 to tree:62f94fd
L11 · T9 corrected from tree:62f94fd to tree:15a0720
