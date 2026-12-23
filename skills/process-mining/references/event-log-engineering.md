# Event log engineering: design the log, then trust it

An event log is a data contract, not a CSV. Every analysis downstream is only
as truthful as the case, activity and timestamp definitions behind it. The
Manifesto calls event data first-class citizens: trustworthy, complete, with
well-defined semantics and handled safely for privacy (GP1), and extracted from
questions (GP2) ([Manifesto](https://www.vdaalst.com/publications/p658.pdf)).

## 1. The event log contract

Write this down before extracting anything, and keep it beside the analysis:

| Field | Definition | Required |
| --- | --- | --- |
| Process | The process and its boundary in one sentence | yes |
| Case | The sentence "one case is one ___" and the exact key (including composite key) | yes |
| Activities | The business activity vocabulary, with the system-to-label mapping | yes |
| Timestamp | Which column, which event it represents, time zone, precision | yes |
| Lifecycle | Whether start/complete are separate and how they are represented | when available |
| Resources | Person, role, team, bot or system; how bots are flagged | when available |
| Case attributes | Snapshot at event time versus current value | when used |
| Window | Exact start and end (half-open), extraction date, cutoff for open cases | yes |
| Source | Tables, joins, filters, script version and data owner | yes |
| Exclusions | What was removed and why, with counts and value | yes |

Expected source items come from the practitioner best practices BP1-BP13:
formulate the analytical angles with stakeholders, balance data minimization
with extraction efficiency, estimate size and time, extract from QA/staging when
possible, modularize event discovery, harmonize timestamp format, currencies and
units, account for ERP customizations, keep business context, use meaningful
event names, add sanity checks, modularize logs by analytical scope, split
attribute types and consider ancillary analytics
([Process Mining Handbook ch. 7](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_7)).
The logging guidelines GL1-GL12 add clear semantics for reference and attribute
names, explicit qualifiers for imprecision and uncertainty, partial ordering of
events, and regular automated consistency checks
([Extracting event data from databases](https://pure.tue.nl/ws/files/3972633/355574242355225.pdf)).

## 2. The case definition decides what the process is

- Write the sentence out loud: **"one case is one ___"**. Examples: one sales
  order item, one invoice, one purchase requisition item, one hospital stay.
- Validate it on 20 random cases end to end with the process owner. If one
  case contains two real instances, or one instance appears as two cases, the
  definition is wrong before any chart is made.
- Never use a value that changes during the case (status, department, current
  owner, date) as the case id. A stable composite key is acceptable if it is
  documented (`order_no || '-' || line_no`).
- When one event genuinely touches several objects (order, invoice, shipment,
  payment), do not force one `Case ID`: represent the objects and their
  relationships in an OCEL 2.0 log and use object-centric process mining
  ([OCEL standard](https://www.ocel-standard.org/);
  [OCPM survey](https://www.mdpi.com/2227-7390/11/12/2691)). Flattening an
  OCEL to one case type later is a deliberate view, not a fact about the
  process: it duplicates or loses events when objects overlap.

## 3. Activity design

- Activity names are **business verbs in the past tense or noun-verb form**
  (`Order created`, `Invoice approved`, `Payment sent`), one label per distinct
  step, stable across time and systems.
- Keep **lifecycle states separate** from activities: `start`, `complete`,
  `suspend`, `resume`, `reopen` belong in `lifecycle:transition` (or a derived
  attribute), not in the activity name. If only a final status exists, say so:
  wait time and rework will be underestimated.
- Aim for a vocabulary a business expert can read. UiPath's guidance puts the
  sweet spot around 10-20 activities: fewer gives little to improve, more
  inflates variants and complexity
  ([UiPath](https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/designing-an-event-log)).
  This is guidance, not a law: a log with 40 genuine business steps is fine if
  each step is meaningful.
- Collapse system noise into explicit activity classes, but never merge two
  activities that a human would distinguish (`Invoice approved` and `Invoice
  paid` are not one activity).
- Watch the four label diseases: **polluted** (same step, superficial
  differences), **distorted** (near-spelling variations), **synonymous** (same
  activity, different names) and **homonymous** (different activities, same
  name) ([Workflow Patterns](http://www.workflowpatterns.com/patterns/logimperfection)).

## 4. Timestamps

- Capture **event time**, not load time, update time or form-save time.
- Use **one time zone** (store UTC and keep the original local time if business
  hours matter) and a documented precision (seconds at least).
- Check for date-only values, midnight collapses, dates in 1900/1970/2999,
  future timestamps, and identical timestamps caused by batch saves or
  form-based capture.
- When timestamps are equal, do not silently sort them into the sequence the
  model expects. They may be genuinely parallel. Treat them as concurrent or
  flag the ambiguity.
- If a timestamp is missing, make the decision explicit: drop the event, flag
  the case as low quality, or impute under a written rule. Never impute silently
  and then report performance numbers as if they were measured.

## 5. Attributes

- Keep event attributes with event semantics (resource at that event, amount at
  that event, channel at that event).
- Case attributes (customer segment, supplier, product category) should be
  taken **as of the event time** when history exists; a lookup that attaches
  today's value to last year's events invents causality.
- Leave lifecycle, resource and role in their own columns so
  organizational/compliance analysis is possible.
- Do not join more rows per case than intended: an unguarded `LEFT JOIN` to a
  one-to-many table multiplies events and invents work.

## 6. Extraction pattern

One validated query per activity, unioned into a simple event table, then
enriched and validated ([ProcessMind](https://processmind.com/resources/blog/how-to-create-a-process-mining-event-log)):

```sql
-- One activity = one validated SELECT with the same columns.
WITH events AS (
  SELECT
    CAST(so.[DocumentNo] AS varchar(40)) AS case_id,
    CAST('Order created' AS varchar(100)) AS activity,
    so.[CreatedAt] AS event_ts,
    CAST(so.[CreatedBy] AS varchar(100)) AS resource,
    'SAP' AS source_system
  FROM dbo.SalesOrder so
  WHERE so.[CreatedAt] >= '2025-01-01' AND so.[CreatedAt] < '2026-01-01'

  UNION ALL

  SELECT
    CAST(di.[OrderDocumentNo] AS varchar(40)) AS case_id,
    CAST('Goods issued' AS varchar(100)) AS activity,
    di.[PostingDate] AS event_ts,
    di.[User] AS resource,
    'SAP' AS source_system
  FROM dbo.DeliveryItem di
  WHERE di.[PostingDate] >= '2025-01-01' AND di.[PostingDate] < '2026-01-01'
)
SELECT
  case_id, activity, event_ts, resource, source_system
FROM events
WHERE case_id IS NOT NULL
  AND event_ts IS NOT NULL;
```

Rules for the extraction:

- Filter by the event date window inside each activity query, not only at the end.
- Use half-open ranges: `event_ts >= :start AND event_ts < :end`.
- Count rows for each activity before and after the union and compare with the
  source system's control totals for the same filter and period.
- Reconcile eligible cases, exported cases, cases with at least one event, and
  cases reaching the terminal event.
- Keep the raw extract immutable, the transformed event log versioned, and the
  query in version control.

## 7. Quality audit: the gates before any chart

Run these checks and write their answers. A failed gate stops the analysis
until the person who owns the data decides. The checks below consolidate
[Fluxicon's data-quality checklist](https://files.fluxicon.com/Templates/Data-Quality-Checklist.pdf),
[Fluxicon's book](https://fluxicon.com/book/read/dataquality), the
[operational log-quality protocol](https://operationscoordinator.com/research/operational-process-mining-event-log-quality)
and the
[event-log creation checklist](https://processmind.com/resources/blog/how-to-create-a-process-mining-event-log).

### Gate 0 - Import and volume
- The log imports without errors.
- There are no unexpected gaps in the timeline (events over time).
- Event and case counts match expectations from the source systems.
- The earliest and latest timestamps fit the requested window; no zero dates.

### Gate 1 - Identity
- `case_id` is never null and never changes during a case.
- No case has an implausible number of steps (an overloaded case ID merges
  many real cases).
- Sample 20 cases: every one is a real, complete process instance.
- If a composite key is used, its parts and separator are documented.
- No event belongs to a case that is outside the requested population without a reason.

### Gate 2 - Time
- Null timestamp rate; date-only rate; time zone; minimum observed duration.
- Count of events with timestamps before the case's first event or after its
  last event (impossible ordering).
- Count of events sharing the same timestamp; how many cases are affected.
- Open cases at the cutoff: count, share, and how they are treated.
- Rework loops detected (same case, same activity, repeated): plausible or a logging artifact?

### Gate 3 - Vocabulary
- Number of distinct activities and top/bottom frequencies.
- Potential synonyms and homonyms; the system-code-to-business-label mapping exists.
- Activities with near-identical names or casing differences.
- Case attributes: null rate and distribution; any attribute that changed history silently.

### Gate 4 - Duplicates and joins
- Exact duplicate `(case_id, activity, timestamp)` count.
- Near-duplicates (same case and activity within seconds): rework, lifecycle transitions, or double writes?
- Row count before and after every join; unmatched rows in both directions.

### Gate 5 - Business validation
- A session with the process owner reviews the log end to end on a sample.
- Expected steps that are missing (work done in email, spreadsheets, phone)
  are listed as known blind spots.
- Each discrepancy between the expected process and the log has an explanation.

### SQL checks that work on almost any warehouse

```sql
-- 1. Mandatory columns and size
SELECT COUNT(*) AS events,
       COUNT(DISTINCT case_id) AS cases,
       SUM(CASE WHEN case_id IS NULL THEN 1 ELSE 0 END) AS null_case,
       SUM(CASE WHEN activity IS NULL THEN 1 ELSE 0 END) AS null_activity,
       SUM(CASE WHEN event_ts IS NULL THEN 1 ELSE 0 END) AS null_ts,
       MIN(event_ts) AS min_ts, MAX(event_ts) AS max_ts
FROM event_log;

-- 2. Duplicates and timestamp collisions
SELECT COUNT(*) AS duplicate_rows
FROM (
  SELECT case_id, activity, event_ts, COUNT(*) AS n
  FROM event_log
  GROUP BY case_id, activity, event_ts
  HAVING COUNT(*) > 1
) d;

-- 3. Vocabulary and suspicious case sizes
SELECT activity, COUNT(*) AS n
FROM event_log
GROUP BY activity
ORDER BY n DESC;

SELECT case_id, COUNT(*) AS steps
FROM event_log
GROUP BY case_id
ORDER BY steps DESC
LIMIT 20;

-- 4. Cases without a terminal activity (fill in the terminal set)
SELECT COUNT(DISTINCT case_id) AS cases_without_terminal
FROM event_log
WHERE case_id NOT IN (
  SELECT case_id FROM event_log WHERE activity IN ('Payment sent', 'Order cancelled')
);

-- 5. Open cases at the cutoff and first/last event dates per case
SELECT MIN(first_ts) AS first, MAX(last_ts) AS last,
       SUM(CASE WHEN last_ts >= TIMESTAMP '2025-12-31 00:00:00' THEN 1 ELSE 0 END) AS touching_cutoff
FROM (
  SELECT case_id, MIN(event_ts) AS first_ts, MAX(event_ts) AS last_ts
  FROM event_log GROUP BY case_id
) c;
```

Adapt syntax to the engine (`TIMESTAMP '...'` is standard; SQL Server uses
`CAST('...' AS datetime2)`). The point is the questions, not the dialect.

## 8. The 11 event log imperfection patterns

From Suriadi et al., as published by the [Workflow Patterns Initiative](http://www.workflowpatterns.com/patterns/logimperfection)
and summarized in the [Process Mining Handbook](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_6):

| # | Pattern | What it looks like | Detect | Repair or mitigate |
| --- | --- | --- | --- | --- |
| 1 | **Form-based Event Capture** | Several events recorded when a form is saved share one timestamp; order is flattened | Groups of events with identical timestamp for one case | Aggregate them, or recover order from form data; say the ordering is not observed |
| 2 | **Inadvertent Time Travel** | A timestamp is slightly wrong because of proximity (events just after midnight dated the previous day) | Durations that are negative or suspiciously tiny; events at day boundaries | Recompute from precise source time or flag |
| 3 | **Unanchored Event** | Timestamp format differs across sources; date parsed as text or wrong time zone | Nulls, unparsable values, years like 1900/1970/2999 | Normalize format and time zone; reject unparsable rows with counts |
| 4 | **Scattered Event** | One recorded event omits information about other events that happened | Known steps absent from the log | Check other tables or systems; do not invent the missing events |
| 5 | **Elusive Case** | Case id values do not link events to their real case | Events not linked to a case; one case with a huge number of steps | Rebuild the key or a crosswalk; validate 20 cases |
| 6 | **Scattered Case** | Events of one case are split or attributed inconsistently | Same logical case under several IDs | Build a case crosswalk rather than merging by name or time |
| 7 | **Collateral Events** | Numerous events describe the same step | Repeated consecutive events; redundant statuses | Collapse into one event or filter with a documented rule |
| 8 | **Polluted Label** | Structurally equal names differ in superficial detail (case, spaces, prefixes) | Group normalized labels and see collisions | Normalize to a canonical activity name |
| 9 | **Distorted Label** | Two labels are syntactically/semantically close but not equal | Similarity review of the vocabulary | Map to one label after human confirmation |
| 10 | **Synonymous Labels** | The same activity has different names | Vocabulary review with the process owner | Mapping table |
| 11 | **Homonymous Label** | Different activities share one name | One label appears in contexts that differ in meaning | Split into distinct labels; never aggregate them |

The MDPI review maps these patterns to concrete data-quality issues
([Event Log Data Quality Issues and Solutions](https://www.mdpi.com/2227-7390/11/13/2858));
the FLAWD language formalizes them for simulation and testing
([ACM JDQ](https://dl.acm.org/doi/full/10.1145/3743144)).

## 9. Filtering and granularity

Three primitive preprocessing operations: **selection** of traces,
**clustering** of cases into sub-logs, and **abstraction/aggregation** of events
([Extracting and Pre-Processing Event Logs](https://arxiv.org/html/2211.04338v1)).
Trace clustering and trace/event-level filtering are the most used preprocessing
techniques in the literature ([Event Log Preprocessing for Process Mining: A
Review](https://www.mdpi.com/2076-3417/11/22/10556)).

Common filters:
- **Activity-based**: keep a subset of activities (e.g., the most frequent).
- **Variant-based**: keep the most frequent variants or those covering a
  percentage of cases.
- **Arc-based**: remove low-frequency directly-follows edges.
- **Time/attribute-based**: restrict to a period, region, amount band, branch.
- **Abstraction**: group fine-grained events into business-level activities.

Rules:
- Apply the filter to the **log** before computing frequencies, times or
  conformance, so every number and the picture describe the same cases.
- Always report how many cases and events remain, and what share of cases the
  excluded ones represented.
- Never drop rare variants silently: rare paths often carry fraud, exceptions,
  high-value cases or the actual problem. Keep the full log untouched and show
  the filtered view as a view.
- Fix granularity to the question. Fine-grained input can be abstracted into
  several views; one fixed granularity cannot answer every question
  ([Granularity in Process Mining](https://ceur-ws.org/Vol-2938/paper-PROBLEMS-40.pdf)).
- Remember that `pm4py` and commercial tools may compute DFG filters at
  visualization level; recompute the numbers on the filtered DataFrame.

## 10. Privacy and access

- A trace is often unique: even with names removed, sequential event data is
  vulnerable to re-identification. One study reports that potentially all cases
  of public event logs could be re-identified with background knowledge
  ([Quantifying the Re-identification Risk of Event Logs](https://pmc.ncbi.nlm.nih.gov/articles/PMC7266437)).
- Pseudonymization is not anonymization while the mapping key exists. Keep
  the mapping outside the analysis dataset and restrict access to it.
- Prefer aggregated outputs, minimal columns and row-level masking; consider
  k-anonymity, t-closeness and differential privacy for publication, and tools
  such as PC4PM or ELPaaS
  ([PC4PM](https://ceur-ws.org/Vol-2973/paper_261.pdf);
  [differentially private release](https://www.sciencedirect.com/science/article/pii/S0306437922001399)).
- Under GDPR, technical anonymization is only one part of compliance: lawful
  basis, purpose limitation, data-subject rights and accountability still apply
  ([Responsible Process Mining](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_12)).
- General personal-data discipline (identifiers, minimization, access logs,
  disclosure control) lives in `data-analyst`'s ethics page; process mining
  adds the trace re-identification risk and the fact that an event log often
  identifies employees.

## 11. Event log quality report (the deliverable)

Include:
- The contract table and the exact source queries.
- Each gate with its answer, the counts behind it, and pass/fail.
- Each imperfection pattern found, how it was repaired or why not.
- Exclusions and known blind spots (unlogged work).
- Privacy decisions and who approved access.
- The log version/hash and the date of extraction.

If any gate fails and the data owner cannot fix it, continue only with the
affected conclusions marked as uncertain, and never hide the failure.
