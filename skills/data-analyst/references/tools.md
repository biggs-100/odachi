# Tools and reproducibility: when to use what

The tool follows the workload, the shape of the data and its size. There is no
ranking of tools; there is a question that each answers more cheaply.

## The toolchain, by job

| Job | Tool | Why |
| --- | --- | --- |
| A quick look at a small CSV/Parquet (roughly under a few million rows), or stats/ML glue | pandas in a notebook or script | Tabular data, eager, the common path |
| Relational SQL over local CSV/Parquet/DataFrames, joins, window functions, big scans of local files | DuckDB | Embedded OLAP engine, queries files and DataFrames in place, no server |
| Repeated aggregations or data larger than memory | Polars lazy API with streaming (or a columnar warehouse) | Lazy evaluation and streaming; pandas is eager only |
| A local single-user file, an app's embedded store | SQLite | Local single file; not for network or concurrent multi-user writes |
| Many concurrent writers, permissions, constraints, a shared system of record | A client/server database (Postgres first) | Concurrency, roles and integrity |
| R's statistics and visualisation ecosystem | R with `renv` | Exact R package versions; see `r4ds.hadley.nz` |
| A human-facing small table, an input template | Excel / spreadsheet | A deliverable, not the compute engine |
| Any number that must be rerun, reviewed or audited | Script or pipeline, lockfile, git, tests | Reproducible and auditable |

Source: DuckDB "Why DuckDB", docs, 2026-12. Source: Polars "Lazy API" and
"Streaming", docs, 2026-12. Source: pandas documentation, 2026-12. Source: SQLite
"Appropriate Uses For SQLite", docs, 2026-12.

- **Excel is a deliverable or an input, not the pipeline.** Large data may not
  display and can distort conclusions; a spreadsheet carries no audit trail. Export a
  clean CSV (UTF-8 with BOM for Excel), and never let Excel mangle IDs or dates on
  the way back in.
- **Notebooks to explore; scripts and pipelines to repeat, review or publish.** A
  notebook's out-of-order cells are not a reproducible run. The minimum for a
  repeated analysis: no manual steps, version-controlled code, peer review, a Git
  audit trail, versioned documentation.
- **Dashboards only as a maintained product**: repeated audience, frequent automated
  updates, someone responsible for it. A one-off finding is a report.

## The reproducibility floor

- Raw input is kept untouched and is named (file, version, extract date).
- Every transformation is code, in version control; no manual edits in a sheet.
- The environment is locked: interpreter version, packages, and a lockfile
  (`uv.lock`, `renv.lock`, etc.) committed with the code.
- The exact command is recorded, and the seeds of any randomness.
- Intermediates are kept so a later reader can inspect each layer.
- Every output can be traced to the run that produced it: who decided what, when,
  with what evidence.
- Before delivery: rerun from raw, dual-run (another tool or a blinded rerun), and a
  peer review that asks "can I generate the same outputs?".
- FAIR for shared data: Findable, Accessible, Interoperable, Reusable (Wilkinson et
  al., 2016).

## Simple statistics before ML

- Start with the question, the metric, the denominator, the baseline, and a simple
  descriptive comparison.
- ML is justified to **predict or classify at scale**, not to explain a cause. A
  model's feature importance is not a cause; use a causal design for that.
- Always beat a naive baseline (last value, majority class, one rule) before
  trusting a complex model, and validate on untouched future data.
- For rare events, report precision, recall and the confusion matrix/PR curve, not
  accuracy or ROC alone.

## When to call a statistician or methodologist

Sampling and weighting; inference and confidence intervals for complex estimates;
causal claims; survival or time-series modelling; small-subgroup estimates;
disclosure control; anything published as official or legal evidence.

## When the data cannot answer

Say it plainly and name what would answer it: a missing outcome, a missing
denominator, no comparison group, no identifying variation, or a period too short.
Do not substitute an explanation for the missing design.

## Authoritative reading

- Bruce, Bruce & Gedeck, *Practical Statistics for Data Scientists*, 2nd ed.
- Wickham, Cetinkaya-Rundel & Grolemund, *R for Data Science*, 2nd ed. -
  https://r4ds.hadley.nz/
- Wilke, *Fundamentals of Data Visualization* - https://clauswilke.com/dataviz/
- Cunningham, *Causal Inference: The Mixtape* - https://mixtape.scunning.com/
- Hernan & Robins, *Causal Inference: What If* -
  https://miguelhernan.org/s/hernanrobins_WhatIf_2jan25.pdf
- Knaflic, *Storytelling with Data* - https://www.storytellingwithdata.com/books
- ASA Ethical Guidelines for Statistical Practice -
  https://www.amstat.org/your-career/ethical-guidelines-for-statistical-practice
