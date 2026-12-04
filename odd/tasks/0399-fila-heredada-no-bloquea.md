# fila-heredada-no-bloquea
Base: 9bc96a320706eb9dda58e61fda7c907804f3e9ed

## Requirements (verbatim, from the user)
R1 · "una fila heredada no bloquea un arbol que no la introdujo: su causalidad se mide contra el rango raiz de la feature, y si su path no esta en ese rango viaja como follow-up"

## Done when
- una fila heredada cuyo path no esta en el rango raiz se hereda con causal:false y no bloquea el cierre
- una fila heredada cuyo path si esta en el rango raiz sigue bloqueando
- una correccion (--since) sigue midiendo contra la raiz de la feature y no contra su delta

## Steps
- [x] T1 · una fila heredada se mide contra el rango raiz de la feature: fuera de el viaja con causal:false, dentro sigue bloqueando   R1 · route:delegated/odachi-worker · skills:tests · tree:48f4b54dd5887c1ec3eb0ab0a9df94453284c462

## History
L1 · "una fila heredada no bloquea un arbol que no la introdujo: su causalidad se mide contra el rango raiz de la feature, y si su path no esta en ese rango viaja como follow-up"
L2 · OFICIO · "La causalidad de una fila heredada se mide contra el rango raiz de la feature, y una correccion tambien: el delta no puede lavar un blocker" (porque una fila conservaba el causal:true del candidato que la produjo y bloqueaba arboles que nunca la introdujeron; medirla contra el delta dejaria que mover un archivo ajeno la retire)
L3 · OFICIO · "Una fila sin path conserva su causalidad" (porque las filas de los checks deterministas no nombran un archivo; sin path no hay rango contra el que medirlas y degradarlas seria silencioso)
