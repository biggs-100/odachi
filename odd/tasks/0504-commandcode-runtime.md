# commandcode-runtime
Base: b3729bdac05af3c1ee2e6057ad7bc30fa9ce9386
Mirror: odd/commandcode-runtime/tasks

## Requirements (verbatim, from the user)
R1 · "odachi solo le damos soporte a opencode: quiero ahora darle soporte tambien a commandcode como runtime administrado, en una feature separada del cliente"

## Done when
- las pruebas del adaptador contra un servidor ACP falso prueban initialize, session/new, set_model opcional, un solo session/prompt, cierre del proceso, observacion del modelo y mapeo de fallos: sin sesion, modelo faltante, NDJSON malformado, salida no cero, autenticacion requerida y respuesta sin texto o con stop distinto de end_turn
- el adaptador rechaza una segunda ejecucion sobre el mismo handle, una sesion repetida en el proceso y cualquier metodo o campo de reanudacion; el argv por defecto es `acp` con binario `cmdc` y se puede sustituir para pruebas
- la politica de permisos responde a `session/request_permission`: reviewer solo aprueba lectura y busqueda; verify aprueba ejecucion y lectura; worker aprueba edicion y ejecucion; toda otra peticion se rechaza sin llamar al modelo
- `odachi run dispatch --runtime commandcode --model <id>` sobre un fixture crea un lease, un grant, una sesion fresca del control ACP y registra el intento con runtime `commandcode`; repetir con la misma clave devuelve el intento registrado sin segundo spawn; un runtime desconocido se rechaza nombrando opencode y commandcode sin tocar lease, grant ni sesion
- `odachi run dispatch --runtime opencode` conserva byte por byte el comportamiento de hoy
- los fakes y pruebas de review y verify usan el request de sesion con directorio y modelo, y siguen probando que no existe entrada de resume/continue/fork
- el arnes opt-in prueba un spawn por grant, replay sin segundo spawn, sesiones distintas por actor, ningun metodo load/resume y candidato mutado sin receipt sellado para Command Code, y conserva el de OpenCode
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0504)

## Steps
- [x] T1 · Adaptador ACP de Command Code: initialize, sesion nueva, modelo observado, prompt y fallos   R1 · S2,S3,S4 · route:inline · tree:fd483c10a0872417bc8fd36e79ba5bccf303761c
- [x] T2 · Politica de permisos ACP por rol: reviewer, verify y worker; lo demas se rechaza   R1 · S5 · route:inline · tree:05aaf3f7c86f03b0ee4f549471ad39cdeff71cd2
- [x] T3 · Los puertos de sesion de review y verify reciben directorio y modelo del candidato   R1 · S6 · route:inline · tree:e74c6a7aa1ca1b12d50a96e55c97da0eb7af83bd
- [x] T4 · run dispatch acepta --runtime opencode|commandcode y registra runtime y modelo observado   R1 · S7 · route:inline · tree:87f8bc37233e4ca9d04a65b08865b9f6d438d959
- [x] T5 · El arnes opt-in de runtime prueba los controles de Command Code con un servidor ACP falso   R1 · S8 · route:inline · tree:15c54c133d7cfc3114e93946aa0177caa38b2309
- [x] T6 · Ayuda, changelog y Unreleased nombran Command Code como runtime administrado   R1 · S1 · route:inline · tree:75860a94bb390e96d2df2e1bf3fc15a2a2bd6551

## History
L1 · "odachi solo le damos soporte a opencode: quiero ahora darle soporte tambien a commandcode como runtime administrado, en una feature separada del cliente"
