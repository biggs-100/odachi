# Review contract

The published shape of the two JSON files a review writes into the clone
store: the **verdict** (`.git/odachi/reviews/<tree>.json`) and its
**refutation** (`.git/odachi/reviews/<tree>.refuted.json`).

- `v16/verdict.schema.json` and `v16/refutation.schema.json` — JSON Schema
  (draft 2020-12) for the shapes writers emit today.
- `v16/fixtures/` — files the suite decodes through the real strict parsers:
  the valid shapes, a schema from the future, and unknown fields. The valid
  verdict fixture carries the acknowledgement a stored approval is sealed
  with and the per-lens model source, so both new properties are decoded and
  not only described.

The directory is named for `schema.Current` in `internal/domain/schema` —
one counter serving every file odachi writes and reads, so a binary older
than the file on disk refuses it by number before it ever reaches a field
it does not know.

## Source of truth

The Go structs in `internal/domain/review` and their strict decoders
(`review.Parse`, `review.ParseRefutation`) are the truth; these schemas
describe them. `TestTheReviewContractMatchesTheCode` in
`internal/archtest` keeps the two from drifting: the schema's property set
must equal each struct's json tag set, its required list must equal the
tags without `omitempty`, the valid fixtures must decode, and the invalid
ones must be refused with the messages below. This contract covers the
review only. The verification record has its own counter and its own
contract at `../verify`; the TOML files sharing this counter
(`agents.toml`, `odd/review.toml`, `odd/rules.toml`) are not published yet.

## Versioning

- **Adding an optional field** (a new `omitempty` tag) is additive for
  readers who know the new schema and a refusal for readers who do not —
  which is why it still bumps: bump `schema.Current`, copy this directory
  to `v<N+1>` with the new property and a fixture that carries it, and
  leave the old directory untouched. It is frozen history, not a draft.
- **Removing, renaming or retyping a field** follows the same bump; the
  old directory stays as the record of what those files meant.
- **Stored files are never rewritten or migrated.** A reader accepts every
  schema from 1 to its own `Current`; an absent or zero `schema` field
  reads as 1, because files written before the field existed carry none.
- A binary that meets a schema above its `Current` refuses with the words
  that name the way out — the file was written by a newer odachi; upgrade —
  instead of calling a well-formed file broken. The strict decoder's
  unknown-field refusal is what a typo earns, and the version check runs
  first so the two never get confused.
