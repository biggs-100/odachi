# el-chore-del
Base: e595fe1bee8ad9db9992cbb7bf9d57ebf8368b88

## Requirements (verbatim, from the user)
R1 · "el chore del cierre no entra en loop: el veredicto sella su base resuelta y nunca el literal HEAD, el --since sugiere el veredicto de la feature, la correccion de solo documentos acarrea el veredicto sin exigir lentes, repagar con otra base nombra su comando, una declaracion de rutas equivocada se completa con --fill y la review de una feature abierta juzga desde su base"

## Done when
- a verdict sealed from --base HEAD stores the resolved commit sha as its base, never the literal string, in exec, attach and correction lanes alike
- the closing refusal --since suggestion names this feature verdict tree, never an older feature verdict, even when the stored verdict predates the sealing fix
- odachi review --since <tree> over a documents-only delta carries the predecessor verdict forward to the new tree sealed with the same base, demanding no lens and no --because
- re-running review with a --base different from the stored verdict base is a new judging question that pays through the named command, while the same base keeps today behavior
- odachi review --fill --exec completes a kept answer whose inspection declaration names a path the candidate does not change, replacing the declaration with the validated one instead of unioning the error forward
- odachi review without --base in an open feature judges from the feature document base, so declarations and coverage match what check will cover at close
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0488)

## Steps
- [x] T1 · el veredicto sella la base resuelta a sha, nunca el literal HEAD   R1 · route:delegated/odachi-worker · skills:tests · tree:1d8f954e40b7573887a9818249374c24c0f3c607
- [x] T2 · la sugerencia --since nombra el veredicto de esta feature, no uno viejo   R1 · route:delegated/odachi-worker · skills:tests · tree:362a163741346421ea357cfe6edc3094b4e1e4c7
- [x] T3 · la correccion de solo documentos acarrea el veredicto sin exigir lentes   R1 · route:delegated/odachi-worker · skills:tests · tree:15144daee23d7c99a3ae1cf6f38a0439098b2c01
- [x] T4 · repagar con otra base es otra pregunta: alreadyStored la distingue y nombra el pago   R1 · route:delegated/odachi-worker · skills:tests · tree:f00645e1302c4ae100c7f9db33e8c377686c7aa5
- [x] T5 · fill completa una declaracion de rutas equivocada sin unionar el error   R1 · route:delegated/odachi-worker · skills:tests · tree:bb2d079b03d69b60ec2fc0739c738d4e90688460
- [x] T6 · sin --base la review de una feature abierta juzga desde la base del doc   R1 · route:delegated/odachi-worker · skills:tests · tree:e656aec9c468c93c6d007725fabbd33b85e7fa81
- [x] T7 · registrar la feature en Unreleased del changelog, minor (0488)   R1 · route:inline · tree:bc276b5ede6d249bf9984d20ebe0e2c79d0e8ed0

## History
L1 · "el chore del cierre no entra en loop: el veredicto sella su base resuelta y nunca el literal HEAD, el --since sugiere el veredicto de la feature, la correccion de solo documentos acarrea el veredicto sin exigir lentes, repagar con otra base nombra su comando, una declaracion de rutas equivocada se completa con --fill y la review de una feature abierta juzga desde su base"
L2 · OFICIO · "partir el segundo reporte en dos features: 0488 la cadena del chore y 0489 plataforma" (porque la cadena del chore tiene una raiz unica (la base sellada) y merece su PR; lock, nietos del candidato y warnings son otra pregunta)
