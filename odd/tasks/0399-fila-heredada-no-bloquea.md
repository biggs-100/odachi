# fila-heredada-no-bloquea
Base: 9bc96a320706eb9dda58e61fda7c907804f3e9ed

## Requirements (verbatim, from the user)
R1 · "una fila heredada no bloquea un arbol que no la introdujo: su causalidad se mide contra el rango raiz de la feature, y si su path no esta en ese rango viaja como follow-up"

## Done when
- una fila heredada cuyo path no esta en el rango raiz se hereda con causal:false y no bloquea el cierre
- una fila heredada cuyo path si esta en el rango raiz sigue bloqueando
- una correccion (--since) sigue midiendo contra la raiz de la feature y no contra su delta

## Steps
- [ ] T1 · una fila heredada se mide contra el rango raiz de la feature: fuera de el viaja con causal:false, dentro sigue bloqueando   R1 · route:delegated/odachi-worker · skills:tests

## History
L1 · "una fila heredada no bloquea un arbol que no la introdujo: su causalidad se mide contra el rango raiz de la feature, y si su path no esta en ese rango viaja como follow-up"
