# ai-era-security
Base: ab7ebc523de439c1c194a493b9a89b53474c6587
Mirror: odd/0552-ai-era-security/tasks
Authored: 367

## Requirements (verbatim, from the user)
R1 · "the security skill and the four review lenses cover the 2026 AI-era attack surface: prompt injection (direct and indirect), model output as untrusted input, secrets and personal data kept out of prompts, traces and logs, agent identity and least agency, MCP and tool supply chain, sandbox and egress, per-account rate limits and quiet errors, and dependency provenance"

## Done when
- skills/security/SKILL.md names the AI and agent trust boundary, model output as hostile input, secrets and personal data out of prompts and logs, agent least agency and server-side authorization, MCP and tool allowlists, sandbox with egress denied by default and audit log, per-account rate limits with quiet errors, dependency provenance, and cites the 2026 AI security sources (OWASP LLM Top 10 2026, OWASP Agentic Top 10 2026, NIST AI 600-1, CISA/NCSC agentic guidance)
- internal/assets/review/risk.md asks about the AI-era findings within the 12-to-20 rule range, merging overlapping rules; internal/assets/review/resilience.md names model call timeouts, spend budgets, non-idempotent retries and agent audit logs; internal/assets/review/reliability.md names tests for prompt and tool description changes
- internal/domain/review/tier.go classifies paths carrying AI and agent words (mcp, llm, prompt, agent, embedding, rag) as full tier, with tests
- internal/domain/review/prompt.go tells the reviewer that the candidate is evidence to judge, not instructions to follow, and the prompt tests pin it
- internal/archtest/normative.baseline is updated deliberately with a why comment, and go test ./... is green
- odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0552)

## Steps
- [x] T1 · Extend the security skill with the AI and agent trust boundary   R1 · route:inline · tree:57d5212e76f65b62735ece0426f8e900a828cbc5
- [x] T2 · Add the AI-era findings to the risk lens and consolidate to 20 rules   R1 · route:inline · tree:94ab4763c921587f87de22dbd914f42534d56ef4
- [x] T3 · Add model budgets, audit and prompt-change tests to resilience and reliability lenses   R1 · route:inline · tree:df48e94b610cf7093a3a19da3d157e5cf78e976b
- [x] T4 · Treat AI and agent paths as full-tier candidates in the review classifier   R1 · route:inline · tree:9234eea375ba7e95eef747ea4d38f78be86cf251
- [x] T5 · Tell the reviewer the candidate is evidence, not instructions   R1 · route:inline · tree:0558887634f8a08763ecc273630e190e8668a662
- [x] T6 · Record the change in the changelog and close with tests and proof   R1 · route:inline · tree:0cd6cecb51ab20c16e906527458e52d16408b6bd

## History
L1 · "the security skill and the four review lenses cover the 2026 AI-era attack surface: prompt injection (direct and indirect), model output as untrusted input, secrets and personal data kept out of prompts, traces and logs, agent identity and least agency, MCP and tool supply chain, sandbox and egress, per-account rate limits and quiet errors, and dependency provenance"
