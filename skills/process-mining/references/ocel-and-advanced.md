# Object-centric process mining, prediction and streaming

## 1. Why a single case is often wrong

The classical event log assumes each event refers to precisely one case. Real
ERP processes break that assumption: creating an invoice touches an invoice, one
or more orders and line items; shipping touches a delivery, packages and orders;
a meeting touches many participants. Forcing one `Case ID` loses links or
duplicates events
([van der Aalst, *Object-Centric Process Mining: Unraveling the Fabric of Real
Processes*](https://www.mdpi.com/2227-7390/11/12/2691)).

Object-centric process mining (OCPM) uses **object-centric event data** where
an event can refer to any number of objects of possibly different types. This
addresses three limitations of traditional process mining: one case per event,
no shared events, no interaction between object lifecycles
([OCPM in Practice](https://link.springer.com/article/10.1007/s41060-023-00427-3)).

Use OCPM when the real question crosses objects (order plus invoice plus
payment), when the case notion forces duplication or lost events, or when
interactions between objects are the process.

## 2. OCEL 2.0 in one table

The [OCEL 2.0 standard](https://www.ocel-standard.org/) has:

| Concept | Meaning |
| --- | --- |
| **Event** | Activity executed at a point in time, with a unique id and attributes |
| **Object** | Typed, uniquely identified entity (order, invoice, item, customer) with attributes that may change over time |
| **Event-to-object (E2O)** | Relationship from an event to an object, optionally qualified (e.g., `organizer`, `participant`) |
| **Object-to-object (O2O)** | Relationship between objects that do not share an event |
| **Object type** | The class of an object (`order`, `invoice`, `item`, `customer`) |
| **Activity / event type** | The type of action performed |
| **Timestamp** | ISO 8601 with time zone offset |

Supported formats: JSON (`*.jsonocel`), XML (`*.xmlocel`), SQLite
(`*.sqlite`), compact CSV, bundled CSV/Parquet archive (`*.ocel.zip`)
([OCEL specification](https://ocel-standard.org/specification/overview)).

Compact CSV columns (OCEL 2.0 spec):
`id`, `activity` (or `o2o` for object-to-object rows), `timestamp`, one
`ot:<ObjectType>` column per object type, and additional event attribute
columns. Timestamps are ISO 8601 with time zone; a malformed timestamp is
invalid.

## 3. OCPM techniques and PM4Py

Verified against the [PM4Py 2.7.23 API](https://processintelligence.solutions/pm4py/api/api/pm4py.ocel.html)
and the PM4Py `ocel.py` module:

```python
import pm4py

ocel = pm4py.read_ocel2("order-management.sqlite")   # or read_ocel, read_ocel2_json, ...
print(pm4py.ocel_get_object_types(ocel))

ocdfg = pm4py.discover_ocdfg(ocel)
ocpn = pm4py.discover_oc_petri_net(ocel)
graph = pm4py.discover_objects_graph(ocel, graph_type="object_interaction")
otg = pm4py.discover_otg(ocel)
etot = pm4py.discover_etot(ocel)

diag = pm4py.conformance_ocdfg(ocel, ocdfg)
# also: pm4py.conformance_otg(ocel, otg) and pm4py.conformance_etot(ocel, etot)
```

Other useful operations:
- `pm4py.ocel_object_type_activities(ocel)`: activities performed per object
  type.
- `pm4py.ocel_objects_ot_count(ocel)`: how many objects of each type each
  event relates to; a high count reveals many-to-many events.
- `pm4py.ocel_flattening(ocel, "order")`: flatten to a traditional log using
  one object type as case. This is a **view**: it can duplicate an event across
  cases or drop events unrelated to that object type.
- `pm4py.write_ocel2(ocel, path)` to export.

Tools: the open-source OCPM tool at <https://www.ocpm.info/> offers OCEL
import/export, flattening, filtering, OC-DFG and object-centric Petri nets, and
conformance over declarative/temporal rules
([OCPM overview](https://www.ocpm.info/)). Commercial suites (Celonis and
others) increasingly support object-centric models; verify support in the
version you use.

### OCPM checklist
- [ ] Object types and their definitions are written down; each object has a
  stable id.
- [ ] Event-to-object relationships are qualified where the role matters.
- [ ] Every event has at least one object; events with no object are listed.
- [ ] Object lifecycles have start and end events where possible.
- [ ] Event overlap and duplication under flattening are quantified if you
  flatten.
- [ ] Discovery and conformance report per object type, not only overall.
- [ ] Results are validated with the process owner on the real objects.

## 4. Predictive process monitoring (PPM)

PPM predicts the future of a running case: the next activity, the whole
remaining sequence, the outcome (approved, rejected, late), or a performance
measure such as remaining time or cost
([PPM concepts survey](https://link.springer.com/article/10.1007/s44311-024-00002-4);
[Handbook ch. 10](https://link.springer.com/chapter/10.1007/978-3-031-08848-3_10)).

Minimum discipline:
- **Define the decision first**: what action will the prediction trigger?
  Which case, when, and what will the team do differently?
- **Define the prediction target precisely**: next activity, final outcome,
  remaining time, or a binary "will breach SLA in the next X days".
- **Build features from prefixes**: activities, last activity, resource,
  elapsed time, case attributes, workload, history.
- **Split by time, never randomly**: train on the past, test on a later period
  of complete cases. A random split leaks future information.
- **Evaluate against a naive baseline** (last activity, majority class,
  average remaining time), with metrics that match the target (accuracy/F1
  for classes, MAE/MSE for time).
- **Report calibration and error by segment**, not one headline number.
- **Explain the limits**: a prediction is a correlation-based estimate, not a
  cause; it can be wrong for new variants and drift.
- **Measure the intervention**: does acting on the prediction improve the KPI?
  A model that predicts delay and no one acts changes nothing.
- Tooling exists in PM4Py, ProM and commercial platforms; if the data is small,
  a simple baseline plus a tree-based model may be enough. Do not present a
  model as production-ready without a backtest and an owner.

## 5. Streaming, online monitoring and drift

- Process mining is moving from static reports to continuous process
  intelligence: periodic refresh, alerts on SLA breaches, conformance drops,
  automation opportunities
  ([Process Excellence Network 2026 trends](https://www.processexcellencenetwork.com/process-mining/articles/6-trends-shaping-process-mining-in-2026)).
- Online/streaming conformance uses prefix alignments to judge a running case
  before it ends
  ([prefix alignments](https://link.springer.com/article/10.1007/s41060-017-0078-6)).
- Check for **concept drift**: the process changes (new policy, ERP upgrade,
  reorganization). Compare periods and variants; never assume the model of last
  year describes today.
- Operational monitoring needs: data refresh lag, extraction failure alerts,
  log quality tests in the pipeline, and a named owner for each alert.

## 6. Process mining and AI agents (2025-2026 state)

- Vendors and analysts describe process intelligence as context and
  monitoring infrastructure for AI agents: agents query process data and
  process mining checks agent behavior. A Forrester survey of 15 process
  intelligence suppliers reported that demand for using process intelligence as
  a precursor to AI averaged 52% while average adoption among existing
  customers was 34%; it called the state "technically viable; operationally
  nascent"
  ([Computer Weekly, 2026](https://www.computerweekly.com/feature/Undercover-agent-Can-process-mining-police-AI-automation)).
- A 2025 Deloitte study reported that 25% of respondents actively used AI with
  process mining, while 74% planned to
  ([Deloitte Global Process Mining Study 2025](https://delivery-p141552-e1488202.adobeaemcloud.com/adobe/assets/urn:aaid:aem:f7f3dfbb-efd7-48b3-8956-86ea1e6d389a/original/as/Document_Ebook_DELO-13844_Process_Mining_Studie_Celonis_Publikation_KS3.pdf)).
- Treat LLM-generated queries, labels and explanations as drafts: they must be
  verified against the log and the process owner. A language model that "reads"
  a process map is not evidence of conformance.
- Emerging research targets mining the behavior of agents themselves and
  governing actions from event data
  ([agentic process mining agenda](https://arxiv.org/html/2609.07984v2)).

## 7. Task mining combined with process mining

- Process mining answers **where across the end-to-end flow**; task mining
  answers **what people do inside a step**
  ([IBM task mining](https://www.ibm.com/think/topics/task-mining);
  [UiPath integration](https://www.uipath.com/blog/product-and-updates/task-mining-process-mining-integration-improving-process-analysis)).
- Workflow: locate the bottleneck or bottleneck candidates with process mining,
  then run task mining on the roles/teams at that step to find manual steps,
  application switching, re-keying and automation candidates.
- Task mining data is highly sensitive (screens, keystrokes): requires a
  privacy review before any collection.
- Deliverables: task-level map, automation candidate list with effort/benefit,
  and the process-mining evidence that the step matters.

## 8. Deliverable checklist

- [ ] Why OCPM or prediction was chosen, and what single-case analysis would
  have missed.
- [ ] OCEL schema: object types, event types, relationships, counts, and the
  format opened.
- [ ] Per-object-type findings and conformance diagnostics.
- [ ] For prediction: target, features, train/test split by time, baseline,
  metrics, calibration, and what action would use the output.
- [ ] For streaming: refresh lag, drift checks, alert owners, and log quality
  gates in the pipeline.
- [ ] For AI/LLM assistance: which parts were generated and how they were
  verified.
