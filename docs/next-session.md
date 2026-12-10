# Next session

Handover written on 2026-12-10. `main` carries 0466-0471, all merged and their
feature branches deleted, plus release **v0.71.0** (PR #860, tag on merge
commit `13cff537`, goreleaser published darwin/linux/windows amd64+arm64 with
SBOMs and sigstore attestations). The installed binary is `odachi 0.71.0`
(`odachi --version` says so). Nothing is in flight.

total: 468 features · 1122 steps done of 1152 · 0 open questions

## The decision that waits

1. **Choose the next feature.** Candidates, in the order this session left them:
   - the P2 of the gentle-design comparison: a Decision Gates table in the
     `design` skill body, plus self-contained 3D and vendored-library sections -
     open only when a real brief needs 3D or a library, or the sections stay
     unproven prose;
   - export PNG/PDF from the canvas (fenced out of 0469 on purpose: rasterizing
     is another decision and another cost);
   - split the head of the size baseline, `internal/app/review/review.go` (the
     file the pin protects at over a thousand lines): one feature per file;
   - the quorum: doctor 17 reports 1 model of 4 lenses (`deepseek-v4.1-flash`
     everywhere) - a second model in a lens row of `odd/review.toml` buys
     independence at per-review cost.
2. **Asking** is still unmeasured as useful: 0 of 18 in autonomous tiradas. It
   returns only when a tirada design makes asking necessary.
3. **19 of 27 skills have no exam** (doctor check 19 says the same today).
4. **Rules without an enforcer: 6** (doctor check 16): two `measure` rules and
   two `drive` rules among them. Naming them as a number is the 0312 doctrine;
   paying one down is a feature, not a warning to silence.

## What this session delivers (0466-0471)

- **0466:** the design canvas hardened - per-route POST body caps (413 past the
  cap, strict one-value JSON), a Content-Security-Policy on canvas and
  artboards, comment screenshots finished (bytes in, sniffed, stored under
  `.screenshots/<id>.<ext>`), and the origin gate on `resolveComment` that its
  siblings already had.
- **0467:** the token inspector - `GET api/system/tokens` serves the synced
  `design/system.md` parsed by section, `POST api/system/match` answers exact
  or nearest, and inspect mode measures a clicked element against the system
  and preloads "Ask agent to fix" as a comment. Shipped inside 0468's merge:
  its own branch was closed as superseded-by-main (the 0467 closure commit
  `7a7b8e3a` travelled in PR #857; the local branch was deleted, never pushed).
- **0468:** the remembered layout - versioned `layout.json` (validated whole,
  unreadable never stops the canvas, 404 for unknown designs), canvas
  row/column/grid/free with drag persistence, and device sizes (Phone 390x844,
  Tablet 820x1180, Desktop, custom, All sizes).
- **0469:** artboard export - `GET .../export/<file>` downloads the original
  byte for byte without the injected picker, under serving's own gate, with an
  Export HTML link on every board.
- **0470:** the gate's macOS job pinned to `macos-15-intel` (ADR 0024
  amendment): `macos-latest` resolves to the short macos-26 ARM64 pool whose
  jobs cancelled at fifteen minutes with no step run; the Intel image passed
  on the introducing PR, satisfying the amendment's nullity condition.
  Advisory status (0456) unchanged.
- **0471:** the named matcher debt closed - `parseColor` reads hsl and oklch
  (percent chroma, CSS hue units) that sync captures verbatim, and the
  nearest distance weighs alpha; reference values pinned against an
  independent computation, and the alpha assertion verified able to fail.

## What was measured, and what it said

- **gentle-design vs odachi, the deep comparison.** Odachi had ported
  gentle-design's core via 0154+0200 and exceeded its done-when; the gap was
  canvas product depth (no CSP, no body caps, no inspector, no layout, no
  sizes, no export) and odachi was ahead twice (Go-coded sync/handoff instead
  of model prose, and a branch checkout incident that swept untracked 0467
  files - restored from committed blobs, re-pinned, and shipped inside 0468
  so the loss could not repeat).
- **The macOS pool, measured.** Three 15-minute cancellations with no step
  executed on PR #857 against an idle arm64 label, next to 0456's 36/40
  passes in under four minutes: intermittent capacity windows, not an outage.
  The 0470 amendment is void if its ratio collapses again - the record says
  so, with the evidence, in the ADR.
- **Review discipline paid for itself.** Verifiers and lenses caught, with
  live probes: a chunked tail past the cap the decoder never reads, a
  selector of 7 MB landing whole in `comments.json`, `rgba(0,0,0,0)` answered
  as the black token, a free-mode drag persisting flow-relative offsets as
  absolute coordinates, and an alpha assertion that could not fail. Every one
  was fixed in the step that introduced it and pinned by a test that was
  watched failing first.
