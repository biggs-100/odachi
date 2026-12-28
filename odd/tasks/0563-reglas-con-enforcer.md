# reglas-con-enforcer
Base: 2165bb146ba5dd3c82a95331bea1173b198ab889
Mirror: odd/0563-reglas-con-enforcer/tasks
Exam: waived - the drive, commits and writing changes are documentation guidance (retired judgment rules as craft), the full suite pins the skill text, doctor check 16 and the new fixture test, and no runtime behavior changed
Authored: 181

## Requirements (verbatim, from the user)
R1 · "Cada regla de odd/rules.toml tiene un enforcer real: las de measure ganan su mecanismo, las de juicio salen del ledger como guía de oficio, y doctor deja de contar reglas sin enforcer."

## Done when
- odd/rules.toml has no `enforces = "none"` row; every row names a fence, check, test or gate mechanism odachi doctor resolves, and check 16 reports every rule enforced.
- A test in internal/probe pins the bytes of the probe fixture and its manifest under internal/probe/testdata/lenses/ and fails on any byte change; the fixture rule in odd/rules.toml names that test.
- odd/fence.toml protects .github/workflows/gate.yml and the measurement rule in odd/rules.toml names `fence:.github/workflows/gate.yml`.
- The four judgment rules (a question is answered not implemented; an irreversible action names its target and waits for a yes; the voice is the profile's; one step is one commit) are no longer rows in odd/rules.toml; drive and commits keep them as craft guidance, and the generated AGENTS.md block no longer claims `odachi check` enforces the one-step-one-commit rule.
- CHANGELOG.md ## Unreleased records the change as patch (0563); `go test ./...` is green and `odachi check --run "go test ./..."` is green.

## Steps
- [x] T1 · Pin the probe fixture and manifest with a test and point the fixture rule at it   R1 · route:inline · tree:b7166c82333302b67cc908544b4dd4c2cbc3b488
- [x] T2 · Fence .github/workflows/gate.yml and point the measurement rule at that fence   R1 · route:inline · tree:3f5431d24aca692fd612be4c4bc83528b5ff6662
- [x] T3 · Retire the four judgment rules from odd/rules.toml and teach them as guidance in drive and commits   R1 · route:inline · tree:1a62c58f2938287dbe27da51ee8729f2155a122b
- [x] T4 · Stop the AGENTS.md block claiming check enforces one-step-one-commit and refresh its pinned tests   R1 · route:inline · tree:2fe958faecbacb168844cf2311c6270bac257233
- [x] T5 · Record the change in CHANGELOG and refresh the baseline pins   R1 · route:inline · tree:68440dde8577e4ec5a2ac3f0595a78314704f1c7
- [x] T6 · Align the init block test with the four hard rules and craft guidance   R1 · correction · tree:230b4cb9634fad25dce3d2ad8afa8f78fe3c3c35

## History
L1 · "Cada regla de odd/rules.toml tiene un enforcer real: las de measure ganan su mecanismo, las de juicio salen del ledger como guía de oficio, y doctor deja de contar reglas sin enforcer."
