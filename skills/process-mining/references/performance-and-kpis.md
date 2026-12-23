# Performance and KPIs: where time goes and what it costs

## 1. The time vocabulary

| Term | Meaning | How to compute |
| --- | --- | --- |
| **Cycle time / throughput time** | From the first to the last event of the case (or between two defined events) | `max(ts) - min(ts)` per case, then median and percentiles |
| **Service / processing time** | Time the activity itself takes | Needs start/end events or lifecycle timestamps; if only completion is logged, say it is unknown |
| **Waiting time** | Time between the end of the previous activity and the start of the next | Gap between consecutive events, decomposed by cause where possible |
| **Queue time** | Waiting specifically because of capacity/queue | Needs queue evidence: tickets, backlog, calendar, staffing |
| **First-time-right** | Share of cases that reach the end without rework or rework activities | Define exactly which activities count as rework |
| **Rework rate** | Share of cases with repeated activities or corrective loops | Count repetitions per case per activity; inspect reason codes |
| **Automation rate** | Share of events executed by bots/batch users | Requires a reliable `resource` and a bot flag; do not infer from names alone |
| **Conformance / compliance rate** | Share of cases or events that satisfy a named rule | Denominator and rule written next to the number |
| **Variants** | Number of distinct paths and the share of the main ones | Group traces by activity sequence |

Cycle time efficiency is useful to explain the split: processing time divided
by processing plus waiting time. It keeps the discussion on the right term
instead of blaming the longest-looking activity.

## 2. Statistics that do not lie

- **Never report only the average.** Use median (p50), p90, p95, min, max and
  n. A small share of very long cases can move the mean far from the typical
  case, and those long cases may be exactly the problem.
- Report the **denominator and coverage**: number of cases included, share of
  all eligible cases, window, filters, and log version.
- Be careful with **open cases**: a case still running at the cutoff has no
  end time. Do not treat it as a short case; mark it or exclude it explicitly.
- Be careful with **concurrency**: the time between two events may include
  waiting caused by other cases. The same activity can be slow in one variant
  and fast in another.
- **Do not compare periods with different process definitions, systems or
  extraction rules** without saying so. A process change or an ERP upgrade is a
  break in the series; segment it.
- **A long edge is a candidate bottleneck, not a proven one.** Evidence for the
  cause can come from queue data, staffing calendars, volumes and interviews.

## 3. Bottlenecks and waiting-time causes

A bottleneck is the step or resource whose capacity or delay constrains
throughput or inflates lead time. Waiting time between two activities often
has one of these causes, and each has different evidence
([Why Am I Waiting? Data-Driven Analysis of Waiting Times in Business
Processes](https://link.springer.com/chapter/10.1007/978-3-031-34560-9_11)):

| Cause | What to look for | Evidence to check |
| --- | --- | --- |
| **Batching** | Work accumulates until a batch is ready | Batch schedules, approval windows |
| **Resource contention** | Same role is overloaded by many cases | Activity volume per resource/time, queue size |
| **Prioritization** | Some cases jump the queue | Case priority, SLA tiers, ordering rules |
| **Resource unavailability** | Nights, weekends, holidays, absence | Calendars, shifts, response time by hour/day |
| **Extraneous factors** | Supplier, customer, upstream system | Segment by supplier/channel and compare |

Diagnose in this order:
1. Find the transitions with the highest total waiting time and the highest
   share of cases affected.
2. Split wait from work (if start timestamps exist).
3. Check calendar effects (business hours, weekends).
4. Check volume/capacity (events per resource per day, backlog).
5. Check case mix (the top variant may have a different path).
6. Validate with the process owner and with source-system evidence.
7. Quantify: hours or days saved per month, share of cases, cost at the
   average handling cost or the actual amounts.

## 4. Variants, happy path and rare paths

- Report: total variants, top variants by case share (with cumulative %),
  share of the main path, and how much of the volume lives in the top 80%.
- One screenshot can show "top variants covering X% of cases"; that is a valid
  filtered view only when the caption says how many cases and variants remain.
- **Inspect rare variants deliberately**: high-value cases, cancellations,
  reopened or high-risk cases usually sit there. A map that hides them can hide
  the finding.
- Segment by case attributes (region, supplier, channel, product, amount
  band). A pooled average can reverse inside every segment (Simpson's paradox).

## 5. KPI catalogue (starting points, define each one)

Common process-mining measures, as used in UiPath templates and SAP / APQC
guidance ([UiPath O2C KPIs](https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/o2c-kpis);
[UiPath P2P KPIs](https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/p2p-kpis);
[Microsoft finance templates](https://learn.microsoft.com/en-us/power-automate/process-mining-finance-ops-templates);
[APQC P2P/AP](https://www.apqc.org/How-Should-Procure-to-Pay-And-Accounts-Payable-Performance-Be-Measured-And-Improved)):

- **Order-to-cash (O2C)**: order-to-payment cycle time, variants, automation
  rate, change rate, order value, delivery delays, invoice-to-payment time,
  DSO, discount realization.
- **Procure-to-pay / accounts payable (P2P/AP)**: invoice receipt to payment
  cycle time, throughput time by item category, happy-path rate, rework rate,
  automation rate, compliance rate, first-time-right rate, payment blocks and
  time blocked, discount available vs captured, paid-on-time rate, invoice
  value.
- **Tickets / service**: resolution time, first-time resolution, reopen rate,
  handover count, queue time, SLA attainment by priority.
- **Master data / quality**: error correction loops, manual intervention rate,
  percentage of cases with a missing mandatory step.

For every KPI write: plain definition, numerator, denominator, eligible
population, exclusions, grain (case, event, item), event date, time zone,
window, source, owner and known limits.

## 6. Rework and loops

- Identify repetitions of the same activity in one case and cycles in the
  model; report how many cases repeat, which activities, and how many times.
- Separate **legitimate repetition** ("second approval after change") from
  **defect rework** ("invoice blocked and released again") with reason codes
  and the process owner. Do not label all loops as waste.
- Reopen events, cancel/recreate pairs and "change" events are often the real
  rework signal; if the system overwrites status, the log hides it.

## 7. Task mining, when the log is blind

Process mining shows the flow between systems; task mining shows what people do
inside a step from UI recordings (clicks, keystrokes, screens).
- Use task mining when the friction is in manual work across email,
  spreadsheets, portals or desktop apps, or when the process log has no detail
  inside an activity.
- Use process mining when you need end-to-end case flow, variants, conformance
  and scale.
- Combine them: process mining locates the hot spot; task mining explains the
  manual steps there and finds automation candidates
  ([UiPath](https://www.uipath.com/blog/product-and-updates/task-mining-process-mining-integration-improving-process-analysis);
  [IBM](https://www.ibm.com/think/topics/task-mining);
  [Handbook ch. 16](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_16)).

## 8. From finding to value

A finding is not a recommendation. Deliver:

1. **Finding**: what happened, with evidence: number of cases, share, median
   and p95, window, filters, severity.
2. **Cause**: why it happened, with the evidence you checked - not just a guess.
3. **Action**: change to make (rule, routing, system, staffing, automation,
   policy).
4. **Owner and date**.
5. **Baseline and target**: same definition, same window type.
6. **How it will be measured** after the change, and when to re-run.
7. **Limits**: what the data cannot show and what would falsify the conclusion.

Validate the expected benefit before promising it, and re-measure after the
change. A dashboard nobody owns does not change a process.

## 9. Deliverable checklist

- [ ] Definitions of every time metric and KPI, with numerator and denominator.
- [ ] Distribution (n, p50, p90, p95, min, max), not only the mean.
- [ ] Coverage: cases included, share of eligible cases, open cases, filters.
- [ ] Variant table with case share and cumulative share.
- [ ] Bottleneck table with wait vs work and validated causes.
- [ ] Rework table with legitimate vs defect classification.
- [ ] Compliance rules and exceptions/anomalies.
- [ ] Segments compared when the answer differs by segment.
- [ ] Actions with owner, baseline, target and measurement date.
- [ ] Explicit limitations and what would change the conclusion.
