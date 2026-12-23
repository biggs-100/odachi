# The numbers: what lives beside every figure, and the traps never crossed

## What always accompanies a number

- The estimate, its **n**, its **time window**, its **definition**, its **source** and
  the **comparison baseline**.
- An interval or a stated uncertainty when the data is a sample of anything.
- The denominator whenever a percentage is printed. A tiny denominator is never a
  bare percentage: print `X% (n=...), 95% CI a-b` (with the numerator and
  denominator), or suppress it per policy. "100% (3 of 3)" is a lie by omission.

**Never report**: a bare percentage from a tiny denominator, "statistically
significant" without direction and magnitude, a p-value alone, an unlabeled partial
period, or more decimals than the raw data supports.

## Choosing the centre

- Skewed data (income, latency, spend, session time): report **median** and **mean**,
  plus p90/p95/p99 when the tail is the experience. The mean follows the tail; the
  median does not.
- Never average averages: combine groups with `SUM(total) / SUM(n)`.
- Rates for comparing populations, counts for burden. A count across unequal
  populations compares population size, not behaviour.
- Log scale for ratios and orders of magnitude only; zero never appears on it.

## The traps

| Trap | What it looks like | How to catch it |
| --- | --- | --- |
| Simpson's paradox | A pooled difference reverses or vanishes inside each group | Stratify by the plausible confounder; show both tables |
| Collider bias | Conditioning on a shared effect (hospitalised, "active users", "respondents") creates a false link | Ask what the selection is; compare with the unselected source if possible |
| Selection / survivorship bias | Only survivors or followers are in the data | Ask who is missing; healthy-user bias makes observational effects look larger |
| Regression to the mean | Extremes improve after any "treatment" | Compare with a control group, not with last period |
| Base-rate neglect | A "90% accurate" test looks certain; a rate ignores how rare the event is | Show the joint counts; compute positive predictive value |
| Denominator shift | A rate falls because the denominator grew | Print numerator and denominator separately every time |
| Average of averages | Weighted mean differs from the mean of group means | Recompute `SUM(total)/SUM(n)` |
| Small sample / "n=1" | Anecdote or small subgroup generalised | Show n, exact interval, and refuse the percentage if it is unreliable |
| Multiple comparisons / forking paths | "It was significant" after many cuts | Pre-specify the primary cut; report every cut attempted |
| Optional stopping (peeking) | A test wins early and loses later | Fix the duration or sample size; check SRM |
| Sample ratio mismatch | Treatment/control split is not the intended ratio | Chi-square test of the split; investigate before reading results |
| Novelty / seasonality | Effect fades over weeks or repeats every year | Compare with the same period last year; watch the trend across the window |
| Leakage | A model is great in dev and bad in production | Split before touching; features available at prediction time only; forward test |
| Class imbalance | Accuracy 99% on a 1% positive class | Precision, recall, PR curve, confusion matrix |
| No baseline | A model "works" but beats nothing | Naive baseline first (last value, majority class, single rule) |

## Time series and cohorts

- Check seasonality (fixed, known period), trend, autocorrelation and structural
  breaks before comparing periods.
- Never compare month-to-date with a full month. Compare equal elapsed days or
  complete periods, and label the window.
- Period and cohort metrics answer different questions (this year's people vs
  people who started together). Keep cohort, event, window and denominator stated.
- Churn = lost in the period / at the start of the period: say which period and
  which denominator.

## Causality

- **Randomised experiment** (A/B test) is the design where the identification
  holds by construction: randomise, pre-size for the minimum detectable effect,
  fix the duration, check SRM and guardrails, then read the effect.
- **Quasi-experiments** are only as good as their untestable assumptions:
  - difference-in-differences: parallel trends in the absence of treatment;
  - regression discontinuity: continuity of potential outcomes at the cutoff;
  - instrumental variables: relevance (testable), exclusion, monotonicity; it
    identifies a local average effect;
  - propensity scores: no unmeasured confounders.
- If there is no randomisation and no defendable design, say the data cannot answer
  the causal question, and name what data or experiment would. Hernan & Robins
  (*What If*) put it plainly: there is no way to test the untestable assumption, so
  causal inference from observational data is a risky task.

## Choosing the statistic

| Question | Tool | It does NOT measure |
| --- | --- | --- |
| Two group means differ | Welch t-test with a CI | A difference in medians |
| Two distributions differ in order | Mann-Whitney U (`P(X<Y)=0.5`) | A median difference; it is sensitive to shape |
| Any statistic's uncertainty | Bootstrap CI, named with its statistic | A probability the true value is in the interval |
| Two variables move together | Pearson correlation (linear) | Causation |
| Prediction | Regression / tree / model validated on untouched future data | Cause, or "importance" as cause |
| Complete count vs sample | Census covers everyone; a sample needs known selection probabilities | Representativeness from a convenience sample alone |

## Reporting p-values

- A p-value is the probability of data at least this extreme if the null were true.
  It is not the probability the null is true, and it does not measure the size or
  importance of the effect.
- Report the estimate, the interval and the direction. **Never conclude "there is
  no difference" because p > 0.05**: absence of evidence is not evidence of absence.
- A statistically detectable effect can be practically trivial. Say whether the
  size matters for the decision.

## Small denominators

- Standard practice suppresses proportions from denominators below ~30, or when
  the 95% confidence interval is very wide (NCHS: denominator < 30, CI width >=
  0.30, or width 0.05-0.30 with relative width > 130%).
- Report `X% (n=...), 95% CI a-b` for anything near the limit.
- Avoid spurious precision: at most one extra decimal over the raw data; round
  consistently within a table.

## When to call a statistician

- Sampling and weighting, survey inference, confidence intervals for complex
  estimates.
- Causal claims: did X cause Y, effect sizes, experiments and quasi-experiments.
- Survival, time-series models, forecasting, small-subgroup estimation.
- Disclosure control and small-cell suppression.
- Any result that will be published as official or legal evidence.
