# las-lentes-a-la-vez
Base: 0983df155809b24763a1ceee0b0a75ca14b25243
Review: waived

## Requirements (verbatim, from the user)
R1 · "las cuatro lentes de un review corren a la vez y el reloj de pared es la mas lenta, no la suma"

## Done when
- cuatro lentes tardan cerca de la mas lenta, no la suma
- una lente que falla no pierde las respuestas de las que si respondieron
- dos reviews a la vez no se pisan el veredicto del store

## Steps
- [x] T1 · el review toma el lock del store, y una segunda corrida se rechaza nombrando la primera   R1 · route:delegated/odachi-worker · skills:tests · tree:b02e7e36bf9d00880ccf12a4fe29ba88b2d51148
- [x] T2 · las lentes de una ronda corren a la vez, y una que falla no pierde las que respondieron   R1 · route:delegated/odachi-worker · skills:tests · tree:95742db44a80020a532334c30fe01b0a7b6b4390

## History
L1 · "las cuatro lentes de un review corren a la vez y el reloj de pared es la mas lenta, no la suma"
L2 · fuera de alcance: el prompt y el modelo de cada lente no cambian, y las reglas del gate no cambian
L3 · "waived the review of this feature: it claims internal/domain/schema/schema.go:38 still says Current = 11, while this tree declares Current = 13 at line 42 and the verdict for this tree carries schema 13; the row was already false of its own candidate (0394 moved 11 to 12), its two refutations are schema 12 with no evidence and no readable prompt, and its path is not in this feature's diff so no fresh citation can be filed; the root fix is 0399"
L4 · OFICIO · "El lock de un verbo largo se refresca mientras trabaja, en vez de medirse por la edad de su archivo" (porque un review vive mas de StaleAfter (600 s por respuesta, --timeout 1800, diez tiradas, checks de hasta 3600 s), y sin latido una segunda corrida tomaba el lock vivo por abandonado y escribia el mismo veredicto)
L5 · OFICIO · "Una ronda paga sus lentes a la vez, procesa en orden y no deja mas de cuatro llamadas en vuelo" (porque el reloj de pared es la lente mas lenta y no la suma, pero una parte de un candidato partido no es otra lente: el tope mantiene la ganancia y evita docenas de procesos pagos)
L6 · OFICIO · "Cuando el arbol se movio, la ronda corta ahi aunque las otras respuestas ya esten pagadas" (porque seguir guardando sella blobs medidos sobre otros bytes bajo el nombre del arbol juzgado; la respuesta pagada se pierde, pero el veredicto no miente)
