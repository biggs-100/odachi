# Tools and implementation: what to open and what to run

## 1. The tool landscape (2026)

| Tool | Type | Best for | Main limit |
| --- | --- | --- | --- |
| **ProM** | Open-source research framework | Experimenting with algorithms and plugins; teaching | Not aimed at business users; plugin-heavy |
| **PM4Py** | Python library (AGPL-3.0) | Scripted checks, repeatable pipelines, research, custom analysis | You write the analysis; no out-of-the-box dashboards |
| **Disco (Fluxicon)** | Desktop app | Fast one-analyst diagnosis from an export | Desktop-first; one-off unless combined with a platform |
| **Celonis** | Enterprise platform (cloud) | Large multi-system enterprises, object-centric models, task mining, Process Designer, Action Flows, PQL | Pricing on request; requires implementation effort |
| **SAP Signavio Process Intelligence** | Enterprise platform | SAP-centric organizations and S/4HANA transformations | Strongest inside the SAP estate |
| **UiPath Process Mining** | Enterprise platform | Teams already in the UiPath automation stack; integrates with task mining and automation | Bought standalone it is less compelling; pricing by quote |
| **Microsoft Power Automate Process Mining** | Microsoft Power Platform add-on | Microsoft 365/Power Platform shops; desktop and web | Add-on cost; best with Power Automate/Premium |
| **IBM Process Mining** | Enterprise (SaaS or on-premises) | Regulated organizations needing on-premises | Cost |
| **ARIS** | Process modeling + mining | Firms with ARIS process governance already | Price; integration effort |
| **Apromore** | Open Core (LGPL) + commercial | Analyst-led mining, BPMN modeling, simulation | Commercial features require a quote |
| **QPR ProcessAnalyzer**, **ABBYY Timeline**, **mpmX** | Niche/specialized | Snowflake-native, document workflows, finance | Smaller ecosystems |

Typical quoted ranges in 2026 comparisons: Microsoft Power Automate
Process Mining is sold as an add-on (around US$5,000 per tenant per month
outside Premium; Premium around US$15 per user per month), IBM Process Mining
from around US$2,885/month on-premises and US$4,250/month SaaS, SAP Signavio
in the thousands of pounds per 200,000 records a year range; most enterprise
vendors are quote-only. Prices change by region and volume; verify with the
vendor
([Rework comparison](https://resources.rework.com/tools/business-process/best-process-mining-software-2026);
[Shurco comparison](https://shurco.ai/guides/best-process-mining-tools);
[TechRivaro](https://techrivaro.com/blog/best-process-mining-software)).

### How to choose
1. **Data sources first**: does it connect to the ERP/CRM/ticket system and
   support the objects you need (OCEL 2.0 included)?
2. **Question type**: one-off diagnosis vs continuous monitoring vs automation
   vs audit/compliance.
3. **Privacy and deployment**: cloud, on-premises, region, anonymization,
   access control.
4. **Scale and skills**: who will build and maintain the models? Business
   analysts vs data engineers.
5. **Total cost**: license + implementation + people + time to first result.
6. **Portability**: can you export the event log and the models (XES, OCEL,
   BPMN, PNML) so you are not locked in?
7. **Evidence**: run a small pilot with the same data in two tools if the
   decision is expensive.

## 2. PM4Py: a minimal reproducible analysis

Install: `pip install pm4py` (version referenced here: 2.7.23 documentation,
2026; check the installed version). API:
<https://processintelligence.solutions/pm4py/api>.

```python
import pm4py

# Read a XES log as a pandas DataFrame (pandas is the default)
df = pm4py.read_xes("events.xes")
print(df.shape)
print(df["concept:name"].value_counts().head(20))

# Basic statistics
variants = pm4py.get_variants(df)
top_variants = sorted(variants.items(), key=lambda item: item[1], reverse=True)[:10]
print(top_variants)

# Discovery
dfg, start_activities, end_activities = pm4py.discover_dfg(df)
perf_dfg, _, _ = pm4py.discover_performance_dfg(df)
tree = pm4py.discover_process_tree_inductive(df)
bpmn = pm4py.discover_bpmn_inductive(df)
net, im, fm = pm4py.discover_petri_net_inductive(df)
split_bpmn = pm4py.discover_bpmn_split_miner(df, epsilon=0.1, eta=0.4)

# Filters (re-run numbers on the filtered log afterward)
top = pm4py.filter_variants_top_k(df, 5)
coverage = pm4py.filter_variants_by_coverage_percentage(df, 0.8)
rework = pm4py.filter_activities_rework(df, "Invoice blocked", 2)
four_eyes_violations = pm4py.filter_four_eyes_principle(
    df, "Create invoice", "Approve invoice", keep_violations=True
)

# Conformance (Petri net)
fitness_tbr = pm4py.fitness_token_based_replay(df, net, im, fm)
fitness_al = pm4py.fitness_alignments(df, net, im, fm)
precision_al = pm4py.precision_alignments(df, net, im, fm)
diagnostics = pm4py.conformance_diagnostics_alignments(df, net, im, fm)

# Object-centric (OCEL 2.0)
ocel = pm4py.read_ocel2("objects.sqlite")
ocdfg = pm4py.discover_ocdfg(ocel)
```

The algorithm table and its guarantees/limits are in
`references/discovery-and-conformance.md`. Exact function names and parameters
are in the
[PM4Py discovery examples](https://processintelligence.solutions/pm4py/examples/process-discovery)
and [conformance API](https://processintelligence.solutions/pm4py/api/api/pm4py.conformance.html).

### PM4Py gotchas
- `read_xes` returns a pandas DataFrame by default in current versions; columns
  use XES names (`concept:name`, `time:timestamp`, `case:concept:name`,
  `org:resource`).
- `filter_*` functions return a new log; they do not mutate the original.
- `filter_variants_top_k` keeps the top-k variants; check how many cases remain
  and state it.
- Alignments can be slow on long traces and complex models; use decomposed
  alignments or token replay for the first pass and say which you used.
- PM4Py is AGPL-3.0: check whether that matters for how you distribute your
  solution.

## 3. SQL checks and extraction

The extraction pattern, the gates and the SQL skeleton live in
`references/event-log-engineering.md`. Keep extraction logic in versioned SQL
or Python, not in spreadsheet edits. For modeling the event table, use a star
shape: one event fact table, with case attributes, activity mapping and
resource dimensions, so filters and reuse do not duplicate joins.

## 4. Public datasets for practice and benchmark

| Dataset | Cases | Events | Source |
| --- | --- | --- | --- |
| BPI Challenge 2012 | 13,087 | 262,200 | 4TU.ResearchData, CC BY 4.0 |
| BPI Challenge 2017 | 31,509 | 1,202,267 | 4TU.ResearchData |
| BPI Challenge 2018 | 43,809 | 2,514,266 | 4TU.ResearchData |
| BPI Challenge 2019 | 251,734 | 1,595,923 | 4TU.ResearchData |
| BPI Challenge 2020 | 10,500 (domestic declarations) | 56,437 | 4TU.ResearchData |
| Sepsis Cases | 1,050 | 15,214 | 4TU.ResearchData |
| Helpdesk | 4,580 | 21,348 | Mendeley Data |

Sources: [pm-bench registry](https://github.com/erphq/pm-bench),
[TF-PM event logs](https://www.tf-pm.org/resources/logs),
[4TU.ResearchData](https://data.4tu.nl/),
[BPI Challenge 2019](https://icpmconference.org/2019/icpm-2019/contests-challenges/bpi-challenge-2019/),
[BPI Challenge 2020](https://icpmconference.org/2020/bpi-challenge).

Use them to practice, to benchmark algorithms and to reproduce a paper.

## 5. Learning path and certifications

1. **Read the foundations**: *Process Mining Manifesto*
   (<https://www.vdaalst.com/publications/p658.pdf>) and the open-access
   *Process Mining Handbook*
   (<https://link.springer.com/book/10.1007/978-3-031-08848-3>).
2. **Practice with PM4Py** on BPI logs: read XES, discover DFG and Inductive
   Miner, run token replay and alignments, filter variants, inspect rework.
3. **Read the data-quality literature**: the 11 imperfection patterns
   (<http://www.workflowpatterns.com/patterns/logimperfection>), the
   preprocessing review (<https://www.mdpi.com/2076-3417/11/22/10556>), and
   the Handbook chapters on process event data and discovery.
4. **Study one platform** if your organization has one:
   - Celonis Academy: free courses, qualification exams (US$75 each at the
     time of writing), certification exams aimed at practitioners with at least
     6 months of experience
     ([Celonis certifications](https://academy.celonis.com/pages/celonis-certifications);
     [Academy](https://academy.celonis.com/pages/about-academy)).
   - Apromore Academy: 22 modules; certifications for Foundations, Advanced
     Analyst, Process Optimization Expert, plus role-based tracks
     ([Apromore](https://apromore.com/blog/empowering-the-future-of-process-mining-through-learning-and-upskilling)).
   - UiPath Academy: Process Mining courses and certifications
     ([UiPath](https://www.uipath.com/learning/certification)).
5. **Practice the method**: run a small real case end to end - question,
   contract, extraction, audit gates, discovery, conformance, performance,
   action, re-run. The Process Mining Handbook's PM² chapter is the template
   (<https://leemans.ch/publications/papers/caise2015eck.pdf>).
6. **Keep current**: the IEEE Task Force on Process Mining
   (<https://www.tf-pm.org/>), the Process Mining Handbook, the BPI Challenge
   logs and the PM4Py release notes are load-bearing references. Tool features
   and prices move; verify before recommending a purchase.

## 6. Version and date notes

- Standards: XES 2.0 / IEEE 1849-2023; OCEL 2.0 specification dated 2023-10-16
  (draft 2.1 in 2026).
- PM4Py: 2.7.x documentation and examples; function names in this skill were
  verified against the 2.7.23 API docs (2026).
- Tool prices and packaging: 2026 comparison articles; check the vendor's
  current page.
- Process mining trends: 2025-2026 industry reports (Deloitte 2025, PEX 2026,
  Forrester 2026 via Computer Weekly).
