# The design system a screen comes with

A new screen is not a page: it is a set of decisions that already exist, or it is
a new system waiting to be copied. An agent copies what it sees, so the screen
starts from what the repository can show it and from what the build refuses.

## The readable half

- **Tokens, by role.** One file holds the raw values, in the DTCG format
  (`.tokens.json`); every name says when to use it, not what it looks like:
  `color.action.primary`, not `blue-500`. A hue tells the agent what it sees; a
  role tells it when to reach for it, and it follows the theme on its own.
- **The catalog.** Every component with its name, purpose, variants, states, and
  when not to use it. An agent that knows what exists reuses it; one that does
  not builds a second version of the button.
- **The golden page.** One real page, compiled and in the suite, that shows the
  composition -who owns the spacing, the heading hierarchy, the form pattern-.
  Components alone do not make a page coherent; the layout grammar is the half a
  library never carries.
- **The gap ledger.** One file where the agent records the need the system cannot
  express. The count measures the system, not the agent: a gap that repeats is a
  component missing from the catalog.

## The enforceable half

The order is strongest first: **impossible** -the API cannot express the error-,
**caught** -a check fails the build-, **derived** -the document is generated and
goes stale-, **stated** -a sentence a person or an agent follows-. Write a rule at
the weakest level that can hold it, and never at prose when a check can see it.

- **One rule engine, four surfaces.** The same check runs as a tool the agent can
  call, as a CLI, as a pre-commit hook, and as a required CI check. Only the last
  does not depend on somebody choosing to run it.
- **Start with color.** No raw hex, no default palette class, the semantic token
  or nothing; spacing and radius follow when the tokens can answer every question
  the check asks. Tokens nobody can name make lint invent what it cannot verify.
- **Ban the legacy import at compile time.** An agent browsing the repository
  cannot tell the current components from the old ones; a folder it can reach is
  a pattern it will copy.
- **The agent games checks.** It tries suppression comments, casts and deleting
  the failing test: forbid suppressions in changed files and flag deleted tests
  for a person.

## The order

1. **Measure before writing a rule**: raw values, duplicate components, overrides.
   A contract nobody counted is a sentence that reads well and lies.
2. Tokens, then the catalog, then the golden page, then the lint as a required
   check, then the ledger.
3. **Measure again**: token escapes, duplicate primitives, reworks per task. A
   count that rises is the system getting worse, whatever the page looks like.

## What not to do

- **A document that restates the tokens.** A copy that drifts, and an agent
  applies a stale sentence with confidence.
- **A rule only prose can see when a check can see it.** The prose is for the
  decisions -one accent per screen, no shadows for elevation- that no check can
  decide.
- **Let the agent invent because the system cannot express the need.** It stops
  and records the gap; the decision belongs to whoever owns the system.
- **Ship the components without the golden page.** Consistent parts, incoherent
  pages, and no example for the next agent to copy.
