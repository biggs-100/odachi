# SQL and data handling

## The grain comes first

- Say what one row of the result means ("one row per user per day in Lima").
- A join with a 1:N relationship repeats the parent row: aggregate the many side to
  the join grain first, or you double every sum and average.
- Check before and after every join: `COUNT(*)` vs `COUNT(DISTINCT key)` and the sum
  of the measure. If they moved unexpectedly, the join fanned out.
- `DISTINCT` is not a fix for duplicates: it hides a broken join instead of proving
  it.

## Aggregation rules

- `WHERE` filters rows before `GROUP BY`; `HAVING` filters groups after it.
- Never average averages: use `SUM(group_sum) / SUM(group_count)`.
- Never sum daily `COUNT(DISTINCT user_id)` (or any distinct count).
- For grouping keys, NULL groups with NULL. To exclude unknown groups, filter
  explicitly.
- `COUNT(*)` counts rows; `COUNT(col)` ignores NULLs; `COUNT(DISTINCT col)` ignores
  NULLs too.
- `AVG` ignores NULLs silently: its denominator is the non-null rows.

## NULL is unknown, not zero and not ''

- `col = NULL` is never true; use `IS NULL` / `IS NOT NULL`.
- `NOT IN (subquery)` returns **no rows** when the subquery yields a NULL. Use
  `NOT EXISTS` or `LEFT JOIN ... WHERE right.key IS NULL`.
- A filter on the right table of a `LEFT JOIN` in `WHERE` turns it into an
  `INNER JOIN`: put it in `ON` or use `IS NULL` on purpose.
- `COALESCE(col, 0)` must be a decision that missing means zero, not a habit. In a
  rate it biases both numerator and denominator.

## Dates and time

- Store instants in UTC (`timestamptz`); display in the reader's zone.
- Use half-open ranges: `ts >= start AND ts < next_start`. `BETWEEN` includes both
  ends, and a bare date is midnight.
- Compute a local day explicitly:
  `ts >= '2026-01-01'::timestamp AT TIME ZONE 'America/Lima'` and the next day.
  `date_trunc('day', ts, 'America/Lima')` is the shorthand where supported.
- Check DST in the zone (Peru has none; other audiences may).
- Never compare a partial period (month to date) with a complete one.

## Population and unit

- Write inclusion/exclusion criteria before grouping; filter them first.
- Decide the unit: events (`COUNT(*)`) vs people (`COUNT(DISTINCT person_key)`).
- Deduplicate by the business event id, not by arbitrary columns:
  `ROW_NUMBER() OVER (PARTITION BY event_id ORDER BY event_ts DESC) = 1`.
- Late-arriving events: filter by event time, keep a lookback window, record the
  extract cutoff.

## Cost and performance

- `LIMIT` does not limit the bytes a warehouse reads: preview with `LIMIT` on a few
  columns, or the table preview, instead of `SELECT * ... LIMIT`.
- `LIMIT` without `ORDER BY` returns an arbitrary subset.
- Filter on partition/cluster columns; dry run when the engine offers it; set a
  maximum bytes billed and a statement timeout.
- Use read-only, least-privilege credentials. Aggregate in the warehouse; do not pull
  raw rows into a notebook to aggregate there.
- Approximate distinct counts (HyperLogLog) are statistical estimates: never for
  billing, contracts or official numbers.

## Quality checks

A query is not trusted because it returned rows. Assert known invariants:

| Check | What it catches |
| --- | --- |
| `unique` on the primary key | Fan-out, duplicate events |
| `not_null` on keys and event time | NULL joins, lost rows |
| `accepted_values` on enums/statuses | Renamed categories, typos |
| `relationships` (foreign key) | Orphan rows (it skips NULL: test not null separately) |
| freshness of the newest event | Stale source |
| row-count drift vs previous period | Silent pipeline change |
| reconciliation to the source total | Filter or unit error |

Tools: dbt tests, Great Expectations, Soda; a data contract (e.g. Open Data Contract
Standard) states grain, owner, filters, time zone, PII class and refresh lag.

## Personal data

- Identify direct identifiers (name, email, id document) and quasi-identifiers
  (date of birth, city, job, sex, income) before reading or exporting.
- Minimise: select only the columns the question needs, aggregate before export,
  drop identifiers as early as possible. GDPR Art. 5(1)(c); Peru's Ley 29733 Art. 7
  ("adecuado, relevante y no excesivo").
- Pseudonymised or hashed data is still personal data: keep the mapping key
  separate and never call it anonymous.
- Aggregated output: k-anonymity (each person indistinguishable from k-1 others),
  l-diversity for sensitive attributes, primary and complementary suppression so
  totals cannot reveal a suppressed cell.
- Suppression thresholds vary by authority (CDC WONDER 1-9; U.S. Cancer Statistics
  < 16; NCHS denominator < 30; CDPH < 5 numerator / < 100 denominator): use the one
  the data-sharing agreement or regulator requires.
- Logs and access: least privilege, documented access review, retention of local
  extracts as the regulation requires (Peru DS 016-2024-JUS asks for access logs
  kept at least two years).

## The pitfalls list

- `DISTINCT` to make duplicated output disappear.
- `UNION` (dedupes) vs `UNION ALL` (faster, keeps everything).
- Integer division: `5 / 2 = 2`; cast to numeric/float before dividing.
- `float` for money rounds cents away; `money` depends on locale: use `numeric`.
- Collation: `'a' = 'A'` may be true or false depending on the column's collation.
- `ORDER BY` in a subquery without `LIMIT` is not an ordering contract.
- Implicit casts: write the cast, do not trust the engine's guess.
- Identifiers are text: Excel strips leading zeros and turns long numbers into
  scientific notation. Export CSV UTF-8 with BOM for Excel and import IDs as text.

## Investigating a number that looks wrong

1. Restate the metric: definition, grain, period, time zone, filters, denominator.
2. Count rows and sums per CTE before and after each join.
3. Check NULL losses, `LEFT JOIN` filters, duplicate event ids, late arrivals and
   incomplete periods.
4. Recompute with half-open date bounds and exact distinct counts.
5. Reconcile against the source total.
6. Compare with an independent source or the previous period before explaining the
   difference.
7. Only then change the definition or the query.
