# toda-respuesta-se
Base: d87b60493f04434be7ca0f2d69bbd1bb7f8c33d3
Light: yes

## Requirements (verbatim, from the user)
R1 · "toda respuesta se lee por su ultimo objeto JSON: la refutacion y el probe dejan de exigir un objeto unico"

## Done when

## Steps
- [x] T1 · toda respuesta se lee por su ultimo objeto JSON: la refutacion y el probe dejan de exigir un objeto unico   R1 · tree:de65f4c960cf900e664483cb4c86b32c4bc9ecdd

## History
L1 · "toda respuesta se lee por su ultimo objeto JSON: la refutacion y el probe dejan de exigir un objeto unico"
L2 · OFICIO · "El sniff que separa un veredicto de una refutacion y el parser de la refutacion se leen por su ultimo objeto JSON completo, y un segundo objeto no se rechaza" (porque R1 deroga la exigencia de objeto unico; la estrictez se queda en el objeto decodificado, igual que en review.Parse y verify.Parse, y el primer review mostro que arreglar solo el parser dejaba el camino --exec sin tocar)
L3 · OFICIO · "El recorte a mano de la sonda se retira sin reclamar un cambio de comportamiento" (porque medir la sonda mostro que review.Parse ya localiza el objeto desde 0388, asi que el recorte nunca podia quitar la respuesta; el test que lo cubre pasa antes y despues, y la afirmacion del cierre anterior no era observable)
