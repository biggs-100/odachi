# What the gate answers

## What a block means

- `0` ready: continue. `1` you can act: the `next:` line names the exact command; run it.
- `2` only the human can unblock: do not retry, do not go around, ask with `ask`.

## The local close

With `odachi review mode on`, a non-passive local close blocks without a valid approved
review verdict for this tree. A named `Risk:` also blocks without independent verification.
On non-passive code, declare `Risk: none - <written reason>`; missing, unknown or bare `none` is invalid.

1. `odachi review --show` inspects this tree's verdict and lenses. It runs no reviewer.
2. `odachi review --exec "<command>"` runs the real reviewer and stores its verdict.
   The command is the reviewer: it receives the prompt on stdin or as `{prompt}`,
   `{model}` is replaced in it, and it must return the verdict JSON on stdout or
   in the `{verdict}` file it names. Printing a prompt or showing an old verdict
   is not approval. A causal `BLOCKER`
   blocks: fix it or `--refute` citing the diff. One correction owes one re-review;
   a `WARNING` or `SUGGESTION` goes to the task doc and earns no round.

   Concrete reviewer commands per runtime (run from the project root; `odachi init`
   installs `odachi-reviewer` for OpenCode, Claude Code, Command Code and Antigravity):

   - **OpenCode** (takes the prompt as a file):
     `odachi review --exec "opencode run --agent odachi-reviewer --model {model} --file {prompt} \"Answer the review prompt in the attached file.\""`
   - **Claude Code** (reads the prompt from stdin):
     `odachi review --exec "claude -p --agent odachi-reviewer --model {model}"`
   - **Codex** (reads the prompt from stdin; `--skip-git-repo-check` lets it run in the frozen copy):
     `odachi review --exec "codex exec --skip-git-repo-check --model {model} -"`
   - **Antigravity** (reads the prompt from stdin; `--agent` selects its installed agent; `{model}` is a slug from `agy models`, like `gemini-4-hydrogen-high`):
     `odachi review --exec "agy --agent odachi-reviewer --model {model}"`
     `odachi verify --exec "agy --agent odachi-verify --model {model}"`

   Each chosen client also carries a marked runtime section in its user-level
   instruction file (`~/.config/opencode/AGENTS.md`, `~/.claude/CLAUDE.md`,
   `~/.commandcode/AGENTS.md`, `~/.gemini/AGENTS.md`) naming that client and its
   command. Use the command your runtime section names. Command Code installs
   `odachi-reviewer` and `odachi-verify` as subagents and has
   no verified headless reviewer command, so do not invent one.

   `odachi verify --exec` takes the same shape with `odachi-verify` replacing the reviewer.
3. `odachi verify --exec "<command>"` runs the independent verifier and stores its
   record for this tree. A named risk cannot close without that record when mode is on.
4. `odachi check` reads the verdict, required verification and proof before the commit.

The verdict and verification belong to that tree: a correction invalidates them.
Mode off leaves review and verification optional. `odachi check --no-review` bypasses one run;
CI has no clone store and makes no model calls.
Review approval never authorizes push, pull request, merge or release.
