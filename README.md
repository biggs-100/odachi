# Odachi

**Two hands: you decide, the agent builds. And you learn the craft.**

## Contents

- [What it is](#what-it-is) - [What it is NOT](#what-it-is-not)
- [The four artifacts](#the-four-artifacts) - [The skills, in your agent](#the-skills-in-your-agent)
- [Ceremony and voice](#ceremony-and-voice) - [Review: mandatory when on](#review-mandatory-when-on)
- [CI: the gate from the base ref](#ci-the-gate-from-the-base-ref)
- [Installation](#installation) - [Contributing](#contributing) - [Status](#status) - [License](#license)

## What it is

- **Proof-Driven Development**: the method has a name. Nothing is done without a
  green run of **this** tree, the close asks for a verdict instead of a summary,
  and the fence -what is not included- is yours. Proof, not product.
- A CLI that makes the agent do the dirty work with senior discipline, while you
  make the decisions that matter: the vision, the scope, what is non-negotiable.
- A tutor: every question explains why it exists, so the person stops being a
  beginner and does not depend on the agent forever.
- Four plain-text artifacts that act as memory: `brief.md`,
  `odd/tasks/NNNN-<slug>.md`, `proof/NNNN-<slug>.txt` and `odd/profile.toml`.

## Installation

If you do not have Go, the installer downloads the binary from a release, verifies
the signature of the checksums and their sha256, and leaves it ready. It needs
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/) on the PATH:
a checksum that travels in the same release as the binary proves nothing until the
signature that names this repository's workflow and the tag verifies.

```sh
# linux and macOS
curl -fsSL https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.sh | bash

# windows (PowerShell)
irm https://raw.githubusercontent.com/biggs-100/odachi/main/scripts/install.ps1 | iex

# and to confirm which version you got
odachi --version
```

Those three lines work. Each release carries six binaries (Linux, macOS and Windows,
amd64 and arm64), a `checksums.txt`, an SBOM and a provenance attestation. The
releases page (https://github.com/biggs-100/odachi/releases) names the newest one, and the installer resolves it through the API
instead of trusting a number written here -a version in prose is a claim nobody
measures. The installer
verifies the sigstore bundle against this repository's release workflow and the
tag, then the sha256, and only then writes; a signature or a checksum that does
not match exits with an error and leaves **nothing** at the destination. The
install path is tested against a release the test builds itself -the tarball, the
checksums and the bundle, served over `file://`- with a shim answering for cosign:
what the test measures is the installer's decision, not sigstore's cryptography.

The installer also runs `odachi setup`: the bootstrap skill in
`~/.agents/skills`, the home door for the agent clients it finds, and OpenCode's
`default_agent`. You open your agent and describe the project; the agent runs
`odachi init` and `odachi start` itself, and asks permission before writing in a
repository that is not yours. You never type those verbs.

### WSL

WSL reports Linux, so use the Linux installer above **inside the distribution**,
not PowerShell on Windows. It installs the Linux binary in the distro's own home
(`~/.local/bin/odachi`, for example `/home/<user>/.local/bin/odachi`) and runs
that home's `odachi setup`. The Windows installer writes into
`C:\Users\<user>` and the Windows `PATH`: the two installations share no binary,
skills, agent configuration or `odachi setup` state. If your agent runs inside
WSL, configure WSL; if it runs on Windows, configure Windows too. The Windows
`odachi.exe` is reachable from WSL as `odachi.exe` through interop, but it is a
Windows process with Windows paths and the Windows home.

- `odachi setup` (which `install.sh` runs) keeps the binary's folder on `PATH`
  for new shells: when your startup file does not already name it, it writes one
  marked block (`# >>> odachi managed PATH >>>` … `# <<< odachi managed PATH <<<`)
  into the file your shell reads — the first existing of `~/.bash_profile`,
  `~/.bash_login` and `~/.profile` for bash (creating `~/.profile` when none
  exists), `~/.zprofile` for zsh, `~/.config/fish/conf.d/odachi.fish` for fish
  and `~/.profile` for sh/dash/ksh. It preserves every other byte, never edits a
  symlink, a non-regular file, a read-only file or a malformed block, and prints
  the exact `export PATH=...` line to add by hand when it cannot edit the file.
  `odachi doctor` (check 23) reports whether a new login shell keeps odachi on
  `PATH`. Non-interactive shells such as `bash -c` read no startup file; if an
  agent or the commit-msg hook starts without that folder on `PATH`, export it in
  the environment that launches the agent or link the binary into `/usr/local/bin`.
- A repository on `/mnt/c` works, but it crosses the 9p mount to Windows: it is
  slower, and `chmod` does not persist unless DrvFS was mounted with the
  `metadata` option. odachi asks for private modes (`0700` folders, `0600`
  files) on its run status, leases, run records and grants, so on DrvFS without
  `metadata` a write that needs one is refused before anything is published,
  naming the path and both fixes: add
  `metadata` to the `[automount]` options in `/etc/wsl.conf` (for example
  `options = "metadata,umask=22,fmask=11"`), run `wsl --shutdown` from
  Windows, or move the repository to the Linux filesystem (`~/...`), which is
  the recommended place anyway.
- `odachi design open` opens the browser with `xdg-open` on Linux and, inside
  WSL when `xdg-open` is missing or exits non-zero, falls back to `wslview`,
  `cmd.exe` or `powershell.exe`; when no opener works the command still prints
  the URL.
- `install.sh` needs `cosign` inside the distro too, the same as on Linux. When
  it detects WSL it says so, and names the Linux home that receives the binary
  and `odachi setup`.

If you prefer a screen to the flags, `odachi tui` opens the installation and
configuration wizard: it detects the project, chooses the clients, the skills
scope, the voice and the review, and applies each choice with the verbs above.
It refuses without a terminal -the flags remain the way a script configures
odachi.

After an upgrade, `odachi setup` is the one command that brings the machine
current -and `odachi setup --dry-run` first shows every file it would write and
writes none. A second run changes nothing, and the report names the clients it did
not find instead of skipping them in silence. On Linux, macOS and WSL, `setup`
also persists the binary's folder on `PATH` in the startup file your shell reads
when it is not named there yet, and `odachi doctor` reports whether a new login
shell will keep it on `PATH`.

If you prefer to build: `go build ./cmd/odachi` (you need Go 1.26.11 or newer), and
the binary says `odachi dev`, because the release injects the version, not the
code.

### Verifying a release

The installer already does this, and it refuses to install when it cannot: the
signature is not optional. If you downloaded the files by hand and want to check
them yourself, the release carries `checksums.txt` and `checksums.txt.sigstore.json`
-cosign signed it without a key, with the identity of the workflow that pushed the
tag-. `v0.11.11` and later carry the bundle; use the version you downloaded.

```sh
# replace <tag> with the tag you downloaded: the certificate names that tag,
# so a signature copied from another release fails
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity 'https://github.com/biggs-100/odachi/.github/workflows/release.yml@refs/tags/<tag>' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  checksums.txt
```

The certificate names the tag, so a signature copied from another release fails
here. Then check the archive you downloaded against the signed list:

```sh
# linux
grep ' odachi_0.11.40_linux_amd64.tar.gz$' checksums.txt | sha256sum -c -
# macOS ships shasum, not sha256sum
grep ' odachi_0.11.40_darwin_arm64.tar.gz$' checksums.txt | shasum -a 256 -c -
```

```powershell
# windows: compare the hash of the zip with its line in the signed list
$want = (Select-String -Path checksums.txt -Pattern 'odachi_0\.11\.30_windows_amd64\.zip$').Line.Split()[0]
(Get-FileHash .\odachi_0.11.40_windows_amd64.zip -Algorithm SHA256).Hash -eq $want.ToUpper()
# True means the zip matches the signed list
```

Each archive also carries an attestation of provenance (`v0.11.12` and later),
which names the repository, the commit and the workflow that produced it. It
lives in the repository, not in the release, and `gh` fetches it by digest:

```sh
gh attestation verify odachi_0.11.40_windows_amd64.zip --repo biggs-100/odachi
```

The three links answer three different questions: the signature says who
published, the attestation says which source built it, and the `.sbom.json`
(SPDX) says what is inside. None of them says the source was good: a signed and
attested build of a compromised tree is still signed and attested.

## What it is NOT

- It is not an agent installer or a per-harness adapter.
- It is not a TUI or an application with screens.
- It is not a proprietary memory or knowledge base: the artifacts are files you
  can read, edit and version.
- It sends no telemetry, opens no network, runs in no cloud.

## The four artifacts

| File | Owner | For |
| --- | --- | --- |
| `brief.md` | human | vision, non-goals, durable decisions |
| `odd/tasks/NNNN-<slug>.md` | agent | requirements R#, steps and history |
| `proof/NNNN-<slug>.txt` | agent | real output of the proof command |
| `odd/profile.toml` | human | 8 lines of ceremony, never of rigor |

Complete examples in `testdata/examples/`.

New repositories keep that state outside the worktree. `brief.md`, the fence,
`docs/next-session.md`, durable memories and repository-specific review config
live as project-scoped Engram documents (cached at `.git/odachi/project/` and
shared with `engram sync` or Engram Cloud); the profile lives in
`~/.odachi/profile.toml`; the full odachi guidance lives in each chosen client's
user-level runtime section; and `proof/` moves to `.git/odachi/proof/`. Only
`odd/tasks/NNNN-<slug>.md` stays in the repository so the plan is readable
without odachi and a collaborator without the binary sees no odachi files. A
repository that still carries the previous tracked artifacts keeps reading them
until it is migrated.

The task document is numbered because the number is how odachi knows which
feature is current. A project that keeps another shape - ODD names a feature
without a number - can keep it: odachi does not read, rename or migrate those
files, and `doctor`, `start` and `summary` say which ones they are, so the two
memories live in the same folder without either pretending the other is not
there.

`proof/` is **generated evidence**, not versioned: the proof carries the hash of
the tree that produced it. The verdict is evidence too, and it lives in the
clone's store (`.git/odachi/reviews/`), outside the worktree: the file name *is*
the tree it judges, so storing it cannot change the tree, and no ignore rule has
to keep it out.

A proof is a green run: `check --run` writes `proof/NNNN-<slug>.txt` only when
the command exits 0. A failed run leaves `proof/NNNN-<slug>.failed.txt` instead,
with the tree, the command, the exit code or the timeout, and the whole output,
because the one-line message the gate prints is not enough to diagnose a test.
Its first line is `# failed <tree>`, which no proof starts with, so the gate
refuses it by construction and `--proof` names it instead of reading it. A green
run removes a stale failed file: `proof/` never shows a failure beside the proof
of the tree that passed. In CI the file rides along with `proof/`, which the
workflow uploads even when the gate fails.

The header may also carry `# covers R1 R2`: the requirements the run **claims** to
prove. It is a claim the agent writes, not evidence the command produced -the suite
does not know which requirement a test belongs to, and the gate treats it that way:
a close whose proof does not declare a requirement says so and stays ready. Read it
as a promise a reviewer can challenge, never as a certificate.

The folder is generated evidence and does not travel with the repository: `/proof/` sits
in the `.gitignore` `init` writes. It keeps one file per feature, and the next run of the
same feature rewrites it. `odachi clean` reports it and never removes it, because the
clone's store keeps the verdict -the claim, named after the tree- and this folder keeps
the output that claim is about.

Review and verify never trust a prompt to confine the model. `odachi review` materializes
the candidate as a read-only view from Git objects with an ordered path manifest beside
it; `odachi verify` and declared checks use the same view as a scratch, minus sensitive
paths, with installed dependency directories (`node_modules`, `.venv`, `vendor`) linked
read-only instead of copied and a receipt beside the candidate naming what was linked,
skipped or missing. A missing prerequisite is `unverified`, never a measurement on the
live tree, and cleanup refuses symlinked or foreign roots and never follows a link into
the workspace. Verifier and declared-check probes run through a probe runner with a clean
allowlisted environment, an output-and-process-tree-CPU progress watchdog and one bounded
retry; a stalled or missing prerequisite becomes `unverified` with a receipt under
`.git/odachi/probes/`.

Sensitive paths share one policy: `.env`, `.env.*`, `.envrc`, `.netrc`, `auth.json`,
credentials, key files and private directories such as `.ssh`, `.aws`, `.gnupg` and
`secrets` are omitted from the review view and the verifier/check scratch, listed as
omitted in the view manifest or scratch receipt, and excluded from review prompt diff
content (the path name stays with a sensitive-path omitted line). `odachi start --brief`,
`odachi review --attach` and `odachi evidence` refuse a sensitive path before reading or
writing it. Diagnostic lines redact the user's home as `~` and credential-shaped values as
`[redacted]`; raw proof and command output are never rewritten. Diagnostic and status lines
printed by review, verify, evidence, doctor and summary redact credential-shaped values as
`[redacted]` at the CLI boundary while preserving exact actionable file paths; a frozen
candidate still held by an external process is left for the next sweep quietly instead of
printing a sharing warning.

`odachi verify` classifies the change (`prompt-contract`, `external-tool`, `user-fix` or
`code`) from the changed paths and requirement, adds the kind's evidence instruction and,
when the task document records a base, includes the changed paths and redacted baseline diff
so rewritten contract sentences are compared one by one; its notes contract asks for
`unrun: <exact command> - <why>` and `setup: <detail>` so unrun checks and prerequisite
failures stay distinct from a code refutation.

Corrections opened with `odachi plan --correction` carry a proportional authored-line
budget of `min(200, ceil(original/2))` from the feature's first close; exceeding it is
refused unless the human records a reason with `--because "<why>"`, which stays in the task
document. A `review --since` correction runs only the lenses the moved paths and the
predecessor's open findings require, names those active findings and the passes preserved
from the prior verdict in the prompt, and carries untouched prior passes into the new
verdict instead of paying for them again. A delta with no active finding and no lens evidence
keeps the zero-lens carry; any open finding re-checks its lens even when the moved paths
select no lens by themselves.

`odachi resume` derives a truthful next-session note from the newest task document,
proof, verdict, verification, open questions and installed version; `--write` saves it as
`docs/next-session.md` with the store backup, and `doctor` marks that note stale when any
of those facts moves. Long proof (`check --run`), review and verify runs write a private
atomic status file with a sanitized command, pid and heartbeat under the clone's store
(`.git/odachi/status/`), clean it on exit, and `doctor` reports live, stuck or orphaned
runs and tolerates corrupt files without a daemon.

`init` takes care of that for you, and of two things that are not artifacts: it
leaves a marked block in the project's `.gitignore` (`/proof/`, `*.bak-*` and
`/docs/next-session.md`, versioned, so it survives a clone) and a rules block in `AGENTS.md` -what the
agent reads before touching anything— plus the commit-msg hook that runs
`odachi check --message` on this tree's proof. In a project without `init`, the
proof protects itself with its own `proof/.gitignore`. The verdicts need no rule:
they are not in the worktree. Evidence still does not travel with the
repository, but it can travel between clones: `odachi evidence export <tree>
--out <file>` in one clone and `odachi evidence import <file>` in another
deposit the verdict, verification, proof, and sidecars at the paths this
clone's gate reads, after validating the bundle whole. Nothing imported is
executed, and bytes already present are skipped and named, never overwritten.

Before rewriting one of your files, `odachi` keeps the previous version so `undo`
can go back. Those versions live in the clone's store,
`.git/odachi/backups/`, preserving the artifact's path, not beside `brief.md` or
the task docs. The ones an older release left in `.odachi/backups/` or beside the
artifact are still read, and `odachi undo --collect` (or `odachi store move`)
moves them into the store without rewriting them: they keep their bytes and date,
and a second run does nothing.

Nothing above has a lifetime of its own. `odachi clean` reads the clone and prints
a map: each class of file, who wrote it, how many files and bytes it holds, and
what the run would do to it. `--apply` keeps the newest ten review records and the
newest five versions of each file, empties `.git/odachi/scratch/` -where an agent
writes the note it is working with, never in the tree- and touches nothing else:
`proof/`, the plan, the client choice and the rest of `.git/` are named and left
alone. `--apply --legacy` also removes the notes an older agent left loose in the
git directory, after naming them. A class the run cannot read stops it before the
first file: deleting on a partial view is how a tool loses evidence.

## The skills, in your agent

There are bundled skills for the situations a project meets, and `odachi init`
already leaves them where your agent looks for them. `odachi pack` copies them
to another client, another folder or another scope, for everything `init` does
not do. Each one is triggered by a situation, not by a command:

| Skill | When it triggers |
| --- | --- |
| `acceptance` | deciding whether something is done |
| `arch-project` | giving a codebase its shape: the kind of project, the decisions before the first file, the boundary the build enforces |
| `arch-tauri` | a Tauri v2 desktop project, new or restructured: Rust core, thin commands, generated contract, verified UI |
| `bootstrap` | starting a project from scratch, or explaining what odachi is |
| `commits` | what goes into a commit, how to split it, what the message says |
| `container-craft` | a Dockerfile, a compose file, `docker run`, an image tag or registry, a container that died at 3 a.m. |
| `data` | saving, migrating, reading or deleting data: owner, lifetime and backup |
| `data-analyst` | analysing a dataset, defining a metric, a SQL question, reading a result or reporting a finding |
| `db-craft` | a schema, a migration, a query or a transaction on a SQL database: Postgres first |
| `design` | designing a screen, iterating artboards, syncing the design system |
| `drive` | working inside an odachi project: which verb at each moment and how to close a feature |
| `go-tests` | Go tests, golden files or Bubbletea flows |
| `measure` | when a number is about to be taken, or when a document claims one: write the criterion before the run |
| `motion-graphics` | a title card, a stat, a chart, a logo sting, kinetic type, or a short video where the movement carries the message |
| `office-peru` | when a public servant in Peru writes a document, research or report with AI and needs the rule, the evidence and the version history to hold |
| `process-mining` | discovering, checking or improving a process from event logs: variants, bottlenecks, rework, conformance, XES/OCEL |
| `pull-request` | a change goes to a PR or the diff passes 400 lines |
| `role-craft` | a new professional: interview, sources and a probe |
| `security` | input, permissions, a secret, a dependency, a log or a failure |
| `shape` | a request does not fit in one reading: explore before the brief |
| `ship` | something is ready for another person to use |
| `skill-craft` | writing a new skill or fixing one that is not used |
| `skill-improve` | a skill is not used, grew too long or the agent does not load it |
| `slices` | splitting a large request, or when the code no longer fits in one read |
| `tests` | what a change tests: the failing test first, the code after |
| `triage` | several bugs, a backlog or a report that repeats |
| `tui-design` | a terminal interface, a panel, a rail, a status bar, a prompt; a TUI that looks busy, flat or generic |
| `ui-craft` | a screen, landing page, dashboard or component's craft and numbers |
| `writing` | a message, a PR, a comment or documentation someone will read |

`bootstrap` is the entry point, and it is the only one that lives in
`~/.agents/skills` and not in the project: it teaches how to start in an empty
folder, and in an empty folder there is no project to put it in yet. The rest are
the craft a project carries, and `init` copies them to `./.agents/skills`. That folder is the convention the Agent Skills standard asks
for, so clients odachi does not know can find it; it also travels with the
repository, and that is why the content of somebody else's repo is untrusted
input. `bootstrap` teaches the first cycle -`init` creates the repository,
`start` asks the human, `drive` plans a step and `check --run` closes with the
first proof- and it only explains it: the agent runs the commands.

`odachi init --skills home` leaves them all in `~/.agents/skills` and writes
no copy in the project; it is for one copy per machine. The flag is a decision and
not a one-time order: it is kept in the clone's store, and a later plain `init`
answers the same way. The default, for a project that never chose, is still
`project`, because the project versions the craft and the catalog stays smaller.

Supported agents:

| Agent | `--agents` | Destination |
| --- | --- | --- |
| Claude Code | `claude` | `~/.claude/skills` |
| Codex | `codex` | `~/.codex/skills` |
| Cursor | `cursor` | `~/.cursor/skills` |
| Gemini | `gemini` | `~/.gemini/skills` |
| Copilot | `copilot` | `~/.copilot/skills` |
| Qwen | `qwen` | `~/.qwen/skills` |
| Kiro | `kiro` | `~/.kiro/skills` |
| **OpenCode** | `opencode` | `./.opencode/skills` (in the project) |
| **Command Code** | `commandcode` | `./.commandcode/skills` (project) and `~/.commandcode/skills` (home) |
| **Antigravity** | `antigravity` | `~/.gemini/config/skills` (home) and `./.agents/skills` (project) |

Without `--agents` it installs into the agents it detects: those with a config
folder in your home, OpenCode or Command Code if the project has
`.opencode/` or `.commandcode/`, and Antigravity when `~/.gemini/config/` exists.
It never deletes anything, backs up what differs
and does not repeat what is already identical.

### Subagents: the worker, the verifier and the reviewer

`init` also writes three native subagents per client: `odachi-worker`
(implements one bounded step), `odachi-verify` (verifies without editing) and
`odachi-reviewer` (answers the review prompt reading only the frozen candidate).
They are not picked with a key: the main agent invokes them when `slices`
triggers. The parent passes them the task doc, the step, the edit surfaces, the
commands and the exact skill paths; they return evidence and ≤2k tokens. The
parent keeps git, the gate and the vision; there is no separate orchestrator.
With `--global` the same subagents are written in the home, next to the door, so
a project that never writes `.opencode/` still has them. Command Code has no
primary-agent selector and no door: its three subagents live in
`~/.commandcode/agents/` (project copies use `.commandcode/agents/`, committed
with the repository), its tools are an explicit allowlist per role, and the
project block reaches it through the `AGENTS.md` `init` already writes.
Antigravity's door and three subagents live in `~/.gemini/config/agents/`
(project copies use `.agents/agents/`) and are selected with `/agents` or
`agy --agent odachi`; its search tools are retired, so the reviewer keeps
`read_file` only and the verifier `read_file` plus `run_command`.

### Three more ways to say where

- `odachi pack --agents standard`: not a client, the folder every client reads;
  `./.agents/skills` in the project, `~/.agents/skills` in the home. It is the
  one `init` already leaves in place.
- `odachi pack --agents opencode --scope home`: the same client, in the other
  root (`~/.config/opencode/skills`), to have one copy for all your projects
  instead of one per project.
- `odachi pack --agents claude --dest ./skills-x`: the folder you name, for a
  client that is not in the table. `--dest` and `--scope` do not go together:
  both answer "where", and two answers are no answer.

`odachi pack --agents opencode` still exists and writes to `./.opencode/skills`,
OpenCode's native folder, for when you want it there and not in `.agents/skills`.
`init` does not delete or move it: if it finds it, it names it and leaves the
project one as the `.agents/skills` one.

### Testing odachi with OpenCode

```sh
mkdir my-project && cd my-project
odachi init    # leaves the project ready in one step
odachi start   # the interview: brief.md, fence and first task doc
odachi check   # tells you what is missing and how to unblock it
```

The setup is not done until the first proof exists: `odachi check --run
"<command>"` runs the proof of the closing tree and writes its real output in
`proof/`. `bootstrap` names the cycle; the proof is what closes it.

`odachi check` answers as data when a script asks: `odachi check --json` prints one
object -`code`, `reason`, `message`, `next`, `lines`, `proof` and `files`- and
exits with the same code, so a hook or a panel reads the gate instead of parsing
English. The reason names are the contract and are pinned by literals in a test.

`odachi init` leaves the project ready in one step: the git history if it was
missing, the rules block the agent reads, the `.gitignore` block, the commit-msg
hook and the profile voice in the `AGENTS.md` block. The agent lives in your
home -one door that appears in any folder- and so does the craft: `init`
installs or refreshes the door of every chosen client in `~/.config/opencode`,
`~/.claude` and `~/.gemini/config`, its worker, verifier and reviewer, the
bundled skills in
`~/.agents/skills`, and, for OpenCode, `default_agent` in
`~/.config/opencode/opencode.json` (or the `.jsonc` you already have), so a new
session starts as odachi; a default you picked before is named, never replaced.
For Command Code it writes the three subagents in `~/.commandcode/agents` and
never a primary agent or a door, and `--model commandcode=<id>` writes the root
`"model"` of `~/.commandcode/settings.json` without touching its other keys.
For Antigravity it writes the door and the three subagents in
`~/.gemini/config/agents`; its model is chosen in its own CLI, so `--model` does
not write it. Open Antigravity with `agy`: the block reaches it, its skills can
live in `~/.gemini/config/skills` through `odachi pack --agents antigravity`,
the door is selected with `/agents` or `agy --agent odachi`, and the reviewer
runs with `odachi review --exec "agy --agent odachi-reviewer --model {model}"`.
For each chosen client `init` also keeps a short marked runtime section in its
user-level instruction file: `~/.config/opencode/AGENTS.md`,
`~/.claude/CLAUDE.md`, `~/.commandcode/AGENTS.md` and `~/.gemini/AGENTS.md`. The
section names the client, its door or subagents and its reviewer/verifier
commands; bytes outside its markers are preserved, a differing file is backed
up before the update, and `odachi doctor` names a missing or stale section.
Command Code has no verified headless reviewer command; its section names its
subagents and the agent tool instead.
The project keeps no agent file: a copy an older release wrote there is named by
`init` and by `doctor`, and deleting it stays your call.

A project that carries its own copy of the craft keeps it: `odachi init --skills
project` is the explicit pin, stored in the clone's store
(`.git/odachi/agents.toml`), and a bare `.agents/` is not it -that folder belongs
to other tools too-. The default is one copy per machine in `~/.agents/skills`,
which is also what a folder with no history gets: the rules here, the agent and
the craft where every folder reads them.

`--agents opencode` installs the door only for OpenCode and stores the choice;
`--agents commandcode` installs only Command Code's subagents;
`--agents antigravity` installs only Antigravity's door and subagents; `init`,
`start`, `level` and `doctor` respect it, and the files of the client you do not
choose are not deleted: they simply stop being written. Without a file, the default is
still `both`, which means every client in the table.

Adopting odachi in a repository that already lives is the same job as starting
one: `AGENTS.md`, the `.gitignore` block and the hook in the tree, the craft and
the agent in the machine. `--skills project` brings the craft into the project and
is stored, so a later plain `init` honours it. A project that already carries that
copy keeps it -`./.agents/skills`- so the inference never moves a project that
adopted odachi the old way.

`odachi role` follows the same scope: a role's skill is written where the craft
lives -`./.agents/skills` in a project that carries it, `~/.agents/skills` when the
project keeps it in the machine- and `odachi role` reads the same folder when it
says whether a role is up to date. Before, the skill landed in the project whatever
the scope, and that one folder was what made the next `init` install the whole
curriculum in a project that keeps it in the machine.

Open the project with OpenCode and that is it: the block names `~/.agents/skills`
and the agent loads the skill it needs from there. `pack` is for taking the
skills to another client's native folder, or to wherever you say.

Your own skill goes where the scope says: `odachi skill new <slug> --scope project`
writes `.agents/skills/<slug>/SKILL.md` in this project, and `--scope home` writes
`~/.agents/skills/<slug>/SKILL.md` once per machine. The `SKILLS.md` of that folder
is updated with it, and the curriculum odachi ships is not touched.

## Ceremony and voice

Two different things, with different owners.

The **profile** is the ceremony the binary enforces: how much it asks, how much
it prints, what counts as proof. It lives in `odd/profile.toml`, `odachi
start` writes it with your answers and the binary reads it. The agent does not
read it: it cannot loosen or change a gate.

Without a file, the default profile is `novato`. `start` does not raise it to
`senior` just because there is a `.git`: `init` is the one that creates that
repo. `senior` is earned with `odachi level --to`, or inferred from a brief the
person already brought.

The **voice** is how deep the agent explains while it works: `novato` teaches
the craft step by step, and `senior` leads with the decision and explains its why
and its cost in fewer lines. Both name and define a concept the first time it
appears and say what an answer changes before asking. It lives in the last
section of the `AGENTS.md` block, `## How you speak`, and in the native agent
the door in the home hands over to.
`odachi init` writes the `novato` voice if there is no profile yet, and
`odachi level --to <profile>` changes the profile and that section
together —and nothing else in the block—.

The native agent has one copy per chosen client, in the home. The **door** is
`~/.config/opencode/agents/odachi.md` and `~/.claude/output-styles/odachi.md`,
with the worker, the verifier and the reviewer beside it: one per chosen client,
and the one that runs in any folder, not only the one that ran `init`. If the
folder has the `odachi` block it reads it and adopts its voice; if not, it loads
the entry skill and guides you to start a project. It is short on purpose: it does
not repeat the rules, it only says where they are. `doctor` tells you if it is
missing or stopped matching, and the command is `odachi init`.

The **project** copy -`.opencode/agents/odachi.md` and
`.claude/output-styles/odachi.md` in the tree- is what releases before 0.32
wrote. This version writes no agent file in the project, no command refreshes or
deletes one, and `init` and `doctor` name the files an older release left, so
deleting them is your decision. `--agents` selects the clients of the door; it does not put a copy
back in the project.
per-profile personas from v0.10.0 remain as
leftovers: `init` names them and does not delete them, they are yours.

## Review: mandatory when on

`odachi review` prints the review prompt for the candidate —brief, changed paths
and diff— and chooses the lenses from the evidence of the change: none if only
documents were touched, `reliability` if there is logic, all four if the diff
touches security, identity, money, data shape, a public contract, concurrency or
the machinery that publishes it. You do not choose the ceremony; the change asks
for it.

```sh
odachi review                            # the prompt, to paste into your agent
odachi review --exec "agent {prompt}"    # or have it run it: prompt on stdin and in {prompt}
odachi review --exec "cli --model {model} {prompt}"   # and with the session's model
odachi review --exec "cli {prompt} > {verdict}"       # if its stdout is noisy, it writes the answer
odachi review --runs 3 --exec "agent {prompt}"        # three answers per lens, filed as one verdict
odachi review --attach verdict.json      # or save what it answered
odachi review --fill --attach answer.json  # merge missing rows from an answer already written
odachi review --show                     # which verdict exists, and whether one is due
odachi review --since <tree> --show      # price a correction delta instead of the whole feature
```

One answer is one draw of one judge, and a reviewer's answers vary between runs: the
same clean code scored 10, 1 and 4 findings in three draws. `--runs N` asks each lens
N times (1 to 10) and files the union as one verdict. A defect is identified by its
file, bytes, lens, place and severity -never by the sentence that describes it-, so a
second draw that names the same defect pays one row, and a row one draw saw stands: the
other draws being quiet is one sample each, not an acquittal. The verdict records how
many answers paid each lens, and `--show` prints it. Asking for three on a lens that
already has one pays only the two missing: the union can only add findings, so drawing
again can never turn a `changes_requested` into an `approved`. A draw that does not
answer leaves the ones that did, and the run names the draw it lost and the top-up that
pays the rest.

The prompt has a home. The printed form writes it into the clone's store as
`reviews/<tree>.prompt.md`, beside the verdict it will judge, and names it on
stderr: stdout carries the prompt alone, because a pipe into a reviewer must carry
nothing else. An agent that needs the prompt on disk -to hand it to a subagent,
say- uses that path instead of picking a folder, and `proof/` keeps meaning "the
output of `check --run` for this tree".

A reviewer answers on stdout, unless the command names `{verdict}`: then odachi
creates that file empty under `answers/` in the clone's store, the reviewer writes
the JSON there, and stdout becomes diagnosis only. That is for a command that
prints banners, spinners or its own logs. The path is quoted the way `{prompt}` is,
the file is emptied before each lens group runs, and it is removed once read; one
left empty is refused rather than read from stdout, and one that cannot be removed
is named.

`--show` also answers whether this tree asks for a review at all: it names the
lenses and the reason -a path, or added lines that touch concurrency or secrets-
or says none is due because only documents changed. The secrets signal reads real
credential shapes (provider prefixes like `sk-...` or `ghp_...`, bearer headers,
`api_key = ...`, `TOKEN=...` and quoted assignments); metric identifiers such as
`Tokens:`, `token_count` or `tokenBudget` and token words inside prose strings do
not fire it, and an added line can opt out with `odachi: no-secret`. Review once per tree: a
causal `BLOCKER` earns one correction and one re-review; `WARNING` and
`SUGGESTION` go to the task doc and do not earn another round.

`--exec` waits for the reviewer up to `--timeout`: the default is 600 seconds,
growing ten seconds per KB once the prompt passes 32 KB, and the review lane has
no silence clock, so a CLI that waits on a remote model and prints only when the
answer is ready is not cut early. An answer refused for missing rows stays in the
store, `--show` names it, and `--fill --attach <file>` merges a finished answer
into the kept one without running a reviewer.

The reviewer is a reader: the prompt says everything it needs is inside, so it
must not run commands, edit files or read others. A reviewer that does puts its
transcript in stdout, and stdout is the verdict unless the command named
`{verdict}`; the retry asks it again with no tools. And a change the evidence
asks nothing of is named as such -`this change asks for no lens: documents only`,
with `--lens all` to ask anyway- : `already has a verdict` is only said when it is
true.

`odachi init` installs `odachi-reviewer` for the clients that have subagents: a
reviewer that cannot read, run or edit, so the rule above is a capability instead
of a request. Run the review with it:

```sh
odachi review --exec "opencode run --agent odachi-reviewer --model {model} --file {prompt} \"Answer the review prompt in the attached file.\""
odachi verify --exec "opencode run --agent odachi-verify --model {model} --file {prompt} \"Answer the verification prompt in the attached file.\""
```

The reviewer answers the JSON from the prompt alone; `review.toml` still decides
which model judges each lens. The verifier reads the whole task document and
answers each requirement with probes; a named risk owes that independent record
before a mode-on close.

`{model}` is the model this session is using, so `--exec` can judge with the
same one you are talking to. The order is `--model`, then `ODACHI_MODEL` —any
host can set it—, then the OpenCode session. When the placeholder is there and
no model resolves, the review stops before starting the reviewer and names
`--model`; it never picks a fallback. A command without `{model}` runs exactly as
before, and the verdict records the command that really ran. With `--attach` or
`--fill`, `--model` names the judge of an answer already written and overrides
the answer's declared attribution; without the flag a usable declared model
stands, placeholder names such as `unknown` count as silence, and the session
stamps or the save refuses.

A model the project's lens table chose is checked against the host's own list
(`opencode models`) before the reviewer starts: a provider the host serves but a
name it no longer lists is refused, and the refusal names the lens, the model,
the line that chose it, the session's model, the free names the host uses and the
three ways to switch. `--model` and the session's model are not refused - they
are the human's and the host's own choices -, a provider the host does not know
is left to the reviewer command, and a host that cannot answer refuses nothing.
The tool names the options and never switches by itself.

### Choosing the model of each lens

`odd/review.toml` names a model per lens, so the cheap model carries the
cheap lenses and the expensive one runs only where you put it:

```toml
mode = "on"

[lenses]
risk = "provider/expensive"
reliability = "provider/cheap"
```

The review groups the required lenses by model and runs one reviewer per group —
one group is one call you pay for. The verdict stores which model judged each
lens, `review --show` prints that plan before anything runs, and a lens with no
entry is left to the reviewer command. A second run judges only the lenses this
tree still owes and adds them to the stored verdict: the store grows by lens and
never replaces an answer that was already paid for.

A run that stops -a reviewer fails, times out or answers something that is not a
verdict- keeps the groups that already answered. The file holds what they paid
for, the message says `saved 2 of 4 lenses (missing reliability, resilience)`, and
the next `odachi review` judges only those. `review --show` calls such a file
**partial**, and with the gate on it still blocks: a partial verdict is not a
review, and `check` asks for the lenses nobody judged.

An answer that came back but cannot be read -a verdict the strict JSON refuses, an
ANSI footer after the JSON- is not thrown away either: it is written in the ignored
store under a name its own bytes decide, and the blockage names the file and
`odachi review --attach <file>`. Repair it and attach it instead of paying for the
same review twice.

The verdict and the proof both name the model behind them. A verdict by the model
that produced the proof is named as **a second reading, not a second opinion** and
the close goes through: `odd/review.toml` is the human's choice, and a project that
names one model has said so on purpose. `odachi review waive --because "<why>"`
records the human's decision that this feature lands without a verdict. That is
**disclosure, not identity**: a model name is
a declaration, and a declaration can be lied about; a verdict with no model (a
human, or one written before the field existed) is still valid.

The verdict lives in the clone's store, `.git/odachi/reviews/<tree-hash>.json`, so approval cannot
float: the file name *is* the state of the code that was approved. A causal
`BLOCKER` blocks, and to unblock it there is `odachi review --refute`: the
refuter has to cite the diff line that disproves the finding, because what cannot
be cited cannot be refuted and what is not refuted stands.

The run is bound to one candidate: the prompt and every group's verdict name the
same tree. A reviewer that edits the worktree stops the run - the answer stays
filed under the tree it judged, and the bytes now in the tree ask for their own
review - because a verdict that describes two trees describes neither.

A fix after a blocker is a correction, not a second review: `odachi review --since
<tree>` builds the prompt from what moved since that verdict and stores a verdict
that carries its rows, so every path stays answered and the run pays for the fix
alone. `odachi review --show` names the tree to pass, and a correction with nothing
to judge is refused instead of paying a reviewer for the same bytes twice.

Review is local evidence, and approval never authorises delivery. The project
switch lives in `odd/review.toml` and is written with
`odachi review mode status|on|off`. With mode on, a non-passive close without a
valid verdict for its required lenses and changed-file coverage blocks; the
commit hook runs `check --message`, reads project artifacts and the review
policy from the staged index, and enforces the same rule on the closing commit.
Proof, review and verification evidence still comes from the clone-local real
filesystem. A named risk also blocks until an independent `odachi verify` record
exists for that tree. Every strict non-passive close must carry a valid `Risk:`
line, and `Risk: none` must include a written reason: `Risk: none - <reason>`.

The verdict judges the diff the feature merges, not just the closing document.
The task doc records the commit the feature started from (`Base:`), and the gate
names `odachi review --base <sha>`. After the close, documents do not reopen it:
a release note, or a note added to the task doc, is ready with its proof because
the verdict already judged the same code. Code written after the close still
owes a verdict. A document with no steps is still an open feature and owes no
verdict yet. Without a `Base:` there is no feature-wide diff, so mode on asks
per non-passive tree. A passive tree with no feature base asks for no verdict
because there is no lens to answer.

Mode off makes review and verification optional. A missing file is still off,
but it no longer closes in silence: a ready `check` names the absence in its
report, and `doctor` warns with the remedy —a declared off stays quiet. `--require-review` requires a
valid review of the current tree, and a verdict by the model that produced the
proof is named as a warning rather than refused. When a closed feature
supplies a `Base:`, that includes a passive closing tree: its verdict must judge
the feature diff even though the closing commit carries only documents. A passive
tree with no feature base, including a document-less change before one is known,
still asks for no lens and no verdict. `--no-review` is an explicit one-run
bypass; neither flag changes the file. The file is versioned, so changing it
moves the tree and the proof is retaken with
`odachi check --run "<command>"`. Commit, push, pull request, merge, tag and
release remain separate human decisions.

A review can run the project's own deterministic tools before any lens reads the
candidate. `odd/review.toml` declares them, one `[[check]]` table each:

```toml
[[check]]
name     = "lint"
command  = "golangci-lint run ./..."
severity = "WARNING"
```

A check that exits non-zero, hangs past `check_timeout_s`, or names a command
nobody installed is filed as a finding in the verdict, at the severity the project
declared, and the prompt carries what the tool said so no lens pays to find it
again. A blocking severity stops the approval and a `WARNING` is recorded and
answered: what the verdict does with it is what it does with any other row. The
exit status is the whole
judgment, so declare a command that fails when the tree is bad: `gofmt -l .` lists
the files it would rewrite and exits zero, and a check that always passes is a
line of the prompt that says nothing. A tool's row cites no line:
it judged the candidate, not a place, and `odachi review --show` prints it as
`check:lint`. A blocking one is retired with `--dismiss check:lint --because
"<why>"`, the one row a person may retire without a refuter, because an analyzer
has no reasoning to refute.

The declaration travels with the repository; the agreement to run it does not. A
cloned `review.toml` runs nothing until the person who cloned it says
`odachi review checks approve`, which records the exact list in the clone's store
-a command that changes asks again-. `odachi review checks` says what is declared
and whether this clone agreed; a project that declares none runs none.

A verdict that requests changes stops the close, and that is the review saying no
rather than the review being absent. The gate prints the row it stands behind and
the row's fingerprint; `odachi review --show` prints the same identity. A person
who decides to ship anyway writes the decision down -
`odachi review waive --row <fingerprint> --because "<why>"` - and it lands in the
task document with the reason, who signed it and when. The close then goes
through, and its line keeps saying both halves: what the review asked for and
that the human waived it. The decision answers that row and only that row: another
tree, changed bytes or a new finding ask again.

Declare a floor after the debt is paid, not before: a check at `CRITICAL` blocks
every review the day it is written, so a tree that already fails the linter stops
being approvable by anyone, and the backlog becomes a wall. Pin the ruleset in the
tool's own file (`.golangci.yml`, `.eslintrc`, whatever it reads) instead of
inheriting the defaults of the installed binary: a default that moves with an
upgrade would start blocking trees nobody touched. This repository does exactly
that: `.golangci.yml` names the five linters, `lint` is declared at `CRITICAL` in
`odd/review.toml`, and a teammate needs `golangci-lint` on the `PATH` -without it
every review here carries a row saying the command could not run, which is the
honest answer and not a pass.

The same holds for the dependencies. `govulncheck ./...` is a second check at
`CRITICAL`: it reads the vulnerability database, follows the code's call graph and
fails only when the candidate calls something a CVE affects. It needs the network
on the machine that runs the review -the database is not vendored-, so a review on a
disconnected machine fails that row instead of passing it, and the way past is a
refutation with the reason written (`--dismiss check:govulncheck --because`). This
repository asks for the Go release that has the fixes: raising the `go` directive in
`go.mod` is how the backlog was paid before the row was declared.

## CI: the gate from the base ref

A local hook can be skipped, and a change can edit the fence it must obey. In CI,
`check --fence-from <base>` reads the fence from that ref, not the worktree, and
the proof names it.

CI does not enforce local review evidence: the verdict and verification live in
the clone's store, and evidence about a tree cannot live inside that tree
-committing it would change the tree it names-. A clean CI runner has no clone
store and makes no reviewer or verifier model calls, so every gate command passes
`--no-review` explicitly. This one-run bypass leaves the base fence and proof in
force and keeps CI deterministic; no second model vendor is mandated
(`docs/decisions/0056-review-mode-blocks-locally.md`). `--base <base>` compares
the changed paths against the base, so the fence meets the change instead of the
checkout's own HEAD. Build the gate from the base ref, not the candidate:

```sh
git worktree add ../gate "$base"
(cd ../gate && go build -o /tmp/odachi ./cmd/odachi)
/tmp/odachi check --fence-from "$base" --base "$base" --no-review --run "go test ./..."
```

The same judgement from the machine that pushes is `check --ci`: it resolves the base once
-`origin/HEAD`, then `origin/main`, then `origin/master`- and reads both the fence and the
compared paths from it. Reproduce the gate with
`odachi check --ci --no-review --run "go test ./..."`, so the answer before the
push is the answer the workflow will give.
It never fetches. The gate works offline on purpose, so the run and the proof name the ref
they read: a stale `origin/main` is a green about an older base, and `git fetch origin` is
what makes it current. It takes no `--base` or `--fence-from` beside it, and a clone with no
origin blocks with the command that creates the ref
(`docs/decisions/0045-the-local-run-reads-the-base-ci-reads.md`).

The fence may also not be loosened behind the brief: with `--fence-from`, when the
non-goals of the brief are the same in the base and the worktree, every base rule
must survive with at least its paths and dependencies. A new list of non-goals may
bring a new fence -`odachi start` writes both- but a fix cannot move the policy it
must obey. Whitespace, comments and a rewritten outcome are not a new policy. An
unreadable candidate fence blocks, because it is the policy after the merge.

`.github/workflows/gate.yml` is the only workflow that judges a tree. Its `gate`
job runs on ubuntu, macos and windows; each builds odachi from the base ref,
reads the fence from it, compares the changed paths against it, and keeps its own
proof. The base is the PR base on a pull request and `github.event.before` on a
push, because `origin/main` after checkout is the pushed commit itself. `gofmt`,
`go vet`, the race detector and the `goreleaser check` are jobs of the same
workflow, so one file defines green. No second workflow runs the suite; a tag
still runs it in `release.yml` before publishing.

A proof is written when the run exits 0. A failing command leaves
`proof/<feature>.failed.txt` with the whole output, and the gate prints the last
line and the path. When the gate blocks for another reason -the fence, an open
question- the proof of that green run is still uploaded. The workflow file itself
is not trusted: `.github/CODEOWNERS` asks for an owner review of `.github/` and `odd/`, and a
pull request can edit the workflow it runs under until a second reviewer exists.

`main` takes a change only through a pull request whose four checks passed. The
policy lives in `.github/main-ruleset.json` and is applied by
`scripts/protect-main.ps1` (idempotent; needs `gh` with admin): it requires the
pull request, the four job names in `gate.yml`, and no force push or deletion.
No approval is required, because a solo maintainer cannot approve their own pull
request; CODEOWNERS still asks for one on `.github/` and `odd/`.

`ODACHI_NO_SETUP=1` makes the installers leave only the binary — no home door, no
default agent — which is what a shared runner wants. A missing file at a valid
ref is "no fence"; a ref that does not exist blocks, because a typo must not turn
the gate off.

## Contributing

A stranger should get from zero to a merged pull request by reading three files:

- [CONTRIBUTING.md](CONTRIBUTING.md): the loop, the gate, the commit shape and
  the size.
- [AI_POLICY.md](AI_POLICY.md): what to disclose, and why the human owns the
  result.
- [SECURITY.md](SECURITY.md): report privately, never in an issue.

The issue forms ask for the version and `odachi doctor`; the feature form also
asks for the problem, the outcome and the non-goals. The pull request template
asks for the proof, the risk and the rollback. `main` only takes a pull request
whose four checks passed, and the gate keeps the failed output when it does not.

## Status

Pure domain in `internal/domain/...` with an import guard, and adapters in
`internal/adapters/...`. The surfaces are the ones `odachi --help` lists, and a
test fails when one of them stops appearing there; the suite is green on Linux,
macOS and Windows, and ubuntu repeats the internal suite with the race detector.
This file keeps no count of packages or verbs: a number in prose is a claim nobody
repeats, and it rots in a week.

Published releases and what changed in each one: [CHANGELOG.md](CHANGELOG.md) and the
[releases page](https://github.com/biggs-100/odachi/releases). This file does not
name the newest for the same reason. The one-line installation is tested against
the real release, not a fixture: `scripts/install.sh` runs over `file://` against a
tarball the test builds, and `scripts/install.ps1` runs the same way on Windows,
with a shim answering for cosign, so what the tests measure is the installer's
decision and not sigstore's cryptography.

The release **signs the checksums, ships an SBOM per archive and publishes a
provenance attestation**, which names the repository, the commit and the workflow
that produced each file:

```sh
gh attestation verify odachi_<version>_windows_amd64.zip --repo biggs-100/odachi
```

There is **no Homebrew tap**: it is added when it exists, not before.

## License

MIT. See [LICENSE](LICENSE).




