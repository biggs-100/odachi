# Discovery and conformance: choosing a model and proving deviations

## 1. Discovery: from log to model

Choose the notation by the question, not by the prettiest picture:

| Question | Use | Not use |
| --- | --- | --- |
| Where do cases go, what is the main path, what looks odd? | DFG with frequency and performance, filtered by % of cases | DFG as a formal conformance model |
| What is the formal process structure for conformance or simulation? | Process tree / Petri net (Inductive Miner) or BPMN (Split Miner or Inductive Miner) | Alpha on a noisy log |
| Need declarative rules (precedence, response, existence)? | Declare / log skeleton | Procedural model for flexible behavior |
| Need to show concurrency without enumerating every interleaving? | POWL or process tree | DFG (it cannot represent AND) |

### Algorithm cheat sheet

Verified against [PM4Py 2.7.23 discovery examples](https://processintelligence.solutions/pm4py/examples/process-discovery)
and [PM4Py API](https://processintelligence.solutions/pm4py/api):

| Algorithm | PM4Py function | Strength | Weakness |
| --- | --- | --- | --- |
| Alpha | `pm4py.discover_petri_net_alpha(log)` | Introduces local constraints; simple semantics | Cannot handle loops of length 1 or 2, invisible or duplicate tasks; weak against noise; may produce an unsound model |
| Alpha+ | `pm4py.discover_petri_net_alpha_plus(log)` | Handles loops of length 1 and 2 | Still cannot handle invisible/duplicated tasks; may be unsound; weak against noise |
| Heuristics Miner | `pm4py.discover_heuristics_net(log)` / `pm4py.discover_petri_net_heuristics(log)` | Frequency-aware, robust to noise, detects short loops | Does not guarantee a sound model |
| Inductive Miner (IM / IMf / IMd) | `pm4py.discover_process_tree_inductive(log)`, `pm4py.discover_petri_net_inductive(log)`, `pm4py.discover_bpmn_inductive(log)` | Block-structured models, sound, handles hidden tasks; IMf filters infrequent behavior via `noise_threshold`; IMd scales from the DFG | Often lower precision (model allows more than observed); IM/IMf can be slow on huge logs |
| Split Miner | `pm4py.discover_bpmn_split_miner(log, epsilon=0.1, eta=0.4)` | Simple BPMN balancing fitness, precision and generalization; fast; deadlock-free cyclic BPMN (per authors) | Does not guarantee soundness in all cases |
| ILP Miner | `pm4py.discover_petri_net_ilp(log)` | High-quality models on bounded logs | Expensive; can fail or take very long on large logs |
| POWL | `pm4py.discover_powl(log)` | Partial orders show concurrency without enumerating interleavings | Newer, fewer tools |
| Declare | `pm4py.discover_declare(log, ...)` | Declarative constraints with support/confidence | Needs careful parameter selection |
| DFG | `pm4py.discover_dfg(log)` / `pm4py.discover_performance_dfg(log)` | Fast overview | Cannot represent concurrency; underfits; spaghetti |

Independent comparisons agree that there is no universal winner: block-structured
miners (Inductive Miner, Evolutionary Tree Miner) score best on fitness,
structure and complexity, Split Miner gives high balanced F-score, and
Heuristics-style approaches are robust on noisy real logs
([Automated Discovery of Process Models from Event Logs: Review and Benchmark](https://arxiv.org/html/1705.02288v3);
[Split Miner](https://link.springer.com/article/10.1007/s10115-018-1214-x);
[multi-dimensional quality assessment](https://www.sciencedirect.com/science/article/abs/pii/S0306437912000464)).

## 2. The four quality dimensions

Evaluate a discovered model against the log on all four
([Foundations of Process Discovery](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_2)):

| Dimension | Definition | What it protects against | PM4Py (Petri net) |
| --- | --- | --- | --- |
| **Fitness / recall** | Fraction of observed behavior that the model allows | Model that rejects real cases | `pm4py.fitness_token_based_replay`, `pm4py.fitness_alignments`, `pm4py.conformance_diagnostics_alignments` |
| **Precision** | Fraction of behavior allowed by the model that was actually observed | Model that allows everything (underfitting) | `pm4py.precision_token_based_replay`, `pm4py.precision_alignments` |
| **Generalization** | How well the model handles unseen cases implied by the log | Overfitted model = a copy of the log |
| **Simplicity** | How understandable/small the model is (nodes, arcs, structure) | Unreadable model with one path per case |

Rules:
- A model is never judged by fitness alone. A process tree or a "flower" model
  can fit 100% of traces by allowing everything.
- When you report a discovered model, report: algorithm and parameters, log
  version and filters, percentage of cases included, and the four dimensions
  where measurable.
- If the model is for **communication**, prefer simpler structures and say
  what abstraction was used. If it is for **conformance**, prefer a model with
  semantics and measure against it.

## 3. Reading a discovered map without lying

- The DFG's percentages are relative to the filtered log, not the universe.
  Say which filter and how many cases remain.
- An arc with high time is an **end-to-start gap** between two activities;
  it is a candidate wait, not a proven bottleneck. Validate with source evidence.
- Parallel activities can produce many apparently crossing arcs; the DFG cannot
  tell concurrency from choice.
- High-frequency happy path is one fact; the slow or risky low-frequency
  variants are often the decision-relevant one.
- After filtering a DFG in a tool, recompute on the filtered log instead of
  trusting numbers drawn from the unfiltered one
  ([DFG limitations](https://vdaalst.com/publications/p1101.pdf)).

## 4. Conformance checking

**Input:** an event log and a model. If the model is **normative** (BPMN, rules,
policy), deviations are potential violations. If the model is **descriptive**
(discovered), deviations are exceptional behavior or noise
([360° overview](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_1)).
GP4 requires events to be related to model elements so the log can be replayed
on the model ([Manifesto](https://www.vdaalst.com/publications/p658.pdf)).

### Token-based replay versus alignments

| Technique | How it works | Use it when | Limit |
| --- | --- | --- | --- |
| **Token replay** | Replays each trace, firing transitions; counts produced, consumed, missing and remaining tokens to compute fitness | Quick diagnostics, large logs, first pass | Local decisions can mislead; early techniques struggle with non-determinism and duplicate activities ([processmining.org](https://processmining.org/conformance.html); [Reviving Token-based Replay](https://ceur-ws.org/Vol-2371/ATAED2019-87-103.pdf)) |
| **Alignments** | Searches the optimal alignment between the observed trace and a run of the model, minimizing a cost function | Explaining **where** and **how much** a trace deviates | Can be expensive on long traces and complex models; use decomposition/prefix alignments when needed |

PM4Py functions:
`pm4py.conformance_diagnostics_token_based_replay(log, net, im, fm)`,
`pm4py.conformance_diagnostics_alignments(log, net, im, fm)`,
`pm4py.fitness_token_based_replay`, `pm4py.fitness_alignments`,
`pm4py.precision_token_based_replay`, `pm4py.precision_alignments`

([pm4py.conformance API](https://processintelligence.solutions/pm4py/api/api/pm4py.conformance.html);
[alignments in WIREs](https://wires.onlinelibrary.wiley.com/doi/full/10.1002/widm.1045);
[Conformance Checking chapter](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_5)).

Practice:
- Use alignments whenever you will state *which step* deviates or *how costly*
  the deviation is. Use token replay only as a fast first look.
- Define the cost function: unit cost for log moves and model moves is the
  default; use domain costs when skipping a control matters more than skipping
  a notification.
- Report both the aggregate fitness and the share of perfectly fitting traces;
  a good average can hide a few catastrophically non-conforming cases.
- Inspect the worst non-conforming cases and read them with the process owner
  before calling them violations.

### Declarative and temporal conformance

- `pm4py.conformance_declare(log, declare_model)` checks Declare constraints.
- `pm4py.conformance_log_skeleton(log, log_skeleton)` checks six declarative
  constraints (directly follows, always before, always after, equivalence,
  never together, activity occurrences).
- `pm4py.conformance_temporal_profile(log, temporal_profile, zeta=1.0)` flags
  pairs of activities whose time gap falls outside the learned mean ± zeta
  standard deviations. It is a statistical screen, not proof of a bottleneck.
- `pm4py.conformance_ocdfg`, `conformance_otg` and `conformance_etot` compare
  object-centric models over OCEL logs.

## 5. Compliance: segregation of duties and four eyes

Process mining tests controls on the **whole population**, not a sample:

- **Segregation of duties (SoD)**: two conflicting activities must never be
  performed by the same person on the same case (or the same person must not
  hold both roles).
- **Four-eyes principle**: an action needs a second, different person. Fluxicon
  shows the follower-filter technique: same case, both activities, same
  `resource`
  ([Fluxicon: How to check segregation of duties with Disco](https://fluxicon.com/blog/2014/03/how-to-check-segregation-of-duties-with-disco)).
- PM4Py exposes `pm4py.filter_four_eyes_principle(log, activity1, activity2,
  keep_violations=True)` (the default discards violations) and
  `pm4py.filter_activity_done_different_resources(log, activity, ...)`
  ([pm4py filtering](https://processintelligence.solutions/pm4py/examples/filtering-event-data);
  [pm4py.filtering API](https://processintelligence.solutions/pm4py/api/api/pm4py.filtering.html)).
- Auditors use conformance for: designed-process adherence, internal-control
  tests, four-eyes, threshold approvals, potential fraud or corruption
  indicators, and efficient vs inefficient paths
  ([CAAF voice from the field](https://caaf-fcar.ca/en/performance-audit/research-and-methodology/voices-from-the-field/voices-issue-9);
  [KPMG process mining](https://compact.nl/articles/process-mining);
  [auditing with process mining](https://www.tf-pm.org/resources/casestudy/auditing-with-process-mining.pdf)).

Classification rule before accusing:
- **Exception**: allowed by policy, by context or by a documented business
  reason (e.g., orders under a threshold need no release; office supplies
  exempt from a step). It is cleared, not reported as a finding.
- **Anomaly**: not explained by the rule or context; report it with the
  evidence and ask the process owner.
- **Violation**: confirmed breach; quantify frequency, people and amount,
  and state the control or system setting that allowed it.

A conformance rate must state its denominator (cases? events? orders?
approvals?), the rule definition, the window and the classification of
exceptions.

## 6. Discovery and conformance deliverables

- Model type, algorithm, parameters, silent-transition treatment and the
  tool/version.
- Quality table: fitness, precision, generalization, simplicity; or token
  replay fitness plus the share of perfectly fitting traces when alignments
  could not run.
- Filters applied and share of cases/events retained.
- Alignments or deviations table with activity, variant, cost, frequency and
  case examples.
- Compliance rules tested, the population, the violations table, and the
  exception versus anomaly classification.
- Explicit statement of what the model/log cannot show.
