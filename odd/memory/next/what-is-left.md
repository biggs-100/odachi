## What is left

- The batching line stopped after three slices (179 → 123 processes). What the
  map still names, if it is resumed: reading the names off the full diff instead
  of a second diff (~12 processes), and caching `merge-base` and the `go.mod`
  probe (~9). Diminishing returns: the snapshot itself now needs a design idea,
  not a tweak.
- The probe was re-measured on the improved clean arm (one draw and three
  draws): it holds, and still wants a per-row classification of its 7 seeded
  noise rows.
- Whether the 74% approval rate means the work arrives filtered or the lenses
  catch little: the probe says the lenses catch what is planted, not that a real
  tree's defects are the planted kind.
- The WSL edge items and the stale status files are resolved: 0551 shipped the
  `install.ps1` WSL hint, the `design open` fallback and explicit Git Bash
  resolution; the old status files under `.git/odachi/status` were removed and
  every merged branch was deleted locally and remotely.
- v0.88.5 is published and installed (feature 0562, bounded memory views). The
  remaining doctor warnings are pre-existing (check 16: 6 rules without an
  enforcer; check 19: 17 of 29 skills with no exam).
- The canvas series is complete: the five 0558 follow-ups and the
  embedded-assets split landed in 0559, with proof `proof/0559-canvas-assets.txt`
  for verdict `8dc8f56c`. Optional cleanup: `odachi clean --apply` would free
  33.5 MB in 1437 store files.
