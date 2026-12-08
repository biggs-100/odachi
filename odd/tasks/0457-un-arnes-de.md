# un-arnes-de
Base: c8e540a2190e365e3cbad479860653a796ff7aa4

## Requirements (verbatim, from the user)
R1 · "un arnés de journeys corre el binario construido sobre repos git temporales y afirma los flujos completos hasta cerrar — artefactos, rechazos y prueba — dentro de go test ./... y sin red ni modelos"

## Done when
- los journeys corren el binario compilado del árbol en directorios temporales con git real y HOME controlada, nunca funciones en proceso
- un journey adopta un repo existente con init y start --light y afirma el bloque AGENTS.md, el hook y el task doc con el requisito literal
- un journey cierra el ciclo completo: plan, un módulo Go mínimo, check --run verde con su proof, commit con el hook y plan --done
- los journeys de rechazo fijan los tres bloqueos con su mensaje: sin brief, cerca sobre un archivo protegido y proof de otro árbol
- todo corre dentro de go test ./... sin red, sin modelos y sin servicios externos
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Steps
- [x] T1 · el arnés compila el binario una vez y corre cada journey en un sandbox git con HOME controlada   R1 · route:inline · tree:c7b296c710f55542a2088923e937f9b28e6777dd
- [x] T2 · el journey de adopción afirma bloque AGENTS.md, hook ejecutable y task doc con el requisito literal   R1 · route:inline · tree:c7b296c710f55542a2088923e937f9b28e6777dd
- [x] T3 · el journey de ciclo completo cierra con check --run, commit con hook y plan --done   R1 · route:inline · tree:c7b296c710f55542a2088923e937f9b28e6777dd
- [x] T4 · los journeys de rechazo fijan sin brief, cerca y proof stale con su mensaje   R1 · route:inline · tree:c7b296c710f55542a2088923e937f9b28e6777dd
- [x] T5 · ## Unreleased lo nombra y check --run cierra verde   R1 · route:inline · tree:e62949ae42dc3ebc26426353a9af2906f2c317de

## History
L1 · "un arnés de journeys corre el binario construido sobre repos git temporales y afirma los flujos completos hasta cerrar — artefactos, rechazos y prueba — dentro de go test ./... y sin red ni modelos"
L2 · OFICIO · "journeys live in a test-only package that builds the binary once and copies it extensionless beside the .exe" (porque the commit-msg hook init writes resolves odachi by exact name through git shell without PATHEXT, so the built binary would otherwise be invisible to its own hook on Windows)
