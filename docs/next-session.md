# Next session

Handover written on 2026-12-11. `main` carries 0472, 0473, and 0474 merged
(PR #861, #863, #864), and this branch carries 0475 closed, pending its PR.
The installed binary is still `odachi 0.71.0`; `## Unreleased` in the changelog
names 0472 through 0475 for the next release.

total: 472 features · 1136 steps done of 1166 · 0 open questions

## The decision that waits

1. **Choose the next feature.** Candidates, in the order this session left them:
   - **Pay down part of the exam debt.** 19 of 27 shipped skills have no exam
     (doctor check 19); `skills eval` exists and is better than gentle-ai's
     contract-only validation — the gap is coverage, starting with `drive` and
     `bootstrap`;
   - the quorum: doctor 17 reports 1 model of 4 lenses (`deepseek-v4.1-flash`
     everywhere) - a second model in a lens row of `odd/review.toml` buys
     independence at per-review cost;
   - the P2 of the gentle-design comparison: a Decision Gates table in the
     `design` skill body, plus self-contained 3D and vendored-library sections -
     open only when a real brief needs 3D or a library, or the sections stay
     unproven prose;
   - export PNG/PDF from the canvas (fenced out of 0469 on purpose: rasterizing
     is another decision and another cost);
   - split the head of the size baseline, `internal/app/review/review.go`.
2. **Asking** is still unmeasured as useful: 0 of 18 in autonomous tiradas. It
   returns only when a tirada design makes asking necessary.
3. **Rules without an enforcer: 6** (doctor check 16): two `measure` rules and
   two `drive` rules among them. Naming them as a number is the 0312 doctrine;
   paying one down is a feature, not a warning to silence.

## What this session delivers (0472-0475)

- **0472:** the verdict seals the bytes it judged. Legacy `review --exec`
  froze the candidate since 0320/0324 but never proved the bytes stayed put
  while reviewers read them, and legacy `verify --exec` read the live worktree
  outright. Both now measure an fsx snapshot digest before paying and after the
  answer, refuse without storing when the candidate moved (restoring the exact
  pre-run verdict state), and seal the digest — verdict schema 14 with
  `contracts/review/v14`, verification record schema 1 with
  `contracts/verify/v2`. PR #861; a CI race flake in the frozen-move tests was
  root-caused (per-call digest script plus a seed owing a concurrent second
  draw) and fixed on the branch before merge.
- **0473:** review off by absence says so. A missing `odd/review.toml` still
  means off (ADR 0010 amended, semantics unchanged), but the ready `check`
  report now names the absence and doctor warns as check 20 with the remedy; a
  declared off stays silent. Includes the go1.26.12 toolchain raise the
  `govulncheck` floor required. PR #863 (recreated after GitHub auto-closed
  the stacked #862 when the parent branch was deleted on #861's merge).
- **0474:** one guard, one spelling, no silent leftovers. The carried-config
  refusal existed byte-for-byte in review and verify and now lives once as
  `scope.CarriesOwnRule`; snapshot validation calls the package's
  `canonicalSnapshot` instead of a second spelling; a failed Discard of the
  frozen candidate is named in the result lines of both verbs instead of
  discarded. PR #864.
- **0475:** evidence travels between clones. `evidence export` now carries
  refutation rounds, the dismissal, and the undo/mutation rows beside the
  primary parts (bundle schema 3; bundles without sidecars keep their exact
  bytes), and `evidence import` validates a bundle whole — schema, tree,
  per-part sha256, sealed verification, tree-bound verdict and proof — before
  depositing each part at the exact path the receiving gate reads. Conflicts
  skip and name per part, never overwrite; nothing from a bundle is executed
  or consented to on import, and no audit record is left beyond the command's
  own output lines. A feature-close review caught orphan sidecars landing
  beside a skipped verdict (they would break the receiver's gate); they now
  follow the verdict's landing. On `feat/0475-evidence-import`, pending PR.

## What was measured, and what it said

- **gentle-ai vs odachi, the deep comparison.** Two read-only maps with
  path:line evidence plus spot checks. Odachi is ahead where the tool
  re-executes instead of trusting: proof by re-run with pre/post tree
  measurement, the undo row, the mutation guard, verbatim requirement quotes,
  and the bidirectional refusal ratchet. Gentle-ai is ahead where the record
  must survive the session and the clone: sealed review transactions over
  immutable trees (0472 closed the reviewer half; ADR 0048 still names that
  reading itself is unprovable), an Engram session protocol odachi deliberately
  refuses (its memory is four text artifacts), and install/version lifecycle.
  Two claims of the first synthesis were corrected by the maps: legacy review
  already froze its candidate, and senior-model self-approval is a warning,
  not a refusal.
- **Review discipline paid for itself again.** Paid lenses and verifiers caught
  with probes: a frozen-moved refusal that left merged answers sealed under the
  pre-move digest on top-up runs, a restore that discarded its own errors, a
  fake whose Remove hid `os.Remove`'s ENOENT false alarm on the headline path,
  a snapshot validator accepting 40 hex against the published 64-hex
  contract, and orphan refutation sidecars landing beside a skipped verdict.
  Each was fixed in the step that introduced it, RED first. One verifier run
  stalled into the silence clock and was re-paid; one review run died silently
  and was re-paid under a taken-over stale lock.
- **CI race job, measured.** `checks (linux)` failed exactly one test under
  `-race` while ubuntu/windows/macos gates passed: scheduling, not logic.
  The fix is state-based (the digest flips when the verdict lands) and the
  seed records the draws already bought; `-count=10` under race is clean.
- **Cross-clone import, measured end to end.** The 0475 verifier exported
  evidence from a sender clone, imported it into a receiver clone, and ran
  the receiver's gate: blocked before import, ready after, with the receiver
  paying no review and no verification.
- **Peru AI norms, researched against official sources.** Ley 31814 (2023) and
  its Reglamento DS 115-2025-PCM (phased in force from January 2026) run the
  regime today: prohibited uses, high-risk uses under controls, and acceptable
  uses under principles, with algorithmic transparency (art. 25), entity duties
  (institutional AI policy, NTP-ISO/IEC 42001:2025, human oversight, impact
  assessment), the ENIA 2026-2030 plan, and Directiva 002-2026-PCM/SGTD
  creating the AI Officer (OIA) in each entity. Ley 32314 (2025) adds the penal
  side: AI use as an aggravating circumstance and deepfake offenses. Personal
  data duties run through Ley 29733 and DS 016-2024-JUS (in force 2025-03-31):
  no solely automated decisions with legal effects, a data protection officer,
  48-hour breach notice, fines up to 100 UIT. Still bills, not law: a
  digital-violence-with-AI dictamen approved in commission on 2026-12-01 and a
  transparency and algorithmic-impact bill from the 2026-2031 period; three
  2021-2026 bills were archived. No AI-specific ANPD sanction and no
  Contraloria guide for public servants were found; do not cite one.
- **The `office-peru` workflow, walked through with a printing office in
  mind.** The agent prepares the full evidence package (intent in the
  requester's words, draft, per-claim primary sources with excerpts and dates,
  version trail in a local notebook); a named human reviews with authority to
  stop, correct, or invalidate; only the approved version is printed, signed,
  and handed over with its cargo, and corrections after printing start a new
  reviewed version. Printing is the delivery, never the review.
