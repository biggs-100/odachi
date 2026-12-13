# el-inicio-y
Base: 697cebf3f032690189499add0667ef3177d034e2

## Requirements (verbatim, from the user)
R1 · "el inicio y la plataforma no mienten: el candidato congelado se limpia en Windows reintentando y barriendo, init deja .gitattributes y avisa quien juzga, el conteo toma su base aun sin commits, el segundo commit del cierre se nombra en su momento y delegate acepta directorios con una razon de paso acotado"

## Done when
- a failed frozen-candidate cleanup retries with backoff and a later review sweeps stale odachi-review leftovers in the temp folder, naming what it removed
- odachi init writes .gitattributes with text=auto eol=lf when the project has none and leaves an existing file untouched
- a project with no commit records a base (the empty tree) at start or first plan, and plan --done reports the authored line count instead of the count not taken
- plan --done names the chore commit that records the step as its next expected commit, and the drive close order documents that second commit
- init warns when the session model will judge every lens, the seeded review.toml shows commented lens rows for buying independence, and the drive close example names --model and --timeout
- odachi delegate accepts a directory surface with tree semantics and a bounded-step reason for an ordinary sequential writer step, while globs stay refused
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0487)

## Steps
- [x] T1 · el descarte del candidato reintenta con backoff y la review barre restos viejos nombrados   R1 · route:delegated/odachi-worker · skills:tests · tree:1b1536c5e9fb59369d54bb684e634c3723aca98b
- [x] T2 · init escribe .gitattributes si el proyecto no tiene uno y no toca uno existente   R1 · route:delegated/odachi-worker · skills:tests · tree:de73a67ef0ddfc17fd1e542323c8220cdf5fa8fe
- [x] T3 · sin commits la base es el arbol vacio y el conteo del paso se toma   R1 · route:delegated/odachi-worker · skills:tests · tree:ab4ab027c3df7d461f80327669f76c51d4692557
- [x] T4 · plan --done nombra su commit chore esperado y drive documenta el segundo commit   R1 · route:delegated/odachi-worker · skills:tests · tree:9d7045cb6aa6a1e05d0929739f8206a783f3ef69
- [x] T5 · init avisa quien juzga, siembra filas de lentes comentadas y drive nombra --model y --timeout   R1 · route:delegated/odachi-worker · skills:tests · tree:271e978a515d4bbf8c129188cc5ae292ad663bdc
- [x] T6 · delegate acepta superficies de directorio y la razon bounded-step   R1 · route:delegated/odachi-worker · skills:tests · tree:458912a9dfbb73aacc234895becec79b46d19707
- [x] T7 · registrar la feature en Unreleased del changelog, minor (0487)   R1 · route:inline · tree:46f8bd0a8a938b1c0cb1ef60c1faeb7a827656de

## History
L1 · "el inicio y la plataforma no mienten: el candidato congelado se limpia en Windows reintentando y barriendo, init deja .gitattributes y avisa quien juzga, el conteo toma su base aun sin commits, el segundo commit del cierre se nombra en su momento y delegate acepta directorios con una razon de paso acotado"
