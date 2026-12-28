# review-session-fixes
Base: e4c5ce3e43c0a163d302522b4d2f92c0d16892f9
Mirror: odd/0564-review-session-fixes/tasks
Authored: 1418

## Requirements (verbatim, from the user)
R1 · "Los cinco problemas reportados de odachi 0.88.4 quedan corregidos: review --exec completa reviews largas sin cortar al reviewer silencioso, --fill acepta --attach, --since acepta las lentes heredadas y --show nombra el refused guardado, --model sella el modelo del veredicto adjuntado, la heurística de secrets no confunde tokens de métricas con credenciales, y el cierre de un paso llama feature al presupuesto de 400 líneas."

## Done when
- `odachi review --exec` runs to its total `--timeout` even when the reviewer prints nothing until the end; a timeout refusal names the total deadline it waited.
- `odachi review --fill --attach <file>` merges an attached answer into the kept or stored answer and saves it with the same merge rules as `--fill --exec`.
- `--since` accepts the lenses inherited from the predecessor verdict without demanding `--because`, and a scope refusal never prints an empty `--lens` flag the caller did not pass.
- `odachi review --show` on a tree with no verdict but a kept refused answer names that file and the `--fill` command that completes it; with `--since` it prices the correction delta instead of the whole feature.
- With `--model`, an attached or fill answer stores that model for every lens and never keeps `unknown`; without `--model`, a declared model is preserved.
- The secrets signal ignores metric or test identifiers such as `Tokens:` and `token_count:`, accepts a line suppression marker, and still fires on real credential shapes (`sk-...`, `api_key = ...`, auth headers, `TOKEN=...`).
- `odachi plan --done` calls the 400-line budget a feature budget and the timeout refusal keeps the model catalog short; the default timeout scales with a large prompt.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the fix as patch (0564).

## Steps
- [x] T1 · Drop the review --exec silence clock and scale the default timeout by prompt size   R1 · S1 · route:inline · tree:05cf0aede299859dfe470e5e325da76ab9172074
- [x] T2 · Allow --fill --attach to merge an attached answer into the kept or stored verdict   R1 · S1 · route:inline · tree:37b0e41a7839477c4603fdea3e326e2d8776dff3
- [x] T3 · Accept --since inherited lenses without --because and name the real scope raiser   R1 · S1 · route:inline · tree:c956e9690b35b505f6905f941012f5b7770651e4
- [x] T4 · Show kept refused answers in review --show with the --fill command that completes them   R1 · S1 · route:inline · tree:4c4a0dfcb21b7b2a7263526436d1578542f268fd
- [x] T5 · Make --model override and validate attached and fill model attribution, refusing unknown   R1 · S1 · route:inline · tree:3b3a305c20a0cab73b0e0c4ce008b98f45ae659a
- [x] T6 · Refine the secrets floor grammar for metric words, known token shapes and a suppression marker   R1 · S1 · route:inline · tree:2a8d6a158f3d216e90f45ea60627bbe6b8e333f8
- [x] T7 · Call the 400-line budget a feature budget and abbreviate the model catalog in refusals   R1 · S1 · route:inline · tree:f52458b60316f12d46b7fd49618c5c607a84efca
- [x] T8 · Record the change in CHANGELOG and close the feature with proof and review   R1 · S1 · route:inline · tree:d313baab6099322378edc327a695cff443731973
- [x] T9 · Keep the skills eval silence clock and close the review warnings   R1 · correction · tree:c626ab279669f6ee3174ede96a89e362f01b55fa

## History
L1 · "Los cinco problemas reportados de odachi 0.88.4 quedan corregidos: review --exec completa reviews largas sin cortar al reviewer silencioso, --fill acepta --attach, --since acepta las lentes heredadas y --show nombra el refused guardado, --model sella el modelo del veredicto adjuntado, la heurística de secrets no confunde tokens de métricas con credenciales, y el cierre de un paso llama feature al presupuesto de 400 líneas."
L2 · T8 corrected from tree:ae468e6 to tree:d1240c7
L3 · T8 corrected from tree:d1240c7 to tree:d313baa
