# la-tui-mide
Base: 58132d16fd8db85dbde7e1a134b466520d4ad27b
Light: yes

## Requirements (verbatim, from the user)
R1 · "la TUI mide el ancho en celdas reales al truncar, sin desbordar con CJK ni emoji"

## Done when

## Steps
- [x] T1 · la TUI mide el ancho en celdas reales al truncar, sin desbordar con CJK ni emoji   R1 · tree:a30f6f2f4aa0dbbcfb49889149952a202465922b

## History
L1 · "la TUI mide el ancho en celdas reales al truncar, sin desbordar con CJK ni emoji"
L2 · OFICIO · "medir el ancho en celdas de terminal y no en runas" (porque un path con caracteres CJK ocupa dos celdas por caracter y la cuenta por runas deja la linea fuera de las 60 columnas prometidas)
