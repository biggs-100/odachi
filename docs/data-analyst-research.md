# The data analyst's craft: research behind the `data-analyst` skill

Researched on 2026-12-23 for feature 0545, to write the skill
`skills/data-analyst/`. Five independent research tracks, each asked to use
primary sources (official documentation, standards, peer-reviewed papers,
authoritative books) and to separate verified facts from practitioner consensus
from recommendation. Every source below was accessed on 2026-12-23.

What a senior data analyst knows, in one sentence: **the question and the
decision come before the query; the number never travels without its
definition, its n, its window and its uncertainty; and the one thing never done
is to hide a transformation, an exclusion or a limitation.**

## 1. The method

### 1.1 The decision before the query

- Analysis is "the collection, manipulation and interpretation of information
  and data for use in decision-making" ([The AQuA Book](https://www.gov.uk/guidance/the-aqua-book)).
  It warns that when a commissioner cannot state a well-defined problem, the
  first work is structuring the problem, not querying.
- "Double check exactly what the customer is asking for... In a worst-case
  scenario this could lead to the wrong analysis informing policy." ([Analysis
  Function, urgent quality assurance](https://analysisfunction.civilservice.gov.uk/policy-store/top-tips-for-quality-assuring-urgent-pieces-of-ad-hoc-statistical-analysis/))
- Confirm the question, then write a ballpark ("back of the envelope")
  estimate before running anything: the estimate is the sanity check the result
  later has to agree with (same source).
- `GovS 010: Analysis` lists "challenging and testing the understanding of the
  problem" as an assurance activity ([GovS 010](https://www.gov.uk/government/publications/government-analysis-functional-standard--2/government-functional-standard-govs-010-analysis)).

### 1.2 A metric is a contract, not a label

- A proportion's "numerator cases are a subset of the denominator cases", and
  "denominator exclusions are cases the measured entity should remove from the
  measure population and denominator before determining whether numerator
  criteria are met" ([CMS measure specifications](https://mmshub.cms.gov/measure-lifecycle/measure-specification/specifications-measure-category)).
- HEART: articulate goals, then signals, then metrics; "Raw counts will go up
  as your user base grows, and need to be normalised; ratios, percentages, or
  averages per user are often more useful." ([Rodden et al., CHI 2010](https://dl.acm.org/doi/pdf/10.1145/1753326.1753687))
- A metric contract states: plain definition, numerator, denominator, eligible
  population, exclusions (bots, tests, employees, refunds), grain, event-date
  field, time zone, time window, source, owner, known limitations. (Synthesis
  of the CMS and HEART sources plus practitioner checklists; the composite
  field list is not itself a standard.)
- SMART objectives (Doran 1981) apply to the decision statement, not to the
  number.

### 1.3 Initial data analysis before exploratory data analysis

"Ten simple rules for initial data analysis" ([Baillie et al., PLOS Comput
Biol 2022](https://journals.plos.org/ploscompbiol/article?id=10.1371/journal.pcbi.1009819))
separates:

- **IDA** - integrity and preconditions: "(1) metadata setup; (2) data
  cleaning; (3) data screening; (4) initial data reporting; (5) refining and
  updating the research analysis plan; and (6) documenting and reporting IDA."
  It expects "50% to 80%" of the time on setup and understanding.
- **EDA** - hypothesis generation. "While EDA is a hypothesis-generating
  activity, IDA primarily ensures transparency and integrity of preconditions."

Profile every dataset before aggregating: rows, columns, types, date coverage,
grain, key uniqueness, duplicates, missingness, ranges, top and bottom values,
count before and after every join, one total reconciled against the source of
truth. Profiling tasks (single-column cardinalities, types, value distributions;
multi-column correlations and outliers; unique column combinations, functional
and inclusion dependencies) are catalogued in [Abedjan, Golab & Naumann,
*Profiling relational data*](https://link.springer.com/article/10.1007/s00778-015-0389-y).

### 1.4 Quality dimensions and data smells

- Six dimensions: completeness, uniqueness, consistency, timeliness, validity
  and accuracy. "It is important not to confuse the completeness of data with
  its accuracy. A complete data set may have incorrect values in fields, making
  it less accurate." ([Government Data Quality Framework](https://www.gov.uk/government/publications/the-government-data-quality-framework/the-government-data-quality-framework))
- Data smells: 36 catalogued in three categories (believability,
  understandability, consistency), e.g. Dummy Value (`999` as an age), Integer
  as String, inconsistent casing, abbreviation inconsistency ([Foidl et al.,
  arXiv:2203.10384](https://arxiv.org/abs/2203.10384)).
- Check units (thousands, millions, billions), date formats, and reconcile the
  total against the source ([Analysis Function urgent QA](https://analysisfunction.civilservice.gov.uk/policy-store/top-tips-for-quality-assuring-urgent-pieces-of-ad-hoc-statistical-analysis/)).

### 1.5 Cleaning without lying

- **Missing data**: mechanisms MCAR, MAR, MNAR. "Listwise deletion or complete
  case analysis, produces unbiased estimates if the data are MCAR, but it may
  result in bias when data are MAR or MNAR." "For any nontrivial amount of
  missing data (say, >5%)... listwise deletion is not recommended." "Even when
  data are MCAR, most single imputation methods provide biased estimates and
  incorrect standard errors." "It is therefore only possible to reject the MCAR
  assumption, but not to test for a particular mechanism." ([Schober & Vetter,
  Anesth Analg 2020](https://pmc.ncbi.nlm.nih.gov/articles/PMC7553195))
  Default: keep and flag, quantify missingness by column, segment and time,
  compare missing vs non-missing, multiple imputation if MAR is plausible,
  sensitivity analysis for MNAR.
- **Outliers**: "Outliers may be due to random variation or may indicate
  something scientifically interesting. In any event, we typically do not want
  to simply delete the outlying observation." "The best attitude is that
  outliers are our 'friends'." Box-plot fences are Q1 - 1.5*IQR / Q3 + 1.5*IQR
  for mild outliers and 3*IQR for extreme ones; modified Z-scores with
  MAD > 3.5 for labelling; Grubbs for a single outlier and generalized ESD for
  several ([NIST/SEMATECH e-Handbook §1.3.5.17](https://www.itl.nist.gov/div898/handbook/eda/section3/eda35h.htm)).
- **Raw data is immutable**: "Whenever possible, rely on the execution of
  programs instead of manual procedures to modify data." ([Sandve et al., PLOS
  Comput Biol 2013](https://journals.plos.org/ploscompbiol/article?id=10.1371/journal.pcbi.1003285))
  "Save the raw data... It is tempting to overwrite raw data files with
  cleaned-up versions, but faithful retention is essential" ([Wilson et al.,
  PLOS Comput Biol 2017](https://pmc.ncbi.nlm.nih.gov/articles/PMC5480810)).
- **Late-arriving data**: use event time, not processing time, for reproducible
  results ([Apache Flink: time](https://nightlies.apache.org/flink/flink-docs-stable/docs/concepts/time));
  a late-arriving fact finds "the dimension keys that were effective when the
  late arriving measurement event occurred" ([Kimball Group](https://www.kimballgroup.com/data-warehouse-business-intelligence-resources/kimball-techniques/dimensional-modeling-techniques/late-arriving-fact)).
  Record the extract timestamp and the cutoff; flag the incomplete final period.

### 1.6 Reproducibility and the deliverable

- The ten rules of reproducible research: track how each result was produced,
  avoid manual manipulation, archive exact program versions, version-control
  scripts, record intermediate results, record random seeds, store raw data
  behind plots, generate hierarchical output, connect statements to results,
  provide access to scripts and runs ([Sandve et al. 2013](https://journals.plos.org/ploscompbiol/article?id=10.1371/journal.pcbi.1003285)).
- **Reproducible is not auditable**: "Who made each decision? When was this
  decision made? What evidence was this decision based on?" ([QA of Code for
  Analysis and Research](https://best-practice-and-impact.github.io/qa-of-code-guidance/principles.html)).
- **A deliverable contains**: metadata, sources and extract date; the sample
  flow or inclusion/exclusion criteria; the cleaning summary and every rule;
  missingness by variable; distributions; the metric definition; the commands
  and versions; the assumptions log (each assumption, its effect, who made it,
  who signed it off); the decisions log; the limitations; and the answer first.
  (PLOS IDA report content; AQuA Book; data dictionary from QA of Code
  guidance.)

### 1.7 The analysis loop

- Pre-specify the main analysis and call everything else exploratory
  ([Nosek et al., PNAS 2018](https://www.pnas.org/doi/10.1073/pnas.1708274114)).
- Beware the **garden of forking paths**: "It is possible to have multiple
  potential comparisons... without the researcher performing any conscious
  procedure of fishing through the data" ([Gelman & Loken, *The Statistical
  Crisis in Science*](https://sites.stat.columbia.edu/gelman/research/published/ForkingPaths.pdf)).
- Ask of every cut: *would I have run exactly this analysis if the data had
  looked different?*
- Before concluding, name the alternative explanations; check whether related
  data sources tell the same story ([Quality statistics in government](https://analysisfunction.civilservice.gov.uk/policy-store/quality-statistics-in-government/)).
- **Stopping**: fix a horizon or use always-valid sequential methods; "peeking"
  at an A/B test as soon as it is significant "seriously inflates false positive
  rates" ([arXiv:2212.11366](https://arxiv.org/html/2212.11366); [Johari et al.
  2021](https://pubsonline.informs.org/doi/10.1287/opre.2021.2135)).
- Before delivery: re-run from raw, dual-run (another tool or blinded), peer
  review, QA checklist with owner and date ([urgent QA](https://analysisfunction.civilservice.gov.uk/policy-store/top-tips-for-quality-assuring-urgent-pieces-of-ad-hoc-statistical-analysis/)).

## 2. Statistics and causality: the traps never crossed

1. **Simpson's paradox**: in Berkeley's 1973 admissions, "About 44 percent of
   the males and about 35 percent of the females were admitted", yet after
   disaggregating by department "there is a small but statistically significant
   bias in favor of women" ([Bickel, Hammel & O'Connell, Science 1975](https://math.mcgill.ca/dstephens/203/Papers/Bickel-science.187.4175.398.pdf)).
   Never conclude from a pooled rate without stratifying.
2. **Collider bias (Berkson's paradox)**: conditioning on a common effect -
   being in hospital, being an "active user", "churn among active users" -
   creates a non-causal association ([Berkson 1946, Biometrics Bulletin 2(3):47-53](https://en.wikipedia.org/wiki/Berkson%27s_paradox)).
3. **Survivorship and healthy-user bias**: "Survivorship bias... results from
   concentrating on entities that passed a selection process over those that
   did not"; healthy-user bias made observational studies "report exaggerated
   relationships that were later contradicted by randomized controlled trials"
   ([Shrank et al., J Gen Intern Med 2011](https://pubmed.ncbi.nlm.nih.gov/21203857/)).
4. **Regression to the mean**: "can make natural variation in repeated data look
   like real change. It happens when unusually large or small measurements tend
   to be followed by measurements that are closer to the mean." "RTM is a
   ubiquitous phenomenon in repeated data and should always be considered as a
   possible cause of an observed change." ([Barnett, van der Pols & Dobson, Int J
   Epidemiol 2005](https://pubmed.ncbi.nlm.nih.gov/15333621/))
5. **Base-rate and denominator neglect**: no comparing raw counts across
   unequal populations; rates for comparison, counts for burden ([CDC Principles
   of Epidemiology](https://archive.cdc.gov/www_cdc_gov/csels/dsepd/ss1978/lesson1/section5.html)).
   Prior probability is one of the factors people neglect ([Tversky & Kahneman
   1974](https://fbaum.unc.edu/teaching/articles/Science_1973_JudgmentUnderUncertainty.pdf)).
6. **Never average averages**: "(80+100)/2 = 90. This is wrong because the
   averages were of different-sized groups" ([Math Doctors](https://www.themathdoctors.org/weighted-averages-averaging-averages-or-rates));
   the weighted mean is `sum(total) / sum(n)`.
7. **Choose the centre on purpose**: the mean "loses power as a measure of the
   typical household's income when the distribution is skewed and in the
   presence of outliers", "The median is generally viewed as a better indicator
   of typical household income" ([CRS R43897](https://www.congress.gov/crs-product/R43897));
   for latency "the 95th percentile or the 99th percentile... is more suitable"
   ([Microsoft STEDII](https://www.microsoft.com/en-us/research/articles/stedii-properties-of-a-good-metric/)).
8. **Sampling**: non-probability samples have undefined selection probabilities
   ([AAPOR 2013](https://aapor.org/wp-content/uploads/2022/11/NPS_TF_Report_Final_7_revised_FNL_6_22_13.pdf));
   "There is no minimum response rate below which survey estimates are
   necessarily subject to bias" ([Groves, POQ 2006](https://academic.oup.com/poq/article/70/5/646/4084443));
   low power both misses true effects and makes significant ones less likely to
   be true ([Button et al. 2013](https://www.nature.com/articles/nrn3475)); people
   treat small samples as representative (law of small numbers, [Tversky &
   Kahneman 1971](https://psycnet.apa.org/record/1972-01934-001)).
9. **Uncertainty is not optional**: "A p-value, or statistical significance,
   does not measure the size of an effect or the importance of a result" ([ASA
   Statement](https://www.amstat.org/asa/files/pdfs/P-ValueStatement.pdf));
   "Overemphasis on hypothesis testing... has detracted from more useful
   approaches... such as estimation and confidence intervals" ([Gardner & Altman,
   BMJ 1986](https://www.bmj.com/content/292/6522/746)); "We should never conclude
   there is 'no difference' or 'no association' just because a P value is larger
   than a threshold such as 0.05" ([Amrhein, Greenland & McShane, Nature
   2019](https://www.nature.com/articles/d41586-019-00857-9)).
10. **Multiple comparisons and optional stopping**: flexibility "dramatically
    increases actual false-positive rates" ([Simmons, Nelson & Simonsohn
    2011](https://pubmed.ncbi.nlm.nih.gov/22006061/)); peeking turned a 5% test
    into 26.1% false positives in [Miller's simulation](https://www.evanmiller.org/how-not-to-run-an-ab-test.html);
    SRM "in most cases completely invalidates experiment results" and occurred in
    ~6% of Microsoft experiments ([Fabijan et al., KDD 2019](https://exp-platform.com/Documents/2019_KDDFabijanGupchupFuptaOmhoverVermeerDmitriev.pdf));
    novelty effects make early gains fade ([Microsoft ExP](https://www.microsoft.com/en-us/research/articles/patterns-of-trustworthy-experimentation-during-experiment-stage/)).
11. **Predictive traps**: leakage - "information that would not be available at
    prediction time is used when building the model" ([scikit-learn](https://scikit-learn.org/stable/common_pitfalls.html);
    [Kaufman et al. 2012](https://gwern.net/doc/www/www.cs.umb.edu/d2c8847e4ba0d751e74f1d15507700d4feb1f238.pdf));
    validate forward on untouched data, with a test set at least as long as the
    forecast horizon ([FPP3](https://otexts.com/fpp3/accuracy.html)); always beat a
    naive baseline ([Holte 1993](https://link.springer.com/article/10.1023/A:1022631118932);
    [M3 competition](https://www.sciencedirect.com/science/article/pii/S0169207000000571));
    on rare events ROC is deceptive and PR/precision/recall are the honest read
    ([Saito & Rehmsmeier 2015](https://journals.plos.org/plosone/article?id=10.1371/journal.pone.0118432)).
12. **Time series**: seasonality (fixed, known period) and autocorrelation
    ([FPP3](https://otexts.com/fpp3/tspatterns.html)); do not compare a partial
    period with a complete one; respect definitional breaks ([GOV.UK pensions
    methodology](https://www.gov.uk/government/statistics/pensioners-incomes-financial-years-ending-1995-to-2025/pensioners-incomes-background-information-and-methodology);
    [ILO 2019](https://www.ilo.org/media/410006/download)); period vs cohort
    metrics ([ONS](https://www.ons.gov.uk/peoplepopulationandcommunity/birthsdeathsandmarriages/lifeexpectancies/methodologies/periodandcohortlifeexpectancyexplained));
    churn needs its cohort, event, window and denominator stated ([Amplitude](https://amplitude.com/explore/analytics/what-is-churn)).
13. **Causal inference**: "in ideal randomized experiments the identifiability
    conditions hold by design"; observational studies must assume them, and
    "no matter how many variables are included in L, there is no way to test
    that the assumption is correct, which makes causal inference from
    observational data a risky task" ([Hernan & Robins, *What If*](https://miguelhernan.org/s/hernanrobins_WhatIf_2jan25.pdf)).
    Quasi-experiments live on their untestable assumptions: parallel trends in
    difference-in-differences, continuity at the cutoff in regression
    discontinuity, exclusion and monotonicity in instrumental variables (which
    identifies LATE), unconfoundedness for propensity scores ([Cunningham, *The
    Mixtape*](https://mixtape.scunning.com/)). If none is defendable, say the
    data cannot answer the causal question and name what data or design would.
14. **What test measures what**: t-test compares two means (Welch when variances
    differ); Mann-Whitney tests `P(X<Y) = 0.5`, not a median, and is sensitive to
    the shapes of the distributions ([Fagerland & Sandvik, Stat Med 2009](https://onlinelibrary.wiley.com/doi/10.1002/sim.3561));
    bootstrap for a confidence interval of whatever statistic you chose
    ([SciPy](https://docs.scipy.org/doc/scipy/reference/generated/scipy.stats.bootstrap.html));
    Pearson correlation is linear; a 95% confidence interval "does not imply a
    95% probability that the true parameter lies within" a given computed interval
    (that is the credible interval's reading).
15. **Small denominators and precision**: NCHS suppresses proportions whose denominator or
    effective sample size is below 30, whose 95% CI width is >= 0.30, or whose CI
    width is 0.05-0.30 with relative width > 130% ([NCHS Data Presentation
    Standards for Proportions](https://www.cdc.gov/nchs/data/series/sr_02/sr02_175.pdf));
    "spurious precision should be avoided" ([Altman & Bland, BMJ 1996](https://www.bmj.com/content/312/7030/572.1.full)).
16. **What always accompanies a number**: estimate, n, interval or uncertainty,
    time window, metric definition and source, comparison baseline. **What is
    never reported**: a bare percentage from a tiny denominator, "statistically
    significant" without direction and magnitude, a p-value alone, an unlabeled
    partial period, more decimals than the raw data supports. ("Stating
    uncertainty does not necessarily undermine trust", [van der Bles et al., R
    Soc Open Sci 2019](https://pmc.ncbi.nlm.nih.gov/articles/PMC6549952/).)

## 3. SQL and data handling

1. **State the grain**: dbt defines fan-out as "one row in a table is joined to
   multiple rows in another table, resulting in more output rows than input
   rows" ([dbt Join logic](https://docs.getdbt.com/docs/build/join-logic));
   `unique_key` is the field(s) that "identify a single unique row". Aggregate
   the many side to the join grain first, and compare `COUNT(*)` with
   `COUNT(DISTINCT key)` before and after each join.
2. **Aggregates are not additive**: PostgreSQL `avg` is "the average (arithmetic
   mean) of all the non-null input values" ([Aggregate Functions](https://www.postgresql.org/docs/current/functions-aggregate.html)).
   Recompose as `SUM(group_sum) / SUM(group_count)`; never add daily
   `COUNT(DISTINCT user_id)`. `WHERE` filters rows before `GROUP BY`; `HAVING`
   filters groups after; for grouping, NULL values are considered equal
   ([SQLite SELECT](https://sqlite.org/lang_select.html)).
3. **NULL is unknown, not zero and not ''**: "Do not write `expression = NULL`
   because NULL is not 'equal to' NULL"; `COUNT(*)` counts rows while
   `COUNT(col)` ignores nulls ([PostgreSQL Comparison Functions](https://www.postgresql.org/docs/current/functions-comparison.html)).
   `NOT IN` over a subquery that contains NULL returns **no rows**; use
   `NOT EXISTS` or `LEFT JOIN ... WHERE key IS NULL` ([Subquery Expressions](https://www.postgresql.org/docs/current/functions-subquery.html)).
   A restriction in the `ON` clause runs before the join, one in `WHERE` after:
   filtering the right table of a `LEFT JOIN` in `WHERE` turns it into an inner
   join ([Table Expressions](https://www.postgresql.org/docs/current/queries-table-expressions.html)).
4. **Time**: timestamptz "are stored internally in UTC" and displayed in the
   session zone ([Date/Time Types](https://www.postgresql.org/docs/current/datatype-datetime.html)).
   Use half-open ranges `ts >= start AND ts < next_start`; `BETWEEN` is
   inclusive at both ends and a bare date means midnight. Convert local day
   boundaries with `AT TIME ZONE` / `date_trunc(..., ts, 'America/Lima')`
   ([Date/Time Functions](https://www.postgresql.org/docs/current/functions-datetime.html)).
5. **Population and unit**: inclusion/exclusion criteria before aggregating;
   events (`COUNT(*)`) vs people (`COUNT(DISTINCT person_key)`); deduplicate by
   the business event id (`ROW_NUMBER() OVER (PARTITION BY event_id ORDER BY
   event_ts DESC) = 1`, [dbt incremental patterns](https://docs.getdbt.com/best-practices/how-we-handle-real-time-data/2-incremental-patterns));
   handle late arrivals with a lookback window ([dbt incremental models](https://docs.getdbt.com/best-practices/materializations/4-incremental-models)).
6. **Cost and performance**: "Applying a `LIMIT` clause to a `SELECT *` query
   does not affect the amount of data read" in BigQuery ([Optimize query
   computation](https://docs.cloud.google.com/bigquery/docs/best-practices-performance-compute));
   `LIMIT` without `ORDER BY` is "an unpredictable subset"
   ([PostgreSQL LIMIT](https://www.postgresql.org/docs/current/queries-limit.html)).
   Prune partitions and clusters; dry run, set maximum bytes billed and
   timeouts; use least-privilege read-only credentials; aggregate in the
   warehouse, not in notebooks. Approximate distinct counts (HLL) are estimates:
   Snowflake's HyperLogLog has an average relative error of `1.62338%`
   ([Snowflake](https://docs.snowflake.com/en/user-guide/querying-approximate-cardinality));
   never use them for billing or legal numbers.
7. **Data quality tests**: dbt's generic tests are `unique`, `not_null`,
   `accepted_values` and `relationships`; "If the data test returns zero failing
   rows, it passes", and `relationships` "automatically excludes NULL values
   from validation" ([dbt data tests](https://docs.getdbt.com/docs/build/data-tests)).
   Add freshness, row-count drift and reconciliation with the source. Data
   contracts (e.g. [Open Data Contract Standard](https://github.com/bitol-io/open-data-contract-standard))
   are where a definition becomes enforceable.
8. **Privacy**: identify direct identifiers and quasi-identifiers ([NIST
   SP 800-188](https://csrc.nist.gov/pubs/sp/800/188/final)); minimise what is
   read and exported (GDPR Art. 5(1)(c); Peru's Ley 29733 Art. 7 requires
   processing to be "adecuado, relevante y no excesivo"); pseudonymised data is
   still personal data ([ICO](https://ico.org.uk/for-organisations/uk-gdpr-guidance-and-resources/data-sharing/anonymisation/introduction-to-anonymisation));
   k-anonymity means each person "cannot be distinguished from at least k-1
   individuals whose information also appears in the release" ([Sweeney
   2002](https://www.worldscientific.com/doi/10.1142/S0218488502001648)) and
   l-diversity adds well-represented values for the sensitive attribute
   ([Machanavajjhala et al.](https://www.cs.rochester.edu/u/muthuv/ldiversity.pdf)).
   Suppression thresholds vary by policy (CDC WONDER 1-9; U.S. Cancer
   Statistics < 16; NCHS denominator < 30; CDPH < 5 numerator / < 100
   denominator): use the one the data-sharing agreement or regulator requires,
   and apply complementary suppression so totals do not reveal a small cell.
   Peru's DS 016-2024-JUS asks for access logs kept at least two years and a
   semiannual review of privileges ([DS 016-2024-JUS](https://www.smv.gob.pe/Uploads/DS016_2024_JUS.pdf)).
9. **SQL pitfalls list**: `DISTINCT` to hide duplicated rows; `UNION` vs `UNION
   ALL`; integer division (`5/2 = 2`); `float` or locale-sensitive `money` for
   amounts (use `numeric`); collation and case/accent equality; `ORDER BY` in a
   subquery without `LIMIT`; `COALESCE(col, 0)` without deciding that missing
   means zero; `LIMIT` without `ORDER BY`; Excel stripping leading zeros and
   reading dates as dates - export CSV UTF-8 with BOM for Excel and import
   identifiers as text ([Microsoft](https://support.microsoft.com/en-us/excel/keeping-leading-zeros-and-large-numbers)).
10. **Investigating a number that looks wrong**: restate definition, grain,
    period, time zone, filters and denominator; count rows per CTE before and
    after joins; check NULL losses, outer-join filters, duplicate event ids,
    late arrivals and incomplete periods; recompute with half-open bounds and
    exact distinct; reconcile with the source; compare against an independent
    source or the prior period before explaining the difference.

## 4. Visualisation, tables and communication

1. **Perceptual ranking** ([Cleveland & McGill 1985](https://ils.unc.edu/bmh/courses/inls541/Readings/Cleveland%20and%20McGill%201985%20-%20Graphical%20Perception%20and%20Cleveland1985-Graphical%20Methods%20for%20Analyzing%20Scientific%20Data.pdf)):
   position along a common scale > position on identical but nonaligned scales >
   length > angle/slope > area > volume/density/colour saturation > colour hue.
2. **Choose the chart from the relationship** ([FT Visual Vocabulary](https://raw.githubusercontent.com/Financial-Times/chart-doctor/main/visual-vocabulary/README.md);
   [Analysis Function charts](https://analysisfunction.civilservice.gov.uk/policy-store/data-visualisation-charts/)):
   distribution, time, ranking, deviation, correlation, magnitude, part-to-whole,
   spatial, flow. Use a table when the reader needs exact lookups or values of
   very different sizes.
3. **One message per chart, written in the title**: "If you cannot write down the
   message your chart is giving in a few sentences, you should think again about
   the chart you have chosen." Titles front-loaded, active voice, 15 words or
   fewer.
4. **Proportional ink**: "Bars on a linear scale should always start at 0" and
   "Bars on a log scale represent ratios and must always start at 1, not 0"
   ([Wilke, *Fundamentals of Data Visualization*](https://clauswilke.com/dataviz/proportional-ink.html)).
   Line and scatter charts may crop if the range is stated; when they do, leave
   about a quarter to a third of the chart as a gap ([ONS axes guidance](https://service-manual.ons.gov.uk/data-visualisation/guidance/axes-and-gridlines)).
   Changing the aspect ratio changes the perceived slope
   ([Huff, *How to Lie with Statistics*](https://online225.psych.wisc.edu/wp-content/uploads/225-Master/225-UnitPages/Unit-07/Huff_StatisticsBook_1954.pdf)).
   Truncated axes make readers exaggerate the difference ([Pandey et al.,
   CHI 2019](https://dl.acm.org/doi/fullHtml/10.1145/3313831.3376222)).
5. **Same scale across comparable charts** and small multiples ([ONS](https://service-manual.ons.gov.uk/data-visualisation/guidance/axes-and-gridlines)).
6. **Avoid dual axes**: "Avoid using dual axis charts as they are often
   misleading and difficult to interpret. Instead, use either two charts or one
   chart with a single axis and annotations." ([ONS](https://service-manual.ons.gov.uk/data-visualisation/guidance/axes-and-gridlines);
   [Datawrapper](https://www.datawrapper.de/blog/dualaxis)). Alternatives: two
   charts, indexed series, direct labels, connected scatterplot.
7. **Pies only for five categories or fewer that sum to a meaningful whole,
   with a dominant slice**, sorted by size, labelled directly ([Analysis
   Function charts](https://analysisfunction.civilservice.gov.uk/policy-store/data-visualisation-charts/)).
8. **Colour**: qualitative palettes work for three to five categories; beyond eight use
   direct labels; never rainbow for magnitude - it "obscures data features
   and/or highlights arbitrary aspects" ([Wilke Ch. 19](https://clauswilke.com/dataviz/color-pitfalls.html);
   [Crameri et al. 2020](https://www.nature.com/articles/s41467-020-19160-7)).
   Use the colorblind-safe Okabe & Ito palette (`#E69F00 #56B4E9 #009E73
   #F0E442 #0072B2 #D55E00 #CC79A7 black`) and test in a colour-vision
   simulator; ~8% of males have some color-vision deficiency.
9. **Uncertainty in charts**: state what the error bars represent and their
   level; put n on the chart; "X% (n=...), 95% CI a-b". Do not judge
   significance from error-bar overlap ([Wilke Ch. 16](https://clauswilke.com/dataviz/visualizing-uncertainty.html)).
10. **Do not connect across missing data**: "do not join the points either side
    of the missing data point, even if the line is dotted or dashed. Joining
    points implies we know something about the data." Annotate outliers and
    events instead of hiding them.
11. **Tables**: left-align text, right-align numbers, the same number of
    decimals per column, units in the header or title, totals at the bottom or
    right ([Wilke Ch. 22](https://clauswilke.com/dataviz/figure-titles-captions);
    [Analysis Function tables](https://analysisfunction.civilservice.gov.uk/policy-store/data-visualisation-tables)).
12. **Dashboards** are for high-level indicators that update frequently and
    automatically, with a known repeated use: "not well-suited to highlighting
    important findings; they put the burden of interpreting and understanding
    data onto the user" ([ONS dashboards](https://service-manual.ons.gov.uk/data-visualisation/guidance/dashboards)).
    A specific finding is a report, not a dashboard.
13. **Executive communication**: bottom line up front (US Army ST 22-2), then the
    Minto pyramid: answer, then reasons, then evidence
    ([The Minto Pyramid Principle](https://www.barbaraminto.com/concept)). Lead
    with a bad result too, with its uncertainty and what would change the
    conclusion. Finding is not recommendation. Tukey: "Far better an approximate
    answer to the right question... than an exact answer to the wrong question"
    ([Tukey, Annals of Math. Stat. 1962](https://mathshistory.st-andrews.ac.uk/Biographies/Tukey/quotations)).
14. **Accessibility (WCAG 2.2)**: text contrast 4.5:1, large text 3:1 (SC 1.4.3,
    [W3C](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html));
    graphical objects 3:1 (SC 1.4.11,
    [W3C](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html));
    colour is never the only means (SC 1.4.1,
    [W3C](https://www.w3.org/WAI/WCAG22/Understanding/use-of-color.html)); every
    chart has a text alternative that serves the same purpose, with a data
    table where practical (SC 1.1.1,
    [W3C](https://www.w3.org/WAI/WCAG22/Understanding/non-text-content.html));
    prefer SVG, keep titles as page text, and provide a data download.
15. **Ethics of presentation**: "The figures are the same and so is the curve. It
    is the same graph. Nothing has been falsified - except the impression that
    it gives." (Huff, *How to Lie with Statistics*). Name the source, link the
    dataset, state the chosen time window, and disclose exclusions. Cairo's five
    qualities: truthful, functional, beautiful, insightful, enlightening
    ([*The Truthful Art*](https://www.oreilly.com/library/view/the-truthful-art/9780133440492/ch02.html)).

## 5. Tools, senior judgment, ethics

1. **Tool follows workload, shape and size**: pandas for ordinary tabular data
   (eager only, [pandas](https://pandas.pydata.org/docs/getting_started/intro_tutorials/01_table_oriented.html),
   [Polars: Coming from Pandas](https://docs.pola.rs/user-guide/migration/pandas));
   DuckDB for embedded analytical SQL over CSV/Parquet/DataFrames
   ([Why DuckDB](https://duckdb.org/why_duckdb)); Polars lazy/streaming for
   data that does not fit in memory ([Polars lazy API](https://docs.pola.rs/user-guide/concepts/lazy-api),
   [streaming](https://docs.pola.rs/user-guide/concepts/streaming)); SQLite for
   a local single file, not network or many writers
   ([SQLite](https://www.sqlite.org/whentouse.html)); a client/server database
   for multi-user writes; R with `renv` when the R statistics ecosystem is the
   point ([renv](https://rstudio.github.io/renv/index.html)).
2. **Excel is a deliverable or an input template, not the compute engine**:
   GDS warns that large data may not display and "distort statistics and
   conclusions", and asks for accessible, versioned sheets with no hidden data
   ([GOV.UK spreadsheets](https://www.gov.uk/guidance/creating-and-sharing-spreadsheets)).
3. **Notebooks to explore, scripts or pipelines to repeat, audit or publish**:
   RAP minimum requirements include minimising manual steps, open-source tools,
   peer review, a Git audit trail and version-controlled documentation
   ([RAP](https://analysisfunction.civilservice.gov.uk/support/reproducible-analytical-pipelines)).
4. **Lock the environment**: pin interpreter and packages (e.g. `uv.lock`
   ["the exact resolved versions... should be checked into version control"](https://docs.astral.sh/uv/concepts/projects/layout/),
   `renv.lock`), commit the file, record the exact command and the seeds.
5. **Decision -> metric -> baseline -> simple statistics -> ML only when
   predicting or classifying at scale** and only with held-out validation.
   Breiman's two cultures: data modelling for information vs algorithmic
   modelling validated by predictive accuracy ([Breiman 2001](https://projecteuclid.org/journalArticle/Download?urlId=10.1214%2Fss%2F1009213726&isResultClick=False)).
   Google's ML rules: design metrics first, start simple, heuristics before ML
   ([Rules of ML](https://developers.google.com/machine-learning/guides/rules-of-ml)).
   A predictive model's feature importance is not a cause.
6. **Call a statistician/methodologist** for sampling and weighting, inference,
   causal claims, survival or time-series models, small subgroups and disclosure
   control. The ASA ethical guideline A.1 says practitioners should not deliver
   work for which they are not qualified
   ([ASA Ethical Guidelines](https://www.amstat.org/your-career/ethical-guidelines-for-statistical-practice)).
7. **Say "the data cannot answer this"** when the outcome, the denominator, the
   comparison group or the identifying variation is absent, and say what data or
   design would answer it.
8. **Counts, rates, means, medians, percentiles, segments and log scales answer
   different questions**: rates to compare populations, counts for burden
   ([CDC](https://archive.cdc.gov/www_cdc_gov/csels/dsepd/ss1978/lesson1/section5.html));
   the median for skewed data ([ABS](https://www.abs.gov.au/statistics/understanding-statistics/statistical-terms-and-concepts/measures-central-tendency));
   log scales for ratios and orders of magnitude ([Wilke](https://clauswilke.com/dataviz/coordinate-systems-axes.html));
   segment by a plausible mechanism and report each subgroup's n.
9. **Professional ethics**: ASA guidelines require communicating sources, known
   biases, assumptions and limitations (B.1-B.2), asking what stakeholders hope
   to obtain (C.1), not using statistical practice to mislead "regardless of
   personal or institutional interests or external pressures" (C.2), stating
   limits on use and reuse (C.4) and protecting privacy (D). The Code of
   Practice for Statistics asks to present data objectively and not withhold or
   misrepresent it under political or commercial influence
   ([Code of Practice 3.0](https://osr.statisticsauthority.gov.uk/wp-content/uploads/sites/3/2026/11/The_Code_of_Practice_for_Statistics_ed3.pdf)).
10. **Quality assurance is proportionate to risk**: verification ("meets its
    specified design requirements") is not validation ("meets the needs of its
    intended users"); independent assurance for high-risk work
    ([AQuA Book](https://www.gov.uk/guidance/the-aqua-book)). Peer review means
    "Can I generate the same outputs that the analysis claims to produce?"
    ([QA of Code peer review](https://best-practice-and-impact.github.io/qa-of-code-guidance/peer_review.html)).

### Authoritative reading list

- Bruce, Bruce & Gedeck, *Practical Statistics for Data Scientists*, 2nd ed. -
  applied statistics, sampling, inference, regression.
- Wickham, Cetinkaya-Rundel & Grolemund, *R for Data Science*, 2nd ed. -
  https://r4ds.hadley.nz/
- Wilke, *Fundamentals of Data Visualization* - https://clauswilke.com/dataviz/
- Cunningham, *Causal Inference: The Mixtape* - https://mixtape.scunning.com/
- Hernan & Robins, *Causal Inference: What If* - https://miguelhernan.org/s/hernanrobins_WhatIf_2jan25.pdf
- Knaflic, *Storytelling with Data* - https://www.storytellingwithdata.com/books
- ASA Ethical Guidelines - https://www.amstat.org/your-career/ethical-guidelines-for-statistical-practice
- UK Government Analysis Function: AQuA Book, RAP, SDC, communicating uncertainty -
  https://analysisfunction.civilservice.gov.uk/

## 6. The consolidated "never" list

**Framing**: query before confirming the question or the decision; a metric
without a contract (denominator, population, exclusions, window, zone, owner);
comparing raw counts across different populations; treating the mean as
"typical" on skewed data.

**Data**: not profiling before aggregating; `dropna()` or mean-imputation by
default; deleting or auto-rejecting outliers; editing raw data or transforming
by hand; mixing units or date formats; ignoring late data and comparing partial
with complete periods; not reconciling one total against the source.

**Statistics**: concluding causation from a pooled rate or a prediction model;
conditioning on a collider (hospital, "active users"); attributing regression
to the mean to an intervention; ignoring base rate or denominator; averaging
averages; generalising from n=1 or a convenience sample; reporting a p-value or
"significant" without direction, magnitude or interval; concluding "no effect"
from p > 0.05; peeking at a test until it is significant; testing cuts until
one is significant; ignoring SRM or guardrails; leakage or tuning on the test;
reporting accuracy or ROC alone on rare events; no baseline; mixing cohort and
period metrics or changing a churn denominator silently; spurious precision or a
percentage from a tiny denominator.

**SQL**: no grain declared; unchecked fan-out after a join; `DISTINCT` to hide
duplicates; summing daily distinct counts; `NOT IN` over a nullable subquery;
filtering a `LEFT JOIN`'s right table in `WHERE`; `BETWEEN` on timestamps;
truncating in UTC and calling it a local day; `COALESCE(col, 0)` without
deciding; `LIMIT` without `ORDER BY` or as cost control; `float`/`money` for
amounts; approximate distinct counts for billing or legal figures; raw PII in
notebooks or CSV; opening a CSV with IDs in Excel.

**Communication**: truncating a bar axis; dual axes; rainbow for magnitude; a
pie with more than five slices; colour as the only channel; different scales
across comparable facets; joining across missing data; alt text like "chart of
sales"; a dashboard when the reader needs a finding; leading with the method
instead of the answer; a cherry-picked time window not disclosed; a number
without n or uncertainty.

**Ethics and process**: unreviewed, unversioned analysis; publishing small cells
or identifiers; hiding a limitation under pressure; no assumptions/decisions/data
log; installing packages without a lockfile or seeds.

## 7. Master decision table

| Situation | Do | Do not | Why |
| --- | --- | --- | --- |
| Vague question | Write the decision it feeds and a draft metric contract; ask 2-3 precise questions | Explore "to see what is there" | The analysis answers what it asked |
| New dataset | Profile: rows, types, dates, grain, key uniqueness, duplicates, missingness, ranges, join counts; reconcile one total | Trust shape, dtypes or summary stats | IDA rule 4; quality dimensions |
| A number will drive a decision | Write the metric contract | Copy a label from a dashboard | CMS measure spec; HEART |
| Missing values | Quantify by column/segment/time; keep and flag; multiple imputation if MAR; sensitivity if MNAR | Drop rows or fill mean/zero silently | Schober & Vetter 2020 |
| Extreme values | Investigate origin; correct only demonstrable errors; report with and without; robust methods or declared winsorising | Delete because they are "wrong" | NIST 1.3.5.17 |
| Incomplete period | Compare equal elapsed days or complete periods; mark the period incomplete | Month-to-date vs full month | ILO 2019; FPP3 |
| Many possible cuts | Pre-specify the primary analysis; label the rest exploratory | Try slices until one is significant | Nosek 2018; Gelman & Loken |
| A/B test | Randomise, pre-size for MDE/power, check SRM and guardrails, do not peek | Stop at the first p < 0.05 | Miller 2010; Fabijan 2019 |
| Causal question, no experiment | Name the quasi-experiment and its assumption; sensitivity analysis | Run a regression and call it causal | Hernan & Robins, *What If* |
| "Is X associated with Y?" | Stratify, plot, regress or use a causal design; state assumptions | Read feature importance as cause | Breiman 2001; Mixtape |
| Predict or classify | Baseline first; split before touching; forward validation; PR curve for rare events | Tune on the test set; report accuracy alone | FPP3; Kaufman 2012; Saito 2015 |
| Skewed distribution (income) | Median + mean + n + distribution | Mean alone as "typical" | CRS R43897 |
| Latency | p50/p95/p99 + mean + n | Average latency only | Microsoft STEDII |
| Combine groups | Weighted mean sum(total)/sum(n) | Average the averages | Math Doctors |
| Full count vs sample | Census when all values or small subgroups matter; sample with known selection otherwise | Treat a convenience sample as representative | ABS; AAPOR 2013 |
| Small denominator | Show numerator/denominator and exact interval; suppress per policy | "100% (3 of 3)" | NCHS; Altman & Bland |
| Date ranges | Half-open `>= start AND < next`, timestamptz UTC, local days via AT TIME ZONE | `BETWEEN` with timestamps; UTC truncated day labeled local | PostgreSQL docs |
| Anti-join | `NOT EXISTS` or `LEFT JOIN ... WHERE key IS NULL` | `NOT IN` over a nullable subquery | PostgreSQL docs |
| People vs events | `COUNT(DISTINCT person)` vs `COUNT(*)`; exact for official figures | Sum daily distinct; HLL for billing | BigQuery/Snowflake docs |
| Personal data | Minimise columns, aggregate before export, classify direct/quasi-identifiers, suppress small cells | Raw PII in notebooks/CSV; hash and call it anonymous | GDPR Art. 5; Ley 29733; ICO; Sweeney |
| Compare categories / rank | Horizontal bars sorted from zero, direct labels | Rotated labels; truncated axis | Cleveland & McGill; Analysis Function |
| Trend | Line, same scale across facets, annotate events, state the range | Dual axis; bars for several series | ONS; Wilke |
| Distribution | Histogram / box / dot; ECDF if skewed | Only the average | Analysis Function |
| Part of a whole | Stacked bar / treemap; pie only <= 5 with a dominant one | Pie with many similar slices | Wilke; Analysis Function |
| Exact values, few rows | Table: numbers right-aligned, same decimals, units in the header | A chart that forces estimation | Wilke Ch.22; ONS |
| Different magnitudes | Two small charts, indexed chart, or annotations on one axis | Dual axis | ONS; Datawrapper |
| Executive delivery | BLUF + pyramid: conclusion, reasons, evidence; finding != recommendation | Chronological narrative or method first | Minto; US Army ST 22-2; Tukey |
| Continuous monitoring | Dashboard only with repeated use, automatable updates and a maintainer | A dashboard for one finding | ONS dashboards |
| Handing over | Rerun from raw, dual-run, peer review, assumptions/data/decisions/date/versions list | A loose notebook or an unexplained number | Sandve 2013; AQuA Book; GovS 010 |
