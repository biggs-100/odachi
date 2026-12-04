# las-lentes-a-la-vez
Base: 0983df155809b24763a1ceee0b0a75ca14b25243

## Requirements (verbatim, from the user)
R1 · "las cuatro lentes de un review corren a la vez y el reloj de pared es la mas lenta, no la suma"

## Done when
- cuatro lentes tardan cerca de la mas lenta, no la suma
- una lente que falla no pierde las respuestas de las que si respondieron
- dos reviews a la vez no se pisan el veredicto del store

## Not included (first version)
- el prompt y el modelo de cada lente no cambian
- las reglas del gate no cambian

## Steps
- [ ] T1 · el review toma el lock del store, y una segunda corrida se rechaza nombrando la primera   R1 · route:delegated/odachi-worker · skills:tests
- [ ] T2 · las lentes de una ronda corren a la vez, y una que falla no pierde las que respondieron   R1 · route:delegated/odachi-worker · skills:tests

## History
L1 · "las cuatro lentes de un review corren a la vez y el reloj de pared es la mas lenta, no la suma"
