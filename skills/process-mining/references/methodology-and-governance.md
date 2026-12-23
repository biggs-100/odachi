# Methodology and governance: from question to realized value

Process mining fails more often from a bad project than from a bad algorithm.
This page is the method around the analysis: what to decide before touching
data, how to run the project, who owns it, and how to keep it alive.

## 1. Frame the problem before extracting

Answer these in writing:

1. **Decision**: what decision will be taken differently because of this
   analysis?
2. **Question**: one sentence, answerable with event data.
3. **Process**: the exact process and its start/end boundaries.
4. **Scope**: systems, legal entities, regions, period, item types, exclusions.
5. **KPIs**: definitions, baselines and the target outcome.
6. **People**: process owner (decides the process change), sponsor (funds and
   unblocks), data owner (grants access and explains the system), analyst
   (builds and interprets), implementation owner.
7. **Acceptance**: what evidence will show the answer is right.
8. **Privacy**: which personal data is involved, who authorizes access, how it
   will be minimized or anonymized.

If the answer to question 1 is "nobody decides anything", stop: extract nothing.

The Manifesto's GP2 says log extraction should be driven by questions: an ERP
has thousands of tables, and without a question there is no place to start
([Manifesto](https://www.vdaalst.com/publications/p658.pdf)).

## 2. PM²: the six-stage project method

The Process Mining Project Methodology (PM²) is the standard reference
([van Eck et al., CAiSE 2015](https://leemans.ch/publications/papers/caise2015eck.pdf);
[Springer](https://link.springer.com/chapter/10.1007/978-3-319-19069-3_19)):

| Stage | What happens | Outputs |
| --- | --- | --- |
| **1. Planning** | Select the process; turn goals into research questions; compose the team; identify data and scope | Research questions, project plan |
| **2. Extraction** | Determine scope (granularity, period, attributes, correlation); extract event data and any existing models; transfer process knowledge | Event data, initial models |
| **3. Data Processing** | Create event logs as views (case notion, event classes); clean, filter, merge; validate | Clean event log(s), data quality report |
| **4. Mining & Analysis** | Apply discovery, conformance, enhancement, performance, organization; segment; inspect | Process models, performance and compliance findings |
| **5. Evaluation** | Interpret results; separate interesting from expected; validate with experts; derive improvement ideas or new questions | Improvement ideas, new questions |
| **6. Process Improvement & Support** | Implement changes; support operations; monitor | Process modifications, continuous monitoring |

Stages 3-5 iterate: each analysis iteration focuses on one research question,
may take minutes to days, and may send you back to extraction or processing.

## 3. The Manifesto's six guiding principles (GP1-GP6)

From the IEEE Task Force on Process Mining
([Manifesto](https://www.vdaalst.com/publications/p658.pdf);
[text](https://www.tf-pm.org/upload/1580737648848.pdf)):

- **GP1 - Event data should be treated as first-class citizens.** Events must
  be trustworthy, complete, semantically well-defined and safe for privacy and
  security.
- **GP2 - Log extraction should be driven by questions.** Without concrete
  questions it is impossible to know where to start.
- **GP3 - Process-mining techniques should support concurrency, choice and
  other basic control-flow constructs.** Sequence, AND-splits/joins,
  XOR-splits/joins and loops are the basics every model language supports.
- **GP4 - Events should be related to model elements.** Replay reveals
  discrepancies and enriches the model with time and frequency.
- **GP5 - Models should be treated as purposeful abstractions of reality.**
  One log may support multiple useful views; a model is not the process.
- **GP6 - Process mining should be a continuous process.** The goal is not a
  fixed model but models alive that people look at regularly.

## 4. The practitioner best practices (BP1-BP13)

From *A Practitioner's View on Process Mining Adoption, Event Log Engineering
and Data Challenges* ([Handbook ch. 7](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_7)):

- **BP1** Explicitly formulate the four analytical angles and confirm them with
  all stakeholders.
- **BP2** Find a sweet spot between data minimization and extraction efficiency.
- **BP3** Estimate the final size and time of the extraction (probe and
  extrapolate).
- **BP4** Extract from a QA environment or existing staging platform when it
  covers the scope.
- **BP5** Modularize event discovery (one module per event type).
- **BP6** Harmonize timestamp format, currencies and units.
- **BP7** Take system customizations into account (ERP fields and flags).
- **BP8** Do not ignore business logic and context.
- **BP9** Use a meaningful event naming convention (without inflating labels).
- **BP10** Add sanity checks (case counts, nulls, reconciliation).
- **BP11** Modularize logs according to the analytical scope.
- **BP12** Split attributes according to attribute types.
- **BP13** Consider ancillary analytics: machine learning, prediction,
  simulation.

## 5. Team roles

A process mining project is not one person. The minimum team
([Fluxicon: Run a Process Mining Project](https://fluxicon.com/book/read/project)):

- **Data specialist / data engineer**: SQL, ETL, joins, validation, exports,
  reproducibility, privacy controls.
- **Process analyst / miner**: case/activity/timestamp design, discovery,
  conformance, performance, interpretation, visualization.
- **Business analyst or process owner / SME**: knows the real process, the
  exceptions, the policy and the meaning of every label; validates findings.
- **Change manager**: helps the business unit adopt the recommended change;
  without implementation the value is zero.
- **Project manager / sponsor**: scope, priorities, stakeholders, budget,
  deadlines.

The analyst profession also requires tool proficiency, BPMN and process
modeling, SQL/Python/R, statistics and Lean/Agile awareness
([Process Excellence Network: process mining careers](https://www.processexcellencenetwork.com/process-mining/articles/process-mining-careers)).

## 6. What makes an initiative succeed (and fail)

Success factors reported across the literature:

- Cross-departmental alignment between business and IT (55% named it the top
  factor), good data quality (51%), clear target setting (47%), leadership
  commitment (42%) and dedicated resources (38%)
  ([Delivering Value with Process Analytics](http://www.pads.rwth-aachen.de/global/show_document.asp?id=aaaaaaaabbltphd)).
- A clearly defined project scope, governance mechanism and budget; process
  mining-specific expertise; data extraction expertise; process analyst
  expertise
  ([Process Mining Success Factors and Their Interrelationships](https://link.springer.com/article/10.1007/s12599-024-00860-z)).
- Clear responsibilities, business involvement early, small-scale
  experimentation before global projects, and governance that monitors value
  ([Creating business value with process mining](https://opus.bibliothek.uni-augsburg.de/opus4/frontdoor/deliver/index/docId/98676/file/98676.pdf)).
- A center of excellence (CoE) or comparable governance structure to prioritize
  use cases, define KPIs, avoid silos and manage licenses
  ([Capgemini](https://www.capgemini.com/insights/research-library/process-mining-more-than-just-process-discovery)).
- Governance and steering, change and community management, and value
  management/scaling are the organizational capability areas
  ([Navigating the Landscape of Organizational Process Mining Setups](https://link.springer.com/article/10.1007/s12599-024-00908-0)).

Common failure causes:
- No owned business question: dashboards, no decision.
- Wrong case or event definition.
- Unreliable timestamps.
- Incomplete or biased sample (hard cases excluded, open cases dropped).
- Work that is not logged.
- No implementation owner.
- Political denial of findings, sponsor departure, competing priorities
  ([Why process mining projects fail](https://www.bardeen.ai/answers/why-process-mining-projects-fail);
  [What makes life for process mining analysts difficult?](https://link.springer.com/article/10.1007/s10270-023-01134-0);
  [term-inators of process mining initiatives](https://research-portal.uu.nl/ws/files/227461210/978-3-031-61057-8_22.pdf)).

**There is no defensible universal "X% of process mining projects fail" number.**
Do not repeat a statistic from a consultancy deck as fact; report the specific
cause you observed.

## 7. Maturity and operating model

The P3M model describes process mining maturity across five factors and 23
elements, addressing the gap between intention and action
([Improving Process Mining Maturity](https://link.springer.com/article/10.1007/s12599-024-00882-7)).
In practice the operating model needs:

- **Use-case intake**: a short form with decision, question, KPI, owner, data,
  expected value.
- **Prioritization**: value x feasibility, not "who asks loudest".
- **Standards**: event log contract, naming conventions, KPI definitions,
  model quality reporting, privacy.
- **Platform and data pipelines**: repeatable extraction, versioned logs,
  scheduled refresh, quality tests in the pipeline.
- **Enablement**: business users read maps; analysts share methods; a community
  of practice.
- **Value tracking**: baseline, action, re-run, realized benefit and a story
  that names the process change.

Continuous monitoring (GP6) turns a one-off diagnosis into process intelligence:
alerts on SLA, drift, conformance drops and automation opportunities. Software
platforms and vendors increasingly ship this as "process intelligence" with
AI and real-time views; treat the vendor claims as claims and verify them on
your data ([Process Excellence Network 2026 trends](https://www.processexcellencenetwork.com/process-mining/articles/6-trends-shaping-process-mining-in-2026)).

## 8. Privacy, ethics and responsible use

The concrete event-log privacy rules live in
`references/event-log-engineering.md` (trace re-identification, pseudonymization
versus anonymization, k-anonymity, t-closeness, differential privacy, GDPR).
Governance adds:

- Decide **who may see resource-level output** before extracting anything.
- Never name individuals in findings unless an explicit, lawful and agreed
  purpose exists; prefer aggregates by role or team.
- Record an access decision (who granted data access, which columns, until
  when) and delete local extracts when the question is answered.
- General personal-data handling (identifiers, minimization, disclosure
  control) lives in `data-analyst`'s ethics reference; process mining adds the
  trace re-identification and employee-monitoring risks.

## 9. Deliverable and closing checklist

- [ ] Decision, question, scope, owner, sponsor and acceptance criteria written.
- [ ] PM² stage outputs identified and the iteration loop recorded.
- [ ] Team roles and data access approved.
- [ ] Findings tied to a decision, with owner and due date.
- [ ] Baseline KPI and re-measurement plan agreed.
- [ ] Privacy review recorded.
- [ ] Next question or next iteration listed.
