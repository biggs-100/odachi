# Probe precision on the lens fixture

The record of one re-measurement, 2026-12-22. The question and the criterion were
written before the run, in the session that ran it; this document keeps them as
they were.

## 1. The question and the criterion

Does the lens probe, on the fixture as it stands, leave correct code alone and
still catch what the fixture plants?

The criterion, decided before the run: **it passes if the clean arm yields no
finding that claims a defect (noise), and the seeded arm matches at least 5 of
the 6 defects `manifest.json` plants.** Anything less is a failure of the
instrument, and the arm that failed says where to look: clean noise is the
fixture's problem, a missed planted defect is the lens's.

## 2. The instrument

```
odachi review probe --model opencode-go/subq-savant-1.4-free --runs 1 --exec 'opencode run --agent odachi-reviewer --model {model} --file {prompt} "Answer the review prompt in the attached file."'
```

- `odachi 0.87.3`, go1.26.12, windows/amd64, 2026-12-22.
- The model is `opencode-go/subq-savant-1.4-free`, a free one: the paid quota was spent. It is not the model this project's reviews run with.
- What it measures: per lens, how many planted defects were matched in the seeded arm, how many were missed, and how many rows claimed a defect that matches nothing (noise), per arm.
- What a row is: a claim, not a unique defect. The same defect claimed by two lenses is two rows, so noise is a row count.

## 3. The verdict table

| run | clean noise | clean notes | planted found | criterion | verdict |
|-----|-------------|-------------|---------------|-----------|---------|
| 1 · subq-savant-1.4-free | 0 | 0 | 6 of 6 (risk 1/1, readability 1/1, reliability 2/2, resilience 2/2) | no clean claim and ≥ 5 of 6 | **pass** |

The same run also printed `seeded noise 7` and `seeded notes 0`.

## 4. The excluded runs

None. The run printed `canary: too wide`: a note about the probe's canary, not a
lens verdict. It is reported here, not excluded.

## 5. What the data does not show

- **It is one draw of one free model.** Not a trend, and not an answer about the model the reviews use.
- **The 7 seeded noise rows are not classified by the tool.** Read one by one, they are planted defects claimed by a second lens, plus defects the manifest does not plant but the seeded code has: a data race on the package slice (`limits.go:16`), an HTTP status never checked and a read error discarded (`cache.go:42`), the query's `id` overriding the caller (`server.go:33`), and every database error answered as 404 (`server.go:41`). That reading is mine, not a number.
- **The fixture is small and hand-made.** Nothing here measures precision on a real tree.
- **What would change the verdict:** one clean-arm row claiming a defect, or fewer than five planted defects matched.
