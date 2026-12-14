# la-plataforma-no
Base: 44f0bda0f59de21bf466f05ce13b277106080d1c

## Requirements (verbatim, from the user)
R1 · "la plataforma no bloquea ni repite: un lock con pid muerto se toma con aviso, el candidato congelado no queda retenido por procesos nietos mas alla de lo razonable, los warnings de check se nombran una vez por arbol, y una lente que expira en el presupuesto por defecto reintenta una vez con el doble antes de aterrizar parcial"

## Done when
- a lock whose pid no longer exists is taken over immediately naming the dead pid, while a lock with a live pid keeps the heartbeat stale rule
- a frozen candidate held by reviewer grandchildren is discarded within a bounded widened window and leftovers become sweepable sooner, with the sweep still naming what it removes
- the self-judge warning and the slice-size note print once per tree and are not repeated by later checks or hooks on the same tree
- a lens answer that times out at the default budget is retried once at double budget (capped) in the same run before the verdict lands partial, and an explicitly configured budget is never retried
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0489)

## Steps
- [ ] T1 · un lock con pid muerto se toma al instante nombrando el pid   R1 · route:delegated/odachi-worker · skills:tests
- [ ] T2 · el descarte resiste nietos del revisor y el barrido llega antes   R1 · route:delegated/odachi-worker · skills:tests
- [ ] T3 · los warnings de check se nombran una vez por arbol y no se repiten   R1 · route:delegated/odachi-worker · skills:tests
- [ ] T4 · una lente que expira en el presupuesto por defecto reintenta una vez al doble   R1 · route:delegated/odachi-worker · skills:tests
- [ ] T5 · registrar la feature en Unreleased del changelog, minor (0489)   R1 · route:inline

## History
L1 · "la plataforma no bloquea ni repite: un lock con pid muerto se toma con aviso, el candidato congelado no queda retenido por procesos nietos mas alla de lo razonable, los warnings de check se nombran una vez por arbol, y una lente que expira en el presupuesto por defecto reintenta una vez con el doble antes de aterrizar parcial"
