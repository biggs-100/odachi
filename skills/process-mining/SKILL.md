---
name: process-mining
description: Trigger: a business process is discovered, checked or improved from event logs: process map, variants, bottlenecks, rework, conformance, event log design, Celonis, PM4Py, XES, OCEL.
---

## When

A process has to be discovered, checked or improved from event logs, or the event log itself has to be designed or audited: process maps, variants, bottlenecks, rework, handovers, conformance, segregation of duties, automation candidates, OCPM. A query or metric question is `data-analyst`; a schema is `db-craft`; retention is `data`. This door owns process-specific evidence.

## Rules

- **The decision first, the log second**: name the decision, the process, the KPIs, the time window, the owner and what "better" means; extraction without a question (Manifesto GP2) answers nothing.
- **One case is one ___**: write the case definition in one sentence and validate 20 cases end to end; never use an ID that changes during a case, and use OCEL/OCPM when events touch several objects.
- **Three columns are mandatory and typed**: case id, activity and timestamp, non-null; one time zone and full precision; activity names are stable business verbs, one per step, not status fields.
- **A log is not ready until it is audited**: reconcile case and event totals with the source, check duplicates, join fan-out, timeline gaps, zero timestamps, open cases, lifecycle and label synonyms; name every exclusion.
- **A model without quality is a picture**: report fitness/recall, precision, generalization and simplicity; never judge discovery by fitness alone, and never use a DFG as a formal model for conformance.
- **Use alignments for conformance**: they explain where and how much a trace deviates; token replay is a fast heuristic that can mislead.
- **Filter the log, not only the picture**: recompute frequencies and times on the filtered log; never drop rare variants without saying how many cases and what value they carry.
- **Never one number alone**: every KPI carries its n, coverage, window, filters and log version; use medians and percentiles, because an average hides the tail.
- **A long edge is not a bottleneck**: split waiting from work, and validate the cause - batching, contention, prioritization, unavailability - against source evidence.
- **A deviation is an exception or an anomaly**: classify it with the rule and the business context before calling it fraud or waste; test SoD and four eyes on the whole population.
- **Privacy before sharing**: remove or pseudonymise personal data, assess re-identification, and keep the mapping key under access control; never publish a raw log.
- **A finding ends in an action**: action, owner, due date, baseline KPI, measurement and a re-run; a dashboard nobody owns changes nothing.

## Decision gates

| Situation | Load |
| --- | --- |
| the process question, terms, three analysis types, DFG vs formal model | `references/foundations.md` |
| designing or extracting the log, case/activity/timestamp, joins, quality audit, privacy | `references/event-log-engineering.md` |
| choosing a discovery algorithm, reading a model, conformance, alignments, SoD | `references/discovery-and-conformance.md` |
| cycle time, waiting time, bottlenecks, rework, variants, KPIs, task mining | `references/performance-and-kpis.md` |
| scoping a project, PM², governance, CoE, success factors, value tracking | `references/methodology-and-governance.md` |
| several objects, OCEL 2.0, OCPM, prediction, streaming | `references/ocel-and-advanced.md` |
| tools, PM4Py or SQL snippets, datasets, learning and certifications | `references/tools-and-implementation.md` |
| something looks wrong or a result looks too good | `references/the-failures.md` |

## Output

The event log contract and its quality report; every finding with n, coverage, window, filters and model quality where a model was discovered; the prioritized actions with owner, baseline and KPI; and what the data cannot show. When the evidence is missing, return the exact question and the data that would answer it.

## Never

- Report a process insight without the source, window, filters and case definition behind it.
- Call a deviation fraud, waste or a bottleneck before classifying it and validating the cause.
- Treat a DFG, a clean-looking map or fitness alone as proof of a valid process model.
- Publish personal data, individual performance or a raw event log.
- Drop rare variants, open cases or failed checks silently.

## References

- `references/foundations.md` - what process mining is, the event log model, analysis types and perspectives.
- `references/event-log-engineering.md` - designing, extracting and auditing the event log; the 11 imperfection patterns.
- `references/discovery-and-conformance.md` - discovery algorithms, the four quality dimensions, alignments, compliance.
- `references/performance-and-kpis.md` - cycle time, waiting, bottlenecks, rework, variants, KPIs, task mining.
- `references/methodology-and-governance.md` - PM², the Manifesto, the Handbook, governance, value and privacy.
- `references/ocel-and-advanced.md` - object-centric process mining, predictive monitoring, streaming and AI.
- `references/tools-and-implementation.md` - tools, PM4Py and SQL patterns, datasets, certifications.
- `references/the-failures.md` - symptom, cause, fix and the page that owns each rule.
