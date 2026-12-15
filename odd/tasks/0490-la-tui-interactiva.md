# la-tui-interactiva
Base: e6d57be6808a87f302ef25209785f11ab786a9f7

## Requirements (verbatim, from the user)
R1 · "la tui interactiva es pantalla completa y configura todo modelo desde el hub: lentes de review, verificador, clientes, timeouts y subagentes, sin tocar archivos a mano"

## Done when
- odachi tui abre a pantalla completa con chrome compartido y degradacion responsive por ancho en cada pantalla
- el hub de modelos edita las cuatro lentes de review y aplica sin pasar por el flujo de instalacion
- lens_timeout_s se edita desde la tui de limites y persiste en odd/review.toml
- cada subagente generado lleva su modelo declarado cuando el humano lo fija desde la tui o setup, y sin fijar hereda el de sesion como hoy
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0490)

## Steps
- [x] T1 · la tui abre a pantalla completa con chrome compartido y degradacion responsive   R1 · route:delegated/odachi-worker · skills:tests · tree:7e8e5842d731923e67882178798d12b8b2343cf3
- [x] T2 · el hub de modelos edita las lentes sin pasar por install   R1 · route:delegated/odachi-worker · skills:tests · tree:d701bbe2c5cfa8db72285134d5b24d91dac2fc75
- [x] T3 · lens_timeout_s se edita desde limites y persiste   R1 · route:delegated/odachi-worker · skills:tests · tree:8bf2a549c87fdb8290f173dce6e0e6a3c79da93c
- [x] T4 · cada subagente lleva su modelo declarado y hereda si no se fija   R1 · route:delegated/odachi-worker · skills:tests · tree:7b6f3b3a24a9cf12a0cccfc0806de69437c99634
- [x] T5 · registrar la feature en Unreleased del changelog, minor (0490)   R1 · route:inline · tree:d2f15e4dcd0ebbe120188e700ddf795aa1045185

## History
L1 · "la tui interactiva es pantalla completa y configura todo modelo desde el hub: lentes de review, verificador, clientes, timeouts y subagentes, sin tocar archivos a mano"
L2 · OFICIO · "la pantalla completa y el hub de modelos va antes que los perfiles con nombre" (porque gentle-ai tampoco tiene perfiles de modelo con nombre, solo presets fijos por host; primero se cierra lo que la ui no puede tocar hoy y los perfiles se disenan sobre esa base)
