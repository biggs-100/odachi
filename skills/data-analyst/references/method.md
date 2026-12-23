# The method: question, metric, profile, clean, conclude

An analysis is a record someone can read and rerun. The order below exists because
each step makes the next one cheaper and harder to fake. The research behind every
rule is in `docs/data-analyst-research.md`.

## Before touching data

- **Say the decision the answer feeds.** "Why do we need this number?" is the first
  question. If nobody decides anything with it, it is not an analysis yet.
- **Write the question in one sentence** and confirm it with the person who asked.
  A vague request comes back with 2-3 precise candidate questions, never with a
  random query.
- **Write a ballpark estimate** (back-of-the-envelope) before running anything. The
  result that disagrees with it by an order of magnitude is where bugs live.
- **Pre-specify the primary analysis.** Every cut you try after seeing the data is
  exploratory and is labelled so: the garden of forking paths is what turns one
  ordinary analysis into many hidden comparisons.

## The metric contract

Before computing a number anyone will act on, write it down:

| Field | What it says |
| --- | --- |
| Definition | The metric in one plain sentence. |
| Numerator | What is counted, in which unit (events, people, sessions, money). |
| Denominator | The population and its count; the unit must match the numerator. |
| Eligible population | Who is in at all. |
| Exclusions | Test accounts, bots, employees, refunds, cancelled orders - named. |
| Grain | What one row of the result means. |
| Event date | Which date field defines when it happened (not when it was loaded). |
| Time zone | Local day boundaries, and whether the window is half-open. |
| Time window | Exact start and end; incomplete periods are marked. |
| Source & owner | The table/file and who owns the definition. |
| Known limits | What the number cannot show. |

Check: numerator is a subset of denominator, and a rate can never exceed 100% for an
honest reason. If a percentage is over 100%, the denominator is wrong.

## Profile before aggregating

For every dataset, before any grouping:

1. Row count, column count, types, first rows.
2. Date coverage: min and max of the event date, count per month or day, gaps.
3. Grain: what makes a row unique; `COUNT(*)` vs `COUNT(DISTINCT key)`; duplicates.
4. Missingness per column: count and percent, and by segment and time.
5. Ranges: min/max/mean/median of numeric columns; top and bottom values of
   categories; dummy values (`999`, `-1`, `1900-01-01`, `"N/A"`, empty string).
6. Unit check: thousands vs millions, currency, date formats, IDs as text.
7. Join integrity: rows before and after each join, unmatched keys on both sides.
8. One total reconciled against the source of truth (an official total, the source
   table, the previous report).

Data smells to look for: dummy values, integer stored as string, inconsistent
casing, abbreviations that mean different things, `unknown` mixed with `NULL`,
duplicate rows differing only in a timestamp, a category that vanishes in a filter.

## Cleaning without lying

- **Missing data**: decide with the mechanism in mind.
  - MCAR (missing completely at random): dropping rows is unbiased but wastes data.
  - MAR (missing explained by other observed columns): multiple imputation is the
    honest route; single imputation understates the uncertainty.
  - MNAR (missing depends on the missing value itself): any imputation is a guess;
    report the range and run a sensitivity check.
  - Default: keep the rows, flag missing values, quantify them per segment and
    time, and say what was done.
- **Outliers**: investigate each one. If it is a demonstrable error, correct it. If
  not, keep it, report the result with and without it, and use a robust statistic
  (median, trimmed mean) if the tail is real. Never auto-delete.
- **Types, dates, units, encoding**: cast explicitly; parse dates with an explicit
  format; keep IDs as text; check the time zone; deduplicate on the natural key,
  not only on exact identical rows.
- **Late-arriving data**: filter by event time, record the extract timestamp and
  the cutoff, and flag the incomplete final period instead of comparing it with a
  complete one.

## The analysis loop

1. Query with the narrowest thing that answers the question.
2. Read the numbers aloud: does the total match the ballpark? Does the sum of
   groups equal the total? Does the count match a first COUNT?
3. Ask what else could explain it: a different population, a season, a definition
   change, a missing source, regression to the mean, a denominator shift.
4. Test the alternative explanation (a second query, a stratifier, the same period
   last year).
5. Only then conclude, and write what would change the conclusion.
6. Stop when the next refinement cannot change the decision, or at the
   pre-agreed stopping point - never because the result just became significant.

## The deliverable

- The answer first, in one or two sentences.
- The metric definition and the time window.
- The exact query or code (the file and the command that ran it).
- The result with n and uncertainty; the comparison baseline.
- What was checked and passed (row counts, reconciliations, tests).
- Assumptions, limits and what the data does not show.
- The next decision or the question that remains open.

## Reproducibility floor

- Raw data stays untouched; every transformation is code in version control.
- Pin the environment (interpreter version, `uv.lock` / `renv.lock`, packages).
- Record the exact command, the seeds, the data extract date and the data version.
- Keep intermediates so a later reader can inspect each layer.
- Before delivery: re-run end to end from raw; get a second person (or a blinded
  re-run) to reproduce the headline numbers (peer review that asks "can I generate
  the same outputs?"); log assumptions, decisions and who signed them off.
- Shared data follows FAIR: Findable, Accessible, Interoperable, Reusable
  (Wilkinson et al., 2016).
