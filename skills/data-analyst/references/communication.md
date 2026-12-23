# Communication: charts, tables, dashboards, and the message

## The perceptual order (why chart choice matters)

Cleveland and McGill (1985) ranked the encodings by how accurately a person judges
the quantity: position along a common scale > position on identical but nonaligned
scales > length > angle/slope > area > volume/density/colour saturation > colour
hue. Use the highest-ranked encoding the data allows.

## Choosing the chart

| The question | Chart | Do not |
| --- | --- | --- |
| Compare categories / rank | Horizontal bars, sorted by value, from zero, direct labels | Rotated labels; truncated axis |
| Trend over time | Line; same scale across facets; annotate events; say the y-range | Dual axis; bars for several series |
| Distribution | Histogram, box/violin, dot; ECDF for skewed data | A single average with no spread |
| Relationship | Scatterplot, stated as correlation | Dual axis; implied causation |
| Part of a whole | Stacked bar / treemap; pie only with <= 5 slices and one dominant | Pie with many similar slices |
| Magnitude across few items | Bar | Pie; 3D; rainbow |
| Exact values, few rows, mixed units | Table: right-aligned numbers, same decimals, units in the header | A chart that forces estimation |
| Small differences between large values | Dot plot, line, or differences charted; state the scale | A truncated bar chart |

- One message per chart, written in the title. If you cannot write the message in a
  sentence, choose another chart.
- Every chart has: title with the message, subtitle with the population and period,
  source, and a text alternative.

## Axes and proportional ink

- **Bars start at zero** (Wilke's principle of proportional ink). Log-scale bars
  start at 1. There is no exception.
- **Line and scatter may crop** the axis if the range is stated and the chart
  leaves a visible gap; the reader must not mistake the slope for growth.
- Same scale across comparable charts and across small multiples.
- Aspect ratio changes the perceived slope: do not use it to dramatise.
- Prefer direct labels over legends; if a legend is used, order it like the data.

## Dual axes, pies, colour

- **Avoid dual axes**: two arbitrary scales manufacture crossings and rankings that
  are not in the data. Use two small charts, an indexed chart, or annotations on
  one axis.
- **Pies** only for <= 5 categories that sum to a meaningful whole, with one
  dominant slice, sorted by size, labelled directly.
- **Colour**: three to five categories at most; beyond that label directly. Use a
  colour-blind-safe palette (Okabe & Ito: `#E69F00 #56B4E9 #009E73 #F0E442
  #0072B2 #D55E00 #CC79A7 black`) and test it in a colour-vision simulator. Never
  encode magnitude with a rainbow. Colour is never the only carrier of meaning
  (WCAG 1.4.1): pair it with shape, label or pattern.

## Uncertainty, missing data, outliers

- Say what an error bar is and at what confidence level; put the n under the chart.
- Format proportions as `X% (n=...), 95% CI a-b` near the limit.
- Do not join points across missing data: a line implies knowledge. Show a gap and
  annotate.
- Annotate an outlier or an event instead of deleting or hiding it.

## Tables

- Text left-aligned; numbers right-aligned, same number of decimals per column,
  thousands separators, zero before the decimal point.
- Units in the header or title; totals at the bottom or right.
- Sort by what matters; no vertical gridlines unless they separate groups; caption
  above.
- A table is the right chart when the reader needs exact lookup or comparison.

## Dashboards

A dashboard is for high-level indicators, updated frequently and automatically, with
a repeated audience. It is poor at explaining a finding and shifts the interpretation
to the reader: a specific answer to a decision is a report or a memo.

## The executive message

- **Answer first (BLUF)**: the first sentence is the finding, the number and what to
  decide. If the reader reads only one sentence, it must be enough.
- **Pyramid structure (Minto)**: conclusion, then the reasons that support it, then
  the evidence. Not the chronology of your exploration.
- **Finding is not recommendation**: "conversion fell 4%" is a finding; "we should
  drop the checkout change" is a recommendation. Say which is which.
- **Bad news is also led with**: the result, its uncertainty, and what would change
  the conclusion. Never bury it under "methodology".
- Prefer an approximate answer to the right question over an exact answer to the
  wrong one (Tukey).

## Accessibility (WCAG 2.2)

- Text contrast at least 4.5:1 (3:1 for large text) - SC 1.4.3.
- Graphical objects essential to understanding at least 3:1 - SC 1.4.11.
- Colour is not the only means of conveying information - SC 1.4.1.
- Every chart has a text alternative with the same purpose; give a data table or
  download when practical - SC 1.1.1. An alt text such as "bar chart of sales" is
  not an alternative.
- Prefer SVG, keep titles and footnotes as page text, and make the source data
  available.

## Ethics of presentation

Every misleading chart in Huff's *How to Lie with Statistics* is a true number with a
selected presentation: the truncated axis, the cherry-picked window, the missing
baseline, the unstated source. Before you publish: state the source and link the
dataset, state the time window, disclose exclusions, and say what the chart does not
show. Truthful first; functional; beautiful; insightful; enlightening.
