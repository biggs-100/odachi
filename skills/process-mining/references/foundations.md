# Foundations: what process mining is and what it works on

Process mining is **discovering, monitoring and improving real processes by
extracting knowledge from event logs** ([van der Aalst, 2012](https://www.kdd.org/exploration_files/V13-02-07-vanderAalst.pdf);
[Process Mining Manifesto](https://www.vdaalst.com/publications/p658.pdf)).
It does not model the process someone believes exists; it reconstructs the one
the information systems actually executed, and it can check a normative model
against that evidence.

## The event log is the substrate

Every technique starts from an **event log**: a set of events where each event
refers to an **activity** (a well-defined step) and belongs to a **case**
(a process instance). Events of a case are ordered and form a **trace**
([van der Aalst 2012](https://www.kdd.org/exploration_files/V13-02-07-vanderAalst.pdf)).

| Element | Meaning | Typical source |
| --- | --- | --- |
| Event | Atomic occurrence of an activity at a point in time; it has no duration | Transaction row, status change, audit record |
| Case / process instance | One complete execution of the process: an order, invoice, ticket, claim, patient | Business key, often composed (document + item) |
| Trace | The ordered sequence of events of one case | Events sorted by timestamp within the case |
| Variant | A distinct trace sequence (`A-B-C-D`) | Grouping traces by their activity sequence |
| Activity | The step in business language | Mapped from system codes through an explicit dictionary |
| Resource | Person, team, role or system that executed the event | `org:resource`, `org:role`, `org:group` |
| Lifecycle | State of the activity: scheduled, start, suspend, resume, complete | `lifecycle:transition` |
| Attributes | Event or case details: amount, supplier, channel, region, outcome | System columns, joined at the event time |

**The XES standard** (IEEE 1849-2023) names the standard keys:
`concept:name` (case or activity), `time:timestamp`, `lifecycle:transition`,
`org:resource`, `org:role`, `org:group`
([XES 2.0](https://www.xes-standard.org/_media/xes:xesstandarddefinition-2.0.pdf);
[IEEE 1849-2023](https://standards.ieee.org/ieee/1849/10907)). XES certification
levels describe how much an event log carries: A (case and activity), B (+
event types and timestamps), C (+ resources), D (+ standard extension
attributes) ([XES certification](http://xes-standard.org/certification)).

**OCEL 2.0** generalizes the log: an event can relate to several objects of
several types, with event-to-object qualifiers, object-to-object relationships
and attributes that change over time
([OCEL standard](https://www.ocel-standard.org/);
[specification](https://www.ocel-standard.org/2.0/ocel20_specification.pdf)).
Use it when one event touches an order, an invoice and a shipment at once;
see `references/ocel-and-advanced.md`.

## The three analysis types

| Type | Input | Output | Question it answers |
| --- | --- | --- | --- |
| **Discovery** | Event log only | Process model | How does the process really run? |
| **Conformance** | Event log + reference model or rules | Deviations, alignments, fitness, violations | Where does reality differ from the model, and how much? |
| **Enhancement** | Event log + model | Model enriched with time, frequency, resources or cost, or a repaired model | Where do cases wait, who does what, what costs more? |

These are the three basic types in the Manifesto and in
[Springer's 360° overview](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_1).
Related branches:

- **Performance mining**: waiting time, service time, cycle time, bottlenecks,
  rework, resource workload.
- **Organizational mining**: handovers, social networks, roles, segregation of
  duties, four-eyes checks.
- **Operational support / predictive process monitoring**: next activity,
  outcome, remaining time, recommendations, online alerting
  ([PPM survey](https://link.springer.com/article/10.1007/s44311-024-00002-4)).
- **Object-centric process mining (OCPM)**: discovery and conformance over
  several interacting object types.
- **Task mining** (a sibling, not process mining): analyzes UI logs of what
  people do inside a task (clicks, keystrokes, screens), not the end-to-end
  case flow ([Handbook ch. 16](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_16)).

## The four perspectives

A process model may describe different aspects of the same log:

1. **Control-flow**: which activities happen, in which order, with which
   choices, loops and concurrency.
2. **Time**: timestamps turn the model into a performance model - waiting,
   service, throughput, bottlenecks.
3. **Organization**: which resource or role executes each event, how work is
   handed over, where segregation of duties is violated.
4. **Data**: case and event attributes - amount, customer, region, supplier -
   used to segment and explain behavior.

The Manifesto adds **operational support** as the forward-looking use of the
same evidence: prediction and recommendation while a case is running
([Manifesto](https://www.vdaalst.com/publications/p658.pdf)).

## Model notations, and what each is for

| Notation | What it is | Good for | Watch out |
| --- | --- | --- | --- |
| **DFG** (Directly-Follows Graph) | Activity nodes and directly-follows edges with frequencies or times | First look, dashboards, prioritization | It cannot represent concurrency; it tends to underfit and produce spaghetti maps; it is not a formal model for conformance ([van der Aalst on DFG limitations](https://vdaalst.com/publications/p1101.pdf)) |
| **Process tree** | Hierarchical block structure (sequence, XOR, AND, loop) | Understandable models; Inductive Miner output | Can be less precise; hidden/silent steps |
| **Petri net / accepting Petri net** | Places, transitions, markings; formal semantics | Conformance, replay, simulation, analysis | Needs good miner or hand modeling |
| **BPMN** | Business notation with activities, events, gateways, flows | Communicating with business; Split Miner and Inductive Miner can export it | A diagram is not automatically executable semantics |
| **Declare** | Declarative constraints (existence, response, precedence, …) | Flexible processes and compliance rules | More constraints than the data can support easily becomes noise |
| **POWL** | Partial orders combined with choice and loops | Showing concurrency without enumerating every interleaving | Newer; tool support is growing |
| **Heuristics net** | Dependency graph with frequency | Quick noisy-log exploration | Does not guarantee a sound model |

## DFG versus model: the distinction that changes conclusions

The DFG is a picture of direct succession; a model has execution semantics.
A Petri net says which transitions can fire from a marking; a process tree
defines allowed sequences; BPMN has gateways. Two consequences:

- **A DFG's edge time is the gap between the end of one event and the start of
  the next**, including all waiting that may be caused by queues, calendars or
  capacity elsewhere. It is not the activity's service time.
- **Filtering a DFG does not filter the log.** Most tools can hide low-frequency
  edges while computing time statistics on the full data, producing misleading
  diagnostics ([van der Aalst, *A practitioner's guide to process mining:
  limitations of the directly-follows graph*](https://vdaalst.com/publications/p1101.pdf)).
  If a map is filtered, re-run the measurements on the filtered log.

## What the data can and cannot show

- **Can show**: the recorded path of cases, timing between recorded events,
  resource assignments, variants, conformance to explicit rules, rework,
  handovers, correlation between segments and outcomes.
- **Cannot show on its own**: work that was never logged (email, calls,
  spreadsheets, manual steps outside the system); the true cause of a delay
  without context; whether a deviation is legitimate; whether an average
  applies to an individual case.
- **A process miner reports what was logged and what was not**, and asks for
  interviews, source-system evidence or task mining when the log is silent.

## Sources

- van der Aalst, *Process Mining: Making Knowledge Discovery Process Centric*,
  2012 - <https://www.kdd.org/exploration_files/V13-02-07-vanderAalst.pdf>
- van der Aalst et al., *Process Mining Manifesto*, IEEE Task Force on Process
  Mining, 2011 - <https://www.vdaalst.com/publications/p658.pdf> and
  <https://www.tf-pm.org/resources/manifesto>
- van der Aalst, *Process Mining: Overview and Opportunities*, 2012 -
  <https://vdaalst.com/publications/p685.pdf>
- van der Aalst, *Process Mining: A 360 Degree Overview*, Process Mining
  Handbook, 2022 - <https://link.springer.com/chapter/10.1007/978-3-031-08848-3_1>
- *Process Mining Handbook*, open access, 2022 -
  <https://link.springer.com/book/10.1007/978-3-031-08848-3>
- XES 2.0 definition - <https://www.xes-standard.org/_media/xes:xesstandarddefinition-2.0.pdf>;
  IEEE 1849-2023 - <https://standards.ieee.org/ieee/1849/10907>
- OCEL 2.0 - <https://www.ocel-standard.org/>
- van der Aalst, *A practitioner's guide to process mining: limitations of the
  directly-follows graph*, 2020 - <https://vdaalst.com/publications/p1101.pdf>
- Maggi et al., *Predictive Process Monitoring* survey, 2024 -
  <https://link.springer.com/article/10.1007/s44311-024-00002-4>
