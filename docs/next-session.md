# Next session

Handover written on 2026-12-15. `main` carries through **v0.77.0** (PRs
#885-#894 merged this session: the 0490-0494 stack, the v0.75.0 and v0.76.0
releases, then 0495 + v0.76.0's successor 0496 + v0.77.0). No feature
branches remain; the installed binary on this machine is **0.77.0**. The
machine global is configured: `~/.odachi/review.toml` declares mode on with
`opencode-go/muse-ember-1.1-free` for verify and all four lenses, so every
project resolves muse first and its `odd/review.toml` only as fallback.

total: 493 features · 1210 steps done of 1240 · 0 open questions

## The decision that waits

1. **Next feature candidate, in the order it was left**: (a) inspection bound
   by construction (phase 2 of "not lite": read-only candidate views the
   reviewer cannot escape, instead of a temp copy policed by prompt text);
   (b) link installed dependencies into the frozen candidate, so a check or
   reviewer can compile inside it (0492 excluded it as its own platform
   feature); (c) named model profiles, still unbuilt (no bundle of lens +
   verify + subagent models switched at once).
2. **Old project keys**: projects still carry mode/model keys in their
   committed `odd/review.toml`. They are fallback only since 0495. A doctor
   count or migration of those keys reopens when they stop being cleaned by
   hand (condition written in the 0495 brief).
3. **User's own list, other repo**: gentle-ai's `mode()` throws on a fully
   corrupt project state instead of projecting disabled. Not fail-open, but
   off-spec against gentle-ai's own "every failure projects disabled"
   principle. Raise it in that repo, not here.
4. **Next release**: owed only when `Unreleased` carries a person-visible
   change again. `v0.77.0` shipped the numbered-specs and mirroring work.

## The last three features

- **0494** generated code stops costing like source: built-in conventions
  (standard header, `dist/`/`build/` segments, `*.min.*`, lockfiles) are
  summarized in the shown diff, the floor reads no signal from generated
  files, and generic secret words need credential context while compound
  names (`api_key`) still fire bare.
- **0495** review configuration is machine-global: per-key resolution
  flag/env > clone (off only) > `~/.odachi/review.toml` > project file >
  shipped defaults, unset mode resolving on. `review mode` and the TUI hub
  write the global once; new projects are seeded silent; corrupt global
  blocks naming its path; outputs name the deciding layer.
- **0496** steps cite numbered specs (S1, S2, … by order in the feature's
  brief block) without copying text, `ask --change --spec` reopens only the
  citing steps, light features stamp S1, and task docs carry a
  `Mirror: odd/<slug>/tasks` locator with the drive skill instructing the
  agent to mirror the full doc to Engram (0496 itself lives under
  `odd/los-pasos-de/tasks`).

## Measured this session, worth remembering

- The full suite takes over 900s here: `check --run` proofs need
  `--timeout 1800`. CI gates run in parallel and take ~10 min on Windows.
- DeepSeek on OpenCode Go hit its monthly limit mid-close (0493); the agent
  once switched models without authorization. The user's standing
  instruction since then: **only `opencode-go/muse-ember-1.1-free`** for
  review/verify/exam work unless they say otherwise. Configured globally
  now, but do not treat the session instruction as license to swap models
  on failure — ask first.
- Tests that reach the machine global must pin home (`TestMain` in
  `internal/cli` and `cmd/odachi`); an unpinned leak wrote fake models into
  the real `~/.odachi/review.toml` during 0495 and was root-caused there.
- An untracked `.commandcode/` folder sits in the worktree; it is not from
  these features and was left untouched.
