# Verification contract

The published shape of the verification record
(`.git/odachi/verifications/<tree>.json`): one independent verifier's answer
about one tree.

- `v2/verification.schema.json` — JSON Schema (draft 2020-12) for both
  record schemas: 1, the unmanaged answer, and 2, the same answer with the
  tool's sealed runtime receipt stamped beside it. Since 0472 a schema-1
  record also seals `snapshot`, the digest the tool measured over the frozen
  candidate before and after the verifier ran; records written before the
  field carry none and still parse.
- `v2/fixtures/` — one valid file per schema, a schema from the future, and
  an unknown field, all decoded or refused by the real parser in
  `internal/domain/verify`.

This file has its **own schema counter** (1 and 2 today), independent of
the review contract's thirteen: a sixth file that starts here moves none of
the others, and a binary that never heard of this file never reads it. The
directory is named for the newest schema the binary writes
(`verify.SchemaRuntime`).

## Source of truth and versioning

The structs and strict parser in `internal/domain/verify` are the truth;
`TestTheVerificationContractMatchesTheCode` in `internal/archtest` keeps
this schema equal to them (Record by its json tags, Receipt by the keys its
canonical encoder emits) and the fixtures decoding and validating.

Versioning follows the review contract's rules in
`../review/README.md`: every bump freezes a new version directory and
leaves the old one untouched, stored files are never rewritten, a reader
accepts every schema up to its own newest, and a newer file is refused as
an upgrade instead of being called broken. No other file shares this
counter.
