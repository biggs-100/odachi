# The failures: symptom, cause, and the page that decides it

A catalogue to start from when something does not add up. Each row names the page
that has the rule.

## The number is wrong

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| Total is bigger than the source after a join | Join fan-out (1:N duplicated the parent) | Aggregate the many side to the join grain; compare `COUNT(*)` and `COUNT(DISTINCT key)` before/after | `references/sql.md` |
| User count changes every day | Summing daily `COUNT(DISTINCT user_id)` | Distinct over the whole period, or a proper window | `references/sql.md` |
| A filter hides all rows | `NOT IN` over a subquery that contains NULL | `NOT EXISTS` or `LEFT JOIN ... WHERE key IS NULL` | `references/sql.md` |
| Unmatched rows disappear after a `LEFT JOIN` | A condition on the right table in `WHERE` | Move it to `ON`, or filter `IS NULL` on purpose | `references/sql.md` |
| Daily totals shifted by a day or missing rows at midnight | Truncating UTC and calling it a local day; `BETWEEN` on timestamps | Half-open ranges in local time (`AT TIME ZONE`) | `references/sql.md` |
| Average of groups does not match the overall average | Average of averages | `SUM(total) / SUM(n)` | `references/the-numbers.md` |
| A rate is over 100% | Denominator is wrong (unit, filter, denominator smaller than numerator) | Recheck denominator definition and unit | `references/method.md` |
| "100%" with 3 users | Tiny denominator | Show numerator/denominator and interval; suppress if policy says so | `references/the-numbers.md` |
| Results differ from the dashboard | Different definition, time window, time zone, exclusions or extract date | Write both definitions side by side and reconcile totals | `references/method.md` |
| `COUNT(*)` and `COUNT(col)` disagree | NULLs in the column | Decide what NULL means; do not silently coalesce | `references/sql.md` |
| Money totals off by cents | `float` or locale `money` | `numeric` | `references/sql.md` |
| IDs lost their leading zeros or turned into dates | CSV opened in Excel | Export CSV UTF-8 with BOM, import IDs as text | `references/sql.md` |
| The result changed between two runs of the same query | Different extract date, late data, non-deterministic ordering, or filters | Record extract cutoff; use `ORDER BY`; check late arrivals | `references/method.md` |

## The conclusion is wrong

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| The overall difference reverses inside every group | Simpson's paradox: a confounder | Stratify; show both tables | `references/the-numbers.md` |
| A treatment "worked" but no control was run | Regression to the mean | Compare with a control group | `references/the-numbers.md` |
| Among active users, X and Y correlate with no mechanism | Collider/selection bias | Ask what selection is happening; compare the unselected source | `references/the-numbers.md` |
| The bug appeared only in the respondents | Nonresponse / convenience sample | Describe selection; do not generalise; weight if possible | `references/the-numbers.md` |
| A/B test win disappeared | Peeking, SRM, novelty effect, seasonality | Check the split ratio, fixed duration, and the same period last year | `references/the-numbers.md` |
| Even after adjustments the effect persists, then reverses in the refresher | Multiple comparisons / forking paths | Pre-specify; hold out for confirmation | `references/the-numbers.md` |
| The model is great in dev, poor in production | Leakage, overfitting, wrong split | Split before touching; forward validation; baseline | `references/the-numbers.md` |
| The comparison used a partial month | Comparing month-to-date with a full month | Compare equal elapsed days or complete periods | `references/the-numbers.md` |
| "There is no effect" because p > 0.05 | Absence of evidence read as evidence of absence | Report the interval; say what the data can and cannot show | `references/the-numbers.md` |
| No randomization and a regression called causal | Untestable assumptions not stated | Name the design and assumptions or say the data cannot answer | `references/the-numbers.md` |

## The message did not land

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| A 5% difference looks huge | Truncated bar axis | Start bars at zero | `references/communication.md` |
| Lines cross, ranking changes with the axis choice | Dual axes | Two charts, indexed chart, annotations | `references/communication.md` |
| Chart is unreadable in grayscale or for a colour-blind reader | Colour as the only channel; rainbow | Direct labels, colour-blind-safe palette, patterns | `references/communication.md` |
| Reader asks "so what?" | Method-first report; no BLUF | Answer first, pyramid, finding vs recommendation | `references/communication.md` |
| Reader cannot find a number | Dashboard used for a finding; no table | A report with a table for exact values | `references/communication.md` |
| The report has a colour palette but nobody can read it with a screen reader | No text alternative, image-only title | Alt text with the message; data table; SVG; page-text title | `references/communication.md` |

## Process failures

| What you see | Likely cause | Fix | Page |
| --- | --- | --- | --- |
| Nobody can rerun the analysis | Manual steps, no lockfile, untracked data | Code, lockfile, exact command, seeds, raw data kept (immutable) | `references/tools.md` |
| Two reports give different answers for "the same" metric | No metric contract | Write definition, numerator, denominator, exclusions, window, zone, owner | `references/method.md` |
| A reviewer finds a number without source | No assumption/source/decision log | Deliverable checklist | `references/method.md` |
| Personal data in a notebook or CSV | No minimisation or classification before querying | Select minimal columns, aggregate, classify identifiers | `references/ethics.md` |
| A small cell is obviously small because the total allows subtraction | No complementary suppression | Suppress a second cell; threshold per policy | `references/ethics.md` |
| A stakeholder says the analysis is biased | No disclosure of assumptions, limitations, alternate explanations | B.1-B.2 of the ASA guidelines: write them in the deliverable | `references/ethics.md` |
| A decision was taken on a number nobody second-checked | No peer review / dual run | Rerun from raw, second pair of eyes, checklist | `references/ethics.md` |
