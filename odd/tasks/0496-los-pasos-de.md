# los-pasos-de
Base: fac12bd9d25be24c87830b978f1b622548d747f8
Mirror: odd/los-pasos-de/tasks

## Requirements (verbatim, from the user)
R1 · "los pasos de una feature citan specs numeradas de su bloque del brief sin copiar el texto: cada bullet de What must exist es una S# por orden dentro del bloque, y el paso nombra la suya"

## Done when
- un paso nuevo cita S2 y el parser resuelve S2 al segundo bullet del bloque del brief de esa feature, sin que el task doc copie la frase
- una cita a una spec inexistente se rechaza nombrando las specs validas del bloque
- ask --change --spec S2 reabre solo los pasos que citan S2 y deja cerrados los demas; sin --spec reabre por requisito como hoy
- una feature light cita S1 en su paso y el documento conserva su forma actual de una linea
- start, plan y plan --done imprimen el topic odd/<slug>/tasks que hay que espejar, y el task doc lleva ese locator en su cabecera
- un task doc anterior a esta feature, sin citas S#, sigue parseando, sumariando y cerrando sin cambios
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0496)

## Steps
- [x] T1 · los pasos citan specs S# del bloque del brief sin copiar texto   R1 · route:delegated/odachi-worker · skills:tests · tree:f4e1b2b17f6eadf23c9a477fbe8a1797175a7bc3
- [x] T2 · ask --change --spec reabre solo los pasos de esa spec   R1 · route:delegated/odachi-worker · skills:tests · tree:82b0b24890dac21aa776f3bdf7bde38303035dec
- [x] T3 · el task doc lleva locator de espejo y drive instruye espejarlo   R1 · route:delegated/odachi-worker · skills:tests · tree:1e0bf2b34544a356ea0ef8667fc0a9bd921a5a69
- [x] T4 · registrar la feature en Unreleased del changelog, minor (0496)   R1 · route:inline · tree:2025270544a523be81086f72d5cf68bc5072d1bd

## History
L1 · "los pasos de una feature citan specs numeradas de su bloque del brief sin copiar el texto: cada bullet de What must exist es una S# por orden dentro del bloque, y el paso nombra la suya"
