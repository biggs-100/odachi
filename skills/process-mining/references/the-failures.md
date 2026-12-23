# The failures: symptom, cause, fix and the page that decides it

Start here when a result looks wrong, too clean, or nobody trusts it. Each row
names the page that owns the rule.

## The log is wrong

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| One "case" has thousands of steps | Overloaded or missing case ID (one customer or one system ID used as case) | Choose the real case key, composite key if needed; validate 20 cases | `references/event-log-engineering.md` |
| Many variants and nonsense throughput times | One real case split into several IDs, or several cases merged | Build a case crosswalk; never merge by name or approximate time | `references/event-log-engineering.md` |
| Events at the same timestamp, order looks flattened | Form-based capture or batch save | Recover order from source or mark events as concurrent | `references/event-log-engineering.md` |
| Negative durations, events before the case starts | Inadvertent time travel, mixed time zones or formats | Normalize to one time zone; reject unparsable rows with counts | `references/event-log-engineering.md` |
| Timeline has no events for weeks | Missing extraction windows, system outage, wrong filter | Check source totals per period and extraction query | `references/event-log-engineering.md` |
| Same step has five names ("Approve", "Approval", "Approved") | Synonymous or polluted labels | Mapping table to canonical business activity names | `references/event-log-engineering.md` |
| One activity name hides different steps | Homonymous label | Split into distinct labels | `references/event-log-engineering.md` |
| Case count exploded after a join | One-to-many join without aggregation | Aggregate the many side first; compare `COUNT(*)` before/after | `references/event-log-engineering.md` |
| Wait times are underestimated, rework disappears | Only completion events or only final status stored | Keep lifecycle states; if absent, state the blind spot | `references/event-log-engineering.md` |
| Many cases end without a terminal event | Open cases at cutoff or missing source system | Mark open cases and report them separately | `references/event-log-engineering.md` |
| An important step is missing | Work happens by email, phone, spreadsheet or another system | Name the blind spot; consider task mining or another source | `references/event-log-engineering.md` |
| Timestamps look right but are not the event time | Using load/update date instead of event date | Find the actual event column in the source | `references/event-log-engineering.md` |

## The model lies

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| "Spaghetti" map nobody reads | Full log shown at 100% with no filtering or abstraction | Filter by variant/activity coverage; cluster; abstract; show how many cases remain | `references/discovery-and-conformance.md` |
| Beautiful model that explains nothing / flower model | Judged by fitness alone; Inductive/Heuristic with default noise | Report precision, generalization and simplicity; tune noise threshold; compare algorithms | `references/discovery-and-conformance.md` |
| Alpha Miner produces an unsound model | Alpha cannot handle loops of length 1-2, invisible or duplicate tasks, noise | Use Inductive Miner or Split Miner for real logs | `references/discovery-and-conformance.md` |
| Conformance says 0.9 but deviations are unexplained | Aggregate fitness hides bad cases; token replay heuristic | Inspect worst cases with alignments; report share of perfectly fitting traces | `references/discovery-and-conformance.md` |
| Filtered map shows times from all cases | Filtering only the DFG visualization, not the log | Recompute on the filtered log; state the filters | `references/discovery-and-conformance.md` |
| Conformance disagrees with the business rule | Wrong reference model or outdated policy | Rebuild the normative model with the process owner | `references/discovery-and-conformance.md` |
| A "violation" turns out to be allowed | Legitimate exception not classified | Classify exception vs anomaly vs violation with the rule and context | `references/discovery-and-conformance.md` |
| Declarative model has too many constraints | `min_support`/`min_confidence` too low; noise | Raise thresholds; validate each constraint | `references/discovery-and-conformance.md` |
| Alignments never finish | Long traces, complex model | Use decomposed alignments, prefix alignments or token replay first | `references/discovery-and-conformance.md` |
| Events touch several objects and the model is nonsense | Forcing a single case notion | Build an OCEL 2.0 log and use OCPM; flatten only as a named view | `references/ocel-and-advanced.md` |

## The numbers lie

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| Average cycle time looks fine, the process is slow | Mean hides a heavy tail | Report n, p50, p90, p95, min, max | `references/performance-and-kpis.md` |
| "The bottleneck is activity X" but changing X does not help | Long edge = wait caused by queue/calendar/capacity elsewhere | Decompose wait vs work; validate cause against source evidence | `references/performance-and-kpis.md` |
| The bottleneck disappears when segmented | Simpson's paradox / case mix | Compare segments explicitly | `references/performance-and-kpis.md` |
| Rework rate is inflated | Legitimate repetition (second approval, re-test) counted as defect | Read reason codes and confirm with the owner; split the two | `references/performance-and-kpis.md` |
| Automation rate suspiciously high | Bots not flagged; shared logins; system user counted as human | Audit `resource`; build a bot flag and state its rule | `references/performance-and-kpis.md` |
| Cycle time drops at the end of the period | Open cases excluded or truncated | Mark open cases; compare equal elapsed periods | `references/performance-and-kpis.md` |
| Before/after comparison shows no effect | Process or system changed in between, different window, different filter | Re-run with the same definition and window type; write the baseline | `references/performance-and-kpis.md` |
| A tiny variant drives the whole average | Rare but extreme cases | Report both with and without it, and investigate it | `references/performance-and-kpis.md` |
| The process looks perfect | Only the happy path or one system was extracted; unlogged work missing | Check coverage against source totals; ask the front line | `references/event-log-engineering.md` |

## The project dies

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| Many dashboards, no change | No decision, no business question | Stop and define the decision, the owner and the KPI before extracting | `references/methodology-and-governance.md` |
| Findings repeat every year | No implementation owner | Name the owner, due date and re-measurement plan in the deliverable | `references/methodology-and-governance.md` |
| Nobody trusts the data | No validation session with the process owner; missing blind spots not disclosed | Run the 20-case review and publish assumptions and limits | `references/methodology-and-governance.md` |
| The area denies the findings | Political resistance, no sponsor | Bring the sponsor and the process owner early; separate exception from violation | `references/methodology-and-governance.md` |
| Project stalls in data preparation | Extracting from production, no staging, no modular queries | QA/staging extraction, modular event discovery, probe the size first | `references/methodology-and-governance.md` |
| Tool bought, nobody uses it | Tool-first, no use-case portfolio or CoE | Prioritize by value x feasibility; train business readers | `references/methodology-and-governance.md` |
| Value cannot be shown | No baseline and no re-measure | Measure before, act, re-run, report the realized delta | `references/performance-and-kpis.md` |
| Analysts and business speak different languages | No glossary or shared KPI definitions | Agree activity names and KPI definitions with the owner | `references/event-log-engineering.md` |
| Pilot works, scaling fails | No governance, no reusable pipelines, one hero analyst | Standards, CoE, templates, pipeline tests, enablement | `references/methodology-and-governance.md` |
| Data access takes months | No data owner in the team | Bring data owner and sponsor from day one; state the exact columns needed | `references/methodology-and-governance.md` |

## Privacy and delivery fail

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| Someone can identify an employee or patient in "anonymous" data | Trace re-identification; mapping key still linked | Pseudonymize, minimize, control the key, apply k-anonymity/t-closeness/DP if publishing | `references/event-log-engineering.md` |
| A report names individual performance | Resource-level output shared without a lawful, agreed purpose | Aggregate by role or team; remove names from slides and extracts | `references/event-log-engineering.md` |
| A model cannot be reproduced next month | Manual query edits, no version of the log or code | Version SQL/code, log hash, extraction date, seeds, package lock | `references/event-log-engineering.md` |
| The reviewer asks for the source of a number | Finding without n, window, filter, denominator or log version | Use the deliverable checklist in `references/performance-and-kpis.md` | `references/performance-and-kpis.md` |
| LLM-suggested activity names or query changed the result | Generated text accepted without checking the log | Compare with source counts and 20 sample cases; verify every label | `references/ocel-and-advanced.md` |
| Prediction model looks great in test, fails in production | Random split, leakage, drift, tiny data | Time-based split, naive baseline, drift monitoring, calibration | `references/ocel-and-advanced.md` |
| The action list has no owner or metric | Analysis stopped at insight | Close with action, owner, date, baseline, re-measure | `references/performance-and-kpis.md` |
