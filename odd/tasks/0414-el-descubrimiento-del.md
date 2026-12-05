# el-descubrimiento-del
Base: fa7e3d3b766afbde6d7a1a7aac0d33864a992ed3

## Requirements (verbatim, from the user)
R1 · "el descubrimiento del dominio ocurre antes del brief: shape pregunta por eventos, decisiones, core y terminos, y arch-project nombra el modelo del dominio"

## Done when
- shape lleva el paso de descubrimiento y dice que su salida son tres lineas para el brief, no un diagrama
- arch-project tiene references/domain-model.md con agregado, invariante y value object, enrutado desde sus puertas de decision
- no se crea una skill nueva y la deuda de su examen queda nombrada
- go test ./... -timeout 30m es verde

## Steps
- [x] T1 · shape lleva el descubrimiento del dominio y dice que su salida son tres lineas para el brief   R1 · route:inline · tree:4f58fce130e253049c5252c64b44164f03ba7b5b
- [x] T2 · arch-project nombra el modelo del dominio y lo enruta desde sus puertas de decision   R1 · route:inline · tree:c4569e0230db4879f0a6a6e4d354b87345b7f859

## History
L1 · "el descubrimiento del dominio ocurre antes del brief: shape pregunta por eventos, decisiones, core y terminos, y arch-project nombra el modelo del dominio"
L2 · "waived the row d96dde7c184bab30: the finding says the payload pin was not raised; this tree raises it to 4c4391de, the correction review passed internal/archtest/contracts.baseline, and the row still cites the old value 5559ec45 that the tree no longer carries. The refuter's citation rule only reaches the finding's own path, so the fact that answers it lives one file away, by USER at 2026-12-05T21:46:59Z"
