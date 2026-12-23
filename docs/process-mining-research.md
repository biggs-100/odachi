# The process miner's craft: research behind the `process-mining` skill

Researched on 2026-12-23 for feature 0546, to write the skill
`skills/process-mining/`. Every source below was accessed on 2026-12-23.
The research question: what process mining is, what a senior does in this
field, which practices wrote the skill's rules, and which mistakes the skill
has to make impossible.

What a senior process miner knows, in one sentence: **the question and the
decision come before the log; the event log is a contract that must be audited
before any model is trusted; a model is judged by more than fitness; and a
finding that does not end in an owned action is only a picture.**

---

## 1. What process mining is

The canonical definition comes from the IEEE Task Force on Process Mining:

> "The idea of process mining is to *discover, monitor and improve real
> processes* (i.e., not assumed processes) *by extracting knowledge from
> event logs* readily available in today's (information) systems."
> — van der Aalst, 2012, <https://www.kdd.org/exploration_files/V13-02-07-vanderAalst.pdf>;
> Process Mining Manifesto, <https://www.vdaalst.com/publications/p658.pdf>

The starting point is an **event log** in which each event refers to an
**activity** and to a particular **case** (process instance). Events of a
case are ordered; additional attributes may name the resource, timestamp,
cost or data elements. The Manifesto states the three basic types of process
mining:

1. **Discovery**: an event log produces a model without a priori
   information.
2. **Conformance checking**: an existing model and an event log are compared
   to find deviations in both directions.
3. **Enhancement**: an existing model is extended or improved with
   information from the log (bottlenecks, service levels, throughput times,
   frequencies).

Related techniques named by the Manifesto include social-network/organizational
mining, simulation model construction, model extension, model repair, case
prediction and history-based recommendations
(<https://www.vdaalst.com/publications/p658.pdf>;
<https://cacm.acm.org/research/process-mining>).

The reference model is: models specify processes; software systems support,
configure and implement them and record events; process mining analyzes those
events against models (Figure 1 in
<https://vdaalst.com/publications/p685.pdf>).

In Spanish, IBM defines *minería de procesos* as applying specialized algorithms
to event-log data to identify trends, patterns and details of how a process
runs (<https://www.ibm.com/es-es/think/topics/process-mining>); Google Cloud
places it at the intersection of data science and business process management
(<https://cloud.google.com/discover/what-is-process-mining?hl=es>).

### 1.1 What is not process mining

| Adjacent discipline | What it does | Difference from process mining |
| --- | --- | --- |
| Business intelligence | Aggregated KPIs and dashboards | BI measures numbers; process mining reconstructs paths, variants and deviations per case |
| BPM / process modeling | Defines the to-be process | Process mining discovers the as-is and checks the to-be against evidence |
| Data mining | Finds general patterns in data | Process mining is process-centric: case, activity, timestamp, model |
| Task mining | Analyzes UI logs of user interactions (clicks, keystrokes, screens) inside a task | Process mining covers end-to-end case flow across systems; task mining covers work inside a step (<https://link.springer.com/chapter/10.1007/978-3-031-08848-3_16>; <https://www.ibm.com/think/topics/task-mining>) |
| Automation / RPA | Executes automation | Process mining finds where to automate and monitors the result; robotic process mining analyzes UI logs to find automatable routines |

### 1.2 The event log anatomy

Definitions from the Manifesto, van der Aalst's overview and the XES standard:

- **Event** - atomic granule of activity, no duration; carries a timestamp.
- **Case / process instance** - one execution of the process; the `case_id`
  groups events. Examples: a loan application, an invoice, an order item, a
  hospital admission.
- **Trace** - the ordered sequence of events of one case.
- **Variant** - a distinct trace sequence; its frequency is the basis of
  variant analysis.
- **Activity** - the business step; its label has to be stable and readable.
- **Resource** - person, team, role, bot or system that performed the event
  (`org:resource`, `org:role`, `org:group`).
- **Lifecycle** - `lifecycle:transition` distinguishes start, suspend, resume,
  complete.
- **Case attributes** - order value, supplier, country, channel.

The XES 2.0 / IEEE 1849-2023 standard defines the XML grammar and extensions
(<https://www.xes-standard.org/_media/xes:xesstandarddefinition-2.0.pdf>;
<https://standards.ieee.org/ieee/1849/10907>). XES certification levels:
A (case and activity names), B (+ event types and timestamps), C (+ resources),
D (+ attributes of standard extensions)
(<http://xes-standard.org/certification>).

OCEL 2.0 is the object-centric standard (<https://www.ocel-standard.org/>;
<https://www.ocel-standard.org/2.0/ocel20_specification.pdf>): events, typed
objects, event-to-object relationships with qualifiers, object-to-object
relationships, and attributes that can change over time. OCEL 1.0 was released
in 2020; OCEL 2.0 is the more expressive successor.

### 1.3 Four perspectives

1. Control-flow: order of activities, choices, loops, concurrency.
2. Time/performance: waiting, service, cycle time, bottlenecks.
3. Organization: resources, roles, handovers, segregation of duties.
4. Data: attributes that segment and explain behavior.

Predictive process monitoring adds the forward-looking perspective: next
activity, outcome and remaining time (<https://link.springer.com/article/10.1007/s44311-024-00002-4>;
<https://link.springer.com/chapter/10.1007/978-3-031-08848-3_10>).

---

## 2. Event log engineering and data quality

### 2.1 The contract

Before extracting: the process boundary, the sentence "one case is one ___",
the activity vocabulary and system-to-label mapping, the exact timestamp and its
time zone, lifecycle handling, resource and bot flags, case attributes as of
event time, the exact window (half-open), sources, owner, exclusions and
privacy authorization.

This follows the Manifesto's GP1 (event data are first-class citizens:
trustworthy, complete, well-defined semantics, safe) and GP2 (log extraction
should be driven by questions), the logging guidelines GL1-GL12
(<https://pure.tue.nl/ws/files/3972633/355574242355225.pdf>), and the
practitioner best practices BP1-BP13
(<https://link.springer.com/chapter/10.1007/978-3-031-08848-3_7>).

### 2.2 The 11 event log imperfection patterns

Suriadi et al. identified eleven patterns across real industry logs, published
by the Workflow Patterns Initiative
(<http://www.workflowpatterns.com/patterns/logimperfection>) and in
*Event log imperfection patterns for process mining*
(<https://www.sciencedirect.com/science/article/pii/S0306437915301344>):

1. Form-based Event Capture - events captured by a form share the save timestamp.
2. Inadvertent Time Travel - timestamp slightly wrong due to proximity.
3. Unanchored Event - timestamp format differs from what the tool expects.
4. Scattered Event - one recorded event omits information about other events.
5. Elusive Case - case id does not correctly link events to their case.
6. Scattered Case - events of one case are recorded inconsistently/split.
7. Collateral Events - numerous events describe the same step.
8. Polluted Label - structurally same values differ in exact text.
9. Distorted Label - labels syntactically/semantically similar but not equal.
10. Synonymous Labels - same activity, different names.
11. Homonymous Labels - different activities, same name.

The review *Event Log Data Quality Issues and Solutions*
(<https://www.mdpi.com/2227-7390/11/13/2858>) maps these to data-quality
categories, and FLAWD formalizes them to simulate and test detection
(<https://dl.acm.org/doi/full/10.1145/3743144>).

### 2.3 Checklist and checks

Fluxicon's checklist asks: no import errors, no gaps in the timeline,
expected amount of data, expected attribute distributions, no unexpected
case sizes, expected timeframe with no zero timestamps, no unexpected
ordering, and a data validation session with the domain expert
(<https://fluxicon.com/book/read/dataquality>;
<https://files.fluxicon.com/Templates/Data-Quality-Checklist.pdf>).

The operational protocol adds: reconcile eligible cases, exported cases,
cases with at least one event and cases reaching a terminal event; sample
cases back to source records and source records forward into the log; record
original timestamp, time zone, precision, extraction time and transformations;
check lifecycle states; classify each defect by the conclusions it can
distort (<https://operationscoordinator.com/research/operational-process-mining-event-log-quality>).

The event-log creation checklist adds: start with case id, activity and
timestamp; stable case ids; consistent activity names; check timestamps are
event time, one time zone, full precision; review duplicates and missing
values; document extraction
(<https://processmind.com/resources/blog/how-to-create-a-process-mining-event-log>).

SQL checks used in the skill:
- mandatory columns, null counts, min/max timestamp;
- duplicate `(case_id, activity, timestamp)`;
- activity vocabulary and top/bottom frequencies;
- cases with implausible step counts;
- cases without a terminal activity;
- open cases at the cutoff.
See `skills/process-mining/references/event-log-engineering.md` for the
queries and the six gates.

### 2.4 A case is one ___ and the case notion trap

Wrong case definitions cause variant explosion, nonsense throughput and
bottlenecks in the wrong place. Validate 20 cases end to end. For processes
where events touch several objects (order, invoice, shipment, payment), the
single-case assumption is unrealistic
(<https://link.springer.com/article/10.1007/s41060-023-00427-3>): use
OCEL 2.0 and OCPM rather than duplicating or losing events.

### 2.5 Filtering

Three basic operations: selection, clustering, abstraction
(<https://arxiv.org/html/2211.04338v1>). The preprocessing review finds trace
clustering and event/trace filtering the most used techniques
(<https://www.mdpi.com/2076-3417/11/22/10556>).
Filters must be applied to the log, then frequencies and times recomputed;
filtering only the displayed DFG yields misleading diagnostics
(<https://vdaalst.com/publications/p1101.pdf>). Never drop rare variants
silently: they often carry fraud, exceptions and high-value cases.

### 2.6 Privacy

Event logs carry personal data; traces are highly unique, and re-identification
with background knowledge is realistic - the study on individual uniqueness
suggests potentially all cases of public event logs may be re-identified
(<https://pmc.ncbi.nlm.nih.gov/articles/PMC7266437>).
Pseudonymization is not anonymization while the key exists. Techniques for
publishing include k-anonymity, t-closeness, differential privacy, and tools
such as PC4PM or ELPaaS
(<https://ceur-ws.org/Vol-2973/paper_261.pdf>;
<https://www.sciencedirect.com/science/article/pii/S0306437922001399>).
GDPR obligations (lawful basis, purpose limitation, data-subject rights,
accountability) survive technical anonymization
(<https://link.springer.com/chapter/10.1007/978-3-031-08848-3_12>).
General personal-data discipline is `data-analyst`'s ethics page.

---

## 3. Methodology

### 3.1 PM²

*PM²: a Process Mining Project Methodology* (van Eck, Lu, Leemans, van der Aalst,
CAiSE 2015) has six stages, with iterations across 3-5
(<https://leemans.ch/publications/papers/caise2015eck.pdf>;
<https://link.springer.com/chapter/10.1007/978-3-319-19069-3_19>):

1. Planning - select the process, derive research questions from goals, form
   the team.
2. Extraction - determine scope (granularity, period, attributes,
   correlations), extract event data and models, transfer knowledge.
3. Data Processing - create event logs as views (case notion, event classes),
   clean and filter.
4. Mining & Analysis - discover, check conformance, enhance, measure.
5. Evaluation - diagnose, verify and validate with experts, derive improvement
   ideas or new questions.
6. Process Improvement & Support - implement changes and support operations.

### 3.2 Process Mining Manifesto guiding principles

- **GP1** Event data should be treated as first-class citizens.
- **GP2** Log extraction should be driven by questions.
- **GP3** Techniques should support concurrency, choice, sequence and loops.
- **GP4** Events should be related to model elements (replay, conformance,
  enhancement).
- **GP5** Models should be treated as purposeful abstractions of reality.
- **GP6** Process mining should be a continuous process.

(<https://www.tf-pm.org/upload/1580737648848.pdf>;
<https://www.vdaalst.com/publications/p658.pdf>)

### 3.3 Practitioner best practices BP1-BP13

From *A Practitioner's View on Process Mining Adoption, Event Log Engineering
and Data Challenges* (<https://link.springer.com/chapter/10.1007/978-3-031-08848-3_7>):
explicitly formulate the analytical angles with stakeholders (BP1); balance
data minimization with extraction efficiency (BP2); estimate extract size and
time (BP3); extract from QA/staging (BP4); modularize event discovery (BP5);
harmonize timestamp format, currencies and units (BP6); account for system
customization (BP7); do not ignore business logic and context (BP8); use
meaningful event naming (BP9); add sanity checks (BP10); modularize logs by
analytical scope (BP11); split attributes by type (BP12); consider ancillary
analytics (BP13).

### 3.4 Team and governance

Roles: data specialist/engineer, process analyst/miner, business analyst/process
owner/SME, project and change manager
(<https://fluxicon.com/book/read/project>).
Traced to practitioner and academic reports, success depends on
cross-departmental business-IT alignment (55%), data quality (51%), clear
targets (47%), leadership commitment (42%) and dedicated resources (38%)
(<http://www.pads.rwth-aachen.de/global/show_document.asp?id=aaaaaaaabbltphd>).
Success factors and their interrelations are studied in
<https://link.springer.com/article/10.1007/s12599-024-00860-z>; organizational
setups (governance and steering, change and community management, value
management and scaling) in
<https://link.springer.com/article/10.1007/s12599-024-00908-0>; maturity in
the P3M model (<https://link.springer.com/article/10.1007/s12599-024-00882-7>).
A center of excellence is recommended for prioritization, standards and
license management (<https://www.capgemini.com/insights/research-library/process-mining-more-than-just-process-discovery>).

### 3.5 Why projects fail

The research and practitioner literature names: no owned business question,
wrong case/event definition, unreliable timestamps, incomplete or biased
sample, unlogged work, no implementation owner, political denial of findings,
sponsor departure, laborious data preparation
(<https://www.bardeen.ai/answers/why-process-mining-projects-fail>;
<https://link.springer.com/article/10.1007/s10270-023-01134-0>;
<https://research-portal.uu.nl/ws/files/227461210/978-3-031-61057-8_22.pdf>).
There is no defensible universal "X% of process mining projects fail"
statistic; consultant deck percentages usually come from general
transformation studies, not from a controlled process-mining census. Do not
repeat one as fact.

---

## 4. Discovery and model quality

### 4.1 The four quality dimensions

- **Fitness / recall**: share of behavior in the log that the model allows.
- **Precision**: share of behavior the model allows that was observed.
- **Generalization**: ability to explain unseen behavior implied by the log.
- **Simplicity**: understandability/complexity of the model.

(<https://link.springer.com/chapter/10.1007/978-3-031-08848-3_2>;
<https://link.springer.com/chapter/10.1007/978-3-642-33606-5_19>)

A model is never evaluated by one dimension: a model that allows everything
has fitness 1 and is useless; one that only allows observed traces is
overfitted and unreadable.

### 4.2 Algorithms and the evidence

| Algorithm | Guarantees / behavior | Limits |
| --- | --- | --- |
| Alpha | Discovers local constraints; simple semantics | No loops of length 1-2, no invisible/duplicate tasks, noisy, may be unsound |
| Alpha+ | Handles loops of length 1-2 | Same limits otherwise |
| Heuristics Miner | Frequency-aware, handles noise, detects short loops | No soundness guarantee |
| Inductive Miner (IM/IMf/IMd) | Block-structured process trees, sound models, handles invisible tasks; IMf filters infrequent behavior via noise threshold; IMd uses DFG and scales | Often lower precision; compute cost |
| Split Miner | Simple BPMN with balanced fitness/precision/generalization, fast, deadlock-free cyclic BPMN per authors | No general soundness guarantee |
| ILP Miner | High-quality model | Expensive, may not scale |
| POWL | Partial orders show concurrency compactly | Newer tool support |
| Declare | Declarative constraints with support/confidence | Parameter sensitivity |
| DFG | Fast overview, frequency/performance | Cannot represent concurrency; underfits; not a conformance model |

Sources: [PM4Py discovery examples](https://processintelligence.solutions/pm4py/examples/process-discovery);
[Split Miner](https://link.springer.com/article/10.1007/s10115-018-1214-x);
[discovery review and benchmark](https://arxiv.org/html/1705.02288v3).
The benchmark shows no universal winner: block-structured miners (Inductive
Miner, Evolutionary Tree Miner) score best on fitness, structure and
complexity; Split Miner gave the best balanced F-score; Heuristics Miner is
stronger on noisy real-world logs.

### 4.3 The DFG trap

van der Aalst's *A practitioner's guide to process mining: limitations of the
directly-follows graph* shows that most tools filter edges at visualization
time while computing time diagnostics on the full log, leading to misleading
results (<https://vdaalst.com/publications/p1101.pdf>). The DFG also cannot
express concurrency and tends to produce spaghetti maps. Use it for a first
look, not as the formal model for conformance.

---

## 5. Conformance checking

- **Token-based replay** replays each trace on a Petri net and counts produced,
  consumed, missing and remaining tokens. It is fast but heuristic and can
  mislead (<https://processmining.org/conformance.html>;
  <https://ceur-ws.org/Vol-2371/ATAED2019-87-103.pdf>).
- **Alignments** search for the optimal alignment between the trace and a run
  of the model under a cost function, explaining where and how much a trace
  deviates. They are the de facto standard
  (<https://wires.onlinelibrary.wiley.com/doi/full/10.1002/widm.1045>;
  <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_5>).
- PM4Py exposes `pm4py.conformance_diagnostics_token_based_replay`,
  `pm4py.conformance_diagnostics_alignments`,
  `pm4py.fitness_token_based_replay`, `pm4py.fitness_alignments`,
  `pm4py.precision_token_based_replay`, `pm4py.precision_alignments`
  (<https://processintelligence.solutions/pm4py/api/api/pm4py.conformance.html>).

**Compliance and audit**: conformance is applied to segregation of duties,
the four-eyes principle, threshold approvals and designed-process adherence.
It tests the whole population, not a sample. Examples:
[Fluxicon's four-eyes/sod filter](https://fluxicon.com/blog/2014/03/how-to-check-segregation-of-duties-with-disco);
[KPMG](https://compact.nl/articles/process-mining);
[auditing with process mining](https://www.tf-pm.org/resources/casestudy/auditing-with-process-mining.pdf).
Classify each deviation as exception (explained by policy/context), anomaly
(not explained) or violation (confirmed breach) before reporting.

---

## 6. Performance, KPIs and bottleneck analysis

- Cycle/throughput time; service/processing time; waiting time; queue time;
  first-time-right; rework rate; automation rate; conformance/compliance rate;
  variants; happy-path share; cost; resource utilization.
- Use median and percentiles (p90, p95), never only the mean; always report
  n, coverage, window and filters.
- A long edge is a candidate bottleneck, not proof. Causes of waiting time:
  batching, resource contention, prioritization, resource unavailability,
  extraneous factors
  (<https://link.springer.com/chapter/10.1007/978-3-031-34560-9_11>).
- Validate the cause with source evidence: queue/backlog, calendars, staffing,
  volumes, interviews.
- KPI sources: UiPath O2C and P2P KPI templates
  (<https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/o2c-kpis>;
  <https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/p2p-kpis>);
  Microsoft finance templates
  (<https://learn.microsoft.com/en-us/power-automate/process-mining-finance-ops-templates>);
  APQC P2P/AP measures
  (<https://www.apqc.org/How-Should-Procure-to-Pay-And-Accounts-Payable-Performance-Be-Measured-And-Improved>).
- Rework: distinguish legitimate repetition from defect rework with reason
  codes and the process owner.
- Quantify impact and re-measure after the action: owner, due date, baseline,
  KPI, measurement method.

---

## 7. Object-centric process mining and prediction

- **OCPM**: event-to-object and object-to-object relationships, object types,
  qualifiers. It addresses the single-case assumption failures. PM4Py:
  `pm4py.read_ocel2`, `pm4py.ocel_get_object_types`,
  `pm4py.discover_ocdfg`, `pm4py.discover_oc_petri_net`,
  `pm4py.discover_objects_graph`, `pm4py.ocel_flattening`,
  `pm4py.conformance_ocdfg`, `pm4py.conformance_otg`,
  `pm4py.conformance_etot`
  (<https://processintelligence.solutions/pm4py/api/api/pm4py.ocel.html>).
  Flattening to one object type is a named view: it can duplicate or drop
  events when objects overlap.
- **Predictive process monitoring**: predict next activity, outcome, remaining
  time; split by time, compare against a naive baseline, check calibration and
  drift; a prediction changes nothing unless someone acts on it
  (<https://link.springer.com/article/10.1007/s44311-024-00002-4>).
- **Streaming/process intelligence**: continuous monitoring, alerts, concept
  drift; 2026 industry reporting pushes from static reporting to real-time
  process intelligence
  (<https://www.processexcellencenetwork.com/process-mining/articles/6-trends-shaping-process-mining-in-2026>).
- **AI/agents**: a Forrester survey of 15 suppliers (reported in 2026) found
  52% average demand for process intelligence as an AI precursor versus 34%
  adoption among existing customers, "technically viable; operationally
  nascent" (<https://www.computerweekly.com/feature/Undercover-agent-Can-process-mining-police-AI-automation>).
  The 2025 Deloitte Global Process Mining Study reported 25% actively using
  AI with process mining and 74% planning to
  (<https://delivery-p141552-e1488202.adobeaemcloud.com/adobe/assets/urn:aaid:aem:f7f3dfbb-efd7-48b3-8956-86ea1e6d389a/original/as/Document_Ebook_DELO-13844_Process_Mining_Studie_Celonis_Publikation_KS3.pdf>).

---

## 8. Tools, datasets and certifications

- Open source: **ProM** (research framework), **PM4Py** (Python, AGPL-3.0,
  <https://processintelligence.solutions/pm4py/api>), **Apromore Core**
  (LGPL), OCPM tools (<https://www.ocpm.info/>).
- Desktop: **Disco** (Fluxicon).
- Enterprise: **Celonis**, **SAP Signavio Process Intelligence**,
  **UiPath Process Mining**, **Microsoft Power Automate Process Mining**,
  **IBM Process Mining**, **ARIS**, **QPR ProcessAnalyzer**, **ABBYY
  Timeline**, **mpmX**.
- 2026 comparison articles give indicative prices (Microsoft add-on around
  US$5,000/tenant/month, IBM from around US$2,885/month on-prem and
  US$4,250/month SaaS, enterprise platforms quote-only)
  (<https://resources.rework.com/tools/business-process/best-process-mining-software-2026>;
  <https://shurco.ai/guides/best-process-mining-tools>). Prices move; verify
  with the vendor.
- Choice criteria: data sources and connectors, OCEL 2.0/OCPM support,
  question type (one-off vs continuous vs automation), privacy/deployment,
  scale and skills, total cost, exportability/portability, pilot evidence.
- Public datasets: BPI Challenge logs on 4TU.ResearchData (BPI 2012: 13,087
  cases / 262,200 events; BPI 2017: 31,509 / 1,202,267; BPI 2018: 43,809 /
  2,514,266; BPI 2019: 251,734 / 1,595,923; BPI 2020; Sepsis 1,050 / 15,214;
  Helpdesk 4,580 / 21,348)
  (<https://github.com/erphq/pm-bench>; <https://www.tf-pm.org/resources/logs>).
- Certifications and training: Celonis Academy (free courses; US$75
  qualification exams; certification exams require experience)
  (<https://academy.celonis.com/pages/celonis-certifications>); Apromore
  Academy (22 modules, role-based certifications)
  (<https://apromore.com/blog/empowering-the-future-of-process-mining-through-learning-and-upskilling>);
  UiPath Academy (<https://www.uipath.com/learning/certification>); the
  open-access Process Mining Handbook
  (<https://link.springer.com/book/10.1007/978-3-031-08848-3>).

---

## 9. What a senior does (competency map)

| Dimension | Senior behavior |
| --- | --- |
| Question | Turns a vague request into a decidable question with a KPI and an acceptance criterion before touching data |
| Data | Designs the event log contract: case, activity, timestamp, lifecycle, resources, attributes, extraction queries, quality gates, lineage, privacy |
| Case | Validates the case definition on 20 real cases; chooses OCPM when the single case notion lies |
| Quality | Runs the 11-pattern audit and reconciles totals with source systems; names exclusions and blind spots |
| Discovery | Picks the algorithm and parameters by the question; reports all four quality dimensions; uses alignments for conformance |
| Analysis | Decomposes time into wait and work; finds causes of wait; classifies rework; quantifies impact |
| Compliance | Tests SoD, four eyes and thresholds on the whole population; distinguishes exceptions from anomalies |
| Business | Facilitates validation sessions; translates findings into decisions, owners and actions; manages sponsors and resistance |
| Technology | Combines SQL/Python/PM4Py with a commercial platform; understands ERP data (SAP O2C/P2P), ETL, BI, OCEL |
| Governance | Builds or uses a CoE, standards, use-case intake, enablement, privacy review, value tracking |
| Delivery | Ends with a re-measurement plan and a dashboard with an owner |

Job descriptions for senior process mining roles (EY, Capgemini, Dariel,
Boehringer Ingelheim, Honeywell, General Mills, BNP Paribas) consistently ask
for process mining tool experience (Celonis, Signavio, UiPath, etc.), SQL and
Python/ETL, case/activity/timestamp design, conformance, KPI dashboards,
OCPM, data pipelines and stakeholder facilitation.

---

## 10. Common mistakes (the catalogue the skill's failure page owns)

### Log/data
- Wrong case id: several instances merged, one instance split, id changes mid-case.
- Timestamps missing, date-only, mixed time zones, form-save time, zero dates.
- Lifecycle collapsed: only completion or final status stored.
- Activity labels: synonyms, homonyms, system codes, status as activity, extreme granularity.
- Join fan-out and duplicates; attributes copied from today instead of event time.
- Open cases and period truncation; unlogged work (email, spreadsheets, calls) ignored.
- Raw production extraction with no authorization or impact control; no lineage or reproducibility.

### Analysis
- Spaghetti map from 100% of the log; no filtering or abstraction.
- Over-filtering and hiding rare high-risk variants.
- DFG filtered visually while performance is computed on all data.
- Concluding conformance with a DFG; judging discovery by fitness alone; Alpha on noisy logs.
- Averages hiding the tail; ignoring concurrency; comparing periods without segmentation.
- Correlation presented as cause; no validation with the process owner.
- Calling a deviation fraud/waste before classification; outdated normative model treated as truth.
- Metric shopping; no pre-specified KPI; no baseline.
- Not distinguishing exception, anomaly and violation.
- Automation of an upstream defect.

### Project/governance
- No decision or business question; tool-first; no sponsor; no implementation owner.
- Nobody believes the data because there was no validation session.
- Siloed tool use, no CoE, redundant efforts, no value tracking.
- Ignoring change management.

### Privacy/delivery
- Exposing individuals' performance; raw log published; pseudonymization called anonymization.
- Findings without owner, due date or re-measurement.

---

## 11. Why the skill has this shape

Design decisions, following the repository's `skill-craft` rules:

1. **The trigger is the human's situation** - discovering, checking or
   improving a process from event logs, or designing/auditing the log - and
   names both English and tool terms (Celonis, PM4Py, XES, OCEL).
2. **The body is a door of ≤60 lines**: rules that can be violated observably
   (name the case, audit the log, report all four quality dimensions, use
   alignments, recompute on the filtered log, report n/coverage, validate
   bottleneck causes, classify deviations, protect privacy, end in an action).
3. **Depth lives in eight routed references**, each owning one kind of
   decision: foundations, event-log engineering, discovery and conformance,
   performance and KPIs, methodology and governance, OCPM and advanced topics,
   tools and implementation, and the failure catalogue.
4. **One owner per rule**: generic metric/SQL/personal-data discipline points
   to `data-analyst`; schema and transactions point to `db-craft`; retention
   points to `data`. The skill repeats only process-specific rules.
5. **Every "what the outside world is like" claim carries a source and a date**:
   XES/IEEE 1849-2023, OCEL 2.0, PM4Py 2.7.23 API, 2025-2026 industry
   surveys and 2026 tool comparisons.
6. **`skills/process_mining_test.go` pins the trigger, the twelve rules, the
   routing of all eight references, and key phrases in each page**, so a
   future edit cannot silently delete the evidence.

## 12. Sources (accessed 2026-12-23)

- <https://www.kdd.org/exploration_files/V13-02-07-vanderAalst.pdf>
- <https://cacm.acm.org/research/process-mining>
- <https://www.vdaalst.com/publications/p658.pdf>
- <https://www.tf-pm.org/resources/manifesto>
- <https://www.tf-pm.org/upload/1580737648848.pdf>
- <https://vdaalst.com/publications/p685.pdf>
- <https://link.springer.com/book/10.1007/978-3-031-08848-3>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_1>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_2>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_5>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_6>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_7>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_10>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_12>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_15>
- <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_16>
- <https://link.springer.com/chapter/10.1007/978-3-642-33606-5_19>
- <https://leemans.ch/publications/papers/caise2015eck.pdf>
- <https://link.springer.com/chapter/10.1007/978-3-319-19069-3_19>
- <https://pure.tue.nl/ws/files/3972633/355574242355225.pdf>
- <https://www.xes-standard.org/_media/xes:xesstandarddefinition-2.0.pdf>
- <https://standards.ieee.org/ieee/1849/10907>
- <http://xes-standard.org/certification>
- <https://www.ocel-standard.org/>
- <https://www.ocel-standard.org/2.0/ocel20_specification.pdf>
- <https://ocel-standard.org/specification/overview>
- <http://www.workflowpatterns.com/patterns/logimperfection>
- <https://www.sciencedirect.com/science/article/pii/S0306437915301344>
- <https://www.mdpi.com/2227-7390/11/13/2858>
- <https://dl.acm.org/doi/full/10.1145/3743144>
- <https://fluxicon.com/book/read/dataquality>
- <https://files.fluxicon.com/Templates/Data-Quality-Checklist.pdf>
- <https://fluxicon.com/book/read/project>
- <https://fluxicon.com/blog/2014/03/how-to-check-segregation-of-duties-with-disco>
- <https://operationscoordinator.com/research/operational-process-mining-event-log-quality>
- <https://processmind.com/resources/blog/how-to-create-a-process-mining-event-log>
- <https://www.mdpi.com/2076-3417/11/22/10556>
- <https://arxiv.org/html/2211.04338v1>
- <https://ceur-ws.org/Vol-2938/paper-PROBLEMS-40.pdf>
- <https://vdaalst.com/publications/p1101.pdf>
- <https://processmining.org/conformance.html>
- <https://ceur-ws.org/Vol-2371/ATAED2019-87-103.pdf>
- <https://wires.onlinelibrary.wiley.com/doi/full/10.1002/widm.1045>
- <https://processintelligence.solutions/pm4py/api>
- <https://processintelligence.solutions/pm4py/api/api/pm4py.conformance.html>
- <https://processintelligence.solutions/pm4py/api/api/pm4py.ocel.html>
- <https://processintelligence.solutions/pm4py/examples/process-discovery>
- <https://processintelligence.solutions/pm4py/examples/filtering-event-data>
- <https://arxiv.org/html/1705.02288v3>
- <https://link.springer.com/article/10.1007/s10115-018-1214-x>
- <https://link.springer.com/article/10.1007/s41060-023-00427-3>
- <https://www.mdpi.com/2227-7390/11/12/2691>
- <https://link.springer.com/article/10.1007/s44311-024-00002-4>
- <https://link.springer.com/chapter/10.1007/978-3-031-34560-9_11>
- <https://pmc.ncbi.nlm.nih.gov/articles/PMC7266437>
- <https://ceur-ws.org/Vol-2973/paper_261.pdf>
- <https://www.sciencedirect.com/science/article/pii/S0306437922001399>
- <https://link.springer.com/chapter/10.1007/978-3-031-05760-1_16>
- <https://www.uipath.com/process-mining/automation-cloud/latest/user-guide/designing-an-event-log>
- <https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/o2c-kpis>
- <https://docs.uipath.com/process-mining/automation-cloud/latest/user-guide/p2p-kpis>
- <https://learn.microsoft.com/en-us/power-automate/process-mining-finance-ops-templates>
- <https://www.apqc.org/How-Should-Procure-to-Pay-And-Accounts-Payable-Performance-Be-Measured-And-Improved>
- <https://docs.celonis.com/en/objects-and-events>
- <https://resources.rework.com/tools/business-process/best-process-mining-software-2026>
- <https://shurco.ai/guides/best-process-mining-tools>
- <https://techrivaro.com/blog/best-process-mining-software>
- <https://www.ocpm.info/>
- <https://github.com/erphq/pm-bench>
- <https://www.tf-pm.org/resources/logs>
- <https://data.4tu.nl/>
- <https://icpmconference.org/2019/icpm-2019/contests-challenges/bpi-challenge-2019/>
- <https://icpmconference.org/2020/bpi-challenge>
- <https://academy.celonis.com/pages/celonis-certifications>
- <https://academy.celonis.com/pages/about-academy>
- <https://apromore.com/blog/empowering-the-future-of-process-mining-through-learning-and-upskilling>
- <https://www.uipath.com/learning/certification>
- <http://www.pads.rwth-aachen.de/global/show_document.asp?id=aaaaaaaabbltphd>
- <https://link.springer.com/article/10.1007/s12599-024-00860-z>
- <https://link.springer.com/article/10.1007/s12599-024-00908-0>
- <https://link.springer.com/article/10.1007/s12599-024-00882-7>
- <https://www.capgemini.com/insights/research-library/process-mining-more-than-just-process-discovery>
- <https://www.bardeen.ai/answers/why-process-mining-projects-fail>
- <https://link.springer.com/article/10.1007/s10270-023-01134-0>
- <https://research-portal.uu.nl/ws/files/227461210/978-3-031-61057-8_22.pdf>
- <https://www.processexcellencenetwork.com/process-mining/articles/process-mining-careers>
- <https://www.processexcellencenetwork.com/process-mining/articles/6-trends-shaping-process-mining-in-2026>
- <https://www.computerweekly.com/feature/Undercover-agent-Can-process-mining-police-AI-automation>
- <https://delivery-p141552-e1488202.adobeaemcloud.com/adobe/assets/urn:aaid:aem:f7f3dfbb-efd7-48b3-8956-86ea1e6d389a/original/as/Document_Ebook_DELO-13844_Process_Mining_Studie_Celonis_Publikation_KS3.pdf>
- <https://arxiv.org/html/2609.07984v2>
- <https://www.ibm.com/es-es/think/topics/process-mining>
- <https://cloud.google.com/discover/what-is-process-mining?hl=es>
- <https://compact.nl/articles/process-mining>
- <https://www.tf-pm.org/resources/casestudy/auditing-with-process-mining.pdf>
- <https://caaf-fcar.ca/en/performance-audit/research-and-methodology/voices-from-the-field/voices-issue-9>
- <https://www.ibm.com/think/topics/task-mining>
- <https://www.uipath.com/blog/product-and-updates/task-mining-process-mining-integration-improving-process-analysis>
