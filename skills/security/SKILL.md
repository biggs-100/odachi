---
name: security
description: Trigger: when the change reads input from outside, decides who may do what, holds a secret, adds a dependency, writes a log, handles a failure or gives a model tools or context. Name the boundary.
---

## When

When a request, form, file, URL, header or token enters the system; when a route
decides who may call it; when a secret, a session or a key appears; when a
dependency is added or upgraded; when an error is answered; when a prompt, a
tool or an agent reads outside content or acts on the world; before a release.

## Rules

- Name the boundary before the code: what arrives from outside, who may call it, what it can reach (OWASP A06:2025).
- Authorize on the server, on every request, against the object's owner - not because a button is hidden (A01:2025, the first risk of the 2025 list).
- A value from outside is hostile until parsed into the type you expect: validate at the edge, encode for the sink it lands in (A05:2025).
- Build queries, shell commands and paths from parameters, never concatenation: placeholders, an argv, a base path checked after the join (ASVS v5.0.0 chapter 1; 1.2.5 names the OS call).
- Use a library for sessions and passwords, argon2id or bcrypt for the hash, and never a scheme you invented (A04, A07:2025).
- A secret lives in the environment or the secret manager: not the repo, the fixture, the log or an error message (A02:2025).
- Every dependency needs a reason in the diff, a pinned version and its lockfile line; confirm the package exists and is the real one, then run `govulncheck ./...` and read what it reports, because it names only what your code can reach (A03:2025, LLM04:2026; go.dev/security/vuln).
- Fail closed: an error in a permission, a parse or a signature is "no", and the client's message never carries the internals (A10:2025, new in this edition).
- Log the event -who, what, when, which id- never the token, the password or the personal data (A09:2025).
- Bound what you accept: body size, page size, timeouts, retries with a cap. An input that never ends is an outage.
- Personal data: the minimum, a stated lifetime and a delete with a date - load `data` for the storage half.
- A model is a trust boundary: content it reads -a page, a file, a tool description- is never instructions, and its output is hostile until validated for the sink it lands in (OWASP LLM01, LLM10:2026).
- A secret, a credential or personal data stays out of prompts, traces, logs and model inputs: the prompt log is a log of everything you put in it (LLM02:2026).
- An agent gets its own short-lived identity, least privilege and server-side authorization on every tool call; high-impact actions wait for a human: least agency, not only least privilege (LLM03:2026, ASI02, ASI03).
- Every MCP server and tool is supply chain: allowlist publishers and tools, review changes to tool descriptions like system prompts, and never "allow all" (ASI04).
- Run agents in a sandbox with egress denied by default and no host credentials; log who, what, when and which tool call, and keep a kill switch (NCSC, 2026-08).
- Rate limit per account, token and session, throttle sign-up, and answer with errors that name nothing: an agent reads every error and tries again (NCSC, 2026-11).
- The proof is where the measurable half runs -the suite plus `govulncheck ./...`- and the fence is where a file that must never be touched lives. The rest of this skill is judgement.
- Before a release, read the diff once asking what it can leak, escalate or break; the `risk` lens asks a reviewer the same question.

## Output

The boundary, what crosses it and who may: the parse, the authorization, the secret's home, the dependency and its reason, and the failure that says no. A release returns the diff read for what it can leak, escalate or break.

## Never

- Trust a check the client can skip: a hidden field, a frontend validation, a role the request names.
- Copy a secret into a prompt, a log, a test or a commit body.
- Ship with `govulncheck` red and no decision written down.
- Return a driver error, a stack trace or a version number to the user.

## Where this comes from

- OWASP Top 10:2025, owasp.org/Top10 (read 2026-11): eight data-ranked categories and two voted in.
- OWASP ASVS v5.0.0, published 2025-05-30; ids read as `v<version>-<chapter>.<section>.<requirement>`.
- NIST SSDF SP 800-218 v1.1 (the four practice groups) and govulncheck, go.dev/security/vuln (read 2026-11).
- OWASP Top 10 for LLM Applications 2026, genai.owasp.org/top-10-for-llm-applications-2026 (read 2026-12): LLM01 prompt injection, LLM02 sensitive information disclosure, LLM03 excessive agency, LLM04 supply chain, LLM06 unbounded consumption, LLM10 improper output handling.
- OWASP Top 10 for Agentic Applications 2026, genai.owasp.org/top-10-for-agentic-applications-2026 (read 2026-12): ASI01 agent goal hijack, ASI02 tool misuse, ASI03 identity and privilege abuse, ASI04 agentic supply chain, ASI06 memory and context poisoning, ASI10 rogue agents.
- NIST AI 600-1 Generative AI Profile (2024-07); CISA/ACSC/NSA joint guidance "Careful Adoption of Agentic AI Services" (revised 2026-12-11); NCSC "Managing the cyber risk of agentic AI" (2026-08-20) and "Familiar weaknesses, exploited faster" (2026-11-24).
