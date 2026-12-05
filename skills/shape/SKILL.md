---
name: shape
description: Trigger: when a request does not fit in one reading, or before the brief of a feature whose edges are not decided. Explore first, then declare.
---

## When

A request arrives and you cannot say, in one sentence, what has to exist, what it
must not touch and how the human will know it worked. Or the human asks for
something whose edges they have not decided yet. Both are the same moment: the
brief would be written with the least information the feature will ever have.

Not for a request already shaped by a brief, a one-line fix, or work whose fence
is obvious: there `drive` is enough.

## Rules

- Explore before you declare. Read the code the request names, run the command
  that fails, look at the data. Three reads that end in "now I know what to
  build" are cheaper than a brief that has to be rewritten.
- **The domain comes before the boundary.** Before the brief, ask what happens,
  who decides, what the business refuses, and what its words mean. Three answers
  place the work: core -what makes it different-, supporting -needed-, generic
  -reuse or buy-. The output is three lines for the brief.
- **One word, one meaning, per context.** If one word means two things, that is
  two contexts and the brief names both; if two words mean one thing, pick one.
- **The smallest change that satisfies the requirement.** Before you declare,
  name what the change reuses, what it adds (files, dependencies, abstractions)
  and what it deletes. A file or an abstraction needs a reason; an abstraction
  needs a second caller, not a guess about the future.
- **Wait for three.** Copy until the same pattern appears three times for the
  same reason -one decision would change every copy at once- and extract then. A
  wrong abstraction costs more than the duplication it replaced; if it is already
  wrong, inline it back first.
- **The props test.** Props that describe the situation -mode, variant, isSpecial- mean similar things merged; props that describe what is rendered mean the abstraction is sound.
- **A screen has a system before it has a page.** Ask which components exist, which page
  is the golden one, and what UI is legacy; `arch-project` owns the tokens and the check.
- Ask the human the question the exploration opened, not the seven questions of
  the interview. One question per real fork; what cannot be answered now is
  recorded with `odachi ask`.
- Do not write the brief for them. Draft it and hand it over: the human owns
  `brief.md` and the agent proposes.
- End in `odachi start --brief <path>`. The draft may live anywhere; the run
  records it as `brief.md`, together with the fence and the task doc, and that is
  the moment the feature exists. Exploration is not a verb and writes no artifact.
- The fence is not shaped by convenience. What exploration found useful but out
  of scope stays out and goes to the "Not included" list.
- **A non-goal says when it comes back.** Every entry in the brief's "Not
  included" names the condition that reopens it, not only what stays out:
  a measurement, a second caller, a version. "Payments" waits forever;
  "payments, when a second tenant pays" has an answer somebody can check.
- If exploring does not end, stop and say what you learned: an exploration
  without an end is a feature nobody planned.

## Output

The draft it hands over: the outcome in one sentence, the observable done-when, the non-goals with the path each one protects and the condition that reopens it, the decisions taken with their reason, and the domain in three lines -the core, the words it uses, the contexts it names. The questions exploration opened that nobody answered, recorded with `odachi ask`, and the `start` command that records the brief.

## Never

- Write code, a test or a plan step before `start` recorded the brief.
- Answer your own question in the brief and call it the human's decision.
- Turn exploration into a phase, a verb or a document: the artifact is the brief.
- Declare a feature whose outcome you still cannot observe.
