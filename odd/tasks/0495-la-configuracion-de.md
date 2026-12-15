# la-configuracion-de
Base: 2ec25dc1051a460ef41e32bc364ba75adb89b26d

## Requirements (verbatim, from the user)
R1 · "la configuracion de review y modelos vive una vez en la maquina, en ~/.odachi/review.toml con el mismo vocabulario que odd/review.toml: modo, modelos por lente, verificador, subagentes, timeouts y presupuesto, sin las comprobaciones declaradas"

## Done when
- un proyecto fixture sin claves de modo ni modelos en su odd/review.toml juzga con el modo y los modelos del global de la maquina, con el home redirigido a una carpeta temporal en el test
- cambiar un modelo en el global cambia el juez en dos proyectos fixture sin tocarlos, y una clave ausente en el global sigue saliendo del proyecto
- sin decision en el clon, el global ni el proyecto, el modo resuelve encendido; un off global o de clon se respeta aunque el proyecto diga encendido
- un clon con override off no exige review aunque global y proyecto digan on, y un intento de fijar modelos por clon se rechaza nombrando la salida global
- un global ilegible o invalido bloquea nombrando el archivo: nunca se juzga con valores inventados ni se cae al proyecto en silencio
- review --show y el estado del modo nombran la capa de donde salieron el modo y cada modelo en un fixture con las capas mezcladas
- odachi init en una carpeta nueva deja un odd/review.toml sin modo ni modelos y con las comprobaciones que siembra hoy
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0495)

## Steps
- [x] T1 · review y modelos se resuelven por clave: flag, clon, global, proyecto, default   R1 · route:delegated/odachi-worker · skills:tests · tree:8af57fc8aa3f50f03ae8f57a73b232092a60e0e9
- [x] T2 · review mode y la TUI escriben lo global una vez; el clon solo apaga   R1 · route:delegated/odachi-worker · skills:tests · tree:3e5d30e48e28feae80dead314de811dc91aab3a2
- [x] T3 · init siembra solo comprobaciones y las salidas nombran la capa de cada valor   R1 · route:delegated/odachi-worker · skills:tests · tree:d2b2abfa955de87a94f668a2fcecce5b82b2274e
- [x] T4 · registrar la feature en Unreleased del changelog, minor (0495)   R1 · route:inline · tree:7803fe3dbee4ae5f0e1de5cbf48c67be54e8d3c5

## History
L1 · "la configuracion de review y modelos vive una vez en la maquina, en ~/.odachi/review.toml con el mismo vocabulario que odd/review.toml: modo, modelos por lente, verificador, subagentes, timeouts y presupuesto, sin las comprobaciones declaradas"
