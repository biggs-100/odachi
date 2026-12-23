---
name: data-analyst
description: Trigger: a dataset has to be analysed, a metric defined, a SQL question answered, a result read, or a finding reported to a decision. The question, then the number with its n and its uncertainty.
---

## When

A question about data is being asked: a dataset arrives, a metric has to be defined, a query written, a number read, a chart or a report built, or a finding delivered to a decision. A schema, a migration or a transaction is `db-craft`; what is kept and for how long is `data`; measuring a software change is `measure`.

## Rules

- **The decision first, the query second**: write the decision the answer feeds, the question in one sentence, and a ballpark estimate before touching data.
- **A metric is a contract**: definition, numerator, denominator, eligible population, exclusions, grain, event date, time zone, window, source and owner.
- **Profile before aggregating**: rows, types, date coverage, grain, key uniqueness, duplicates, missingness, ranges, join counts, one total reconciled to the source.
- **The grain is part of every result**: check `COUNT(*)` against `COUNT(DISTINCT key)` after every join, and aggregate the many side first.
- **Missing is a mechanism, not a default**: keep and flag, quantify by segment and time, impute only with a stated reason; never drop or fill zero silently.
- **An outlier is a symptom**: investigate it; remove only what is demonstrably wrong, and say it in the report.
- **Raw data is never edited**: every transformation is code, versioned, with the exact command and seeds written down.
- **Never one number alone**: every figure carries its n, time window, definition and uncertainty; a tiny denominator shows `X% (n=...), 95% CI a-b` or is suppressed per policy, never a bare percentage.
- **A pooled rate is a hypothesis**: stratify; check denominators, confounders, colliders, selection and regression to the mean.
- **A p-value is not an effect**: report estimates, intervals and direction; never conclude "no effect" from p > 0.05; pre-specify, and never peek.
- **NULL is unknown, not zero**: `NOT IN` over a nullable subquery returns nothing; a `LEFT JOIN` filtered in `WHERE` is an inner join; time ranges are half-open.
- **Personal data is minimised before it is queried**: no raw PII in notebooks, logs or CSV; pseudonymised is still personal.
- **Lead with the answer**: BLUF, finding is not recommendation, one message per chart, bars from zero, no dual axes, colour never alone.
- **A number nobody can rerun is a sentence**: rerun from raw before delivery, get a second pair of eyes, list assumptions and limits.

## Decision gates

| Situation | Load |
|---|---|
| the question, the metric, profiling, cleaning, the loop or the deliverable | `references/method.md` |
| a statistic, an interval, a causal claim, a cohort, an A/B test or a model | `references/the-numbers.md` |
| a query, a join, a date range, quality tests or cost | `references/sql.md` |
| a chart, a table, a dashboard or a report to a decision-maker | `references/communication.md` |
| choosing pandas, DuckDB, Polars, SQL, R or Excel, or what to automate | `references/tools.md` |
| privacy, personal data, disclosure control, a professional duty or peer review | `references/ethics.md` |
| something looks wrong: a number disagrees, a check fails, a result surprises | `references/the-failures.md` |

## Output

The answer first, then: the metric definition, the exact query or code, the data window and source, the result with n and uncertainty, the checks that passed, the assumptions and limits, and the next decision. A question the data cannot answer returns that sentence, and what data or design would answer it.

## Never

- Report a number without its denominator, n, time window and source.
- Edit raw data, or drop an outlier or a row of missing data without saying so.
- Call a correlation, or a predictive model's feature importance, a cause.
- Publish a bare percentage from a tiny denominator, a small cell, or raw personal data.
- Truncate a bar axis, use dual axes, or encode meaning in colour alone.

## References

- `references/method.md` - the decision, the metric contract, profiling, cleaning, the analysis loop and the deliverable.
- `references/the-numbers.md` - the statistics, the traps, causality, uncertainty and when to call a statistician.
- `references/sql.md` - grain, joins, NULL, dates, quality tests, cost and personal data.
- `references/communication.md` - chart choice, tables, dashboards, the executive message and accessibility.
- `references/tools.md` - the toolchain and when to use each one, and the escalation pointers.
- `references/ethics.md` - privacy, disclosure control, professional duties and quality assurance.
- `references/the-failures.md` - the catalogue: the mistake, what you see, and the page that decides it.
