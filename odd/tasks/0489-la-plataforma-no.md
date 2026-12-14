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
- [x] T1 · un lock con pid muerto se toma al instante nombrando el pid   R1 · route:delegated/odachi-worker · skills:tests · tree:62b5683d53ccc7f2e85d269ef6c6546b7a197dde
- [x] T2 · el descarte resiste nietos del revisor y el barrido llega antes   R1 · route:delegated/odachi-worker · skills:tests · tree:453513139907f4b4e97ede0d873452dfb415cd2f
- [x] T3 · los warnings de check se nombran una vez por arbol y no se repiten   R1 · route:delegated/odachi-worker · skills:tests · tree:4840e6ca9c4c803d9d3a39b8b46df7caa1f243e9
- [x] T4 · una lente que expira en el presupuesto por defecto reintenta una vez al doble   R1 · route:delegated/odachi-worker · skills:tests · tree:2197fd525baadd5d1d724d440c13458d081a3e8b
- [x] T5 · registrar la feature en Unreleased del changelog, minor (0489)   R1 · route:inline · tree:9f521aecbf1989c05bfad81047f2c966f20edfbc

## History
L1 · "la plataforma no bloquea ni repite: un lock con pid muerto se toma con aviso, el candidato congelado no queda retenido por procesos nietos mas alla de lo razonable, los warnings de check se nombran una vez por arbol, y una lente que expira en el presupuesto por defecto reintenta una vez con el doble antes de aterrizar parcial"
L2 · CAMBIO R1 · "un lock cuyo pid no existe se nombra con pid y host registrados y se toma tras el grace de 5m en todos los casos, sin atajo por hostname: la igualdad de hostname no prueba el mismo espacio de pids"
L3 · OFICIO · "partir el segundo reporte en dos features: 0488 la cadena del chore y 0489 plataforma" (porque la cadena del chore tenia raiz unica en la base sellada; lock, candidatos retenidos y warnings son higiene de plataforma con otra superficie)
L4 · OFICIO · "la toma por pid muerto espera el grace en todos los casos, sin atajo por hostname" (porque la igualdad de hostname no prueba el mismo espacio de pids (WSL hereda el nombre de Windows); el heartbeat que viaja por el filesystem si distingue vivo de muerto)
L5 · "waived the row 70ee0a1fb6800c25: the human decided grace-for-all this session and confirmed the exact CAMBIO R1 wording verbatim (History L2): a dead-pid lock is named and taken over after the 5m grace in all cases, no hostname shortcut, because hostname equality does not prove a shared pid namespace; brief.md does not move by design under ask --change, by USER at 2026-12-13T22:34:23Z"
L6 · "waived the row 8c53821dcb81dece: the human decided grace-for-all this session and confirmed the exact CAMBIO R1 wording verbatim (History L2): a dead-pid lock is named and taken over after the 5m grace in all cases, no hostname shortcut, because hostname equality does not prove a shared pid namespace; brief.md does not move by design under ask --change, by USER at 2026-12-13T22:34:23Z"
L7 · "waived the row 48d7768122deb985: the human decided grace-for-all this session and confirmed the exact CAMBIO R1 wording verbatim (History L2): a dead-pid lock is named and taken over after the 5m grace in all cases, no hostname shortcut, because hostname equality does not prove a shared pid namespace; brief.md does not move by design under ask --change, by USER at 2026-12-13T22:34:24Z"
L8 · "waived the row f79ed9775c8c4eb7: the human decided grace-for-all this session and confirmed the exact CAMBIO R1 wording verbatim (History L2): a dead-pid lock is named and taken over after the 5m grace in all cases, no hostname shortcut, because hostname equality does not prove a shared pid namespace; brief.md does not move by design under ask --change, by USER at 2026-12-13T22:34:25Z"
