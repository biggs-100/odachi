package cli

import (
	"fmt"
	"io"
)

// usage is the help a human reads with `odachi start -h`.
func Usage(out io.Writer) {
	_, _ = fmt.Fprint(out, `odachi · two hands: you decide, the agent builds

usage:
  odachi                      the same as odachi start
`)
	// One table owns the list; the bare-invocation line above is a description,
	// not a verb, and stays outside it (0360).
	for _, v := range VerbCatalog {
		for _, line := range v.Usage {
			_, _ = fmt.Fprintln(out, line)
		}
	}
	_, _ = fmt.Fprint(out, `
the version:
  --version       prints "odachi <version>" and exits 0 (a build without ldflags says dev)

check flags:
  --run s         run the command and write this tree's proof
  --proof path    use a proof that is already written (agents and CI)
  --message path  the message file a commit-msg hook was handed: judge the change
                  before it is a commit, and defer the proof to the tree it carries
  --base ref      what to compare the fence against (default HEAD; empty: against nothing)
  --fence-from ref  read the fence from this git ref instead of the worktree (CI: the base branch)
  --ci            judge the tree the way CI does: the fence and the base come from the
                  remote's default branch, so a policy that lands before the feature is
                  verified before a push; it takes no --base or --fence-from beside it
  --timeout n     seconds --run may take (default: proof_timeout_s, shipped 1800)
  --quiet         prints nothing when ready except the reminder the hook must read
  --require-review  requires a valid verdict and, for a named Risk, independent
                  verification at a non-passive close (default: the project mode)
  --no-review     bypasses the review and verification gate for this one run
                 (CI: no clone store and no model calls)
  --json          machine output

review flags:
  --exec s        run this command with the prompt on stdin (and {prompt} as the path to that
                  same file) and save the verdict it answers; a command that names
                  {verdict} writes its answer in that file and stdout is diagnosis
  --model s       model that replaces {model} in --exec and names the judge of an
                  --attach or --fill answer (overrides a declared model; default:
                  the session's, or ODACHI_MODEL)
  --attach path   save a verdict or a refutation that is already written (agent or human)
  --fill          complete the kept answer a coverage refusal stored for this tree
                  by re-asking only its missing rows and a wrong inspection
                  declaration: with --exec or --attach it merges the answer and
                  saves the verdict; alone it prints the fill prompt and replaces nothing
  --show          which verdict exists for this tree, or that there is none; also prices the review it would run
  --ack token     seal this tree's pending approval with the token the store printed;
                  until then the gate does not count the verdict
  --all           the newest verdicts the clone's store holds, newest first: the
                  tree a correction is named after comes from here (default 20)
  --limit n       with --all: how many newest verdicts to list (0 lists every one)
  --since tree    correct the verdict for that tree: the prompt is only what moved since
                  those bytes, and the stored verdict carries its rows; with --show it
                  prices the correction delta
  --lens s        explicit lens: risk | readability | reliability | resilience | all
  --runs n        how many draws each lens answers: n calls per lens filed as one
                  verdict, 1 to 10 (default 1); a later run pays only the draws missing
  --timeout n     seconds one reviewer answer may take (default 600, grown for prompts
                  over 32 KB; no silence clock cuts a reviewer that is thinking)
  --refute path   print the refuter's prompt for that verdict
  --base ref      what to compare the candidate against (default: this tree's stored verdict base, else the newest feature's recorded base, else HEAD; empty: against nothing)
  --json          machine output

review mode:
  odachi review mode status          the resolved mode and the layer that decided it (clone, global, project, default)
  odachi review mode on              writes the machine-global ~/.odachi/review.toml: a non-passive close requires a valid verdict; a named Risk requires independent verification
  odachi review mode off             writes the machine-global ~/.odachi/review.toml: review and verification are optional, even when the hook runs check
  odachi review mode off --clone     this clone only, in its store: review is off here whatever the layers above say
  odachi review mode inherit --clone this clone decides nothing again; the layers below decide
  a clone can only turn review off; --require-review forces it and --no-review bypasses one run

review checks:
  odachi review checks           what odd/review.toml declares, and whether this clone agreed
  odachi review checks approve   this clone agrees to run those exact commands: the record
                                 lives in the store, so a cloned repository runs nothing
                                 until the person who cloned it says so

verify flags:
  --exec s        run this command with the prompt on stdin (and {prompt} as a path to it)
                  and store the record it answers under the tree this worktree is; without
                  it the verb prints the prompt and runs nobody
  --model id      the model that replaces {model} in --exec (default: the verify key in
                  odd/review.toml, then the model of the session odachi runs in)
  --pass-env s    comma-separated environment names the verifier may inherit from the
                  caller; HOME stays a private scratch unless named here, and
                  XDG_CONFIG_HOME and XDG_DATA_HOME already cross for clients that read
                  agents and credentials from them
  --feature N     the feature number whose words the verifier reads (default: the newest),
                  for the close that lands after a newer feature opened
  --step Tn       judge only that step and its tied requirement, not the whole
                  feature (default: the whole feature); --feature picks the
                  document the step is read from
  --silence-seconds n  seconds the verifier may stay silent before the silence clock
                  stops it (default 120); process-tree CPU progress counts as work,
                  and 0 disables the silence clock, leaving --timeout as the only stop
  --timeout n     seconds the verifier may take (default 1800)

plan flags:
  the step text   one line of at most 120 characters; summarize it when it does not fit
  --req R<n>      requirement the new step is tied to
  --spec S<n>     spec of this feature's brief block the new step answers (repeatable
                  or comma-separated, e.g. --spec S1,S3); the step cites the number
                  and never copies the bullet's text
  --route s       who runs the new step: inline (the parent) | delegated (another
                  agent); a step with no route is not declared, never assumed inline
  --agent s       agent that runs a delegated step; an inline step has none
  --skill s       skill a delegated step owes (repeatable); the plan records it
                  and odachi delegate resolves it to the exact path
  --done T<n>     step that is marked done
  --commit sha    commit that closed the step (goes with --done; its tree is recorded when git can read it)
  --json          machine output

undo flags:
  --list          what can be undone, with its date
  --collect       move old backups into the clone's store; it deletes no version
  --file s        only that artifact: brief | profile | fence | task
  --artifact s    the one document to restore: the path --list prints, or its
                  file name; it is the way out of a project with several tasks
  --json          machine output

clean flags:
  (no flags)      what this clone accumulated, who owns each class and what it
                  would do; it reads and removes nothing
  --apply         remove what the report names, keeping the declared lifetimes:
                  the newest 10 review records, the newest 5 versions of each
                  file, and it empties the scratch folder
  --legacy        with --apply, also remove the notes an older agent left in .git/
  --json          machine output, with the same map as data

skills flags:
  --check         validate each skill and SKILLS.md; exits 1 when something does not comply
  --write         regenerate SKILLS.md from the frontmatter
  --resolve s     the skills a step of the current feature would receive, with their
                  exact path and whether they come from the project or the home
  --json          machine output

pack flags:
  --agents s      only these agents, comma-separated (default: the detected ones);
                  standard is the folder every client reads (.agents/skills)
  --scope s       project | home: the same agent, in the other root (default: the one in the table)
  --dest path     install everything in this folder: absolute, or relative to the project
  --dry-run       what it would do, without writing anything
  --json          machine output

bench flags:
  --journeys s    only these journeys, comma-separated
  --binary path   the binary each journey runs (default: the one that is running)
  --json          machine output

init flags:
  --skills s      project | home: the project carries the craft skills; home leaves all of
                  them in ~/.agents/skills and writes no copy in the project. Without the
                  flag the default is the stored choice, then the copy already here, then
                  home: a plain init keeps the choice the store recorded, a project that
                  carries .agents/skills keeps project, and one with neither gets home
  --agents s      opencode | claude | commandcode | antigravity | both (default both): which clients
                  receive the native agents and the home door; the choice stays in the
                  clone's store and does not delete the files another client already has
  --model s       <client>=<model>, repeatable: opencode, claude and commandcode are the
                  clients. The value goes where that client reads it -the root "model" of
                  ~/.config/opencode/opencode.json (or an existing .jsonc),
                  ~/.claude/settings.json and ~/.commandcode/settings.json- which is the
                  file the tui writes too. A different value is replaced in place; every
                  other byte stays.
  --subagent-model s <name>=<model>, repeatable: the model a generated subagent
                  runs with (worker, verify, reviewer). It is recorded in
                  odd/review.toml's [subagents] and written into that
                  subagent's generated file; a subagent the flag never names
                  keeps the table the file already had, and one the file never
                  names inherits the session model.
  --global        install the home door: the agent that shows up in any folder,
                  not only in this project, and make it OpenCode's default agent.
                  Nothing to choose: init always installs the home door since 0242,
                  with or without this flag, so the flag stays accepted only so
                  older scripts do not break; it changes nothing. A plain init is
                  the run that writes a project's own files and the home door.
  --json          machine output, with the destinations of the skills and of the agent

adopting odachi in a repository that already lives: a project with a commit and no copy of the
craft at .agents/skills gets the minimal footprint -AGENTS.md, .gitignore, .gitattributes and the hook here, the
craft refreshed in the machine (~/.agents/skills) and no project agent, and the run says so.
--skills project and --agents put the copies back in the project and are stored; a plain init
afterwards honours them, and naming a client does not decide where the craft goes. A project that
already carries that copy keeps it (a bare .agents/ is not it: that folder belongs to other tools
too), and a folder with no history still gets the full install.

role: a role's skill goes to the folder every client reads, in the scope the project has:
  ./.agents/skills in a project that carries its craft, ~/.agents/skills in one that keeps it in
  the machine. The role never decides the scope -the stored choice, then the copy already here,
  then home do, the same order init weighs- so a role cannot hand the next init a folder it
  wrote itself.

setup flags:
  odachi setup    the global half only, from any folder: the bootstrap skill in
                  ~/.agents/skills, the door for the clients found in the home,
                  OpenCode's default agent and, on POSIX, a marked PATH block in
                  the startup file your shell reads (bash login profile, zsh
                  .zprofile, fish conf.d/odachi.fish, sh .profile). It writes
                  nothing here. The installer runs it, so the user only installs
                  odachi and talks. After an upgrade it is the one command that
                  refreshes the machine: run it twice and the second run changes
                  nothing.
  --agents s      opencode | claude | commandcode | antigravity | both (default: the clients installed in the home)
  --model s       <client>=<model>, repeatable: opencode, claude and commandcode are the
                  clients. The value goes where that client reads it -the root "model" of
                  ~/.config/opencode/opencode.json (or an existing .jsonc),
                  ~/.claude/settings.json and ~/.commandcode/settings.json, which is
                  created when missing.
  --subagent-model s <name>=<model>, repeatable: the model a generated subagent
                  runs with (worker, verify, reviewer), written into that
                  subagent's home file; setup keeps no project file to record
                  it in, so run it from the project -or odachi tui- to keep it.
  --dry-run       report every file this run would write, and write none: the
                  rehearsal names each destination, says "would write", and leaves
                  the bytes exactly as they were
  --json          machine output

what init leaves written, in one command (the skills default is the stored choice, then the
copy already here, then home; --skills project|home names it):
  AGENTS.md              the rules block the agent reads, with the voice at the end
  .gitignore             /proof/, *.bak-* and /docs/next-session.md do not dirty the tree
  .gitattributes         * text=auto eol=lf when the project has none; an existing one is kept
  .git/hooks/commit-msg  no commit without odachi check --message green
  .agents/skills         with --skills project, or when this project already carries it:
                         this project's own copy of the craft
  ~/.agents/skills       the home end of the default: one copy of the craft per machine
  ~/.config/opencode/AGENTS.md, ~/.claude/CLAUDE.md,
  ~/.commandcode/AGENTS.md, ~/.gemini/AGENTS.md
                         one marked runtime section per chosen client, naming the
                         client and its gate commands; bytes outside the markers
                         are preserved and doctor names a missing or stale section

no command writes an agent file in the project: the agent is the door in the home.

the home door -the agent that shows up in any folder- is always installed since 0242:
an init with or without --global writes it to ~/.config/opencode/agents,
~/.claude/output-styles and ~/.gemini/config/agents, one per chosen client, with
the subagents it invokes next to it, and OpenCode gets default_agent
in ~/.config/opencode/opencode.json (or the .jsonc that already exists) unless a
default you picked is already there. Command Code has no primary selector: it
gets its three subagents in ~/.commandcode/agents and no door, and the project
block reaches it through the AGENTS.md init already writes. Antigravity gets its
door and three subagents in ~/.gemini/config/agents, selected with /agents or
agy --agent odachi; odachi pack --agents antigravity installs its skills in
~/.gemini/config/skills, or in ./.agents/skills with --scope project, and its
model is chosen in its own CLI because --model does not write it.

with --agents opencode nothing is written to .claude, and with --agents claude nothing is
written to .opencode; with --agents commandcode nothing is written for either of them,
and with --agents antigravity nothing is written for the other clients.
The files of a client that is already installed are not deleted. The choice
is kept in the clone's store and a later init preserves it; without the file, the default
is still both, which means every client in the table.

with --skills home, all the skills go to ~/.agents/skills and the project gets no copy;
if it already had .agents/skills from an earlier init, it is not deleted: it is reported.
The flag is a decision and not a one-time order: it is kept in the clone's store, and a
later plain init answers the same way until --skills names the other value.

the odachi-worker and odachi-verify subagents are invoked by the agent, they are not chosen with
a key. The parent hands them the task doc, the step, the surfaces, the commands and
the skill paths; they come back with evidence and ≤2k tokens, and they do not commit.

the voice —how the agent talks to you— is the last section of the block, and the binary
writes it: novato when there is no odd/profile.toml yet, otherwise the one of the profile
it names. The native agent has two copies per chosen client: the project
mirror, with the same rules and the same voice, and the home door, which shows up
in any folder and reads the project block when it exists; when it does not exist, it guides you to start with
odachi init and odachi start. odachi level --to <profile> changes the profile, that
section and the project mirror, and touches nothing else in the block.

flags:
  --outcome s     answer 1: what has to exist when we finish
  --audience s    answer 2: phone | cpu | both
  --done s        answer 3 (repeatable): how you will know it worked
  --exclude s     answer 4 (repeatable): a catalog key (pagos | login | historia-clinica |
                  recordatorios) becomes a fence rule -for example --exclude pagos writes
                  not = "pagos" with paths ["payment*", "**/payments/**"]-; free text naming
                  paths does the same -for example --exclude "no tocar legacy/**" writes a
                  rule with paths ["legacy/**"]-; free text naming none stays in brief.md
                  as a non-goal (for example --exclude "patient data")
  --sensitive s   answer 5: none | names | health | money
  --deadline s    answer 6: today | week | relaxed
  --learn s       answer 7 (repeatable): what you want to learn
  --brief path    read the brief this path carries instead of asking, and record it as brief.md
  --force         append this feature to an existing brief.md as a new block,
                  keeping the previous ones (the file is backed up first)
  --waive-review  record that this feature lands without a review verdict (the proof and the fence still apply)
  --waive-undo    record that this feature lands without the row that reverts the change;
                  --because "<why>" is its reason, and without it the run is refused
  --light         open a feature that fits one line: no brief, one step with the same words,
                  and the fence and the voice untouched; the line is the requirement
                  (at most 120 characters)
  --json          machine output

delegate:
  odachi delegate <taskdoc> --step T1 --reason <reason> --trigger <evidence> --return-bound <tokens>
      --surface <path> --command <command>
      validates and prints the prompt a parent hands a delegated worker: the task,
      requirement, role, reason, trigger, surfaces, commands, resolved skills and
      return bound. The surfaces and the commands are required and come from the
      invocation; the skills are the ones the plan recorded. An incomplete mission
      is refused before any prompt is printed.

delegate flags:
  --reason s        why this step leaves the parent: independent-parallelism | context-backstop |
                    bounded-step; bounded-step is an ordinary sequential step handed over bounded
                    (surfaces, commands, return bound), neither parallel nor emergency; a writer
                    hand-off never takes an explorer or per-action reason
  --trigger s       required: the evidence that launched this delegation
  --return-bound n  required: approximate tokens the worker may return, 1..8192
  --surface path    required: exact repository-relative path the worker may edit (repeatable);
                    name a directory with a trailing slash (src/domain/) for any path under it
  --command s       required: verification command the worker runs (repeatable) and reports
                    as <command>: <observed result>

run:
  odachi run <status|next|events|dispatch> --run <id> [--json]
      reads one local run from the clone's journal: status is the full picture,
      next is the one command that follows, and events is the proven log in order.
      dispatch runs one Planned worker under one lease, one fresh grant and one
      fresh session -opencode (default) or Command Code over ACP, chosen with
      --runtime- and reports the observed model. The pending attempt is durable
      before its only prompt; a successful actor still awaits T2 output capture,
      so dispatch never fabricates an output tree or settles success. Other
      future mutating actions and recover still fail closed until their
      coordinator step lands.

run flags:
  --run id        required: the canonical run identity the journal was started with
  --expected n    dispatch only: required expected journal revision (CAS guard)
  --key s         dispatch only: required idempotency key for this intent
  --role worker   dispatch only: T1 accepts a worker mission only
  --runtime s     dispatch only: opencode | commandcode (default opencode): the runtime
                  that creates the fresh worker session and reports the observed model
  --model id      dispatch only: optional planned provider/model identity
  --json          machine output: the view, dispatch evidence or refusal as one object

after start:
  odachi ask "<question>"                       record an open question
  odachi ask --answer "<answer>" [--for P1]     record your answer
  odachi ask --craft "<decision>" --because "<reason>"  record a decision the agent took
  odachi ask --change "<words>" --req R1        record the requirement the human changed; its steps reopen
  odachi ask --change "<words>" --spec S2       record the spec the human changed; only the steps that cite it reopen
  odachi plan "<text>" [--req R1] [--spec S1,S2] [--route inline | delegated --agent <name> --skill <name>]   add the next step to the task doc
  odachi plan --done T2 [--commit abc1234]      mark a step done; the tree of its commit is recorded
  odachi level                                  see your facts; it proposes senior when earned
  odachi level --to <profile>                   apply a profile and its voice (both are backed up)
  odachi summary                                newest five features plus any open one; --all for every feature,
                                                --feature N for one, --limit N for another window
  odachi changelog [--unreleased | --version X | --limit N]  one CHANGELOG.md section (newest by default)
  odachi recall [<query>] [--limit N] [--at path:line]  a bounded memory card, compact search hits, or one context window
  odachi design list [slug]                     the designs a project keeps, their artboards and open comments
  odachi design comments <slug> [--resolve ids]  what a person asked on the artboards, or mark it resolved
  odachi design open [slug] [--port n] [--no-browser]  the canvas: every artboard, click to comment
  odachi design stop                           close the canvas this clone opened
  odachi design handoff <slug>/<artboard>      the chosen artboard, ready to implement
  odachi design sync                           write design/system.md from the project's stylesheets
  odachi undo                                   restore the last thing odachi wrote (the current one is backed up)
  odachi undo --list                            what can be undone, with its date
  odachi undo --file brief                      only that one: brief | profile | fence | task
  odachi clean                                  what this clone accumulated, who owns it, and
                                                 what each class would do
  odachi evidence export <tree> --out <path>    the verdict, verification and proof of that tree
                                                  as one portable bundle, keyed by the tree
  odachi evidence import <bundle>               deposit an exported bundle's parts where this
                                                   clone's gate reads them; nothing in it runs
  odachi check                                  is it ready? brief, fence, questions, planned requirements and proof
  odachi check --run "<command>"                run the proof and save it with its tree
  odachi review                                 the review prompt for this candidate, also saved
                                                 in the clone's store and named on stderr
  odachi review --exec "<command>"              the command is the reviewer: the prompt reaches it on stdin or as {prompt},
                                                 {model} is replaced in it, and it must return the verdict JSON, which is saved
  odachi review --exec "agent {prompt}"         the same, but the reviewer receives the prompt path
  odachi review --exec "agent --write {verdict}"  the answer comes from that file as verdict JSON, and stdout is diagnosis
  odachi review --attach <file>                 save a verdict or a refutation that is already written
  odachi review --fill --exec "<command>"       re-ask the kept answer's missing rows and a wrong
                                                  declaration, and merge them into the saved verdict
  odachi review --fill --attach <file>          merge an already written fill answer into the kept answer
  odachi review --fill                          print that fill prompt and store nothing
  odachi review --since <tree>                  correct that verdict: the prompt is only what moved,
                                                 and the stored verdict keeps its rows
  odachi review --since <tree> --show           price the correction delta and its required lenses
  odachi review --show                          which verdict exists for this tree, and what it would cost
  odachi review --ack <token>                   seal this tree's pending approval; the run that stored it printed the token
  odachi review --all                           newest verdicts the clone's store holds, newest first (default 20;
                                                --limit N changes the window, 0 lists every verdict)
  odachi review --lens risk                     add a lens to the ones the evidence asks for
  odachi review --lens --show                   which lenses this tree asks for and which are missing
  odachi review --refute <verdict>              the refuter's prompt for that verdict
  odachi check --require-review                 requires a valid verdict and named-risk verification for this tree
  odachi verify --exec "<command>"              run the independent verifier and store this tree's record
  odachi doctor                                 health checks, read-only
  odachi bench                                  measures how a person gets stuck (in-band / dead-end)
  odachi init                                   AGENTS.md (with the profile voice) + the hook
                                                 + the agent door in the home, the one that runs in
                                                 every folder, + the craft by the one skills default
                                                 (stored choice, copy here, then home; --skills names it)
  odachi setup                                  the home half alone: the door, the subagents, the
                                                 craft and, on POSIX, the PATH block in your
                                                 shell startup file; writes nothing in the
                                                 current folder
  odachi tui                                    the wizard: detects the state, chooses clients, skills,
                                                 voice and review, and applies each with the verbs above
  odachi skills                                 the project's skills and their trigger
  odachi skills --check                         validate (CI runs it); exit 1 when something does not comply
  odachi skills --write                         regenerate SKILLS.md from the frontmatter
  odachi skills --resolve T1                    what T1 would receive: path and scope of each skill
  odachi skill new <slug> --scope project           create .agents/skills/<slug>/SKILL.md and its SKILLS.md
  odachi skill new <slug> --scope home              the same, once per machine in ~/.agents/skills
  odachi pack --agents claude,codex             install the bundled skills into each agent
  odachi pack --agents standard                 in ./.agents/skills, the folder every client reads
  odachi pack --agents standard --scope home    in ~/.agents/skills: one copy for every project
  odachi pack --agents opencode --scope home    the project agent, installed in your home
  odachi pack --agents my-client --dest ./skills-x  a client with its own path
  odachi pack --dry-run                         what it would copy, without writing anything

exit codes: 0 artifacts written · 1 blocked · 2 a human answer is missing
`)
}

// IsTerminal reports whether the input is a terminal. Anything else (a pipe, a
// file, a test) means no human is there to answer.
