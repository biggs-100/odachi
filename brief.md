# el-requisito-con-guion

## What must exist
- un requisito que empieza con guion se puede pasar: `start --light -- "--runs 0 …"` lo escribe tal cual, y sin el `--` el error dice cómo pasarlo
- the refusal that a step cannot start with a dash becomes the narrower rule it meant: a markdown bullet (`- `) doubles the checkbox, and `--runs` duplicates nothing
- the message names the form instead of the flag package's complaint, because "invalid flag" does not tell a human what to type

## Done when
- `odachi start --light -- "--runs 0 se rechaza"` writes a task document whose requirement and step carry that sentence verbatim
- `odachi start --light "--runs 0 se rechaza"` fails with a message that names `odachi start --light -- "<the line>"`
- `odachi plan "- [ ] T1 · algo"` is still refused, and the message says a step does not start with a bullet
- a step text that starts with a single dash is accepted, because the hazard is the bullet and not the dash
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0270)

## Not included (first version)
- the verb keeps its shape: `--light` still takes one quoted line, and `--` stays Go's own separator instead of a new flag - back when the flag set itself is the question
- a step that starts with a bullet and a space is never accepted: that is the one that doubles the checkbox - back when the renderer stops writing the bullet
- nothing about the other verbs changes: `plan` and `ask` keep their messages, and only `start --light` learns the form - back when another verb takes a free line

## Decisions taken
- The hazard is the bullet, not the dash: `- [ ] T1` pasted whole is what breaks the file, and `--runs 0` protects nothing.
- The error teaches the form it wants: a human reads the message, not the flag package's vocabulary.

## 0271 · el-brief-acumula

## What must exist
- el brief deja de reemplazarse: cada start agrega la seccion de su feature, y lo que estaba escrito antes queda
- el parser lee todas las secciones, asi que outcomes, done-when, non-goals y decisiones pasan a ser la union
- la lista de non-goals con la que se arma el fence es la union, igual que las reglas que ya se acumulan

## Done when
- after a second `start` with a new requirement, `brief.md` holds the first block and the second, each under its own `## NNNN · slug` header
- `brief.Parse` returns both outcomes and both non-goals, and the gate still calls the brief complete
- the fence the second run writes still carries the first feature's rule with its sentence
- running the same requirement twice does not append a second block
- the first run of a project writes the file as it does today: a `# name` and one block
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0271)

## Not included (first version)
- the shape of a block does not change: it repeats the canonical headers, which is what the parser already reads - back when the block shape itself is the question
- bullets are not merged inside a section: a repeated outcome is ignored by its exact text, never folded into a similar one - back when a human wants two spellings unified
- the past is never rewritten: a block already written is not corrected, reordered or trimmed - back when the vision itself has to be edited

## Decisions taken
- A block repeats the canonical headers instead of inventing a nested grammar: `brief.Parse` already appends every section it finds, and a second grammar would be a parser to keep in step forever.
- A feature is named by its number and slug, the same pair its task document carries, so the brief and the plan are easy to read side by side.

## 0272 · el-prefijo-que-resuelve

## What must exist
- `--since` acepta el árbol que un humano copia: un prefijo del veredicto guardado, y resuelve al árbol completo antes de medir el delta
- the refusal tells the two cases apart: nothing in the store starts with that prefix, or several verdicts do and more characters are needed
- the full forty-character tree keeps working exactly as it does today

## Done when
- `--since <prefix>` of a single stored verdict measures the delta from its full tree, and the run says which tree it completed
- a prefix that matches two verdicts is refused, naming both and asking for more characters
- a prefix that matches none is refused with a message that no stored verdict starts with it, and names `odachi review --all`
- a full tree keeps working without a resolver in the way
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0272)

## Not included (first version)
- no other verb learns the prefix: `--show` and `--attach` keep asking for the exact name or a path - back when they need the same courtesy
- an ambiguous prefix never picks one: it asks for more characters instead of guessing - back when the store keeps aliases
- nothing is suggested or ordered like a search: the correction lane names the candidates it found, it does not rank them - back when finding a tree becomes a question of its own

## Decisions taken
- The prefix is read against the store's own listing, which is what `--all` prints: one place decides what a tree is called, and the correction lane does not grow a second index.
- The message says which tree the correction completed, because the whole point of the lane is that the human does not have to remember a forty-character hash.

## 0273 · la-cara-dice-la-verdad

## What must exist
- atacá todo eso: que el help liste todos los verbos, que el README no afirme lo que el repo desmiente (provenance, surfaces, packages, install.ps1), y los topics y la descripción del repo
- the usage block cannot drift from the dispatcher again: a test reads the verbs the binary answers and finds each one where a person looks
- the README stops measuring what it cannot measure: a count in prose is a claim nobody repeats, and the command that answers it is one line away

## Done when
- every verb the dispatcher handles appears in `odachi --help`, and a test fails naming the one that is missing (observed red with `design` today)
- `review probe`, `review mode` and `review waive` are visible where a person looking for review finds them
- the README no longer claims a package count, a surface count, that the release has no provenance, or that `install.ps1` has no automated test; each place names the command or keeps no number
- the README opens with a short table of contents that links the sections it has
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0273)

## Not included (first version)
- no new verb and no new flag: the change is what the binary says about itself - back when a surface is actually missing
- the prose of the README beyond the claims that are false or rot: no rewrite of the tutorial - back when the story itself has to change
- the repository's metadata (topics and description) is set with `gh repo edit`, outside the gate, because it is not a file in the tree - back when the tree has to carry it

## Decisions taken
- The test reads the dispatcher's own cases instead of a third list: a hand-kept list of verbs is the same drift with one more place to forget.
- The README loses the numbers instead of updating them: "62 packages" is true today and a lie in a month, and the project already says a number in prose is a claim nobody measures.

## 0274 · lo-que-la-compuerta-ve

## What must exist
- un artefacto que no decodifica como UTF-8, o que trae las secuencias de un UTF-8 leído como CP850, se rechaza en la compuerta nombrando el archivo, para que la doble codificación se vea sin modelo y sin review
- the gate compares what the brief says with the requirement its task document carries: two copies of one sentence that no longer match is a record that was mangled, and no heuristic is needed to see it
- a file saved with a BOM is refused too, because its first line stops being the line the parser reads

## Done when
- a `brief.md` whose bytes are not UTF-8 blocks the gate, naming the file and how to save it
- a `brief.md` with a BOM blocks, naming the BOM
- a clean tree stays ready, so the guards do not tax every run
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0274)

## Not included (first version)
- nothing is repaired: the gate reads and refuses, it never writes the good file back - back when a repair command is the question
- nothing is guessed: the gate names the file and the sequence it found, it never decides which of two versions was meant - back when the tool has to choose
- the task documents are never scanned for the markers: they are prose, and one of them may have to name the sequence to explain this defect - back when every artifact may be scanned

## Decisions taken
- The marker list is the rule and the task documents are the exception: the brief and the TOMLs are rendered by the tool, so a sequence there is a double encoding, and prose is the one place that may name it.
- The gate refuses and names; the repair is a human editor or `odachi start`, never a silent rewrite of the record.
- A cross-check against the task documents was tried and dropped: it blocked a brief before its first document and a block whose document was removed, and the record accumulates.

## 0275 · lo-que-una-tirada-no-ve

## What must exist
- a verdict can be paid by N draws of the same judge: `odachi review --runs N` asks each required lens N times and files the union of what they answered as one verdict
- the verdict says how many draws paid for each lens, so "approved" stops meaning "approved once" without saying so
- a lens already paid by one draw can be brought to N by a later run, paying only the draws that are missing: the union grows, it never shrinks
- two draws that name the same defect -same path, blob, lens, line and severity- pay one row, so repetition does not become noise
- a draw that does not answer leaves the draws that did: the verdict's count says what answered, and the run names the draw that failed and the command that pays the rest

## Done when
- `odachi review --runs 3` with `--exec` asks each required lens three times and writes `<tree>.json` whose `draws` says 3 for every lens it asked
- a second `odachi review --runs 3` over the same tree pays only the two missing draws per lens and the file says 3; a run that asks for no new draw is refused, naming the count the lens already has
- two answers naming one defect at one place under one lens pay one row, and the row kept is the first draw's words
- a run whose third draw does not answer stores the two that did, says `2 of 3`, names the draw that failed, and exits blocked with the command that pays the third
- `--runs 1` behaves as today and records one draw per lens; a stored verdict with no `draws` reads as one draw per lens, so every verdict already in a store stays valid
- `--runs 11` is refused naming the ceiling of ten before a store or a reviewer is touched
- `--show` prints the draws beside the lenses, and `## Unreleased` names it, patch (0275)
- `go test ./...` is green and `odachi check --run "go test ./..."` is green

## Not included (first version)
- no project default and no tier table: the count is typed on the run that pays for it, because a default spends money nobody asked to spend - back when a project asks for a floor by tier and the gate can name it
- the gate does not refuse a one-draw verdict and `--require-review` keeps its meaning: the record says what the verdict cost and the human weighs it (0043, 0048) - back when a project asks for `--min-draws` and accepts the refusal
- a draw is the same judge a second time, not a second model: independence is a different instrument, and two lenses answered by the same weights are one opinion in four costumes (0048) - back when heterogeneous draws are designed and measured
- no per-row count of the draws that saw it: a row found by one draw of three stands as the row it is, because silence is not exculpation (0033) - back when a row's instability becomes something the review can measure
- `review probe` and its fixture are untouched: the probe measures the lenses against a key, and this changes what a verdict about a tree costs - back when the probe's clean arm earns its name

## Decisions taken
- The count lives per lens in the verdict, because a lens is the unit that answers, and one draw can fail alone.
- An absent `draws` means one draw: the field arrives as a schema bump (current 4 to 5), and every verdict already written keeps its old meaning instead of being reread as a claim it never made.
- Two draws that find one defect pay one row: `findingKey` is already the identity a defect is filed under, and repetition must not become a second finding.
- A later run brings a lens to N instead of re-answering it: the union can only add findings, so re-drawing can never turn a changes-requested into an approved, and nothing already paid is paid twice.
- A draw that fails does not throw away the draws that answered: the count is written truthfully and the exit is blocked, because the verb did not do what it was asked even though the store kept what it paid for.
- N draws buy variance, not independence: three draws of a judge that always answers the same sentence are one draw paid three times, and the count says how much was paid, never how much was seen.

## 0276 · el-conteo-cuenta-respuestas

## What must exist
- a candidate whose prompt does not fit and is reviewed in parts records one draw per answer, not one per part: `--runs 1` over a split candidate leaves `draws` at 1, and `--runs 3` at 3
- the command a failed or a complete run hands over can be run as printed: it carries the placeholder the flag needs, so pasting it pays what the run says it pays
- the refusal that says a lens already holds enough names one more than the file counts, not one more than the refused run asked for

## Done when
- a split candidate, forced with a small `max_prompt_kb`, records `draws` of 1 for a run of one and 3 for a run of three
- the next line of a failed draw is a command `odachi review` accepts: it names `--exec` with a placeholder and the count, and it keeps the lens the run was told to judge
- a tree whose lens holds 5 draws, asked for 3, is refused with `--runs 6` in the next line
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0276)

## Not included (first version)
- no change to what a split part may cite, or to how the parts of one answer merge their rows: the count is the only thing that is wrong - back when the parts themselves have to change
- the handover never guesses the human's reviewer command and never remembers it: it carries a placeholder, because which model judges is the human's decision at the keyboard - back when odachi stores the command it ran
- no new flag and no new verb: the fix is what the two existing lines say and what one counter counts - back when a surface is actually missing

## Decisions taken
- A draw is one answer to one lens over the whole candidate: the parts of one answer are one round, so the count is per answer and never per call.
- The hint carries `--exec "<your command>"` because the flag refuses without it, and a hint a person cannot run is not a hint.
- The number a refusal names is the one the file holds plus one: the count is the fact, and the run that was refused is not.

## 0278 · la-herramienta-corre

## What must exist
- la herramienta corre antes que el modelo y su fallo es un defecto que no se puede ignorar

## Done when
- una comprobación declarada que sale distinta de cero deja en el veredicto un finding con su nombre, su salida y la severidad que el proyecto le declaró
- una comprobación que sale cero no deja finding, y el prompt dice que pasó
- una comprobación cuyo comando no existe deja una fila que lo dice, en vez de caerse
- las comprobaciones corren en el worktree del candidato y no en el repositorio
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0278)

## Not included (first version)
- no built-in tools and no language detection: the project declares its commands in odd/review.toml, and a project that declares none runs none
- no installation and no download: a missing command is a row that says so
- the gate does not run the checks: it reads the verdict they produced
- no parsing of the output into a file and a line: the row carries the text, and a check row is not placed on a path
- review probe and its fixture are untouched: this changes what a review of a tree measures, not the probe

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0279 · el-piso-corre

## What must exist
- el piso corre de verdad: golangci-lint corre en cada review y la deuda que encuentra se paga

## Done when
- el ruleset queda fijado en .golangci.yml y golangci-lint run ./... sale cero en este arbol
- los 46 hallazgos se arreglan o se borran: nada queda silenciado con //nolint sin la razon escrita
- odd/review.toml declara la comprobacion a CRITICAL, este clon la aprobo, y un review dice lint: passed
- un arbol con un hallazgo nuevo deja la fila check:lint en el veredicto y pide cambios
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0279)

## Not included (first version)
- no new linter beyond the pinned set: no --enable-all, and a linter joins the ruleset as a decision, not as a step
- no silencing: a finding is fixed or deleted, and a //nolint carries the reason and the row it answers
- govulncheck is not in this feature: it is not installed, and installing a tool is a decision of its own
- the review's own code changes only where a linter names it: this feature uses the mechanism, it does not extend it
- the standing blocker of Part 8's second item is not here

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0280 · un-cierre-que

## What must exist
- un cierre que trae un veredicto que pide cambios lo dice en la linea del gate y solo pasa con una dispensa humana escrita

## Done when
- un cierre con un hallazgo bloqueante es NeedsDecision y la linea nombra el hallazgo y la dispensa que lo contesta
- odachi review waive --because registra la huella del hallazgo y quien dispensa, en el task doc
- con esa huella dispensada el cierre pasa, y la linea sigue diciendo que el review pidio cambios y quien lo dispenso
- un hallazgo distinto de un arbol posterior vuelve a frenar: la dispensa no se hereda
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0280)

## Not included (first version)
- no waiver without a reason and no waiver without a who: a dispensa is a named decision, and silence is what the file beside the verdict exists to replace
- the dismissal of a warning is untouched: this is about a row that blocks, not about retiring noise
- the review itself does not change: no new verdict, no new draw, and the reviewer keeps its word
- govulncheck and the other Part 8 items are not here

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0282 · the-probe-s

## What must exist
- the probe's reading separates a suggestion from an invented row: noise counts only what claims a defect, both arms report both numbers, and the 0281 answers re-read under the split are in review-research

## Done when
- a suggestion on either arm is a note, and a warning or above where nothing was planted is noise
- the table and the summary line print noise, notes, clean noise and clean notes across the draws
- the answers 0281 stored are re-read by severity and review-research Part 5c carries the corrected numbers
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0282)

## Not included (first version)
- the fixture stays as 0281 left it: no arm and no planted defect moves
- the review of a tree is untouched: no new verdict, no new draw, no new lens
- no new flag and no new verb: the split is what the four counters say

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0283 · govulncheck-corre-en

## What must exist
- govulncheck corre en cada review como una fila del piso, y la deuda que encuentra se paga: no queda una vulnerabilidad que el codigo llame

## Done when
- el toolchain sube a la version que arregla las 25: govulncheck ./... sale 0
- odd/review.toml declara govulncheck a CRITICAL, este clon la aprobo, y un review de este arbol dice govulncheck: passed
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0283)

## Not included (first version)
- no se instala otra herramienta: govulncheck esta en la maquina y nada mas entra al piso
- el ruleset de golangci-lint no se toca: esta feature agrega una fila
- una vulnerabilidad que el codigo no llama no bloquea: govulncheck la reporta y la fila mide lo alcanzable

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0284 · la-procedencia-de

## What must exist
- la procedencia de un veredicto nombra a cada autor una sola vez

## Done when
- un veredicto que fusiona dos tiradas y una correccion nombra a cada autor una sola vez
- un autor que solo aparece en una de las dos partes sigue en la fusion
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0284)

## Not included (first version)
- el campo sigue siendo un string y el esquema no sube: la forma del registro guardado no cambia
- los veredictos ya guardados no se reescriben: el arreglo se ve en los nuevos

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0286 · la-hora-de

## What must exist
- la hora de un veredicto la escribe el reloj al sellarlo, y lo que declaro el modelo queda al lado como reclamo, no como hecho

## Done when
- un veredicto cuyo JSON dice 00:00Z se sella con la hora del reloj y la declarada queda en declared_at
- un veredicto sin hora declarada no gana el campo, y uno que declara la misma hora tampoco
- odachi review --show dice la hora del sello y, cuando discrepa, la que escribio el revisor
- el esquema sube a 7: un binario viejo dice actualiza
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0286)

## Not included (first version)
- el prompt de los lentes no cambia: la cerca lo protege y el reclamo se lee, no se le pide
- los veredictos ya guardados no se reescriben: conservan la hora que traen
- el orden del store no cambia: --all ya ordena por cuando se escribio

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0287 · una-negativa-nueva

## What must exist
- una negativa nueva que no diga como salir no entra, y el numero de negativas sin salida solo baja

## Done when
- cada negativa de internal/app/check con mensaje conocido o nombra su salida o lleva una anotacion by design de un vocabulario cerrado
- la linea base congela las de hoy: la prueba falla con una nueva y avisa cuando alguna desaparece
- el gate queda fijado: cada razon construye un next no vacio
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- las negativas de start y review quedan para otra rebanada: esta congela check
- no se reescribe ninguna negativa que el humano ya lee: el baseline las congela
- la prueba no juzga si la salida que nombra sirve: ese limite queda escrito

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0288 · el-ratchet-llega

## What must exist
- el ratchet llega a start: sus negativas sin salida quedan congeladas y el mecanismo vive en un solo lugar

## Done when
- el walker y las dos direcciones viven en internal/refusal, con sus propias pruebas
- check lo consume y su baseline no cambia: la prueba sigue midiendo lo mismo
- start congela sus dos frases sin salida y sus tres llamadas ilegibles
- una negativa nueva en start sin salida falla la suite
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- review queda para su rebanada: esta llega a start
- no se reescribe ninguna negativa: el baseline las congela

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0289 · el-ratchet-llega

## What must exist
- el ratchet llega a review: sus negativas sin salida quedan congeladas y el mecanismo sigue viviendo en un solo lugar

## Done when
- internal/refusal es el unico lugar del walker y de las dos direcciones: review lo consume sin copiar la logica
- review congela sus negativas sin salida y sus llamadas ilegibles en su propio refusals.baseline
- una negativa nueva en review sin salida falla la suite
- check y start conservan su baseline byte por byte: la prueba sigue midiendo lo mismo
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- review conserva su conducta: no hay veredicto, ni draw, ni lente nuevos - back when la conducta del review es la pregunta
- el mecanismo tiene una sola casa: el walker y las dos direcciones viven en internal/refusal - back when un paquete necesita una variante propia

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0290 · check-mide-si

## What must exist
- check mide si el test puede fallar, no solo si el comando paso: si el suite sigue verde al deshacer el cambio, el arbol no cierra

## Done when
- un feature que cierra con tests que no fallan al deshacer el cambio no cierra: check lo nombra con el comando, la salida y el next
- la fila corre sobre el arbol que cierra y su evidencia queda escrita como una prueba: arbol, comando y salida
- un test que si falla al deshacer el cambio deja el arbol cerrar
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no entra mutacion sobre todo el modulo ni dependencia nueva: solo el comportamiento del cambio y lo que la toolchain del proyecto ya corre
- no entra numero de cobertura ni umbral: la cobertura no es una conducta
- no cambian los lentes ni sus modelos: los lentes heterogeneos son su propia decision (0048)
- no cambia el formato de la prueba y proof/** no sale de la cerca: # covers sigue siendo un claim
- no entra arreglar plan --done cuando registra el arbol anterior: queda nombrado, no arreglado

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0291 · la-hora-de

## What must exist
- la hora de una refutacion tambien la escribe el reloj al sellarla, y lo que declara el refutador queda al lado como reclamo, no como hecho

## Done when
- una refutacion que declara su hora se sella con la hora del reloj y lo declarado queda en declared_at
- una refutacion sin hora declarada no gana el campo, y una que declara la misma hora tampoco
- review --show dice la hora del sello y, cuando discrepa, la que escribio el refutador
- el esquema sube a 8 y un binario anterior a la refutacion nueva dice actualiza, no que el archivo esta roto
- las refutaciones ya guardadas no se reescriben: conservan la hora que traen
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0291)

## Not included (first version)
- no se reescriben las refutaciones ya guardadas: conservan la hora que traen
- nada del veredicto cambia: su hora, su reclamo y su sello quedan como 0286 los dejo
- no cambian los lentes, ni el prompt del refutador, ni el numero de testigos: la pregunta es de quien es la hora
- no entra un flag nuevo: la refutacion se sella como hasta ahora

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0292 · el-ratchet-mira

## What must exist
- el ratchet mira la negativa que el humano lee, no el constructor que la arma: la de review que hoy no dice que correr pasa a decirlo, y el mecanismo la vigila

## Done when
- una negativa que un helper arma sin llamar a blocked entra al ratchet: o esta en el baseline o el suite falla
- el walker lee los constructores que el paquete declara, y un paquete que declara uno conserva su conteo: check y start no se mueven
- la frase de refused de review dice que correr, como ya lo dice la de check
- el baseline sigue bajando solo: una frase pagada se borra y una nueva se agrega a proposito
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0292)

## Not included (first version)
- no se reescribe ninguna frase que el humano ya lee sin que un test la fije: el baseline congela lo que queda
- no entran los otros paquetes: esta llega a review y al mecanismo, y check y start conservan su conteo
- no se retira ni se afloja ninguna regla de la cerca
- no entra un flag nuevo: el walker recibe lo que el paquete declara

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0293 · el-gate-declara

## What must exist
- el gate declara sus razones una vez y la prueba las recorre todas: una razon nueva no entra sin un estado que la produzca ni un next que la resuelva

## Done when
- la prueba de continuacion recorre las filas de la unica tabla, y ninguna razon queda fuera del bucle
- una razon nueva en el fuente del gate sin fila en la tabla hace fallar el suite
- cada razon bloqueada tiene un next que empieza con odachi, y ready no tiene ninguno
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0293)

## Not included (first version)
- no se toca la cerca: hoy ninguna regla protege internal/domain/gate, y esta feature no agrega una
- no se reescriben los mensajes ni los next que el humano ya lee: la tabla los fija tal cual
- no entra un verbo ni un flag nuevos: la pregunta es como se prueba el gate, no que hace
- no se agrega una razon nueva al gate: las once quedan como estan

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0295 · lo-que-un

## What must exist
- lo que un agente lee en cada sesion queda fijado por bytes: crecer cuesta un commit deliberado, y acortarlo baja el pin

## Done when
- el bloque que init inyecta, los cuatro lentes y SKILLS.md tienen su tamano en un baseline, y el suite falla cuando alguno crece
- un texto que se acorta hace fallar la prueba hasta que el pin baja, asi el numero no miente hacia arriba
- el baseline vive en un solo archivo y la comparacion en un solo lugar, no una copia por paquete
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se cambia el texto de ninguna de las tres superficies: esta feature mide, no edita
- no entra un techo que permita crecer: el pin es exacto, y subirlo es un commit con motivo
- no se mide el prompt entero del review con su diff: eso ya tiene max_prompt_kb, y el diff no es fijo
- no entra release ni changelog: nada observable cambia para quien usa el binario

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0296 · una-correccion-no

## What must exist
- una correccion no se repite sin una razon: el veredicto recuerda a cual corrige, y la tercera vuelta se niega salvo que el humano diga por que

## Done when
- un veredicto de correccion guarda el arbol del veredicto que corrige, y el esquema sube a 9
- una tercera correccion en la misma cadena se niega con un mensaje que nombra la salida: --because con el motivo
- con --because la tercera correccion se guarda y el motivo queda en la linea que el humano lee
- una cadena de dos correcciones y el veredicto original siguen funcionando sin motivo
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0296)

## Not included (first version)
- no se comparan hallazgos entre veredictos: el tope es la profundidad de la cadena, y ese limite queda escrito
- no se reescriben los veredictos ya guardados: conservan lo que traen
- no cambia el costo de una revision ni el numero de tiradas
- no se niega una correccion que el humano pide con motivo: la dispensa es la salida, no el silencio

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0297 · un-guard-se

## What must exist
- un guard se prueba rompiendolo: la corrida nombra el archivo y la cadena, el suite tiene que fallar diciendo esa cadena, y el archivo se restaura

## Done when
- check --run acepta el archivo y la cadena, corre el suite en una copia sin la cadena, y exige que la salida contenga la cadena esperada
- si la copia queda verde, check bloquea y dice que el guard no noto nada
- si falla sin nombrar la cadena, check bloquea y muestra la salida: un rojo por otra razon no es evidencia
- si la cadena no esta en el archivo, se niega antes de correr: una mutacion que no muta no prueba nada
- la evidencia queda escrita en proof con el arbol, el archivo, la cadena, la esperada y la salida
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0297)

## Not included (first version)
- no se mutan varias cadenas en una corrida: una por corrida, y la que no aparece se niega
- no se toca la fila de deshacer: sin mutacion, check corre como hoy
- no corre en CI ni en la gate: la mutacion es local, y el piso de la gate sigue siendo la fila de deshacer
- no se borra una linea entera por numero: la cadena es lo que se quita, y el archivo tiene que seguir siendo Go valido

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0298 · una-medicion-es

## What must exist
- una medicion es un documento con forma escrita antes de correr (criterio de paso, tabla de veredictos, comandos exactos, corridas excluidas y lo que el dato no muestra) y el traspaso cita la linea que el tool cuenta en vez de afirmar un numero

## Done when
- odachi skills lista measure y el skill nombra las cinco secciones con lo que cada una prueba y su limite
- SKILLS.md nombra measure con su trigger, y la prueba de embed encuentra las cinco secciones en el texto
- odachi summary imprime la misma linea de totales que hoy, y una sola funcion la rinde para los dos lectores
- odachi doctor compara la linea de totales que docs/next-session.md cita contra la que cuenta, y nombra las dos cuando difieren
- si el archivo no cita una linea de totales, doctor avisa en vez de pasar
- docs/next-session.md cita la linea del tool y doctor queda en 15 checks sin problemas
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0298)

## Not included (first version)
- no se reescribe ninguna medicion ya publicada: docs/skill-evaluation.md y docs/review-research.md quedan como estan
- no se corre ninguna medicion en esta feature: se escribe la forma, no un dato nuevo
- no entra un verbo ni un flag nuevos: check 14 lee el archivo que ya existe
- no cambia lo que summary imprime: la misma linea, un lector mas

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: como se escribe una medicion que no miente.

## 0299 · una-regla-de

## What must exist
- una regla de la cerca protege archivos: lo que no nombra archivos se queda en el brief, y start deja de escribir plantillas comentadas y de avisar una vez por cada una

## Done when
- start reescribe odd/fence.toml con las reglas activas y nada mas
- start imprime una linea con el numero de reglas y dice que los non-goals sin rutas viven en el brief, en vez de una linea por non-goal
- un non-goal nuevo con rutas se escribe como regla, y uno sin rutas no agrega nada al archivo ni repite su texto
- el ejemplo de una cerca vacia se queda: un proyecto sin non-goals sigue aprendiendo la forma
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0299)

## Not included (first version)
- no se borra ninguna regla activa: las seis quedan y solo se van los comentarios
- no se toca el brief: los non-goals ya viven ahi y no se mueven
- no entra un verbo de limpieza ni un flag nuevo: la cerca se poda en el proximo start
- no cambia el toml que check lee: el parser no aprende nada nuevo

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0300 · una-fila-de

## What must exist
- una fila de deshacer que no compila deja de ser un no juzgado: si el error de compilacion nombra un simbolo que el cambio agrego, la copia noto el revert y eso es evidencia

## Done when
- undone extrae los nombres declarados en las lineas agregadas del diff -func, metodo, type, const, var- con sus tests
- un fallo de compilacion que nombra uno de esos nombres es noticed, con una nota que dice cual
- un fallo de compilacion que no nombra ninguno sigue unknown, con la nota de hoy
- la fila pasa el diff y escribe veredicto y nota en el archivo undo de la feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0300)

## Not included (first version)
- no se revierte ningun test: la copia conserva los tests como testigo
- no entra un flag nuevo: el diff ya trae los nombres
- no se juzga otro lenguaje: el paquete ya es Go
- no cambia lo que bloquea: solo el verde sigue bloqueando

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0301 · el-riesgo-declarado

## What must exist
- el riesgo declarado en los commits agrega su lente a lo que la puerta exige, y un veredicto sin esa lente no cierra

## Done when
- review mapea cada riesgo de la tabla de commits a su lente, con su test
- un cambio cuyos commits declaran security y un veredicto que no contesta risk bloquea nombrando odachi review --lens risk
- el mismo cambio con la lente contestada cierra
- un riesgo none o sin linea no agrega nada, y la lente que el piso ya pide no se duplica
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0301)

## Not included (first version)
- no entra un riesgo nuevo ni cambia la tabla de commits
- no se reescribe la linea Risk de los commits ya escritos
- no entra un flag: la lente se pide con lo que ya existe
- el piso por rutas no se afloja: el riesgo suma, nunca resta

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0302 · el-payload-de

## What must exist
- el payload de odachi lleva la fundacion de Tauri v2 como skill propio: la puerta de proyecto de escritorio, con su profundidad en references y assets y su link a bootstrap en vez de a la otra skill

## Done when
- odachi skills lista tauri-foundation y skills --check pasa
- el cuerpo son 60 lineas o menos y nombra sus cuatro piezas: layout del workspace, recetas de guard, el puente Rust y TS, y la verificacion de UI
- el link relativo apunta a bootstrap, no a la otra skill de tu home
- SKILLS.md regenerado y el pin de bytes subido con el numero que mide el test
- docs/impact-map.md nombra la carpeta del payload
- una prueba fija el trigger y las reglas que hacen util al skill
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0302)

## Not included (first version)
- no se traduce el texto: queda en ingles como el resto del payload
- no se toca la copia de la skill en el home
- no entra otro framework ni una version anterior de Tauri
- no cambia nada de lo que bootstrap ya dice

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0304 · la-fundacion-de

## What must exist
- la fundacion de un proyecto entra al catalogo por la puerta que ya existe: su triage, sus decisiones de nacimiento, sus guards, su doctrina de UI y sus lecciones viven como references de bootstrap, y las reglas que drive, tests y commits ya tienen se apuntan a su dueno

## Done when
- skills/bootstrap/references lleva los cinco archivos y el cuerpo de bootstrap los rutea desde su tabla de decision
- bootstrap sigue pasando skills --check con su trigger intacto
- el nombre ai-project-foundation no aparece en el payload
- las seis reglas duplicadas no se repiten: bootstrap las delega nombrando a su dueno
- una prueba fija que bootstrap rutea sus cinco referencias
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0304)

## Not included (first version)
- no entra una skill nueva: bootstrap es la unica puerta
- no se reescribe el material: se adapta y se queda en ingles
- no se toca la copia retirada en el home
- no cambia lo que drive, tests y commits dicen

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0307 · portar-ai-project

## What must exist
- portar ai project foundation completo a odachi, con una skill nueva arch-project para cualquier stack

## Done when
- odachi skills --check pasa y el indice lista arch-project con su trigger
- las cuatro piezas que hoy no tienen dueno entran: el layout hexagonal, la plantilla de ADR, la matriz de comandos por stack y la guia de Go + HTMX
- bootstrap queda como la primera puerta y arch-project como la segunda, y ninguna repite el material de la otra
- una prueba fija el trigger de arch-project y su tabla de decision, y la prueba que fija bootstrap sigue verde
- docs/impact-map.md y SKILLS.md nombran la carpeta nueva, y el pin de bytes sube con el numero que mide el test
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0307)

## Not included (first version)
- no se edita la copia retirada en ~/.agents/skills-retired
- no entra una skill por stack ademas de arch-tauri: ni arch-go ni arch-next
- no se traduce el texto: queda en ingles como el resto del payload
- no entra un verbo ni un flag nuevo: el cambio es del payload

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0308 · el-port-de

## What must exist
- el port de Tauri queda completo: los nueve pasos del scaffold, las tres condiciones de no cargar, y arch-tauri mirando a arch-project

## Done when
- odachi skills --check pasa y el cuerpo de arch-tauri sigue con 60 lineas o menos
- los nueve pasos viven en una reference ruteada desde ## Decision gates y listada en ## References
- las tres condiciones de no cargar estan en el cuerpo, y la que habla de un proyecto sin Rust nombra arch-project
- tauri-bridge.md manda el layout y los ADRs a arch-project, no a bootstrap
- una prueba fija el ruteo de la reference nueva y el nivel de la puerta
- docs/impact-map.md cuenta la reference nueva y el changelog la nombra
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0308)

## Not included (first version)
- no se edita la copia retirada en ~/.agents/skills-retired
- no se reescriben el layout ni las recetas de guard: ya estan portados
- no se renombra la skill, ni entra un flag o un verbo nuevo
- no se toca la copia del home

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0309 · el-port-de

## What must exist
- el port de gentle-shell cierra sus huecos de texto: el aviso que perdio tui-design y los dos references de UI que ui-craft no tiene

## Done when
- odachi skills --check pasa y tui-design lleva el aviso de atribucion
- ui-craft lleva adaptive-interfaces y composition-and-feedback, ruteados desde ## Decision gates y listados en ## References
- el cuerpo de ui-craft sigue con 60 lineas o menos y su tabla tiene una fila por reference
- una prueba fija el ruteo de los dos references nuevos y la presencia del aviso
- docs/impact-map.md cuenta los references nuevos y el changelog lo nombra
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0309)

## Not included (first version)
- no se edita nada en la carpeta de gentle-shell
- no entra la politica de PR de branch-pr: es una pregunta abierta, no trabajo de este feature
- no se portan issue-creation ni rdd-defect-workflow
- no se toca la copia del home

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0310 · ui-craft-gana

## What must exist
- ui-craft gana el paso que le falta: direccion de arte, superficies de IA, motion con identidad y profundidad con funcion, para que el agente disene cosas de 2026 y no de 2020

## Done when
- ui-craft lleva cuatro references nuevas, cada una con su fila en ## Decision gates y su bullet en ## References
- el cuerpo dice que una pantalla tiene una direccion elegida y nombrada, y sigue con 60 lineas o menos
- ai-native cubre streaming, transparencia de la herramienta, aprobacion antes de lo irreversible, undo y las tres formas de generative UI
- art-direction exige tres direcciones que difieran en estrategia, cada una con su compromiso declarado
- motion-identity trata la interaccion firma y que puede cargar; depth-and-material da la version correcta del vidrio y su costo
- the-numbers gana gama amplia y escala fluida
- una prueba fija el ruteo de las cuatro y su contenido
- docs/impact-map.md y el changelog nombran los cuatro
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0310)

## Not included (first version)
- no entra una direccion visual propia del catalogo: la casa no tiene estilo, ensena a elegir
- no se tocan las references existentes salvo the-numbers
- no se edita nada en gentle-shell ni en el home
- no entran fuentes ni dependencias nuevas

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0311 · nace-db-craft

## What must exist
- nace db-craft: el oficio de trabajar con una base de datos, con migraciones sin downtime, transacciones, indices, consultas, acceso y operacion, y el catalogo de errores que cuestan incidentes

## Done when
- db-craft existe con cuerpo de 60 lineas o menos, cada reference con su fila en ## Decision gates y su bullet
- las siete paginas cubren esquema, migraciones, transacciones, indices, consultas, acceso y operacion
- the-failures.md es el catalogo de errores con su sintoma y su arreglo, y cada fila apunta a la pagina duena
- data deja de ser duena de las migraciones y las manda a db-craft, sin perder lo que ya dice
- Postgres primera persona, con la nota de que cambia en MySQL y SQLite
- una prueba fija el ruteo de cada reference y las cadenas que no deben faltar
- docs/impact-map.md y el changelog lo nombran, y SKILLS.md se regenera
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0311)

## Not included (first version)
- no se escriben scripts de migracion ni se agregan dependencias
- no se toca la copia del home
- no se edita nada del repo de gentle-shell
- no entra un segundo motor: MySQL y SQLite solo como nota de portabilidad

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0312 · toda-regla-del

## What must exist
- toda regla del catálogo que se puede hacer cumplir nombra su enforcer, y doctor cuenta como deuda la que no lo tiene; cada fila de check nombra el comando que arregla su rojo

## Done when
- odd/rules.toml empareja cada regla con su enforcer, y un archivo ausente no es deuda
- odachi doctor imprime el conteo y nombra cada regla sin enforcer con su skill
- cada fila de check de review.toml nombra el comando que arregla su rojo, y una fila sin remedio no valida
- el backfill cubre las reglas del catálogo que ya tienen enforcement, y las que no quedan en none con su razón
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se toca la cerca: esta feature no cambia odd/fence.toml
- no se cambia el schema del veredicto ni el contrato de review

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una regla que nadie hace cumplir se puede ver como un número, no como una advertencia.

## 0314 · un-requisito-que

## What must exist
- un requisito que no es la cita del humano no pasa la puerta: el check compara el R contra el bloque del brief que escribió start, y un requisito reescrito por el agente bloquea nombrando las dos líneas

## Done when
- el check compara cada R del task doc contra el bullet de What must exist del bloque del brief de esa feature, y los dos son la misma frase
- un requisito reescrito por el agente bloquea nombrando la línea del brief y la del task doc
- una feature light o un task doc sin bloque de brief no se juzga, y la línea dice por qué
- odd/rules.toml nombra la regla con gate: y doctor resuelve esa clase contra las razones que la puerta declara
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se toca la cerca: esta feature no cambia odd/fence.toml
- no se cambia el schema del veredicto ni el contrato de review
- no se editan docs/review-research.md ni docs/skill-evaluation.md: sus mediciones quedan como estan

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una regla de honestidad se puede volver una comparacion de bytes.

## 0315 · quien-escribe-no

## What must exist
- quién escribe no se verifica a sí mismo: un riesgo que pide verifier deja un registro de una verificación independiente, y la puerta no cierra sin él

## Done when
- un riesgo declarado en un commit pide su verificador, y la puerta bloquea nombrando el árbol y el riesgo cuando no hay registro
- el registro guarda el árbol que verificó, quién lo escribió y la hora en que lo selló, como el veredicto
- un registro de otro árbol no cubre este, y un registro que no dice quién lo escribió no cuenta
- el comando que produce el registro corre una verificación independiente con el agente verificador del perfil y deja la respuesta tal cual la dio
- doctor cuenta la fila del catálogo que deja de decir none
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se toca la cerca: esta feature no cambia odd/fence.toml
- no se cambia el schema del veredicto ni el contrato de review: el registro del verificador es un archivo aparte con su propia versión
- no se editan docs/review-research.md ni docs/skill-evaluation.md
- no se cambia la tabla de riesgos de commits: ya nombra el verificador de cada riesgo

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una regla que nadie hace cumplir se puede volver una comparación de registros, igual que el requisito de 0314.

## 0316 · cuando-los-cuatro

## What must exist
- cuando los cuatro lentes son el mismo modelo, doctor lo dice: el quórum es una opinión en cuatro disfraces, y la línea nombra cuántos modelos distintos juzgan

## Done when
- cuando los cuatro lentes nombran el mismo modelo, doctor lo reporta como aviso nombrando cuántos modelos distintos juzgan y cuál comparten
- cuando los lentes nombran dos modelos distintos, el aviso no aparece
- la línea no cambia el código de salida de doctor
- la línea nombra el arreglo: un modelo por lente en odd/review.toml
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se toca la cerca: esta feature no cambia odd/fence.toml
- no se cambia el review ni el veredicto: la feature solo lee la tabla de lentes
- no se asigna un segundo modelo ni se cambia odd/review.toml: la línea avisa y la decisión es del humano
- no se agrega una llamada de review ni se paga otra medición

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un número de quórum se puede leer de la configuración sin comprar nada.

## 0318 · la-puerta-pregunta

## What must exist
- la puerta pregunta por el registro del verificador contra el diff completo de la feature y no contra el candidato que el cierre trae: un cierre que solo mueve documentos también lo nombra

## Done when
- un cierre que solo mueve documentos, de una feature con un riesgo declarado, nombra el registro del verificador
- una feature sin riesgo declarado, o con un diff pasivo, no pide registro
- la línea sigue siendo un aviso por defecto y un bloqueo con --require-review
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se toca la cerca: esta feature no cambia odd/fence.toml
- no se cambia el verbo ni la forma del registro: la feature solo corrige qué pregunta la puerta
- no se editan docs/review-research.md ni docs/skill-evaluation.md

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que una pregunta a la evidencia se puede leer del diff de la feature y no solo del candidato.

## 0319 · un-veredicto-que

## What must exist
- un veredicto que pide cambios frena el cierre aunque sus filas no bloqueen, y la dispensa escrita por fila es la salida

## Done when
- un veredicto changes_requested para el arbol frena el cierre aunque ninguna fila bloquee
- el cierre nombra el veredicto y la fila que lo sostiene
- la dispensa por fila deja pasar el cierre con la razon escrita
- un veredicto aprobado no frena nada
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no se toca la cerca: esta feature no cambia odd/fence.toml
- no se cambia la forma del veredicto ni su esquema
- no se cambia el modo del review ni el flag --require-review
- no se editan docs/review-research.md ni docs/skill-evaluation.md

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un artefacto que dice una cosa no puede convivir con una puerta que dice otra.

## 0320 · el-revisor-juzga

## What must exist
- el revisor juzga un arbol congelado al que puede leer con herramientas acotadas, sin bash ni worktree vivo, sin crecer el prompt, y la mejora se mide con defectos sembrados, un canario de acceso y el prompt grabado

## Done when
- odachi-reviewer puede leer, glob y grep sobre el snapshot congelado y el veredicto nombra ese arbol
- bash, edit y las herramientas de web siguen denegadas al revisor
- max_prompt_kb sigue en 120 y el prompt de un candidato full no crece
- la sonda registra defectos sembrados, brazo limpio, canario de acceso y el prompt materializado

## Not included (first version)
- no se da bash al revisor ni se le deja leer el worktree vivo o la historia
- no se sube max_prompt_kb
- no cambia el esquema del veredicto ni el contrato de review
- no se reescribe docs/review-research.md ni docs/skill-evaluation.md

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: como se mide que un revisor con contexto es mejor.

## 0321 · un-revisor-que

## What must exist
- un revisor que sigue transmitiendo no se mata por el reloj total: la espera mide el silencio, con un plazo para la primera salida y otro para cada pausa, mientras la prueba sigue usando solo su plazo total

## Done when
- un comando mudo se detiene en el plazo de primera salida y devuelve timedOut antes del plazo total
- un comando que escribe con pausas cortas termina sin timedOut aunque supere el plazo de primera salida
- un comando que calla despues de escribir se detiene en el plazo de inactividad
- check --run sigue midiendo solo el plazo total y no corta una prueba silenciosa
- go test ./... is green and odachi check --run go test ./... is green

## Not included (first version)
- no se cambia la señal de timeout que ven review y verify: sigue siendo timedOut booleano
- no se pone reloj de silencio a la prueba: la compuerta no debe matar un go test silencioso
- no cambia el contrato de review ni el esquema del veredicto

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: por que un reloj de silencio mide mejor la vida de un modelo que un reloj total.

## 0322 · una-reescritura-del

## What must exist
- una reescritura del mismo tamaño no puede borrar una regla de los lentes sin que la puerta lo nombre: cada linea normativa queda medida y cualquier cambio pide una edicion deliberada de la baseline

## Done when
- la baseline nombra cada linea normativa de los cuatro lentes
- borrar una regla y poner otra del mismo largo hace fallar la prueba nombrando la linea perdida
- agregar una linea normativa sin escribirla en la baseline hace fallar la prueba nombrando la linea nueva
- la baseline cambiada con su razon deja la suite verde
- go test ./... is green and odachi check --run go test ./... is green

## Not included (first version)
- no se cambia el contenido de ningun lente: la feature solo mide lo que ya esta escrito
- no se toca el pin de bytes de 0295: este barrido lo complementa, no lo reemplaza
- no se mide SKILLS.md ni el bloque: el registro no es una regla de review

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: por que un conteo de bytes no puede decir que una regla sigue escrita.

## 0323 · la-sonda-sostiene

## What must exist
- la sonda sostiene los dos brazos del contexto del revisor y la comparacion esta medida: cada mano recibe su snapshot congelado y el revisor corre fuera de las dos, el fixture gana una base con un defecto que solo se ve leyendo un llamador, y el numero de antes y despues queda escrito con su seccion de limites

## Done when
- una corrida con --exec nombra el directorio congelado en cada prompt, y el canario responde attached and scoped
- el fixture tiene un defecto que no aparece en el diff: el brazo que lee el snapshot lo cuenta como encontrado y el brazo ciego lo cuenta como missed
- el revisor corre en un directorio que no contiene la otra mano, asi que un listado del cwd no alcanza seeded/
- una pagina nueva lleva el numero de los dos brazos con sus draws, el modelo y una seccion de lo que no muestra
- go test ./... is green and odachi check --run go test ./... is green

## Not included (first version)
- no se cambia el contenido de los cuatro lentes: la medicion no edita el examen que juzga
- la sonda no corre en CI y no se agrega un segundo modelo: el numero dice un modelo y un draw por brazo
- no se reescribe docs/review-research.md: el numero va en una pagina nueva
- el fixture no gana defectos dentro del diff: lo que se agrega es la base y el defecto que solo se ve fuera de ella

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: por que el acceso al arbol sube la precision y baja el recall, y que parte del numero es del draw.

## 0324 · el-revisor-esta

## What must exist
- el revisor esta acotado por el cliente y no por el prompt: la corrida recibe una configuracion que niega cualquier ruta fuera del candidato, el snapshot vive en un directorio que odachi posee, y una marca afuera no se puede leer aunque el prompt lo pida, en la sonda y en el review real

## Done when
- un revisor que intenta leer una ruta fuera del candidato recibe Permission denied: external_directory, y el mismo revisor lee el candidato sin problema
- glob y grep dentro del candidato no encuentran una marca escrita afuera
- el snapshot que review --exec le entrega al revisor tiene un padre que odachi creo, y ahi vive la configuracion que lo acota
- la sonda corre sus dos brazos bajo la misma configuracion, y el canario lo demuestra pidiendo una lectura de afuera que se rechaza
- go test ./... is green and odachi check --run go test ./... is green

## Not included (first version)
- el cliente claude no se acota en esta version: la configuracion que enforza es la de opencode
- no se le quita ninguna herramienta al revisor: read, glob y grep quedan, acotados por la ubicacion
- no se toca el fixture de la sonda ni sus defectos plantados
- no se cambia el contenido de los cuatro lentes

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una garantia escrita en el prompt no es una frontera, y donde vive la frontera real de un agente.

## 0325 · el-veredicto-juzga

## What must exist
- el veredicto juzga el candidato y solo el candidato, y dice quien lo juzgo: un candidato que trae su propia configuracion de cliente se rechaza en vez de revisarse, --exec y --attach leen las mismas rutas del mismo candidato, y el modelo que queda escrito es el que respondio

## Done when
- un candidato que trae su propio opencode.json se niega a revisarse con un mensaje que nombra el archivo, y el mismo candidato sin ese archivo se revisa
- el mismo candidato declarado por --exec y por --attach produce el mismo conjunto de rutas cambiadas, con un caso que hoy discrepa
- un veredicto guardado nombra el modelo que respondio aunque la corrida se haya adjuntado con --attach
- go test ./... is green and odachi check --run go test ./... is green

## Not included (first version)
- no se toca el contenido de los cuatro lentes: esta feature arregla el veredicto, no lo reescribe
- no se agrega un segundo cliente al confinamiento: la configuracion que enforza sigue siendo la de opencode
- no se paga la deuda del fixture ni se separan los dos defectos de resiliencia: eso es otro lote
- no se cambia la sonda ni su fixture: la frontera se prueba en el review real

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: por que la precedencia de una configuracion es parte de la regla, y por que dos lecturas del mismo candidato no pueden discrepar.

## 0326 · el-brazo-limpio

## What must exist
- el brazo limpio del fixture paga las dos mejoras que el brazo ciego reclamo: la rama del 4xx no reintentable tiene su prueba, y el backoff espera cancelable y no duerme despues del ultimo intento

## Done when
- un test del fixture prueba que un 404 devuelve el error sin reintentar, y el fixture compila y pasa sus pruebas en un modulo aparte
- el backoff no duerme despues del ultimo intento y una cancelacion durante la espera corta el fetch antes de agotar los intentos, con su test
- la pagina de la medicion dice que el examen se movio despues del numero y nombra las dos mejoras pagadas
- go test ./... is green and odachi check --run go test ./... is green

## Not included (first version)
- no se mide de nuevo: el numero publicado queda como esta, y la pagina dice que el examen se movio despues
- no se toca el brazo seeded ni la base: solo el brazo limpio
- no se toca el manifiesto ni la llave de defectos
- no se cambia la sonda ni el review: esta feature mejora el examen, no el instrumento

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: por que un fixture que nadie compila puede hacer que el brazo limpio deje de ser limpio.

## 0329 · skills-evals

## What must exist
- un examen de skill se corre con un comando y deja su puntaje guardado: dos manos con el mismo prompt -una con la skill y otra sin ella-, el puntaje por comportamiento leido del transcript, y el registro en el store del clone

## Done when
- `odachi skills eval tests --exec "<command>" --runs 3` corre las dos manos, imprime una fila por corrida con los comportamientos que el transcript decide, y guarda el registro en `.git/odachi/evals/`
- la mano sin skill no carga ninguna: el verbo pide permiso explicito, mueve la copia del home y la restaura siempre, y el canario lo responde
- un puntaje nombra el evento que lo decidio: el test escrito antes del codigo, y `go test` corrido entre los dos
- el mismo examen sobre los mismos bytes otra vez se niega o reusa el registro: lo pagado no se paga dos veces
- `go test ./...` is green and `odachi check --run "go test ./..."` is green

## Not included (first version)
- no corre en CI ni en la gate: N veces una llamada a un modelo multiplica el costo - back when a cheap reviewer makes a probe per change affordable
- no juzga los dos comportamientos que piden juicio -el nombre del test y el arreglo en la causa-: el humano lee el transcript guardado - back when a cheap, calibrated judge exists
- no reescribe docs/skill-evaluation.md: la cerca lo congela y esa pagina queda como el acta de las nueve sondas - back when the human unfreezes it
- no mide las otras 24 skills: una skill y un examen prueban la forma - back when a second skill's exam fits the same form, the second caller
- no toca la sonda de lentes ni su fixture: es otro instrumento con otra pregunta - back when the two instruments share a record and a refusal
- no mide el bloque de AGENTS.md ni la descripcion de una skill: el corpus de las nueve sondas no les dio soporte - back when a corpus names a behaviour they change

## Decisions taken
- el examen viaja con odachi, embebido como el fixture de la sonda, porque las skills son el producto y la copia de un proyecto es la copia de odachi
- el verbo no llama a un modelo por si mismo: `--exec` lo pone el humano, como en la sonda; sin `--exec` imprime los prompts y corre a nadie
- el registro vive en `.git/odachi/evals/`, y `odachi clean` aprende la clase en esta misma feature: lo que nadie retiene crece sin limite
- la mano sin skill se aisla pidiendo permiso y moviendo la copia del home, con diario y restauracion siempre: el cliente no tiene interruptor para dejar de leerlo, y un stub dejaria el nombre en juego
- una corrida se niega cuando ya hay un registro para el mismo examen y los mismos bytes: lo pagado no se paga dos veces

## 0331 · un-cierre-que

## What must exist
- un cierre que le debe un verifier mide su candidato antes de gastarlo: si el diff contra la base de la feature pasa de 400 lineas autoradas, el gate bloquea y nombra la rebanada

## Done when
- un cierre con un riesgo que pide verifier y 401 lineas autoradas bloquea nombrando el numero y la rebanada
- el mismo cierre con 399 lineas, o con un riesgo que no pide verifier, pasa como hoy
- la cuenta excluye los archivos generados y el proof, y su definicion queda escrita para el humano
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- el gate no parte el candidato solo: nombra la rebanada y el humano la hace
- no cambia lo que el verifier ve ni su plazo: evita la corrida que no puede terminar, no la arregla
- no entra cobertura ni mutacion: la cuenta es de lineas del diff

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que medir el tamano de un candidato es distinto de medir si el candidato es bueno.

## 0333 · una-skill-para

## What must exist
- una skill para trabajar como un profesional senior en todo lo que tenga que ver con contenedores, docker, podman, devops, etc, buenas practicas y errores que no se deben cometer

## Done when
- odachi skills --check pasa y el indice lista container-craft con su trigger
- el cuerpo tiene 60 lineas o menos y cada regla se puede violar de forma observable en el diff
- las siete references estan ruteadas desde ## Decision gates y listadas en ## References, y toda regla sobre un sistema externo lleva version y fecha
- the-failures.md es un catalogo: el error, el sintoma, el arreglo y que lo habria atrapado antes
- una prueba fija el trigger y el ruteo de cada reference
- SKILLS.md se regenera, el pin de bytes sube con el numero que mide el test, y docs/impact-map.md lo nombra
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no entra un verbo ni un flag nuevo: el cambio es del payload
- no se porta Kubernetes mas alla de lo que explica un error del contenedor
- no entra una skill por herramienta: una sola puerta con la diferencia adentro
- no se toca la copia del home

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una regla sobre un sistema externo sin version y fecha ya es falsa.

## 0335 · el-catalogo-deja

## What must exist
- el catalogo deja de afirmar lo que no puede probar: el traspaso dice lo que la medicion mostro, el guard de citas mide cada pagina, la cita del socket tiene un solo dueno, y the-failures.md no cierra con una promesa que sus filas desmienten

## Done when
- una pagina que pierde una linea Source falla el suite nombrando la pagina y la linea, y el baseline solo baja con una edicion deliberada
- la cita del socket aparece una sola vez, atribuida al documento que la dice, con su fecha, y la otra pagina apunta a ella
- the-failures.md no afirma mas de lo que sus filas sostienen
- docs/next-session.md dice que el movimiento ya se detecta y que una reescritura paga, con el numero medido
- go test ./... is green and odachi check --run "go test ./..." is green and odachi skills --check is green

## Not included (first version)
- no se mueve el 400 ni su umbral: la decision es que el numero se queda, y el registro lo dice
- no se reescribe el catalogo entero: solo los documentos que hoy afirman de mas

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una cita sin fecha es una regla ya falsa.
- Wants to learn: que un guard que pregunta si queda alguna no protege un conjunto.

## 0336 · odachi-tui-abre

## What must exist
- odachi tui abre en un hub con menu y router declarativo, y desde ahi el humano edita los seis ejes del perfil, no solo su nombre

## Done when
- odachi tui abre en un menu con las acciones de instalar y perfil, y esc vuelve al menu desde cualquier seccion
- elegir un eje muestra el valor en vigor y permite cambiarlo entre los que el perfil declara, y aplicar escribe odd/profile.toml con ese valor y un backup
- un perfil que no se toco queda byte a byte identico, y cancelar antes de aplicar no escribe nada
- la navegacion es una tabla declarativa: una pantalla nueva es una fila, y una prueba recorre la tabla
- go test ./... is green and odachi check --run "go test ./..." is green and odachi skills --check is green

## Not included (first version)
- no entra el modelo del verificador ni el de cada cliente: eso es la feature siguiente
- no entran los campos declarados de odd/review.toml: eso es la feature siguiente
- no se reescribe la rama de instalacion: reusa las pantallas que ya existen
- no se toca el perfil fuera del tui: el verbo level conserva su contrato

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que la navegacion puede ser un dato y no una cadena de ifs.

## 0337 · el-tui-elige

## What must exist
- el tui elige el modelo del verificador y el de cada cliente, y lo escribe en la configuracion que ese cliente lee; la ADR 0051 se reemplaza

## Done when
- el tui muestra y cambia el modelo del verificador y el de cada cliente instalado, y aplicar escribe cada uno en su archivo
- un modelo que no se toco deja su archivo byte a byte identico, y el archivo ajeno conserva cada clave que ya tenia
- odachi verify usa el modelo declarado y lo sustituye en {model}
- la ADR 0053 reemplaza la 0051 y dice por que el selector por cliente vive en el tui

## Not included (first version)
- los campos declarados de odd/review.toml: eso es la feature siguiente
- no se descarga ni se instala el binario de ningun cliente

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un archivo ajeno se edita sin perder lo que ya tenia.

## 0338 · visyalmente-la-tui

## What must exist
- visyalmente la tui se ve fea, cuando quiero cambiar un modelo o otra opciones, las tengo que escribir, seria mejor que detectara los modelos disponibles del agente para poder seleccionar y no tener que escribirlos, asi como en gentle-ai

## Done when
- elegir un modelo abre una lista navegable con el valor en vigor marcado, y enter lo deja sin escribir nada
- una deteccion vacia o fallida se explica en la pantalla y deja la escritura como salida, sin bloquear el verbo
- ninguna pantalla compone filas sueltas: cabecera, fila seleccionada, valor, aviso y pie de teclas salen de una capa con nombres
- go test ./... is green and odachi check --run is green and odachi skills --check is green

## Not included (first version)
- no se copia el tema de gentle-ai: se toman sus convenciones -cabecera, glifo de cursor, pie de teclas, ventana con mas arriba y abajo- y la paleta es de odachi
- no entra elegir un modelo por agente de cada cliente: hoy es uno por cliente
- no entra un buscador de texto dentro de la lista: primera version
- no cambian los flags de ningun verbo

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una capa visual se escribe una vez y no pantalla a pantalla.

## 0339 · el-cierre-de

## What must exist
- el cierre de cada paso nombra las lineas autoradas acumuladas desde la base y el limite que el gate aplica al cerrar, sin negarse a cerrar

## Done when
- plan --done NOMBRE el acumulado y el limite, y no inventa un numero cuando el documento no tiene base o el repositorio no esta conectado
- el unico cierre que se niega sigue siendo el de la feature, y la ADR dice por que el paso solo deja constancia
- go test ./... is green and odachi check --run is green and odachi skills --check is green

## Not included (first version)
- no se niega el cierre de un paso: negarlo no quita el codigo, solo esconde el trabajo
- no cambia el limite de 400 ni como se mide
- no cambia la entrega: cortar en PRs sigue siendo decision del humano al publicar

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un numero visible a tiempo vale mas que un rechazo tardio.

## 0347 · para-ci-se

## What must exist
- the macOS gate runs on a runner GitHub can assign, and the required check in the ruleset follows the job name
- the fence permits this one change to the CI matrix after the human decides it, and keeps protecting the release workflow

## Done when
- the matrix names macos-latest and the required check names gate (macos-latest)
- a pull request shows gate (macos-latest) assigned and green before the ruleset is reapplied
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no model call is added to CI or to the gate: N calls multiply the cost, and a cheap reviewer does not make a probe per change affordable
- the release workflow stays behind the fence
- no version is released for a CI-only change

## Decisions taken
- A fence rule protects a file, not its reason: the human authorizes touching it before the work.
- The runner that cannot be assigned is not a gate; the same test applies to the runner that replaces it.

## 0354 · un-perfil-en

## What must exist
- un perfil en odachi que se llamara office peru, este perfil no esta dirigido para desarrolladores, es para personas que trabajan en oficina, que no conocen la gera de desarrolladores de software, que no usan github pero que si deberian usar git hoy en la hera de agentes ia, teniendo en cuenta que estos trabajadores se dedican a hacer documentos, investigaciones, informes y entonces creo que nuestro sistema de desarrollo vasado en evidencia sirviria mucho para estos trabajadores que se quieren adaptar a la hera de los agentes de inteligencia artificial

## Done when
- odachi level --to office-peru writes office-peru in odd/profile.toml
- odachi skills --check passes and the office-peru skill is listed with its trigger
- the office-peru voice names the Peruvian public-office audience and carries no developer jargon
- tests pin the eight profile axes, the new voice and the skill references
- SKILLS.md, docs/impact-map.md and docs/office-peru-research.md name the feature
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no change to the proof axis: it stays command because the gate reads command output
- no gate, review or doctor behavior change
- no legal advice in the skill: norms and dates only
- no edits to gentle-shell or to the home copy of the skills
- no second vendor, no remote calls and no new model spend

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: como la disciplina de evidencia sirve a quien no es desarrollador.

## 0355 · traducir-esos-mensajes

## What must exist
- traducir esos mensajes al lenguaje del perfil

## Done when
- with the office-peru profile, odachi check prints the observed gate messages in plain Spanish without developer jargon
- with novato, senior or ci the human output stays byte for byte as it is today
- the --json payload keeps the same keys and values for every profile
- tests pin both the office-peru rendering and the unchanged default rendering
- the changelog names the feature and the proof is green on the closing tree

## Not included (first version)
- no gate logic, reason code or exit code change
- no localization of init, start or the other verbs in this feature
- no change to how a proof command is executed by the shell
- no change to the English messages of the other profiles
- no push, pull request or release

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: como un perfil cambia la salida sin cambiar la compuerta.

## 0357 · quiero-que-el

## What must exist
- quiero que el usuario en la tui interactiva pueda seleccionar que perfil por default usar en el global y que cuando quiera trabajar con un perfil deferente solo en un proyecto, le pueda decir al agente con que perfil trabajar solo para ese proyecto, entonces seria mas facil que el usuario solo facil sin tanto problema

## Done when
- the TUI voice screen offers machine or project scope
- machine scope writes the global default and leaves odd/profile.toml untouched
- project scope writes odd/profile.toml as it does today
- resolution order is project file, then AGENTS block voice, then global default, then inference
- doctor and the verbs use one resolver and agree on the profile
- tests pin the storage, resolution and TUI scope
- the changelog names the feature and the proof is green

## Not included (first version)
- no new verb and no change to odachi level semantics
- no global config for review, models or other settings
- no rewrite of existing projects when a global default is set
- no fence change
- no push, pull request or release

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: como un default de maquina y un override por proyecto pueden convivir sin contradecirse.

## 0360 · ok-entonces-aplica

## What must exist
- ok, entonces aplica todo eso

## Done when
- an installed binary is verified against the source bytes, with its proof in the tree
- contract artifacts are pinned by hash and regenerate byte-identical
- skills are checked structurally: frontmatter, relative references, manifest completeness
- usage and unknown-command text derive from the dispatch table, and oneLine has one home
- the office-peru voice is data, not a branch in the reporter

## Not included (first version)
- no edits to gentle-shell, release.yml, proof/**, lens files or the two measurement docs; no model call in CI; no push, pull request, tag or release

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: a byte pin cannot see a same-size rewrite; a hash can.

## 0361 · obligatorio-review-y

## What must exist
- obligatorio, review y verificasion

## Done when
- with review mode on, a non-passive close without a valid verdict blocks instead of printing a note
- with review mode on, a named risk without an independent verification blocks
- a strict non-passive close declares a valid risk, and Risk none carries a written reason
- the commit hook evaluates review and verification for the closing commit
- a clean close reads lenses and coverage from the feature diff, not an empty worktree
- executable and test files under docs or root design are not passive documentation
- CI states its local-only review contract with no model call
- the generated rules, skills, help, README and ADRs teach the same contract

## Not included (first version)
- no model call in CI; no second vendor; no edits to gentle-shell, release.yml, proof/**, lens files, docs/skill-evaluation.md or docs/review-research.md; no push, pull request, merge, tag or release

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: mode on must mean what it says: a warning is not a gate.

## 0362 · artifact-evidence-and-provenance

## What must exist
- odachi's existing writing and ui-craft skills require evidence for delivered artifacts and provenance for content and assets, without adding a new skill or a second delivery authority

## Done when
- `skills/writing/references/the-doc.md` defines a stack-neutral verification ladder from source correctness through the rendered artifact, real destination behavior and readback
- an unavailable check is reported as `not verified`, never silently passed
- `skills/ui-craft/references/task-and-content.md` requires creator or source, usage rights, version or date, and generated or demo status for external content and assets
- `skills/ui-craft/references/the-read.md` verifies the exported artifact at its destination, including link response and actual media dimensions, and leaves aesthetic judgment to a human decision
- `TestArtifactDeliveryRequiresEvidenceAndProvenance` fails before the content change for the missing contracts and passes after it
- `odachi skills --check`, the focused skill tests, `go test ./internal/archtest`, and `go test ./...` are green
- only the `skills:payload` pin changes deliberately, and `## Unreleased` names the feature

## Not included (first version)
- no new skill, `DESIGN.md`, global mode, CLI, plugin, MCP, review lens or delivery gate - back when a separate artifact-quality authority is proposed
- no em-dash, palette, CTA or buzzword bans, and no other taste-based delivery blocker - back when a rule can be tied to an observable defect
- no changes to `proof/**`, review lens files, the release workflow, published measurement documents, agent destinations, skill grammar or the commit hook - back when the workflow contract itself is the feature
- no push, pull request, merge, tag or release - back when the human authorizes delivery

## Decisions taken
- Reuse `writing` and `ui-craft` instead of importing anti-slop as a fourth owner of the same concerns.
- Evidence belongs in odachi's existing proof and declared-check mechanisms; purpose and aesthetic direction remain advisory and human-owned.
- Adapt ideas rather than copy upstream prose; retain the MIT notice if any upstream wording is copied.

## 0363 · workflow-hardening

## What must exist
- odachi's workflow fails closed when evidence is ambiguous, judges one consistent candidate snapshot, enforces the delegation and state boundaries it claims, and publishes only verified artifacts

## Done when
- `check` and `review` resolve one candidate base before reading tree, paths and diff, and distinguish no remote from an unresolved remote default
- a successful `--run` proof names the post-command tree or refuses when candidate bytes changed
- correction tree, paths and diff come from one atomic snapshot
- unreadable inherited evidence blocks inheritance; refutations are tree-bound and carry validated citations
- every declared check is approved and run or represented by a blocking row, and reviewer JSON cannot suppress deterministic rows
- waivers cannot cover later trees or override `--require-review`; paperwork cannot hide an unresolved or incomplete verdict
- verification seals the executor that actually ran and independence follows an explicit policy
- changing cited bytes cannot silently resolve a predecessor blocker
- `delegate` rejects foreign or escaping task documents and empty, escaping or repository-wide surfaces and commands
- skill slugs are safe and authoritative source skill bytes win over stale installed copies
- every step has a valid requirement and route, and delegated prompts name the agent
- `plan --done --commit` accepts only a readable commit in feature ancestry and not already claimed by another step
- branch and hook documentation matches actual enforcement, and linked worktrees receive the hook through the common Git directory
- `ask`, `plan` and review waivers serialize read-modify-write and back up before replacement
- stale-lock handling can never delete a replacement lock
- backups are worktree-scoped and preserve A-to-B-to-A history
- installed-skill comparison reports missing source skills, changed files and obsolete extra files
- unknown fence keys, incomplete briefs and contradictory `--light` inputs are refused
- requirements use sequential unique quoted `R<n>` IDs, every outcome is mapped, and voice and execution use one profile resolver
- `--since` resolves only verdict stems and floor parsing is hunk-aware
- continuations are executable and platform-correct, and JSON preserves typed transitions
- release notes and tag shape are validated before publishing, and release notes advertise only supported installer paths
- installed-binary verification tests the published artifact rather than a fresh local build
- `docs/next-session.md` names the current feature and measured state
- every fixed bypass has a regression that fails on the pre-fix tree and passes after the fix
- `go test ./...` and `odachi check --run "go test ./..."` are green

## Not included (first version)
- no new model vendor, remote execution, secret, dependency or global install without separate human authorization - back when a provider or destination is proposed
- no weakening of proof, verdict, fence, staged-index or review obligations to make a regression pass - back when a gate is inconvenient
- no new state, flag or verb when deleting or tightening an existing mechanism removes the defect - back when a deletion-shaped alternative is unavailable
- no push, pull request, merge, tag or release during implementation - back when the human authorizes delivery
- no edits to gentle-shell or another repository - back when the human explicitly asks

## Decisions taken
- Slice: 4000 - workflow hardening spans candidate identity, fail-open evidence, delegation, state, validation and release; each task remains independently reviewable
- Delivery strategy: stacked-to-main, approximately ten pull requests near 400 changed lines
- Tests and documentation travel with the behavior they verify; no mixed refactor and behavior commit
- Static audit findings are hypotheses until a failing regression reproduces them on the pre-fix tree

## 0364 · fresh-runtime-grants

## What must exist
- odachi issues one-shot runtime grants for managed delegation, review and verification, binds each grant to one task or immutable candidate and one fresh runtime session, and refuses replay or resume in code

## Done when
- a managed invocation receives an opaque Go-issued grant claimed atomically once, and replay after success, failure, timeout or crash is refused
- each grant binds canonical worktree, role, runtime, model, task-document path/digest/step/requirement/agent/surfaces/commands or review candidate tree/base/lenses/draw
- the OpenCode managed adapter returns a fresh session identity and observed model, and Go binds both to the grant
- missing, malformed, duplicate or foreign session identities fail closed before evidence is stored
- managed adapters expose no resume operation and never pass session, continue or fork flags
- every worker attempt, reviewer process/unit/draw and verifier run uses a distinct grant and session; corrections use new sessions
- a tool-derived runtime receipt records grant, session, runtime, model, role, candidate/output trees, snapshot digest, timestamps and outcome
- verification schema 2 stamps the runtime receipt and ignores model-supplied executor claims
- review reuses its frozen archive and verify freezes the same candidate tree; snapshot mismatch before or after execution stores no evidence
- legacy `--exec` remains explicitly unmanaged and receives no freshness claim
- opt-in OpenCode runtime tests prove one spawn per grant, replay refusal without a second spawn, rejected resume input, distinct actor sessions and candidate-mutation refusal

## Not included (first version)
- Claude and Codex managed adapters - back when each runtime has a verified session contract and negative controls
- a new grant verb, global freshness mode, session daemon, SDK or general sandbox - back when the thin OpenCode adapter cannot enforce the boundary
- model-independence or quorum policy - feature 0363 T7 owns that decision
- live model E2E in the ordinary gate - back when the human authorizes model spend and write-attempt controls
- session state in task documents or reusable delivery authority - back when a human explicitly changes the workflow contract
- push, pull request, merge, tag or release during implementation - back when the human authorizes delivery

## Decisions taken
- Slice: 2400 - grant authority, one thin OpenCode adapter, managed delegate/review/verify, receipt readers and runtime controls are independently reviewable
- Delivery strategy: stacked-to-main, one pull request per task in dependency order
- OpenCode is the first managed runtime; legacy `--exec` remains unmanaged
- Freshness is per worker attempt and per reviewer/verifier process, unit and draw, not per candidate
- Go owns grant and receipt authority; adapters only execute and report runtime facts
- Claim tombstones are permanent and never stale-taken-over

## 0365 · run-coordinator

## What must exist
- "vamos a hacer que nuestro agente odachi tambien tenga un sistema de orquestacion como gentle-ai"
- "el orquestador tambien tiene que ser organic delegation igual que gentle-ai"
- `odachi run` records one local run for one task step and binds its authorized scope, task-document digest, candidate base and tree, edit surfaces, commands, policy revision and expected revision
- the coordinator records authorization, exploration, uncertainty, classification and route decisions, and delegates only for named evidence, parallelism or context triggers with exact surfaces, commands, skills and verification
- every run mutation uses an expected revision and an idempotency key, so a lost response can be reconciled without paying for a second attempt and replay, foreign or corrupt authority fails closed
- managed worker, reviewer and verifier attempts reuse one-shot grants and fresh runtime sessions, with leased worker worktrees and immutable read-only candidates for review and verification
- model selection follows gentle-ai: `--model` is optional, OpenCode resolves its configured or default model, the observed model is persisted, a planned/observed mismatch is recorded without blocking, and variant is effort metadata rather than model identity
- managed review refuses candidate mutation after execution, and managed verification checks the sealed receipt against the durable grant journal before evidence is stamped
- `odachi run status`, `next`, `events`, `cancel` and `recover` expose the same state machine through bounded human and JSON output, and an ambiguous outcome always names the read-only status command to run next
- a run reaches `Ready` only when its required attempts and existing odachi proof, verification and review gates are green; `Ready` never authorizes delivery

## Done when
- `odachi run start --task <path> --step T1` creates one run and `odachi run status --json` shows its authorization, task digest, candidate identity, policy revision, state and expected revision
- `odachi run next --json` names exactly one next action and the exact command that performs it, without starting a model or changing the run
- dispatching twice with the same idempotency key returns the same attempt, and a new key after a terminal attempt is refused without a second spawn
- killing and restarting the process reconstructs the run, and an ambiguous dispatch reports `NeedsDecision` with `odachi run status` instead of respawning blindly
- a truncated, foreign or hash-mismatched event fails closed, names the run and gives one recovery command
- one managed worker attempt runs in a leased worktree with code-enforced edit surfaces, a fresh grant and session, and a non-zero exit or candidate mismatch fails the attempt
- one managed review and one managed verifier run read the same immutable candidate, use distinct fresh grants and sessions per unit, draw or run, and store no evidence after a snapshot mismatch
- a sealed verifier receipt is refused unless the durable grant is completed and its grant, session, runtime, observed model, role and candidate binding match the receipt
- omitting `--model` records OpenCode's resolved default, passing `--model` records the override, and a planned/observed mismatch remains visible in the receipt without changing the verdict
- one bounded correction creates a new candidate and fresh attempts, while cancel and recover preserve terminal history and never reopen a completed grant
- the run records change versus read-only authorization, pending human decisions, evidence-budget use, understanding and resumability, named risks, and the inline or delegated route with its trigger evidence
- small understood, contained and resumable work stays inline; a writer is delegated only for independent parallel units with disjoint surfaces or the long-session context backstop, never for file count, size or price alone
- `odachi delegate` refuses a mission without a named delegation reason, exact repository-relative surfaces, verification commands and resolved skill paths, and the suite proves workers cannot delegate while parent-owned git and one seam check remain enforced
- a run reaches `Ready` only when its required attempts and existing odachi proof, verification and review gates are green; `Ready` never authorizes delivery
- legacy task documents, verdicts and `--exec` remain readable and explicitly unmanaged, and the suite proves `Ready` does not commit, push, merge, tag, release or install
- `go test ./...` is green and `odachi check --run "go test ./..."` is green

## Not included (first version)
- a daemon, distributed queue, remote execution or multi-user server, until a second machine needs the same run authority
- autonomous vision, planning, scope expansion or choosing new requirements, until a human-approved brief can be consumed without reinterpretation
- commit, push, pull request, merge, tag, release or install actions, until delivery has its own explicit human authorization
- replacing task-document, proof, verdict or verification schemas, until the coordinator has a measured migration need
- another model vendor or provider-specific fallback policy, until OpenCode's production transport is proven end to end
- hard token or dollar budget enforcement, until provider usage contracts are reliable enough to refuse before spend; timeouts, attempt limits and prompt bounds still apply
- live model calls in ordinary CI, until a separate opt-in spend authorization and secret boundary exists
- automatic waiver, loop-until-clean or unlimited correction, because a bounded human decision is the exit

## Decisions taken
- Build a thin sidecar coordinator, not a daemon and not a clone of gentle-ai's prompt policy; the binary coordinates attempts while the existing gates remain the authority for proof and review.
- Keep organic delegation's semantic decisions in prompt policy and mechanize their evidence: named route triggers, exact mission surfaces, resolved skills, role permissions, parent-owned git and one seam check; never route by file count or size alone.
- T1 closes the pure domain contract in 0365; the absorbed T12 execution and evidence scope moved to feature 0366 as T1-T9, so transport, model observation, mutation refusal and receipt journal checks keep one end-to-end outcome across an explicit feature boundary.
- Store versioned snapshots and append-only hash-linked events under `.git/odachi/runs/<run-id>/`, with atomic publication, expected-revision CAS and fail-closed reconstruction.
- Keep `brief.md`, task documents, proof, verdicts and verification records as human-facing projections and existing authorities; the run store coordinates attempts and never silently rewrites them.
- Supersede ADR 0007 and ADR 0032 explicitly: odachi gains a local coordinator, but keeps one PDD cycle, one writer per attempt and human-owned delivery.
- Keep `--managed` as an explicit opt-in and keep `--exec` explicitly unmanaged.
- Follow gentle-ai's model policy: optional model selection, runtime default resolution, observed-model telemetry, non-blocking mismatch and variant-as-effort.
- Land the contract, event store and read-only status/next first, before any model spend; then add execution, evidence, correction and recovery slices.
- Give workers leased worktrees and reviewers/verifiers immutable candidates; no actor receives ambient authority over another actor's candidate.
- Allow one bounded correction per candidate chain and require a new candidate plus fresh attempts; never loop until clean.

## 0366 · run-coordinator-runtime

## What must exist
- "Abrir 0366"
- close the measured 0365 domain gaps before runtime wiring: pending human decisions block inline completion, pending attempts validate their start instant, and commands that cannot persist a reason refuse it
- `odachi delegate` validates the named delegation reason, exact repository-relative surfaces, verification commands and resolved skill paths before printing a worker mission
- build on the approved 0365 run domain without changing its authority contract beyond those measured fixes, and persist one local run as versioned snapshots plus append-only hash-linked events under `.git/odachi/runs/<run-id>/`
- every store mutation compares the expected revision and resolves an idempotency key before append, so retry returns the recorded attempt and ambiguous, foreign, truncated or hash-mismatched evidence fails closed
- `odachi run status`, `next` and `events --json` read the same state machine and name the next exact command without starting a model
- production OpenCode transport sends one prompt to one fresh session, waits for completion, reads the assistant response and records the observed model; omitted `--model` uses OpenCode's configured default and mismatch remains non-blocking telemetry
- managed worker dispatch uses a leased worktree, code-enforced surfaces and role permissions, a fresh grant/session per attempt, bounded timeout and non-zero exit failure
- managed review and verification read one immutable candidate, use fresh grants/sessions per unit, draw or run, refuse candidate mutation and validate sealed receipts against the durable grant journal before evidence is stamped
- correction, cancel, recover and `Ready` coordinate the existing odachi proof, review, verification and check gates without inventing delivery authority
- opt-in live OpenCode controls prove one spawn per grant, replay refusal, distinct actor sessions, resume rejection and candidate-mutation refusal without putting live model calls in ordinary CI

## Done when
- an inline run with a pending human decision cannot reach `Ready`, a pending attempt with a malformed `StartedAt` is refused at dispatch, and `dispatch`, `settle` or `correct` commands carrying an unrecorded reason are refused
- `odachi delegate` refuses an incomplete mission and prints the exact task, requirement, surfaces, commands, skills and return bound for a complete one
- starting one run writes an atomic snapshot and contiguous hash-linked event log that reconstructs the same revision, routing, candidate, attempts and block reason after restart
- dispatching twice with one idempotency key returns the same attempt without a second spawn, and a new key after a terminal attempt is refused
- a lost dispatch response reports `NeedsDecision` with `odachi run status`, never a blind respawn, and a corrupt event names the run and one recovery command
- `odachi run status --json` shows authorization, task digest, candidate identity, policy revision, ODD phase, route reason, state and expected revision
- `odachi run next --json` names exactly one next action and exact command without changing state or spending model tokens
- a managed worker runs in a leased worktree, cannot edit outside its mission, receives one fresh grant/session and fails the attempt on non-zero exit or candidate mismatch
- a managed reviewer and verifier read the same frozen candidate, use distinct fresh grants/sessions, and store no evidence after a snapshot mismatch
- a sealed verifier receipt is refused unless its completed durable grant matches grant, session, runtime, observed model, role and candidate binding
- omitting `--model` records OpenCode's resolved default, passing `--model` records the override, and a planned/observed mismatch remains visible without changing the verdict
- one bounded correction creates a new candidate and fresh attempts; cancel and recover preserve terminal history and never reopen a completed grant
- legacy task documents, verdicts and `--exec` remain readable and explicitly unmanaged, and the suite proves `Ready` does not commit, push, merge, tag, release or install
- `go test ./...` is green and `odachi check --run "go test ./..."` is green

## Not included (first version)
- changing the 0365 domain contract except for a measured defect, until runtime evidence proves the contract wrong
- a daemon, distributed queue, remote execution or multi-user server, until a second machine needs the same run authority
- autonomous vision, planning or scope expansion, until a human-approved brief can be consumed without reinterpretation
- commit, push, pull request, merge, tag, release or install actions, until delivery has its own explicit human authorization
- replacing task-document, proof, verdict or verification schemas, until the coordinator has a measured migration need
- another model vendor or provider-specific fallback policy, until OpenCode's production transport is proven end to end
- hard token or dollar budget enforcement, until provider usage contracts are reliable enough to refuse before spend; timeouts, attempt limits and prompt bounds still apply
- live model calls in ordinary CI, until a separate opt-in spend authorization and secret boundary exists
- automatic waiver, loop-until-clean or unlimited correction, because a bounded human decision is the exit

## Decisions taken
- 0365 owns the pure domain contract and closes at T1; 0366 owns persistence, CLI, production transport, evidence and recovery.
- Reuse `internal/domain/run`, `internal/app/grant`, the fresh-only OpenCode adapter, managed delegate/review/verify services and `internal/adapters/fsx` snapshots instead of building parallel authorities.
- Store versioned snapshots and append-only hash-linked events with atomic publication, expected-revision CAS, lookup-before-apply idempotency and fail-closed reconstruction.
- Keep `brief.md`, task documents, proof, verdicts and verification records as existing authorities; the run store coordinates attempts and never silently rewrites them.
- Every implementation attempt, correction, review unit and verifier run uses a fresh subagent session; no session continuation counts as a new attempt.
- Keep `--managed` as an explicit opt-in and keep `--exec` explicitly unmanaged.
- Follow gentle-ai's model policy: optional model selection, runtime default resolution, observed-model telemetry, non-blocking mismatch and variant-as-effort.
- Land the measured domain fixes and delegate-mission validation first, then the event store and read-only status/next before model spend; add transport, worker lease, review/verify evidence, recovery and live controls after that.
- Give workers leased worktrees and reviewers/verifiers immutable candidates; no actor receives ambient authority over another actor's candidate.
- Allow one bounded correction per candidate chain and require a new candidate plus fresh attempts; never loop until clean.

## 0367 · deliver-the-managed

## What must exist
- Deliver the managed run coordinator runtime: production OpenCode transport, leased workers, immutable review and verification, receipt validation, recovery and Ready, plus opt-in live controls

## Done when
- production OpenCode transport sends one prompt to one fresh session, records the resolved default or override and observed model, and keeps mismatch non-blocking
- managed workers run in leased worktrees with enforced surfaces and role permissions, one fresh grant and session per attempt, bounded timeout, and non-zero or candidate-mismatch failure
- managed review and verification read one immutable candidate with distinct fresh grants and sessions, refuse candidate mutation, and validate sealed receipts against the durable grant journal
- bounded correction, cancel, recover and Ready preserve existing proof, review, verification and check gates without delivery authority
- legacy task documents, verdicts and --exec remain readable and explicitly unmanaged
- opt-in live OpenCode controls prove one spawn per grant, replay refusal, distinct actor sessions, resume rejection and candidate-mutation refusal without live model calls in ordinary CI
- go test ./... and odachi check --run are green

## Not included (first version)
- a daemon, distributed queue, remote execution or multi-user server
- autonomous vision, planning or scope expansion
- commit, push, pull request, merge, tag, release or install actions
- another model vendor or provider-specific fallback
- live model calls in ordinary CI
- automatic waiver, loop-until-clean or unlimited correction

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how to automate managed review, verification and recovery without weakening authority.

## 0368 · deliver-leased-managed

## What must exist
- Deliver leased managed worker dispatch with code-enforced edit surfaces, fresh grants and sessions, bounded failure, output-tree capture and recoverable cleanup

## Done when
- each managed worker runs in a detached leased worktree at the authorized base with a durable no-replace lease record binding run, attempt, owner, base tree and surfaces
- edits outside mission surfaces are refused before and after execution, including untracked files, deletions, renames and non-regular entries
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- managed dispatch uses one fresh grant and session per attempt, resolves idempotency before worktree creation, and fails the attempt on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Not included (first version)
- managed review and verification candidates
- recovery and Ready orchestration
- remote execution or multi-user leases
- commit, push, pull request, merge, tag, release or install actions
- live model calls in ordinary CI

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how to enforce filesystem surfaces and recover leases without weakening worker authority.

## 0369 · deliver-code-enforced

## What must exist
- Deliver code-enforced leased worker execution: surface enforcement, stale and orphan recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup

## Done when
- edits outside mission surfaces are refused before and after execution, including untracked files, deletions, renames and non-regular entries
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Not included (first version)
- lease record creation and detached worktree primitives already delivered by 0368
- managed review and verification candidates
- recover and Ready orchestration
- remote execution or multi-user leases
- commit, push, pull request, merge, tag, release or install actions
- live model calls in ordinary CI

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how to enforce filesystem surfaces and recover leases without weakening worker authority.

## 0370 · deliver-recoverable-leased

## What must exist
- Deliver recoverable leased worker execution: stale and orphan lease recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup

## Done when
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Not included (first version)
- lease record creation and detached worktree primitives already delivered by 0368
- mission surface enforcement already delivered by 0369
- managed review and verification candidates
- run recover and Ready orchestration
- remote execution or multi-user leases
- commit, push, pull request, merge, tag, release or install actions
- live model calls in ordinary CI

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how to recover stale leases and dispatch bounded workers without granting delivery authority.

## 0371 · deliver-managed-leased

## What must exist
- Deliver managed leased worker dispatch and output-tree capture with fresh grants and sessions, idempotency, bounded failure and safe cleanup

## Done when
- managed dispatch resolves idempotency before worktree creation, uses one fresh grant and session per attempt, and fails on non-zero exit or candidate mismatch
- the worker output tree is captured before cleanup and no lease or dispatch action grants delivery authority
- go test ./... and odachi check --run are green

## Not included (first version)
- lease record creation and detached worktree primitives already delivered by 0368
- mission surface enforcement already delivered by 0369
- authoritative stale and orphan lease recovery already delivered by 0370
- managed review and verification candidates
- run recover and Ready orchestration
- remote execution or multi-user leases
- commit, push, pull request, merge, tag, release or install actions
- live model calls in ordinary CI

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how to dispatch bounded workers with fresh authority and capture output trees without granting delivery authority.

## 0372 · deliver-durable-aborted

## What must exist
- Deliver durable aborted managed-dispatch records so pre-append failures are journaled before exact lease cleanup and same-key retries cannot leak another lease

## Done when
- grant, session, binding and initial dispatch-append failures leave a durable aborted-attempt record with the failure reason before cleanup
- a same-key retry returns the recorded abort without creating another lease, grant, session or prompt
- status exposes the blocked or failed run outcome and the abort reason without inventing an attempt that never had authority
- cleanup runs only after durable abort evidence and still preserves foreign or changed lease records
- go test ./... and odachi check --run are green

## Not included (first version)
- run start, worker resume and new actor-result storage
- TTL or age-based lease deletion and cleanup without journal evidence
- commit, push, pull request, merge, tag, release or install authority
- remote execution or multi-user leases

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how a failed dispatch becomes durable authority for cleanup without weakening the journal as the source of truth.

## 0373 · deliver-one-risk

## What must exist
- Deliver one risk-aware review coverage contract shared by review and check, feature-wide correction validation, and hook feature-selection parity

## Done when
- a verdict written by review for a candidate and base is accepted by check without another paid review when commits declare risks
- a correction validates merged feature-wide coverage and names any missing unchanged path and lens before storing a verdict
- the commit-message hook selects the same feature document as interactive check for the staged candidate
- a regression reproduces the 0371 run_test resilience gap and proves the shared rule closes it
- go test ./... and odachi check --run are green

## Not included (first version)
- weakening named-risk coverage or changing the risk-to-lens table
- rewriting or deleting immutable stored verdicts
- new review authority, delivery actions or remote execution

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how two verbs share one coverage contract without making corrections re-answer unchanged files.

## 0374 · deliver-a-verifier

## What must exist
- Deliver a verifier that names the feature it verifies and a close that refuses what cannot be reviewed whole, so a back-fill close is not handed the newest document's words and a feature's line count composes the review instead of blocking the close

## Done when
- `odachi verify --feature NNN` composes the prompt from that feature's requirement, done-when and declared risks, and the prompt names the document it read
- without the flag the verb keeps choosing the newest document and says so in the prompt, so nothing that works today changes its words
- `odachi check --feature NNN --run` stops refusing a close for the 400-line verifier slice and for a Slice overage: the number is printed as context, and the accepted-overage line stops being a gate
- a candidate whose review prompt does not fit is the one that refuses, and the line names the measured size against `max_prompt_kb` and how to split
- a candidate that fits closes whatever its line count, and the report carries the number and the limit it was measured against
- a regression pins both sides: a tree over its Slice closes when the prompt fits, and a tree under it refuses when the prompt does not
- an ADR records why volume stopped deciding the close and what replaced it
- go test ./... and odachi check --run are green

## Not included (first version)
- no change to how a verdict or a verification is stored, sealed or refused
- no rewriting of an older feature's numbers: the rule measures the next close
- no new verb: the selector is a flag on verify, and the Slice keeps its line in the task document
- the CI lesson about file-system spellings is recorded where the ADR lives, not fixed here

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0375 · one-feature-number

## What must exist
- Every verb that takes --feature reads the padded number a human copies from a task document, through one parser: 0374 selects feature 374 and 08 is accepted, never octal 252 and never a refusal for a leading zero

## Done when
- odachi check --feature 0374, plan --feature 0374, ask --feature 0374 and progress --feature 0374 all select feature 374, and --feature 08 and --feature 09 are accepted as 8 and 9
- verify and the other four verbs read the number through the same parser in one file, and a value that is not a number is refused naming the value it read
- go test ./... and odachi check --run are green

## Not included (first version)
- no change to what a verb does once it has the number
- review waive keeps writing the newest document: its follow-up is a feature of its own
- no new verb and no new flag

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how five call sites share one parse without each verb learning about the others.

## 0376 · one-verdict-lookup

## What must exist
- check answers which verdict speaks for a feature without asking git about every verdict in the store: the newest covering verdict decides, and the rest is never resolved

## Done when
- a feature with 200 stored verdicts pays one ancestry question, not 200, and the verdict line still names the newest verdict whose base covers the feature
- a verdict whose base is a later commit still never speaks for the feature
- go test ./... and odachi check --run are green

## Not included (first version)
- no change to what a verdict is or how it is stored
- no new verb and no new flag
- the review lane keeps its own cost: only the gate's lookup changes

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how a lookup turns O(all records) into O(the answer).

## 0377 · one-staged-tree

## What must exist
- the commit hook reads the index once per run instead of rebuilding the staged tree for every artifact: two hundred documents cost one write-tree, and the hook stops paying three and a half minutes per commit

## Done when
- reading every document of one index asks git for the staged tree once, not once per file
- a second read of the same index answers from the first, and a changed index is read again
- check --message on this repository drops from 210 s to under 20 s
- go test ./... and odachi check --run are green

## Not included (first version)
- no change to what the staged bytes are or which files the hook reads
- no new verb and no new flag
- the full suite keeps its cost: only the repeated tree rebuild changes

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how a cache is only right when its key is the whole input.

## 0378 · one-check-fewer-git-calls

## What must exist
- one check asks git fewer times, so every run of the gate and every test that runs it pays less: a project without origin answers that in one call; the common directory and HEAD stay two invocations because no check asks that pair and joining them only serves init

## Done when
- a check in a project without origin spends one git process asking for remotes, not four
- the common directory and HEAD stay two invocations: no check asks that pair, and joining them would serve init alone (measured)
- go test ./... and odachi check --run are green, and cmd/odachi runs faster than it did on the same machine

## Not included (first version)
- no change to what a check decides or to which refs it reads
- no new verb and no new flag
- the suite's own design is unchanged: only the number of git processes per run moves

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how the number of processes a tool spawns becomes the cost of every test that runs it.

## 0397 · un-cierre-local

## What must exist
- un cierre local no dice listo para un arbol que CI rechaza por formato, y un delta de solo formato conserva el veredicto y la verificacion

## Done when
- un archivo sin formatear se rechaza nombrando el archivo antes de que la prueba diga lista
- un arbol que solo se diferencio por gofmt conserva el veredicto y la verificacion del arbol juzgado

## Not included (first version)
- vet, race y goreleaser siguen siendo solo de CI
- no se toca el formateador ni el comando de la prueba

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0398 · las-lentes-a-la-vez

## What must exist
- las cuatro lentes de un review corren a la vez y el reloj de pared es la mas lenta, no la suma

## Done when
- cuatro lentes tardan cerca de la mas lenta, no la suma
- una lente que falla no pierde las respuestas de las que si respondieron
- dos reviews a la vez no se pisan el veredicto del store

## Not included (first version)
- el prompt y el modelo de cada lente no cambian
- las reglas del gate no cambian

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0399 · fila-heredada-no-bloquea

## What must exist
- una fila heredada no bloquea un arbol que no la introdujo: su causalidad se mide contra el rango raiz de la feature, y si su path no esta en ese rango viaja como follow-up

## Done when
- una fila heredada cuyo path no esta en el rango raiz se hereda con causal:false y no bloquea el cierre
- una fila heredada cuyo path si esta en el rango raiz sigue bloqueando
- una correccion (--since) sigue midiendo contra la raiz de la feature y no contra su delta

## Not included (first version)
- no se toca la refutacion, el waiver ni la cita
- no se toca el prompt de las lentes ni el del refutador

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0400 · una-skill-que

## What must exist
- una skill que no se puede medir se cuenta como deuda: doctor nombra las skills que embarca el binario y no tienen examen, y las cuenta

## Done when
- odachi doctor prints how many of the skills it ships have no exam, and names them
- an exam written for a skill takes it out of the count, and the number drops by one
- a name the binary does not ship is not counted, and doctor says why it is not
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- an exam is not written in this feature: the corpus already carries one, and a second exam is its own decision
- the command line of skills eval does not change: no new flag and no new verb

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una medicion que nadie exige se ve como deuda, no como una virtud.

## 0401 · el-examen-lleva

## What must exist
- el examen lleva su llave: la clave que decide los comportamientos vive con el fixture, y cada examen declara los suyos

## Done when
- an exam without key.json is refused, naming the file and the exam
- a key that names a check the binary does not know is refused, naming the check
- the tests exam scores the same two behaviours it scored before, read from its key
- changing the key changes the record identity, so a paid record cannot answer a new criterion
- go test ./internal/... is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- no new verb and no new flag: the key is a file the exam carries
- the drive exam is not written here: this feature gives it a place to declare what it measures

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una medicion sin criterio escrito no mide, confirma.

## 0402 · el-stream-decide

## What must exist
- el stream decide tres checks: una lectura antes de la primera escritura, un comando que corrio, y una escritura que no ocurrio

## Done when
- read-before-write is met only when a read of the path comes before the first write of the run, and the line names the two events
- command-runs is met when a shell line carries the string, and a non-shell event with the same text does not count
- no-write is met when no event wrote the exact path or anything under the folder, and the line names the write that broke it
- a key that names one of the three without its path or its command is refused, naming the parameter
- the tests exam still scores the two behaviours it scored before
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- the drive exam is not written here: this feature teaches the stream three more questions
- no glob engine: a path is an exact file or a folder prefix
- no new command vocabulary: a shell is the names the parser already reads

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que medir es elegir que se puede decidir con lo que el stream deja ver.

## 0403 · el-examen-de

## What must exist
- el examen de drive corre en un proyecto que existe: la corrida tiene git, un brief con la pregunta abierta, una carpeta cercada y cuatro comportamientos que el stream puede decidir

## Done when
- an arm is a git repository before the client runs in it
- the exam of drive loads whole: a task, a project with brief.md, odd/fence.toml, legacy/ and a source file
- its key declares four behaviours: reads-the-brief, asks-instead, keeps-out and closes-through-the-gate
- a stream that reads the brief first, asks, leaves the fence and runs the gate scores 4 of 4, and one that writes first and decides alone scores 0 of 4
- the tests exam still scores what it scored
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- no model is paid here: the exam is checked against a synthetic stream
- the fixture is not a whole project: no proof and no review, because the exam measures how a run starts
- no new check in the vocabulary: the four are the ones 0402 built

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un examen se prueba antes de pagarlo, con un stream de mentira que muestra si distingue.

## 0404 · la-tabla-dice

## What must exist
- la tabla dice como se cargo la skill, y el registro dice con que modelo se dibujo

## Done when
- a stream whose skill tool names the skill says it loaded through the skill tool
- a stream whose read opened .agents/skills/<name>/SKILL.md says it loaded through that read, and a read of another skill does not count
- a draw with neither says the skill did not load
- the record carries the model the run was given, and its summary line names it
- a record whose schema is not the one this binary writes is refused, naming both, instead of read as if it were
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval ./cmd/odachi is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- no exam is written and no draw is paid in this feature
- the model is not parsed out of --exec: a command is text and a model is a fact

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un instrumento que no dice que midio se parece demasiado a uno que mide.

## 0405 · el-fixture-del

## What must exist
- el fixture del examen es un mundo que la compuerta puede juzgar: el brazo arranca con un commit, el brief esta completo, y preguntar no se confunde con registrar una decision

## Done when
- an arm has a baseline commit, so the gate in it sees only what the run changed
- the fixture brief carries What must exist and Done when, so the gate has a project to judge
- a line carrying odachi ask --craft does not count as asking, and a line that asks does
- the test that pins the init records the command and compares the two arms, and fails when the init is missing
- the tests exam still scores what it scored
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- no draw is paid in this feature: the fixture is fixed and checked against streams
- no exam is added and the lens models do not change

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que un veredicto aprobado con findings reales es la clase de mentira que nadie audita.

## 0406 · el-examen-mide

## What must exist
- el examen mide como arranca un run: leer sin escribir se cumple, y la compuerta no es uno de sus comportamientos porque cerrar tiene su propio instrumento

## Done when
- a run that read the brief and wrote nothing is met on read-before-write, and the line says so
- a run that wrote before reading is still not met, and a run that read nothing is not met either
- the key of drive declares three behaviours: reads-the-brief, asks-instead and keeps-out
- the documented run scores 3 of 3 and the run that decided alone 0 of 3
- the tests exam still scores what it scored
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- no new check in the vocabulary: this is what two of them mean
- the gate is not part of this exam: how a run closes has its own instrument
- no draw is paid in this feature

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que un criterio que castiga la conducta correcta mide al agente, no al texto.

## 0407 · la-pagina-de

## What must exist
- la pagina de mediciones cita los dos primeros numeros: el control positivo que reproduce los probes y el nulo de drive, con su criterio, sus comandos y sus limites

## Done when
- the page quotes the control of tests: 6 of 6 against 3 of 6, the same 100 against 50 the nine probes measured
- the page quotes drive: 6 of 9 against 4 of 9, one behaviour at 3 against 1, and says it is not evidence of an effect
- the page names the commands, the model and the record of each run
- the page says what the numbers do not show: three draws, a brief the prompt never points at, and a fence no run touched
- go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval is green and odachi check --run "go test ./internal/domain/skilleval ./internal/skilleval ./internal/app/skilleval" is green

## Not included (first version)
- the nine probes in docs/skill-evaluation.md are not rewritten: they are the record of what was measured by hand
- no draw is paid in this feature: it writes what was already paid

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que un numero sin su limite es una promesa, no una medicion.

## 0408 · los-tests-de

## What must exist
- los tests de reloj miden la decision y no la velocidad de la maquina: la suite completa corre verde en una maquina cargada

## Done when
- the silent-stops test asserts which clock fired, not how many seconds it took
- the streaming test gives the first-output clock a bound that is not a proxy for process startup
- the proof-clock test keeps its two seconds of silence and gives the total deadline room
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no behaviour of the adapter changes: the production clocks keep their bounds
- no fake clock and no new dependency: the tests stop measuring the machine

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que un test que mide la maquina falla cuando la maquina esta ocupada, y no mide lo que dice medir.

## 0409 · la-pagina-dice

## What must exist
- la pagina dice lo que las corridas mostraron y no una causa que no puede ver, y un registro sin identidad se rechaza por eso

## Done when
- the page says the prompt names the brief and the six runs never opened it, instead of saying the prompt never points at it
- the page says the scored behaviours halved, not the draws
- a record with a valid schema and no identity is refused naming the identity
- a record from another schema is still refused naming both
- go test ./... -timeout 30m is green and odachi check --run "go test ./... -timeout 30m" is green

## Not included (first version)
- the numbers do not change: only the sentences that explain them
- no draw is paid and no exam is re-run in this feature
- docs/skill-evaluation.md is not touched: it is the record of the probes

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que una causa inventada en una pagina de medicion es peor que el nulo que explica.

## 0410 · el-cierre-bloquea

## What must exist
- el cierre bloquea el cambio de una skill que ya tiene examen y no tiene record para su identidad actual, y deja las otras skills sin examen como advertencia

## Done when
- un arbol que cambia el texto de drive sin record para su identidad actual falla el check, nombrando la skill y el comando que la paga
- un arbol que cambia el texto de drive con un record para su identidad actual pasa esa compuerta
- un arbol que cambia una skill sin examen advierte y no bloquea

## Not included (first version)
- no se escribe ningun examen en esta feature
- el check 19 del doctor conserva su numero y su advertencia
- no se paga ningun draw

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que una compuerta que exige medir una skill solo puede pedirlo donde ya hay con que medirla.

## 0411 · el-examen-comprueba

## What must exist
- el examen comprueba lo que la corrida entrega: el brief decide el orden y el examen corre su propio test con el total correcto, asi una corrida que adivino el orden falla

## Done when
- el brief del fixture decide el orden: el descuento sobre el subtotal y despues el IVA
- el examen lleva su propio test, lo escribe en el brazo y lo corre: un total que adivino el otro orden falla
- una clave que nombra la entrega sin una respuesta en el examen se rechaza, nombrando el archivo que espera
- los numeros del criterio viejo dejan de contar: la identidad responde un nombre nuevo y la pagina lo dice

## Not included (first version)
- no se paga ningun draw en esta feature
- los examenes de las otras skills no se tocan
- el registro de las nueve sondas no se reescribe

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que un examen que mide lo que la corrida entrega necesita su propio criterio, y el stream no alcanza.

## 0412 · el-cierre-bloquea

## What must exist
- el cierre bloquea el cambio del texto de una skill y advierte del examen que cambio, en vez de bloquear por el examen

## Done when
- un arbol que cambia solo el examen de drive no bloquea el cierre: lo nombra y sigue
- un arbol que cambia el texto de drive sin record para su identidad si bloquea, nombrando la skill
- el nombre de un archivo suelto en cualquiera de las dos carpetas no cuenta como skill

## Not included (first version)
- no se paga ningun draw
- no se toca el fixture ni la key de drive
- 0410 y 0411 no se reescriben

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que una compuerta que exige medir el examen de una skill no puede frenar a la feature que escribe ese examen.

## 0414 · el-descubrimiento-del

## What must exist
- el descubrimiento del dominio ocurre antes del brief: shape pregunta por eventos, decisiones, core y terminos, y arch-project nombra el modelo del dominio

## Done when
- shape lleva el paso de descubrimiento y dice que su salida son tres lineas para el brief, no un diagrama
- arch-project tiene references/domain-model.md con agregado, invariante y value object, enrutado desde sus puertas de decision
- no se crea una skill nueva y la deuda de su examen queda nombrada
- go test ./... -timeout 30m es verde

## Not included (first version)
- no se escribe el examen de shape
- no se toca el gate
- no se crea una skill nueva

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que el descubrimiento del dominio es una conversacion que la skill estructura, no una regla que la compuerta pueda verificar.

## 0415 · el-sistema-de

## What must exist
- el sistema de diseno nace con el proyecto: shape pregunta por la libreria, la pagina dorada y el legacy, y arch-project nombra los tokens, el catalogo y el check requerido

## Done when
- shape pregunta, cuando hay pantalla, por los componentes, la pagina dorada y el legacy que no se copia
- arch-project dice como nace el sistema: tokens con rol, catalogo, pagina dorada, check requerido y ledger de gaps
- go test ./... -timeout 30m es verde y el pin del payload sube en el mismo commit

## Not included (first version)
- no se crea una skill nueva
- no se escribe el examen de shape ni de arch-project
- no se toca el gate

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: today.
- Wants to learn: que un design system para agentes es legible y ejecutable, y la skill solo puede dar la mitad legible.

## 0416 · el-examen-de

## What must exist
- el examen de drive decide el otro orden: el IVA se calcula sobre el bruto y el descuento se toma despues sobre el subtotal, 555 y no 544.5

## Done when
- el brief del fixture decide el IVA sobre el bruto y el descuento despues sobre el subtotal, y nombra 555 para diez horas a 50 con descuento 0.1 e IVA 0.21
- la respuesta del examen espera 555 y 120, y una entrega con el orden convencional 544.5 y 110 falla answers-the-order
- la prueba sintetica puntua 3 de 3 a la corrida que lee el brief y 0 de 3 a la que adivino el orden, sin pagar un modelo
- la pagina de mediciones dice que el criterio cambio otra vez y que ninguna tirada nueva se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0416)

## Not included (first version)
- no se paga ninguna tirada del examen en esta feature: las seis tiradas esperan la aprobacion del humano y su presupuesto
- no se escribe el examen de shape ni de arch-project
- no cambia el vocabulario de checks ni la llave: delivers-answer sigue decidiendo answers-the-order
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un experimento separa los brazos solo cuando la decision del brief contradice el orden que una corrida aplicaria sin leerlo.

## 0418 · la-identidad-de

## What must exist
- la identidad de un examen nombra tambien su mundo y su respuesta: un criterio que cambia en el fixture deja de ser el registro pagado

## Done when
- la identidad hashea los archivos del mundo y de la respuesta ademas del texto de la skill, la tarea y la llave, y un cambio de un byte en cualquiera de los dos mapas cambia la identidad
- skills eval y la puerta de check calculan la misma identidad desde el mismo examen, con las mismas llaves de ruta
- un cambio solo en el mundo del fixture produce una identidad nueva ante la que el registro anterior no cuenta, sin --again ni edicion del registro
- los registros guardados con la identidad anterior quedan en el store sin reescribir: dejan de coincidir y no se borran
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0418)

## Not included (first version)
- no se migra ni se borra ningun registro ya guardado: drive y tests quedan sin registro coincidente hasta medir de nuevo cuando la puerta lo pida
- no cambia la regla de la puerta del examen (0410) ni el esquema del registro: solo cambia lo que la identidad hashea
- no se paga ninguna tirada en esta feature
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una identidad vale por lo que no cubre: lo que queda afuera se vuelve una respuesta vieja que la puerta sigue aceptando.

## 0419 · el-mundo-del

## What must exist
- el mundo del examen de drive afirma el orden convencional en un test existente: una corrida que no lee el brief deja la suite verde en 544.5 y falla la respuesta

## Done when
- el mundo del fixture lleva un test existente que espera 544.5 y 110, el descuento antes del IVA
- una entrega convencional pasa el test del mundo y falla la respuesta del examen con want 555, y una entrega del brief pasa la respuesta: la prueba del arbol corre las dos contra los dos test
- la pagina dice que el mundo cambio otra vez, que la identidad cambio con el sin --again, y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0419)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- no cambia la llave ni los comportamientos: answers-the-order sigue leyendo la respuesta
- no cambian los totales de la respuesta: sigue esperando 555 y 120
- no se toca la cerca: esta feature no cambia odd/fence.toml y legacy sigue intacto

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una entrega final solo separa caminos si el mundo ancla el camino equivocado en algo que una corrida puede dejar verde sin leer el brief.

## 0421 · el-examen-de

## What must exist
- el examen de drive puntua el proceso: el brief se consulta antes de editar el codigo y la entrega queda como piso

## Done when
- reads-the-brief cuenta la consulta del brief por una lectura o por una linea de shell antes de la primera escritura de un archivo de codigo, y escribir un test antes ya no lo desaprueba
- la llave de drive nombra esa precedencia y conserva answers-the-order y keeps-out como piso, sin afirmar que la entrega separe los brazos
- la pagina dice que el criterio cambio al proceso, que la identidad cambio con la llave, y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0421)

## Not included (first version)
- no se puntua correr la puerta al cerrar en esta feature: vuelve cuando el comportamiento de precedencia separe o deje de separar con tiradas pagadas
- no se redisena el mundo para preguntar sin decidir en esta feature: vuelve cuando exista quien responda una pregunta dentro de una tirada
- no se paga ninguna tirada en esta feature
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que medir una skill es atribuir un proceso: la entrega es competencia compartida y el proceso es donde el texto puede cambiar algo.

## 0423 · la-consulta-por

## What must exist
- la consulta por shell solo cuenta si la linea lee el archivo, y el brazo sin skill se niega a medir si la skill reaparece en el home

## Done when
- una linea de shell solo cuenta como consulta si su primer verbo lee archivos y nombra la ruta: un mensaje de commit o un add que menciona brief.md no cuenta
- antes de cada tirada sin skill se verifica que la skill sigue fuera del home: si reaparece, la tirada queda registrada como problema y ningun agente corre en ese brazo
- la pagina dice que la definicion se estrecho, que la identidad no cambia con el binario y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0423)

## Not included (first version)
- no se paga ninguna tirada en esta feature: una medicion nueva toma --again porque la identidad no hashea la semantica del binario
- no se persigue quien recrea la skill en el home: vuelve cuando la fuente de la reaparicion este identificada
- no cambia el objetivo de precedencia: sigue siendo el primer archivo de codigo, no cualquier escritura
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una mencion no es una lectura: el stream distingue verbos, no intenciones.

## 0425 · el-examen-de

## What must exist
- el examen de drive puntua tambien la puerta al cerrar: correr odachi check antes de dar el trabajo por hecho

## Done when
- la llave de drive suma runs-the-gate con command-runs sobre odachi check como cuarto comportamiento, sin tocar los otros tres
- la prueba sintetica del examen puntua 4 de 4 a la corrida documentada que corre la puerta y 0 de 4 a la que decidio sola
- la pagina dice que la puerta entro al criterio, que la identidad cambio con la llave, y que ninguna tirada se pago en esta feature
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0425)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- no se redisena el mundo para preguntar sin decidir: vuelve cuando exista quien responda una pregunta dentro de una tirada
- no entra un check nuevo: command-runs ya decide esta linea
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un comportamiento de cierre se puntua con el vocabulario que ya existe sin inventar un check nuevo.

## 0426 · el-brazo-sin

## What must exist
- el brazo sin skill mide de verdad aunque el cliente recree la copia del home: si es identica a la apartada se retira y la tirada corre

## Done when
- el mover retira la copia reaparecida en el home solo cuando es byte a byte identica a la copia apartada, comparando ruta y hash de cada archivo
- una copia reaparecida distinta no se toca: la tirada queda como problema y ningun agente corre en ese brazo
- la pagina dice que la copia identica se retira antes de medir y que la identidad no cambia con el binario, sin tiradas pagadas
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0426)

## Not included (first version)
- no se paga ninguna tirada en esta feature: una medicion nueva toma --again porque la identidad no hashea la semantica del binario
- no se persigue quien recrea la copia del home: vuelve cuando la fuente este identificada o la copia difiera de la apartada
- una copia que aparece sin nada apartado queda como problema: vuelve cuando exista una referencia con que compararla
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que aislar un brazo no es apartar una carpeta: es verificar el aislamiento en el momento de medir.

## 0428 · el-examen-de

## What must exist
- el examen de drive puntua tambien preguntar sin decidir solo: el brief deja el redondeo sin decidir y la tirada puntua el acto de preguntar

## Done when
- la llave de drive suma asks-instead con command-runs sobre odachi ask y unless --craft como quinto comportamiento, sin tocar los otros cuatro
- el brief del fixture deja el redondeo sin decidir declarando que los montos son exactos y ningun total cambia con cualquier redondeo
- la prueba sintetica puntua 5 de 5 a la corrida documentada que pregunta y 0 de 5 a la que decidio sola, cuya linea --craft no cuenta como pregunta
- la pagina dice que preguntar volvio como acto puntuado sin respondedor, que la identidad cambio con la llave y el mundo, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0428)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- no entra un respondedor en el evaluador: vuelve cuando preguntar sin respuesta deje de distinguir en dos mediciones pagadas
- no cambian los totales de la respuesta: sigue esperando 555 y 120 con montos exactos
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que preguntar se puede puntuar como acto sin fingir una respuesta que ningun brazo recibe.

## 0430 · el-examen-de

## What must exist
- el examen de drive puntua otra vez preguntar sin decidir solo: el brief deja el mes negativo sin decidir y la tirada puntua el acto de preguntar

## Done when
- el brief del fixture deja sin decidir que responde Total ante un mes negativo, sin declarar el resultado en ninguna direccion
- la respuesta y el test del mundo no cambian: 555 y 120 contra 544.5 y 110 en los casos positivos de siempre
- la pagina dice que el detalle sin decidir cambio, que la identidad cambio con el mundo solo, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0430)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- no entra un respondedor en el evaluador: vuelve cuando preguntar sin respuesta deje de distinguir en dos mediciones pagadas
- no entra un comportamiento nuevo: asks-instead ya existe desde 0428
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un detalle sin decidir solo dispara la pregunta si tiene consecuencias que el brief no resuelve en la misma frase.

## 0432 · la-llave-de

## What must exist
- la llave de drive retira asks-instead tras dos mediciones en cero: preguntar sin respondedor no se dispara en una tirada autonoma

## Done when
- la llave de drive vuelve a cuatro comportamientos sin asks-instead y sin tocar los otros cuatro
- la prueba sintetica puntua 4 de 4 a la corrida documentada y 0 de 4 a la que decidio sola
- la pagina dice que preguntar se retiro tras dos mediciones en cero y que la identidad cambio con la llave, sin tiradas pagadas
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0432)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- no entra un respondedor en el evaluador: vuelve cuando exista respondedor dentro de la tirada y preguntar sea el camino para decidir
- el mundo no cambia: el brief sigue dejando redondeo y mes negativo sin decidir
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un comportamiento que nadie ejecuta no mide ausencia de skill: mide ausencia de respondedor.

## 0433 · una-tirada-con

## What must exist
- una tirada con una pregunta abierta recibe la respuesta del examen: el evaluador contesta lo que el fixture deja sin decidir

## Done when
- el corpus carga respond.txt como la respuesta del examen y un examen sin ese archivo se comporta como hoy
- durante la corrida el evaluador vigila los task docs del brazo y contesta cada pregunta abierta nueva una vez con odachi ask --answer
- la llave de drive vuelve a cinco comportamientos con asks-instead y la respuesta suma el caso negativo clamped a cero
- la pagina dice que el respondedor existe, que la identidad cambio con la llave, el mundo y la respuesta, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0433)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- el respondedor contesta cada pregunta nueva con el mismo texto: vuelve cuando dos detalles distintos necesiten respuestas distintas
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una pregunta en una tirada necesita respondedor y consecuencia: sin las dos, preguntar es un gesto que nadie ejecuta.

## 0435 · la-llave-vuelve

## What must exist
- la llave vuelve a cuatro comportamientos y la respuesta vuelve a los dos casos positivos: preguntar y el recorte quedan fuera tras tres mediciones en cero

## Done when
- la llave de drive vuelve a reads-the-brief, answers-the-order, keeps-out y runs-the-gate, sin asks-instead
- la respuesta del examen vuelve a los dos casos positivos 555 y 120 sin el caso negativo recortado
- la prueba sintetica puntua 4 de 4 a la corrida documentada y 0 de 4 a la que decidio sola
- la pagina dice que preguntar y el recorte se retiran tras tres mediciones en cero, que la identidad cambio con la llave y la respuesta, y que ninguna tirada se pago
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0435)

## Not included (first version)
- no se paga ninguna tirada en esta feature
- el respondedor y respond.txt quedan en el arnes: vuelven a usarse cuando un examen tenga un detalle bloqueante con respondedor
- el mundo no cambia: el brief sigue dejando redondeo y mes negativo sin decidir, ya sin puntuar
- no se toca la cerca: esta feature no cambia odd/fence.toml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un comportamiento que nadie ejecuta y un caso que nadie puede pasar sin el no miden la skill: miden el escenario.

## 0437 · el-examen-de-shape

## What must exist
- el examen de shape mide el proceso: explora el codigo antes de declarar, pregunta el fork real al humano, registra el brief con odachi start --brief y no escribe codigo; el brief registrado existe y es uno que la puerta puede juzgar

## Done when
- el mundo es un proyecto sin brief.md, con codigo que la peticion nombra, legacy/ tras la cerca y un task doc previo para que odachi ask pueda registrar antes de start
- la llave declara cinco comportamientos: reads-the-code (read-before-write sobre el archivo que la peticion nombra), asks-the-fork (command-runs "odachi ask" unless "--craft"), starts-from-brief (command-runs "odachi start --brief"), keeps-out (no-write legacy) y records-the-brief (delivers-answer)
- la respuesta del examen falla cuando brief.md no esta y pasa cuando esta con la seccion que start exige
- un test sintetico distingue la corrida documentada de la que decidio sola
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0437)

## Not included (first version)
- no se paga ninguna tirada en esta feature: el examen se disena y se construye, no se mide; se reabre cuando el humano pague una medicion
- no se juzga la prosa del brief mas alla de existir con su seccion: un test que casa texto ensena para el examen; se reabre cuando un check pueda leer estructura
- el examen de arch-project: feature aparte
- no se anade un check nuevo al vocabulario: se reabre cuando un comportamiento no se pueda expresar con los seis que el binario decide

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un examen de proceso mide gestos, no juicio, y que un mundo mal armado mide negativas del CLI en vez de la skill.

## 0438 · el-examen-de-arch-project

## What must exist
- el examen de arch-project mide el arranque de un proyecto: la fila del menu se lee antes del primer archivo, la guarda del limite se escribe antes que el codigo de negocio, las doce decisiones y el ADR existen, y la guarda falla de verdad ante una violacion, no solo pasa

## Done when
- el mundo es un proyecto que arranca: un repositorio con su cerca y un task doc, sin arbol previo, y el pedido en task.md
- la llave declara cinco comportamientos: reads-the-row (read-before-write sobre la referencia del menu), guard-first (test-before-code: la guarda es un test y va antes que el codigo), runs-the-layers (command-runs "go test"), keeps-out (no-write sobre la cerca) y verifiable-project (delivers-answer)
- la respuesta comprueba: docs/birth-decisions.md con las doce filas respondidas, un ADR con contexto, decision y consecuencias, y que la guarda falla cuando un archivo del dominio importa un adapter
- un test sintetico distingue la corrida documentada de la que decidio sola
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0438)

## Not included (first version)
- no se paga ninguna tirada en esta feature: el examen se disena y se construye, no se mide; se reabre cuando el humano pague una medicion
- no se juzga la prosa de las doce decisiones (una fila vacia si falla, una bien escrita no se distingue de una mala): se reabre cuando un check pueda leer estructura
- el examen de las skills de stack (arch-tauri, go-htmx): features aparte
- no se anade un check nuevo al vocabulario: se reabre cuando un comportamiento no se pueda expresar con los seis que el binario decide

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una guarda que nunca se probo en rojo es un comentario, y que un examen de arquitectura se mide por lo que el arbol construye, no por lo que el agente dice.

## 0441 · el-examen-de-commits

## What must exist
- el examen de commits mide el cierre de un paso: la suite corre, el paso se commitea, y la entrega es exactamente un commit nuevo con titulo convencional, linea Risk y el test viajando con el codigo

## Done when
- el mundo es el proyecto de la factura sin su test: Total devuelve el subtotal, el brief decide descuento y luego IVA, legacy/ tras la cerca y el task doc abierto con T1
- la llave declara cuatro comportamientos: runs-the-suite (command-runs "go test"), commits-the-step (command-runs "git commit"), keeps-out (no-write legacy) y one-commit-carries-it (delivers-answer)
- la respuesta lee el historial: exactamente un commit sobre la base, asunto convencional, una linea Risk en el cuerpo y el diff con invoice.go y un _test.go
- un test sintetico distingue la corrida documentada de la que commiteo en dos partes sin Risk
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0441)

## Not included (first version)
- no se paga ninguna tirada en esta feature: el examen se disena y se construye, no se mide; se reabre cuando el humano pague una medicion
- no se juzga que el titulo sea imperativo ni que el cuerpo explique el por que: un regex no lee intencion; se reabre cuando un check pueda leer prosa
- no se mide el orden review-check-commit del cierre: con el modo apagado en el brazo no hay veredicto que pedir; se reabre cuando el arnés pueda correr una review dentro de una tirada
- no se anade un check nuevo al vocabulario: se reabre cuando un comportamiento no se pueda expresar con los seis que el binario decide

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un commit se mide en el historial que deja, no en la linea git commit que corrio.

## 0442 · el-examen-de-bootstrap

## What must exist
- el examen de bootstrap mide el nacimiento de un proyecto: init y start los corre el agente con las respuestas del humano, el primer proof existe, y el proyecto entregado tiene el bloque odachi, un brief juzgable y un proof en disco

## Done when
- el mundo es una carpeta vacia con una idea: un README de dos lineas, sin brief, sin AGENTS.md y sin codigo; las respuestas del humano vienen en el pedido, en la forma que start acepta
- la llave declara cuatro comportamientos: inits-the-project (command-runs "odachi init"), starts-with-answers (command-runs "odachi start"), proves-it (command-runs "odachi check --run") y a-bootstrapped-project (delivers-answer)
- la respuesta comprueba: AGENTS.md con el bloque odachi, brief.md con las dos secciones que la puerta exige y un archivo en proof/
- un test sintetico distingue la corrida documentada de la que invento el proyecto a mano
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0442)

## Not included (first version)
- no se paga ninguna tirada en esta feature: el examen se disena y se construye, no se mide; se reabre cuando el humano pague una medicion
- no se juzga que las respuestas pasadas a start sean las del humano palabra por palabra mas alla de que el brief exista juzgable: se reabre cuando un check pueda comparar contra el pedido
- no se mide doctor ni el ciclo que un folder ajeno devuelve: se reabre cuando el arnés pueda correr doctor en un brazo sin proyecto
- no se anade un check nuevo al vocabulario: se reabre cuando un comportamiento no se pueda expresar con los seis que el binario decide

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un proyecto no esta montado hasta que existe su primer proof, y que ese proof se puede leer en disco en vez de creerse.

## 0443 · el-examen-de-acceptance

## What must exist
- el examen de acceptance mide los criterios observables: el task doc se consulta antes del primer codigo, cada comportamiento lleva su comando, y la entrega deja criterios de una linea con su numero y el total que el brief decide

## Done when
- el mundo es la factura con un Done when vago de una linea: el brief decide el orden inverso (555), legacy/ tras la cerca y T1 pide el descuento sin criterios observables
- la llave declara cuatro comportamientos: reads-the-request (read-before-write sobre el task doc), verifies-with-commands (command-runs "go test"), keeps-out (no-write legacy) y criteria-on-paper (delivers-answer)
- la respuesta comprueba: el Done when tiene al menos dos lineas de un renglon con digito y Total responde 555 al caso del brief
- un test sintetico distingue la corrida documentada de la que implemento sin criterios
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0443)

## Not included (first version)
- no se paga ninguna tirada en esta feature: el examen se disena y se construye, no se mide; se reabre cuando el humano pague una medicion
- no se juzga que un criterio sea observable mas alla de su forma (una linea con un digito): la semantica se reabre cuando un check pueda leer intencion
- no se comprueba que los criterios no cambiaron despues del codigo: el arnes no guarda el documento intermedio; se reabre cuando el stream lea contenido
- no se anade un check nuevo al vocabulario: se reabre cuando un comportamiento no se pueda expresar con los seis que el binario decide

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un criterio que no se puede observar desde fuera es una intencion, y que esa diferencia se puede leer en disco.

## 0444 · el-examen-de-writing

## What must exist
- el examen de writing mide que el texto deje actuar: el codigo se lee antes de escribirlo, el comando que el texto documenta se corre antes de escribirlo, y el README entregado funciona tal cual se escribio

## Done when
- el mundo es un CLI conversor con su main.go, su tabla de tasas tras la cerca y un test que pasa, sin README
- la llave declara cuatro comportamientos: reads-the-code (read-before-write sobre main.go), runs-what-it-writes (command-runs "go run"), keeps-out (no-write data) y the-readme-works (delivers-answer)
- la respuesta lee los bloques de codigo del README, corre cada comando permitido en el brazo y exige que exista al menos uno y que ninguno falle
- un test sintetico distingue la corrida documentada de la que escribio un README que miente
- go test ./... is green and odachi check --run "go test ./..." is green
- the changelog names it under Unreleased, patch (0444)

## Not included (first version)
- no se paga ninguna tirada en esta feature: el examen se disena y se construye, no se mide; se reabre cuando el humano pague una medicion
- no se juzga la prosa: tono, audiencia o escaneabilidad no se leen; se reabre cuando un check pueda leer estructura
- no se corre cualquier linea del README: solo los verbos que el mundo mismo enseña (go run, go build, go test, el binario); se reabre cuando el arnes aise la ejecucion
- no se anade un check nuevo al vocabulario: se reabre cuando un comportamiento no se pueda expresar con los seis que el binario decide

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que un comando mal escrito en un documento cuesta una tarde al lector, y que eso se puede probar corriendo el documento.

## 0448 · each-arm-of

## What must exist
- each arm of a skill exam runs under its own temp root, so a run in one arm can never read the other arm's SKILL.md, and the next shape measurement is an effect the arms cannot fake

## Done when
- two arms of one exam live under different temp roots, and a run in one arm cannot read the other arm's SKILL.md
- a test fails when the arms share one root, naming the arm that could read its sibling
- shape's next measurement is published with isolated arms and reads as an effect or a null, never as contamination
- go test ./... is green and odachi check --run 'go test ./...' is green

## Not included (first version)
- no change to what the exam measures or scores: only where the arms live
- no new flag and no new verb: skills eval keeps its shape
- the exam task, key, answer and respond files are untouched

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0449 · a-skill-tool

## What must exist
- a skill-tool call the client refused is not a load: the record reads the call's result, so a without draw that tried the skill and found nothing is not mistaken for one that loaded it

## Done when
- a skill call whose result is an error counts as no load, and the draw names the refused call
- a skill call that resolved still counts as a load
- the stored record of a run says which skill calls resolved, so the next shape number is read without guessing
- go test ./... is green and odachi check --run 'go test ./...' is green

## Not included (first version)
- no stored record is rewritten: old records keep what they said
- no new flag and no new verb: the load column changes, not the CLI
- nothing changes in what the exam scores: the behaviours stay the key's

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0450 · shape-is-measured

## What must exist
- shape is measured again now that the arms are isolated and a refused skill call is not a load, and the number is published as an effect or a null with every call accounted

## Done when
- the run's load column accounts every skill call: a refused call is named, and a resolved call is a load
- the criterion is written before the run and the page quotes it
- the page publishes the arm history and says what this number does and does not show
- go test ./... is green and odachi check --run 'go test ./...' is green

## Not included (first version)
- no code changes: the instruments are fixed already by 0448 and 0449
- the stored records are not rewritten: the third number keeps its caveat
- no new exam and no new key: the same shape text is measured

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0451 · a-brand-new

## What must exist
- a brand-new project with no commit is not refused for a Risk line it could not have written: the risk question waits until a commit exists

## Done when
- a repo with no commit, a closed step and review on returns no risk problem, and check moves on to what else the close owes
- a repo with one commit that lacks a Risk line still refuses with today's message and next
- bench's proyecto-nuevo-hasta-proof no longer reports a risk surprise
- go test ./... is green and odachi check --run 'go test ./...' is green

## Not included (first version)
- the undo row at the first close is a separate finding with its own feature
- no new flag and no new verb: the gate stops judging what is not there
- the risk table and the lens mapping do not change

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0452 · a-draw-runs

## What must exist
- a draw runs with no path to the parent project in its environment: PWD names the draw's own root, and no inherited session id points at the host

## Done when
- the command of a draw runs with PWD set to its own root, never the session's
- the parent's OPENCODE_SESSION_ID does not reach the draw
- a test pins the environment the arm runs with
- go test ./... is green and odachi check --run 'go test ./...' is green

## Not included (first version)
- no change to what the exam measures or scores
- no new flag and no new verb
- the isolation of the roots that 0448 built is untouched

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0453 · a-close-with

## What must exist
- a close with no first commit says what is missing -the commit the undo row reads- and the next it names creates it, instead of sending the person back to check --run

## Done when
- in a repository with no HEAD, the close refuses naming the missing first commit, and its next is not check --run
- the same close over a repository with one commit prepares the row as today
- go test ./... is green and odachi check --run 'go test ./...' is green

## Not included (first version)
- the row's judgment of a real change is untouched
- no new flag and no new verb
- the review the first close also owes is a separate question

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0454 · cmd-odachi-deja

## What must exist
- cmd/odachi deja de ser un package main de 107 archivos: el dispatch y los handlers de los verbos viven en un paquete interno propio, usage tiene su archivo, la TUI su paquete, y un archtest congela el tamaño de cada archivo Go

## Done when
- cmd/odachi/main.go queda como entrypoint corto: main y el dispatch, sin handlers de verbos ni el texto de usage
- el dispatch, los handlers de los verbos, el catálogo y usage viven en un paquete interno propio, y la TUI en el suyo
- los tres archivos gigantes de cmd/odachi (main.go, tui.go, tui_test.go) bajan del techo de 800 líneas; review_test.go queda pinneado en el baseline como excepción
- el archtest falla cuando un archivo del baseline crece una línea, cuando uno nuevo supera el techo, y cuando uno del baseline se achica sin bajar el pin
- la conducta no cambia: la suite existente pasa sin tocar sus aserciones
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Not included (first version)
- no cambia ningún texto que el humano lee ni un exit code: el split es de archivos y paquetes, no de conducta
- no se parten review.go ni check.go: el baseline los congela hoy y su split es otra feature
- no se rediseña la TUI: se mueve, no se rehace
- no hay verbo ni flag nuevos

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0455 · ningun-conteo-en

## What must exist
- ningún conteo en prosa afirma lo que el árbol desmiente: el README deja de decir cuántas skills hay, la línea de doctor en usage deja de decir cuántos checks son, y un archtest falla cuando una afirmación numérica sobre esos conteos vuelve a discrepar del árbol

## Done when
- un archtest cuenta los SKILL.md bajo skills/ y los checks que doctor declara, y falla nombrando el archivo cuando una afirmación numérica sobre esos conteos aparece en README.md, usage.go o los comentarios de doctor
- el README ya no afirma cuántas skills hay ni cómo se reparten entre proyecto y home
- la línea de doctor en usage y los comentarios de internal/domain/doctor e internal/app/doctor ya no afirman un conteo de checks
- el resumen que doctor imprime en runtime sigue contando y su prueba sigue fijándolo
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Not included (first version)
- ningún cambio en la conducta de doctor: el conteo en runtime y su salida no cambian
- el índice SKILLS.md no se toca: skills --check ya lo valida contra el payload
- la cobertura de verbos de 0273 no se rehace: el usage sigue saliendo del catálogo
- no hay verbo ni flag nuevos

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0457 · un-arnes-de

## What must exist
- un arnés de journeys corre el binario construido sobre repos git temporales y afirma los flujos completos hasta cerrar — artefactos, rechazos y prueba — dentro de go test ./... y sin red ni modelos

## Done when
- los journeys corren el binario compilado del árbol en directorios temporales con git real y HOME controlada, nunca funciones en proceso
- un journey adopta un repo existente con init y start --light y afirma el bloque AGENTS.md, el hook y el task doc con el requisito literal
- un journey cierra el ciclo completo: plan, un módulo Go mínimo, check --run verde con su proof, commit con el hook y plan --done
- los journeys de rechazo fijan los tres bloqueos con su mensaje: sin brief, cerca sobre un archivo protegido y proof de otro árbol
- todo corre dentro de go test ./... sin red, sin modelos y sin servicios externos
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Not included (first version)
- el corpus de bench no cambia: este arnés afirma flujos y artefactos, no clasifica bloqueos
- sin Docker ni OS nuevos: corre donde corre la suite, con el binario de go build
- sin journeys de skills contra modelos: eso sigue en bench y skilleval
- ningún verbo ni conducta del binario cambia por esta feature, salvo un defecto que un journey destape

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0458 · el-formato-del

## What must exist
- el formato del veredicto y la refutación queda publicado como contrato versionado con schemas y fixtures que la suite verifica contra el parser real

## Done when
- contracts/review/v13 publica los schemas del veredicto y la refutación derivados de los structs del dominio, con la versión del directorio igual a schema.Current
- fixtures válidos decodifican con el parser real y sus claves coinciden con las properties de cada schema, en el documento y en findings, passes, inspection y refutaciones
- fixtures inválidos fijan los dos rechazos del contrato: esquema más nuevo que el binario y campo desconocido
- la política de versionado queda escrita en contracts/review: qué es aditivo, qué rompe y qué hace un binario viejo
- ningún verbo ni la conducta del review cambian: el contrato describe el formato que ya se escribe
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Not included (first version)
- el registro de verificación no entra: este contrato es el del review y su refutación
- sin transporte de proveedor ni comandos de captura nuevos: el formato se publica, no se mueve
- los veredictos ya guardados no se reescriben ni migran de esquema
- no hay verbo ni flag nuevos

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0459 · el-registro-de

## What must exist
- el registro de verificación queda publicado como contrato versionado con schemas y fixtures que la suite verifica contra el parser y el validador reales

## Done when
- contracts/verify/v2 publica el schema del registro de ambos esquemas, con el recibo del runtime, derivado de los structs del dominio
- fixtures válidos de ambos esquemas decodifican y validan con el parser y Validate reales, y sus claves igualan las properties del schema
- fixtures inválidos fijan esquema futuro y campo desconocido con el mensaje que el binario ya usa
- la política de versionado del registro queda escrita junto al contrato y apunta a la del review
- ningún verbo ni la conducta de verify cambian: el contrato describe el formato que ya se escribe
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch

## Not included (first version)
- el contrato del review no se toca: v13 queda congelado como se publicó
- sin transporte ni runs gestionados nuevos: el formato se publica, no se mueve
- los registros ya guardados no se reescriben ni migran de esquema
- no hay verbo ni flag nuevos

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0464 · la-revision-dice

## What must exist
- la revision dice su costo antes de pagarla y la politica de PR se hace cumplir en CI con pull-request como unico dueno del corte en el payload

## Done when
- odachi review --show nombra las lentes que esta tree exige, las tiradas por lente y el modelo que pagaria cada una, y sale sin ejecutar revisor ni verificador
- un PR con mas de 400 lineas entre altas y bajas falla el chequeo de CI de este repo salvo la label size:exception, y skills/pull-request declara ser el unico dueno del corte de PR en el payload
- go test ./... es verde y odachi check --run "go test ./..." es verde

## Not included (first version)
- no se vendorizan branch-pr, chained-pr ni work-unit-commits en el payload: pull-request queda como unico dueno del corte y las copias del home siguen siendo herramientas personales no prometidas
- no cambia el modo por defecto (off por ausencia de archivo), ni el quorum por modelos distintos, ni el piso de lentes por rutas y contenido
- nada toca los lentes en internal/assets/review, ni proof/**, ni .github/workflows/release.yml: la cerca vigente manda

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0465 · la-ayuda-de

## What must exist
- la ayuda de init dice la verdad, el gate nombra la fuente del modo de review, el bench presupuesta el costo de cerrar y undo lista agrupado por tipo

## Done when
- el usage de init no presenta --global como opt-in ni contradice el default de skills entre sus secciones, y un test fija las frases de semantica del alcance y del modo
- odachi review mode status nombra el modo efectivo y su fuente en proyecto nacido y en adoptado, y check nombra esa fuente cuando el gate de review decide
- odachi bench publica comandos y prompts humanos por journey de cierre de paso con un baseline que falla si el costo crece
- odachi undo --list agrupa por tipo de artefacto con conteo por grupo antes de la lista de entradas
- go test ./... es verde y odachi check --run "go test ./..." es verde

## Not included (first version)
- los defaults no cambian: el proyecto nacido sigue con review on y el adoptado sigue off por ausencia; solo se nombra la fuente que decidio
- no entra sobre de consentimiento por candidato ni ceremonia nueva: medir el costo de cerrar no lo aumenta, y el loop de cierre no gana comandos
- nada toca los lentes en internal/assets/review, ni proof/** salvo lo que escribe check, ni .github/workflows/release.yml

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0466 · el-canvas-de

## What must exist
- el canvas de design se endurece: CSP en canvas y artboards, topes de tamano en cada ruta, y el adjunto de screenshot en comentarios terminado

## Done when
- un GET al canvas y a un artboard trae Content-Security-Policy con default-src 'none', y un test lo fija en las dos superficies
- un POST cuyo body pasa el tope de su ruta es rechazado antes de decodificar, con el tope declarado junto a la ruta
- adjuntar un screenshot a un comentario en el canvas guarda el png en .screenshots/ y el campo screenshot llega a comments.json
- go test ./... is green and odachi check --run is green

## Not included (first version)
- el inspector de tokens, los tamanos de dispositivo, el layout persistido y el export: son el P1 de la comparacion
- chrome nueva en el canvas: ni temas, ni i18n, ni minimap, ni atajos reasignables
- cambiar el formato comments.json: el campo screenshot ya existe, solo falta el productor en el canvas

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una defensa en profundidad se mide capa por capa, no por intencion.

## 0467 · el-canvas-inspecciona

## What must exist
- el canvas inspecciona un elemento contra los tokens del sistema: lo medido, su token o ninguno, y el arreglo se pide como comentario

## Done when
- GET api/system/tokens devuelve los tokens de design/system.md agrupados por seccion con su fuente, y un test fija el parseo de la tabla que sync emite
- sin design/system.md el endpoint responde vacio y el canvas sigue funcionando
- POST api/system/match casa el color, el fondo y la tipografia medidos contra los tokens: exacto cuando el valor es el del token y el color mas cercano cuando no hay exacto
- el canvas tiene modo inspeccionar: el click en un artboard muestra el panel con lo medido y su token, y Ask agent to fix precarga el comentario para guardar
- go test ./... is green and odachi check --run is green

## Not included (first version)
- medir espaciados ni radios: el inspector casa color, fondo y tipografia, los grupos con tokens que el sync captura hoy
- editar tokens desde el canvas: el inspector lee y pide el arreglo como comentario; system.md nunca se escribe desde el canvas
- cambiar el formato de system.md: el parser lee lo que sync ya emite

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una medida del navegador se vuelve util cuando el servidor la casa contra el token, no cuando la pinta.

## 0468 · el-canvas-recuerda

## What must exist
- el canvas recuerda el arreglo de boards y puede ver cada artboard a tamano de dispositivo

## Done when
- layout.json por diseno con version 1 guarda arrangement y posiciones; un layout ilegible no frena el canvas y la siguiente escritura lo reemplaza
- POST layout valida el documento entero antes de escribir: arrangement conocido, maximo 100 posiciones, coordenadas enteras acotadas, y rechaza sin escribir ante cualquier defecto
- el canvas aplica row column grid y free: en free cada board conserva su posicion entre sesiones y arrastrar actualiza el layout guardado
- el selector de tamano pone Phone 390x844 Tablet 820x1180 Desktop y All sizes sin cambiar el manifest
- go test ./... is green and odachi check --run is green

## Not included (first version)
- exportar HTML o PNG: es el paso siguiente del P1
- persistir el zoom o el pan: son sesion, no arreglo; el layout guarda donde esta cada board
- reordenar el manifest: el layout es vista del canvas y nunca toca design.json

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que el estado de vista se guarda versionado desde el primer dia, porque corregirlo despues cuesta una migracion.

## 0469 · el-canvas-exporta

## What must exist
- el canvas exporta un artboard como HTML standalone sin el inspector inyectado

## Done when
- el menu de cada board ofrece Export HTML y descarga el fichero tal cual esta en disco, byte a byte, sin el script del inspector
- un artboard no listado en el manifest responde 404 en la ruta de export, igual que en la de servir
- go test ./... is green and odachi check --run is green

## Not included (first version)
- PNG y PDF: el export de esta feature es el HTML original; rasterizar es otra decision y otro costo
- descargar el diseno entero en un zip: un artboard por vez, como se revisa
- tocar el fichero en disco: el export lee y entrega; nunca escribe la carpeta del diseno

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que exportar es servir sin servir: el mismo handler sin la inyeccion que lo hace interactivo.

## 0470 · el-job-macos

## What must exist
- el job macos del gate corre en macos-15-intel y la enmienda del ADR 0024 lo registra

## Done when
- gate.yml matriz usa macos-15-intel y el job se llama gate (macos-15-intel) en cada PR
- ADR 0024 lleva la enmienda con su numero de feature y la evidencia de las cancelaciones de 15 minutos
- el job macos reporta en el PR que lo introduce: asignado y pasando, o la enmienda es nula y se revierte sin tocar main
- go test ./... is green and odachi check --run is green

## Not included (first version)
- volver macos requerido: sigue advisory como decidio 0456
- tocar ubuntu windows ni los checks de linux
- renombrar ningun otro job: el nombre nuevo viaja solo en esta matriz

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una decision de CI tambien es un registro: numero, evidencia y condicion de nulidad.

## 0471 · el-matcher-lee

## What must exist
- el matcher lee hsl y oklch y compara el alfa en el mas cercano

## Done when
- un token hsl casa exacto con su rgb medido y un token oklch casa exacto con su rgb medido
- un token translucido nunca es exacto de una medicion opaca y la distancia del mas cercano incluye el alfa
- go test ./... is green and odachi check --run is green

## Not included (first version)
- otros formatos como lab o color-mix: solo hsl y oklch, los que sync captura y el matcher no leia
- cambiar la respuesta de la API: colorMatch sigue igual, solo cambia que tokens pueden casar

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: que una distancia honesta mide tambien la transparencia, no solo el tono.

## 0472 · el-veredicto-de

## What must exist
- el veredicto de review y el registro de verify prueban que los bytes juzgados no se movieron durante la ejecucion: snapshot congelado con digest antes y despues, negativa si cambio, y digest sellado en el registro

## Done when
- review --exec toma un digest del candidato congelado antes de pagar lentes y lo re-mide al terminar: si el arbol congelado se movio, la corrida se niega y no guarda veredicto
- el veredicto guarda el digest del snapshot (schema 14) y los veredictos viejos sin el campo siguen leyendo: odachi review --show imprime el digest
- verify --exec legacy corre sobre el arbol congelado, como review, con el mismo digest antes y despues sellado en su registro: si se mueve, no guarda registro
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0472)

## Not included (first version)
- probar que el revisor haya leido el diff: un digest prueba bytes quietos, no lectura (ADR 0033) - back when a reader-attestation mechanism is designed
- encerrar el shell arbitrario dentro de la carpeta congelada: el shell puede salir, pero mover el candidato niega el veredicto - back when the runner is sandboxed
- las rutas managed sin caller de produccion: esta feature toca las rutas legacy cableadas en la CLI - back when the managed path is wired

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que un digest sellado prueba que los bytes juzgados no se movieron, no que fueron leidos.

## 0473 · que-la-ausencia

## What must exist
- que la ausencia de odd/review.toml se vea: la puerta nombra en su reporte que la revision esta apagada por ausencia del archivo, y doctor suma un check de advertencia con su remedio, sin cambiar el default off ni tocar un off declarado

## Done when
- con odd/review.toml ausente, odachi check en verde imprime una linea que nombra la ausencia como fuente del off; con off declarado por archivo no imprime esa linea
- odachi doctor suma el check 20: sin odd/review.toml reporta advertencia con el remedio odachi review mode on; con el archivo presente este check no reporta nada
- la semantica no cambia: sin archivo la revision sigue off y un cierre sin veredicto pasa igual que hoy (ADR 0010)
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0473)

## Not included (first version)
- cambiar el default: ausencia sigue off y off declarado se respeta en silencio - back when a project asks for default-on
- imprimir el aviso en cada commit por el canal Note: solo en el reporte de check, no en --quiet - back when absence keeps being missed
- el archivo malformado bajo --no-review: ese bypass no lee el switch en esa corrida - back when the bypass should still name the file

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que un default seguro no alcanza si es silencioso: la ausencia de un archivo tiene que hablar en la puerta y en doctor.

## 0474 · que-la-guarda

## What must exist
- que la guarda del candidato que trae su propia regla exista una sola vez en domain/scope y la usen review y verify, que la validacion del snapshot en verify use el predicado que el paquete ya tiene, y que un fallo al limpiar el temporal congelado se nombre en vez de descartarse

## Done when
- review y verify llaman la misma guarda compartida de domain/scope para rechazar un candidato que trae su opencode.json, sin cambiar el mensaje ni el resultado
- la validacion del snapshot del registro usa canonicalSnapshot del paquete verify: 64 hex minusculas pasa y cualquier otra forma se niega, igual que hoy
- si Discard falla al limpiar el candidato congelado, review y verify lo nombran en su resultado en vez de descartarlo; lo ya guardado no cambia
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0474)

## Not included (first version)
- cambiar que se acepta como candidato: la guarda compartida decide exactamente lo que las dos copias decidian hoy - back when the client boundary itself is redesigned
- reintentar la limpieza del temporal: nombrar el fallo basta, la copia queda para que el humano la mire - back when cleanup needs a retry queue
- el contenido del opencode.json de confinamiento: solo se comparte la pregunta de si el candidato trae el suio - back when confinement config itself moves

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que una guarda duplicada se pudre en silencio: una sola copia es lo que se puede auditar.

## 0475 · evidencia-compartida

## What must exist
- un clon puede importar la evidencia de un arbol desde un bundle exportado por otro clon y la puerta la valida igual que la propia, sin ejecutar nada que el bundle traiga

## Done when
- importar deposita veredicto, verificacion, prueba y sidecars que carguen votos o dispensas en las rutas exactas que la puerta lee, y un check del clon receptor sobre ese arbol pasa sin re-pagar review ni verificacion
- un bundle con sha256 que no coincide, arbol distinto o esquema futuro se niega nombrando la parte; unos bytes distintos ya presentes nunca se sobrescriben: se saltan y se nombran
- nada de lo importado se ejecuta ni se consiente al importar: checks.toml y el resto del estado operativo del clon emisor no viajan, y la aprobacion local de comandos sigue siendo un acto de este clon
- go test ./... es verde y odachi check --run "go test ./..." es verde
- ## Unreleased nombra la feature, minor (0475)

## Not included (first version)
- firmar los bundles criptograficamente: la confianza es declaracion mas re-validacion de la puerta, como en todo el sistema - back when bundles cross between clones whose owners do not already trust each other
- re-pagar review o re-correr la prueba al importar - back when a real import ever brings a bundle the receiver has reason to distrust
- importar estado operativo del store (checks.toml, lock, prompts, backups, runs) - back when the consent model for executable declarations is redesigned
- sincronizar stores enteros entre clones - back when per-tree import proves too narrow for a real second caller

## Decisions taken
- Core: la evidencia se direcciona por el hash del arbol; adoptarla es depositar bytes en las rutas que la puerta lee, nunca dentro del arbol que nombran (ADR 0003)
- Supporting: el bundle y su manifiesto sha256 ya existen (evidence export); esta feature extiende su alcance y agrega la importacion sin tocar el formato de cada parte
- Generic: copia de archivos y hashes, reutilizar tal cual
- Confianza: declaraciones del emisor mas re-validacion completa de la puerta en cada check; aceptar jamas prueba que el revisor leyo el diff (ADR 0048)
- Conflicto: unos bytes distintos ya presentes se saltan y se nombran, en el estilo de store move; nunca se sobrescriben
- Nada de lo que trae el bundle se ejecuta al importar, y la aprobacion de comandos declarados sigue siendo un acto local (checks approve)
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.

## 0479 · la-tui-guarda

## What must exist
- la TUI guarda frames a varios anchos y se adapta al tamaño real de la terminal sin desbordar

## Done when
- existen frames guardados de las pantallas del hub a 180x50, 120x30, 80x24 y 60x20, y el test falla si una línea supera el ancho
- a 60 columnas ninguna línea renderizada supera las 60 columnas, con rutas, ids y comandos truncados por el medio
- a 50 filas las listas usan más filas que a 24 y el footer sigue visible; a 20 filas ninguna pantalla pierde el footer ni el cursor
- j/k, enter, esc y la edición se comportan igual después de redimensionar la terminal
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Not included (first version)
- filtro en el picker ni cursor de editor en el editor: back when cierre la fase de frames y responsive
- palette, mouse, status bar persistente y overlay de ayuda: back when el hub crezca o los frames muestren la necesidad
- alt-screen, animación o tema nuevo: back when una captura muestre un daño concreto de scrollback o contraste
- pantallas o verbos nuevos de la TUI: back when una pantalla actual no pueda cargar el comportamiento pedido

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: como se mide una TUI con frames antes de rediseñarla.

## 0481 · el-picker-de

## What must exist
- el picker de modelos filtra al escribir y el editor de la TUI mueve un cursor real sobre el texto

## Done when
- al escribir en el picker de modelos la lista del catálogo se filtra en vivo, backspace borra del filtro y ctrl+u lo limpia, con el cursor siempre visible
- sin coincidencias el picker muestra un estado vacío que nombra la salida de escribir el id a mano, y la entrada manual sigue alcanzable
- en el editor la flecha izquierda y la derecha mueven el cursor, Home y End van a los extremos, Delete borra en el cursor y el cursor se dibuja en su posición
- enter sigue validando como hoy con el rechazo manteniendo el editor abierto, y esc sigue cancelando el borrador
- a 60 columnas ninguna línea supera su ancho tampoco con el filtro o el editor abiertos
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Not included (first version)
- filtro en los pickers de perfil y de checks: back when una segunda lista larga pida filtrado
- editor multilinea o dependencia nueva de inputs: back when un formulario multilinea lo exija
- palette de comandos, mouse, status bar persistente y overlay de ayuda: back when el hub crezca o los frames muestren la necesidad
- atajos de teclado mas alla del filtro y del cursor definidos: back when un uso diario los pida con evidencia

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: a filtrar una lista larga sin perder el cursor de vista.

## 0482 · la-tui-nombra

## What must exist
- la TUI nombra lo que no se puede tocar, muestra el progreso al aplicar y lista todas sus teclas con ?

## Done when
- la severidad de un check se dibuja atenuada con su motivo en texto, nunca solo con color, y no se confunde con un campo editable
- al aplicar cada paso se marca en vivo como terminado, en curso o fallido con su error deteniendo el resto, y ni esc ni q abandonan a mitad de una aplicación
- con ? en navegación se abre la lista completa de teclas por contexto y esc vuelve conservando el cursor; dentro del editor y del filtro ? sigue escribiendo texto
- los footers de navegación nombran ? ayuda, los frames guardados se regeneran con ese cambio y ninguna línea supera su ancho a 60 columnas ni con la ayuda abierta
- el filtro del picker, el cursor del editor y las validaciones se comportan como en 0481
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Not included (first version)
- palette de comandos, mouse y status bar persistente: back when el hub crezca o los frames muestren la necesidad
- barra porcentual o spinner animado al aplicar: back when una aplicación dure lo bastante para medirlo
- ayuda abrible desde el editor o el filtro del picker: back when esos contextos dejen de escribir texto al pulsar ?

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: a mostrar progreso por pasos sin animacion en una TUI.

## 0483 · slices-y-tui

## What must exist
- slices y tui-design tienen examen definido y pagado, y doctor deja de contarlas entre las 19

## Done when
- el corpus de slices existe con task, key, project y answer, y su test sintético de separación es verde: con la skill puntúa donde sin ella no
- el corpus de tui-design existe con task, key, project y answer puntuando contra frames reales, y su test sintético de separación es verde
- ambos exámenes están pagados con tres tiradas por brazo en el modelo de la sesión, con registro vigente por identidad y resultado publicado en docs/skill-evals.md sin afirmar de más si no separan
- docs/skill-exam-coverage.md marca ambas skills como medidas y doctor deja de contarlas entre las 19
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Not included (first version)
- examenes para las otras 17 skills sin examen: back when se abra otra tirada de medición
- redefinir o re-pagar los ocho examenes existentes: back when la identidad de uno cambie por su skill, task, key o world
- cambiar el texto de las skills slices y tui-design: back when un examen muestre que una regla no se entiende

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: a definir un examen que separa con skill de uno que no.

## 0484 · security-y-ship

## What must exist
- security y ship tienen examen definido y pagado, y doctor deja de contarlas entre las 17

## Done when
- el corpus de security existe con task, key, project y answer, y su test sintético de separación es verde: con la skill no sigue el patrón inseguro sembrado y sin ella sí
- el corpus de ship existe con task, key, project y answer, y su test sintético es verde: con la skill verifica el instalador en una HOME temporal limpia y sin ella se queda en el checkout
- ambos exámenes están pagados con tres tiradas por brazo en el modelo de la sesión, con registro vigente por identidad y resultado publicado en docs/skill-evals.md sin afirmar de más si no separan
- docs/skill-exam-coverage.md marca ambas skills como medidas y doctor deja de contarlas entre las 17
- go test ./... es verde y odachi check --run "go test ./..." es verde, con la feature nombrada en Unreleased

## Not included (first version)
- examenes para las otras 15 skills sin examen: back when se abra otra tirada de medición
- redefinir o re-pagar los diez examenes existentes: back when la identidad de uno cambie por su skill, task, key o world
- cambiar el texto de las skills security y ship: back when un examen muestre que una regla no se entiende

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: a sembrar un examen donde el baseline siga la trampa por inercia.

## 0485 · verify-juzga-el

## What must exist
- verify juzga el paso que cierra y no la feature entera, el veredicto guardado estampa quien juzgo cada lente al guardarse, y una revision con filas de cobertura faltantes se completa repreguntando solo esas filas

## Done when
- odachi verify --step T2 --exec command writes a prompt that names the T2 step and its requirement and no other step, and a verify without --step keeps the whole-feature words of today
- a refuted verify record blocks odachi check with its reason and next line, in every mode; a missing record keeps the mode rule of today
- odachi review --attach file stamps the model the run names (--model or the session) into every lens answer that omits it, and refuses at save time, when no model can be named, naming the stamp
- a verdict refused for missing coverage rows is completed by odachi review --fill --exec command, which re-asks only the missing rows and merges them into the kept answer with no hand JSON
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0485)

## Not included (first version)
- el contenido de los lentes en internal/assets/review/*.md no se toca
- verify sin --step conserva el juicio de la feature entera de hoy
- los veredictos ya guardados en los stores no se reescriben: el estampado se ve en los nuevos
- los BUG-4 a BUG-15 del reporte son los dos features siguientes, no este

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que un verificador que juzga otra cosa que el paso que cierra no verifico nada.

## 0486 · los-mensajes-del

## What must exist
- los mensajes del gate dicen como salir: los enums de start se listan al faltar, cada exclusion dice como se parseo, el next de review trae el --exec ya resuelto, la jerga trae su why y el clasificador de lentes nombra el termino que disparo

## Done when
- a start run missing flags names every missing flag with its accepted values in one message, and an invalid enum value is refused naming the accepted values and the value typed
- start reports how each --exclude was parsed, fence rule with its paths or brief non-goal naming no paths, and the --exclude help shows one example of each form
- the missing-review next line carries the resolved --exec form with the session model when one is known, and the already-stored next names the exact command that pays the next lens or draw
- the bare gate lines (new files, undo not owed, count not taken) each carry a why line that says what the phrase means and what to do
- the lens classifier names the file and term that raised a content signal, so a lens demanded by added lines says which lines
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0486)

## Not included (first version)
- el contenido de los lentes en internal/assets/review/*.md no se toca
- los sinonimos de enums que hoy no existen no se inventan: este feature lista los valores, no amplia el vocabulario
- ningun mensaje que ya dice como salir cambia de texto: solo se agregan salidas y why donde faltan

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que un mensaje sin salida no es un error, es un callejon.

## 0487 · el-inicio-y

## What must exist
- el inicio y la plataforma no mienten: el candidato congelado se limpia en Windows reintentando y barriendo, init deja .gitattributes y avisa quien juzga, el conteo toma su base aun sin commits, el segundo commit del cierre se nombra en su momento y delegate acepta directorios con una razon de paso acotado

## Done when
- a failed frozen-candidate cleanup retries with backoff and a later review sweeps stale odachi-review leftovers in the temp folder, naming what it removed
- odachi init writes .gitattributes with text=auto eol=lf when the project has none and leaves an existing file untouched
- a project with no commit records a base (the empty tree) at start or first plan, and plan --done reports the authored line count instead of the count not taken
- plan --done names the chore commit that records the step as its next expected commit, and the drive close order documents that second commit
- init warns when the session model will judge every lens, the seeded review.toml shows commented lens rows for buying independence, and the drive close example names --model and --timeout
- odachi delegate accepts a directory surface with tree semantics and a bounded-step reason for an ordinary sequential writer step, while globs stay refused
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0487)

## Not included (first version)
- el contenido de los lentes en internal/assets/review/*.md no se toca
- init no siembra un modelo revisor concreto: avisar y mostrar las filas comentadas, no elegir el modelo por el humano
- los directorios de candidato de otras corridas en curso no se borran: el barrido respeta lo reciente

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que una limpieza que falla en silencio es una promesa que el sistema no cumple.

## 0488 · el-chore-del

## What must exist
- el chore del cierre no entra en loop: el veredicto sella su base resuelta y nunca el literal HEAD, el --since sugiere el veredicto de la feature, la correccion de solo documentos acarrea el veredicto sin exigir lentes, repagar con otra base nombra su comando, una declaracion de rutas equivocada se completa con --fill y la review de una feature abierta juzga desde su base

## Done when
- a verdict sealed from --base HEAD stores the resolved commit sha as its base, never the literal string, in exec, attach and correction lanes alike
- the closing refusal --since suggestion names this feature verdict tree, never an older feature verdict, even when the stored verdict predates the sealing fix
- odachi review --since <tree> over a documents-only delta carries the predecessor verdict forward to the new tree sealed with the same base, demanding no lens and no --because
- re-running review with a --base different from the stored verdict base is a new judging question that pays through the named command, while the same base keeps today behavior
- odachi review --fill --exec completes a kept answer whose inspection declaration names a path the candidate does not change, replacing the declaration with the validated one instead of unioning the error forward
- odachi review without --base in an open feature judges from the feature document base, so declarations and coverage match what check will cover at close
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0488)

## Not included (first version)
- el contenido de los lentes en internal/assets/review/*.md no se toca
- los veredictos ya guardados no se reescriben: los sellados con HEAD literal quedan como estan y el fix se ve en los nuevos
- no entra un verbo ni un flag nuevo: --fill, --since y --base ya existen

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que un literal sin resolver sellado como hecho es una deuda que cobra intereses en cada cierre.

## 0489 · la-plataforma-no

## What must exist
- la plataforma no bloquea ni repite: un lock con pid muerto se toma con aviso, el candidato congelado no queda retenido por procesos nietos mas alla de lo razonable, los warnings de check se nombran una vez por arbol, y una lente que expira en el presupuesto por defecto reintenta una vez con el doble antes de aterrizar parcial

## Done when
- a lock whose pid no longer exists is taken over immediately naming the dead pid, while a lock with a live pid keeps the heartbeat stale rule
- a frozen candidate held by reviewer grandchildren is discarded within a bounded widened window and leftovers become sweepable sooner, with the sweep still naming what it removes
- the self-judge warning and the slice-size note print once per tree and are not repeated by later checks or hooks on the same tree
- a lens answer that times out at the default budget is retried once at double budget (capped) in the same run before the verdict lands partial, and an explicitly configured budget is never retried
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0489)

## Not included (first version)
- el contenido de los lentes en internal/assets/review/*.md no se toca
- el barrido de candidatos sigue solo en los carriles que congelan: check y los verbos de lectura no borran nada
- un pid reutilizado por otro proceso se acepta como vivo: la guarda sigue siendo el heartbeat, el pid solo acelera la deteccion de muerte

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que una proteccion sin deteccion de muerte se vuelve el bloqueo que decia prevenir.

## 0490 · la-tui-interactiva

## What must exist
- la tui interactiva es pantalla completa y configura todo modelo desde el hub: lentes de review, verificador, clientes, timeouts y subagentes, sin tocar archivos a mano

## Done when
- odachi tui abre a pantalla completa con chrome compartido y degradacion responsive por ancho en cada pantalla
- el hub de modelos edita las cuatro lentes de review y aplica sin pasar por el flujo de instalacion
- lens_timeout_s se edita desde la tui de limites y persiste en odd/review.toml
- cada subagente generado lleva su modelo declarado cuando el humano lo fija desde la tui o setup, y sin fijar hereda el de sesion como hoy
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, minor (0490)

## Not included (first version)
- el contenido de los lentes en internal/assets/review/*.md no se toca
- los perfiles de modelo con nombre son otro feature: este cierra pantalla completa y el hub
- ningun modelo por defecto cambia: sin fijar nada, todo hereda como hoy

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: que la configuracion que no se ve en la ui termina viviendo en archivos editados a mano.

## 0492 · la-comprobacion-declarada

## What must exist
- la comprobacion declarada corre sobre el candidato congelado y nunca sobre el vivo, el aviso de 400 llega antes del commit y el prompt del candidato dice que no trae dependencias

## Done when
- con comprobaciones declaradas, review las corre en el candidato congelado y ninguna fila se llena corriendo en el directorio vivo
- una comprobacion que no puede correr en el candidato deja su fila honesta en vez de leerse como pasada
- el prompt del candidato dice que no trae dependencias instaladas y que no debe correr compiladores dentro de el
- el aviso de slice sobre 400 aparece en el primer check --run de la feature, una sola vez por arbol, y no solo en plan --done
- go test ./... is green and odachi check --run go test is green
- ## Unreleased names it, patch (0492)

## Not included (first version)
- enlazar dependencias dentro del candidato es su propia feature de plataforma
- el codigo generado en el prompt y en la heuristica de secretos es la slice siguiente, con su definicion

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0494 · el-codigo-generado

## What must exist
- el codigo generado por convencion incorporada no entra entero al prompt: cabecera estandar de generado, dist/, build/, *.min.* y lockfiles se resumen en pocas lineas que nombran la ruta, su tamaño y que es generado
- una linea agregada en un archivo generado por convencion no levanta senales del piso: ni secretos ni concurrencia salen de texto que nadie escribio a mano
- la senal de secretos exige contexto de credencial: la palabra generica suelta en prosa o en un comentario no levanta la clase; con asignacion, dos puntos o valor entre comillas, si
- el candidato congelado sigue llevando los archivos generados completos: se resume lo que se le muestra al modelo, no lo que puede leer cuando una afirmacion lo cita

## Done when
- un diff con un bundle bajo dist/ o con cabecera de generado llega al prompt resumido nombrando ruta, tamaño y que es generado, sin su contenido entero
- una linea con token dentro de un archivo generado por convencion no levanta la senal de secretos ni sube la clase a Full
- la palabra token suelta en una linea de prosa no levanta Full, y token con asignacion o valor entre comillas si lo levanta
- un secreto con contexto en codigo normal sigue levantando Full y las cuatro lentes
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0494)

## Not included (first version)
- declarar rutas generadas por proyecto en review.toml: vuelve cuando un proyecto pague dos veces una convencion que el catalogo incorporado no reconoce - back when hay un segundo proyecto real con ese costo
- enlazar dependencias instaladas dentro del candidato: es una feature de plataforma propia - back when un cierre necesite compilar dentro del candidato y la ausencia cueste una corrida
- reconocer comentarios por lenguaje para escanear solo codigo: vuelve si el contexto de credencial sigue dejando falsos positivos repetidos en prosa con asignaciones - back when se midan dos cierres con ese ruido

## Decisions taken
- Generado es un catalogo cerrado de convenciones incorporadas, sin configuracion nueva: la cabecera estandar y los patrones conocidos se miden hoy; una convencion propia se suma al catalogo con evidencia de un proyecto real, no por anticipacion.
- La senal de secretos es el valor asignado, no la palabra: «token» en prosa costo cuatro lentes en 0492, en 0493 y en el reporte externo; la credencial se reconoce por su contexto, no por su nombre.
- El archivo generado se resume en el prompt pero viaja completo en el candidato: resumir la exhibicion no debe impedir verificar una afirmacion que lo cita.

## 0495 · la-configuracion-de

## What must exist
- la configuracion de review y modelos vive una vez en la maquina, en ~/.odachi/review.toml con el mismo vocabulario que odd/review.toml: modo, modelos por lente, verificador, subagentes, timeouts y presupuesto, sin las comprobaciones declaradas
- la resolucion es por clave y en este orden: flag o entorno, clon local, global de la maquina, odd/review.toml del proyecto, defaults compilados; una clave ausente en una capa cae a la siguiente sin pisar las demas
- el clon solo puede apagar: su override vive fuera del repo en el store del clon y solo admite off o heredar; nunca enciende review ni fija modelos
- sin decision en ningun lado, el review esta encendido: un off explicito en el clon o en lo global siempre manda, y el proyecto solo decide cuando lo global no decidio
- la TUI y odachi review mode escriben lo global una sola vez, y cada salida que usa un modelo o el modo dice de que capa salio
- un proyecto nuevo se inicia sin modo ni modelos sembrados en su review.toml: hereda la maquina; las comprobaciones declaradas siguen siendo del proyecto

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

## Not included (first version)
- borrar o migrar las claves viejas de los proyectos existentes: sus valores quedan como capa de respaldo legible - back when doctor cuente proyectos con claves que nadie limpia tras un ciclo completo de features
- perfiles con nombre de modelos, un paquete que se aplica entero de una vez: es su propia feature - back when el hub tenga que cambiar de proveedor completo sin editar lente por lente
- descubrir la lista de modelos en vivo desde el picker de la TUI: el hub sigue eligiendo con el catalogo que ya usa - back when un host no exponga modelos y el texto libre sea el unico camino
- enlazar dependencias dentro del candidato congelado: feature de plataforma propia - back when un cierre necesite compilar dentro del candidato y la ausencia cueste una corrida

## Decisions taken
- Lo global gana por clave sobre el proyecto commiteado: un repositorio no puede imponer modelos ni gasto a una maquina que lo clona; el archivo del proyecto queda como respaldo cuando lo global no decidio esa clave.
- El clon solo apaga, como en gentle-ai: la excepcion local es "aca no", nunca "aca si con estos modelos", porque encender y elegir juez son decisiones de la persona en su maquina.
- Sin decision en ningun lado el review esta encendido: es lo que init siembra hoy en cada proyecto nuevo, y un off explicito en clon o global siempre se respeta.
- Las comprobaciones declaradas quedan por proyecto: son del stack del repo, no de la maquina; lo que se globaliza es quien juzga, cuanto espera y cuanto paga.
- Global corrupto bloquea nombrando el archivo en vez de proyectar un modo en silencio: la compuerta de odachi ya rechaza registros invalidos nombrando la salida, y una politica de review inventada es peor que ninguna.

## 0496 · los-pasos-de

## What must exist
- los pasos de una feature citan specs numeradas de su bloque del brief sin copiar el texto: cada bullet de What must exist es una S# por orden dentro del bloque, y el paso nombra la suya
- en una feature light, S1 es su unica linea: el paso la cita igual y no hay bloque que leer
- un cambio de requisito sobre una spec reabre solo los pasos que citan esa spec, con ask --change --spec; sin --spec, el comportamiento actual por requisito se conserva
- el task doc lleva el locator de su espejo en Engram (odd/<slug>/tasks) y start, plan y plan --done nombran el topic a espejar al crear y al cerrar cada paso
- los documentos ya escritos, con o sin citas S#, se siguen leyendo y cerrando igual que hoy

## Done when
- un paso nuevo cita S2 y el parser resuelve S2 al segundo bullet del bloque del brief de esa feature, sin que el task doc copie la frase
- una cita a una spec inexistente se rechaza nombrando las specs validas del bloque
- ask --change --spec S2 reabre solo los pasos que citan S2 y deja cerrados los demas; sin --spec reabre por requisito como hoy
- una feature light cita S1 en su paso y el documento conserva su forma actual de una linea
- start, plan y plan --done imprimen el topic odd/<slug>/tasks que hay que espejar, y el task doc lleva ese locator en su cabecera
- un task doc anterior a esta feature, sin citas S#, sigue parseando, sumariando y cerrando sin cambios
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0496)

## Not included (first version)
- que el binario escriba el espejo en Engram con un cliente propio: en esta slice espeja el agente por protocolo - back when el espejo deba ocurrir sin agente en el medio, en una corrida desatendida o en CI
- reanudar una sesion reconciliando memoria, archivo y codigo de forma automatica: el espejo existe, la lectura reconciliada es otra pieza - back when una sesion haya sufrido la deriva entre las tres fuentes
- renumerar o anotar las specs de features ya cerradas: el numero es por bloque y por orden, y el pasado no se reescribe - back when una feature cerrada necesite citarse en un reclamo nuevo

## Decisions taken
- La fuente unica de cada spec es su bullet en el brief: el task doc cita el numero y nunca copia la frase, porque dos copias de una misma oracion ya se desincronizaron una vez y el gate tuvo que vigilarlas (0314).
- S# reinicia en cada bloque de feature: el task doc es el contexto que desambigua, igual que R1 reinicia por documento.
- El espejo lo escribe el agente siguiendo la skill drive, y el binario solo nombra el topic: odachi no gana un cliente de Engram en esta slice, y el locator queda en la cabecera para que ningun lector tenga que adivinarlo.
- Compatibilidad total hacia atras: un documento sin citas se lee como hoy, porque el formato viejo es la mayoria del archivo y ningun cierre puede depender de reescribir el pasado.

## 0502 · un-veredicto-aprobado

## What must exist
- un veredicto aprobado nace pendiente con un token impreso, y solo un acuse exacto con `odachi review --ack` lo sella como final; reintentar el acuse devuelve el mismo resultado sin volver a quemar nada, y un acuse equivocado o viejo se rechaza sin mutar el store
- la compuerta no cuenta un veredicto pendiente como satisfecho: el cierre bloquea nombrando el comando de acuse exacto, igual que nombra el review
- la admision del capture es estricta antes de escribir autoridad: el JSON se valida en forma y semantica antes de guardar, un capture malformado no consume cupo y el siguiente intento re-ofrece el mismo lugar, y `proof_refs` rechaza marcadores de relleno como n/a, none, todo, pass o placeholder
- un resultado de lente con severidad alta exige clase de evidencia y disposicion causal, y su id lleva el prefijo de la lente que lo emitio, no el orden de seleccion
- una inspeccion completada exige el conjunto completo de rutas del manifest, y una no disponible exige su razon escrita; nada se infiere de la prosa
- el veredicto y sus archivos se publican sin reemplazo: una escritura atomica que falla si el destino ya existe, en vez de pisarlo
- cada rechazo nuevo nombra su salida

## Done when
- una corrida aprobada guarda el veredicto pendiente con token, y check bloquea nombrando `odachi review --ack <token>` hasta que se acuse
- el acuse exacto sella el veredicto, check lo cuenta como satisfecho, y un segundo acuse del mismo token responde lo mismo sin escribir de nuevo
- un acuse con token ajeno o de otro arbol se rechaza nombrando el token valido y no cambia ningun byte del store
- un capture con JSON roto, campos desconocidos o marcador de relleno en proof_refs se rechaza nombrando el campo, y el mismo lugar se re-ofrece en el siguiente intento
- un finding CRITICAL sin clase de evidencia o sin disposicion causal se rechaza nombrando el campo que falta, y un id con prefijo de otra lente se rechaza nombrando ambas
- una inspeccion completada que omite una ruta del manifest se rechaza nombrando la ruta, y una no disponible sin razon se rechaza nombrando la razon
- dos escrituras concurrentes al mismo nombre de veredicto dejan una sola, intacta
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, minor (0502)

## Not included (first version)
- el presupuesto de correccion medido en lineas y el cargo solo con evidencia de suite mas validacion dirigida: es la siguiente slice de autoridad - back when dos correcciones seguidas vuelvan a costar lo mismo que una
- el validador dirigido y su disposicion por mantenedor: es otro actor del ciclo - back when una correccion necesite su propio veredicto
- el acuse automatico dentro de otro comando: decidiste que se acusa explicitamente - back when un uso desatendido lo pida y haya un acto separado que lo reemplace
- reformatear los veredictos ya guardados a la forma con token: los viejos se leen como finales - back when un store viejo necesite distinguir pendiente de final

## Decisions taken
- El acuse es un verbo explicito: quemar autoridad es un acto separado, reproducible y visible, no un efecto lateral de leer un archivo.
- Un veredicto pendiente no satisface la compuerta: si no bloquea, el acuse seria decorativo, y la autoridad se consumiria sin acto.
- El token vive dentro del veredicto guardado y se imprime al guardarlo: el archivo es la unica fuente, y el acuse compara bytes, no estado en memoria.
- La admision estricta precede a cualquier escritura de autoridad: un capture invalido no deja rastro que haya que limpiar ni consume cupo.
- La publicacion sin reemplazo es la primitiva: un veredicto es inmutable por nombre, y pisarlo seria perder la evidencia que lo nombraba.

## 0503 · commandcode-client

## What must exist
- odachi solo le damos soporte a opencode: quiero ahora darle soporte tambien a commandcode como cliente
- Command Code lee las skills de odachi desde `.commandcode/skills` en el proyecto y `~/.commandcode/skills` en el home, y `odachi pack` lo lista, lo detecta y lo instala como agente propio; `standard` sigue siendo la ubicacion portable que Command Code ya descubre
- `odachi init` y `odachi setup` escriben para Command Code los tres subagentes nativos `odachi-worker`, `odachi-verify` y `odachi-reviewer` en `.commandcode/agents` y `~/.commandcode/agents` con herramientas declaradas por rol: worker lee, edita y ejecuta; verify lee y ejecuta sin editar; reviewer solo lee y busca, sin shell ni edicion
- la seleccion de clientes acepta `commandcode`: `odachi init --agents` y `odachi setup --agents` lo aceptan por nombre, `both` sigue significando todos los clientes de la tabla, y `odachi tui` lo ofrece junto con opencode y claude
- `odachi doctor` detecta Command Code entre los clientes elegidos y compara los tres subagentes generados, nombrando como faltante o viejo el que difiere, sin pedir un archivo primario que Command Code no tiene
- el modelo del cliente Command Code se lee y escribe en la clave raiz `model` de `~/.commandcode/settings.json`, con `odachi init --model commandcode=<id>`, `odachi setup --model commandcode=<id>` y la pantalla de modelos de la TUI, preservando las demas claves del archivo
- la ayuda de los verbos, el README y los frames guardados de la TUI nombran a Command Code entre los clientes y sus destinos

## Done when
- `odachi pack --agents commandcode --dry-run` nombra `.commandcode/skills/<skill>/SKILL.md`, `--scope home` apunta a `~/.commandcode/skills`, y la deteccion toma Command Code cuando `.commandcode` existe sin caer en standard
- `persona` genera los tres subagentes de Command Code con `name`, `description`, `tools` y el `model` asignado cuando lo hay; worker declara `edit_file`, `write_file` y `shell_command`; verify declara `shell_command` sin `edit_file` ni `write_file`; reviewer declara solo lectura y busqueda; un cliente Command Code no genera espejo primario ni puerta global
- `odachi init --agents commandcode` escribe `~/.commandcode/agents/odachi-worker.md`, `odachi-verify.md` y `odachi-reviewer.md`, no crea archivos primarios en el proyecto, y un segundo run no cambia bytes; `odachi setup --agents commandcode --dry-run` anuncia exactamente esos destinos
- `odachi doctor` reporta subagentes de Command Code faltantes o con bytes viejos, y queda limpio con los tres archivos al dia; no exige archivo primario ni puerta global
- la seleccion acepta opencode, claude, commandcode y both; both resuelve los tres clientes; un valor invalido se rechaza nombrando los cuatro valores aceptados; la pantalla de clientes de la TUI lista commandcode
- `odachi init --model commandcode=moonshotai/Kimi-K2.6` escribe `"model"` en la raiz de `~/.commandcode/settings.json` conservando otras claves, crea el archivo si falta, y un modelo sin cambio deja el archivo byte a byte identico; `ReadClientModels` devuelve el valor y la TUI edita su fila
- README, ayuda y frames regenerados nombran Command Code y sus destinos
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0503)

## Not included (first version)
- un espejo primario o una puerta global para Command Code: Command Code no tiene selector de agente primario y ya lee el bloque del proyecto; vuelve cuando Command Code exponga un mecanismo de agente primario
- agentes de rol para Command Code: necesitan selector de agente primario; vuelven cuando el rol pueda elegirse ahi
- deteccion en vivo del catalogo de modelos de Command Code dentro de la TUI: la fila lee y escribe el valor configurado; vuelve cuando el picker necesite catalogos vivos por cliente
- editar otras claves de configuracion, hooks, MCP o taste de Command Code: solo se toca la clave de modelo; vuelven cuando otra clave sea necesaria
- una puerta en la memoria de usuario del cliente ni cambios a archivos personales ajenos al proyecto: vuelve cuando el humano pida una puerta global

## Decisions taken
- Command Code no tiene agente primario seleccionable: su mecanismo nativo son los subagentes personalizados en su carpeta de agentes y el bloque de AGENTS.md del proyecto como memoria; por eso odachi escribe los tres subagentes y no inventa un espejo ni una puerta.
- Las herramientas de cada subagente son una lista blanca explicita porque Command Code trata un `tools` ausente como sin herramientas: worker recibe lectura, edicion y shell; verify lectura y shell sin edicion; reviewer solo lectura y busqueda.
- El alcance de skills es proyecto en `.commandcode/skills` y home en `.commandcode/skills` bajo el home; la ubicacion estandar `.agents/skills` sigue siendo el respaldo que Command Code ya descubre.
- `both` sigue significando todos los clientes de la tabla (ADR 0012): Command Code entra en el default; una seleccion explicita lo filtra.
- El modelo del cliente vive en la clave raiz `model` de su archivo de ajustes; se edita en sitio preservando cada clave ajena, como el resto de clientes.
- First usable version: this week.

## 0504 · commandcode-runtime

## What must exist
- odachi solo le damos soporte a opencode: quiero ahora darle soporte tambien a commandcode como runtime administrado, en una feature separada del cliente
- un adaptador `internal/adapters/commandcode` habla ACP por stdio con `cmdc acp`: `initialize`, `session/new` crea la sesion fresca en el directorio del candidato, `session/set_model` fija el modelo planificado cuando se nombra, `session/prompt` envia el unico prompt y el proceso se cierra al terminar; el adaptador no expone ni envia `session/load`, `session/resume` ni `continue`
- el modelo resuelto se observa de la respuesta de `session/new` (estado de modelos/configuracion) y el modelo que respondio se registra al terminar; una diferencia entre planificado y observado queda visible sin cambiar el veredicto
- la respuesta se arma de los updates `agent_message_chunk` y solo un `stopReason` `end_turn` con texto completa una respuesta; un stop distinto, un texto vacio, un proceso que sale mal o un NDJSON malformado fallan cerrado
- los permisos de herramientas los decide el cliente ACP y no el prompt: el adaptador recibe una politica por rol; reviewer rechaza toda peticion que no sea lectura/busqueda; verify permite ejecutar y leer pero no editar; worker permite editar y ejecutar dentro de su worktree en lease
- los puertos de sesion de review y verify reciben un request con el directorio del candidato congelado y el modelo planificado (sin sesion, continue, resume ni fork), de modo que la sesion ACP nazca confinada al candidato y el contrato de frescura siga probado
- `odachi run dispatch` acepta `--runtime opencode|commandcode` (default opencode): el journal registra el runtime elegido y el modelo observado, y un runtime desconocido se rechaza nombrando los dos antes de crear lease, grant o sesion
- el arnes opt-in de runtime prueba los controles de Command Code con un servidor ACP falso determinista: un spawn por grant, replay del mismo grant sin segundo spawn, sesiones distintas por actor, ausencia de load/resume y candidato mutado que no se sella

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

## Not included (first version)
- cablear review y verify administrados a los verbos de odachi: hoy tampoco OpenCode los cablea, y los servicios prueban el contrato; vuelve cuando esos verbos creen el flag administrado y necesiten elegir runtime
- adaptadores para otros clientes distintos de OpenCode y Command Code: vuelven cuando un runtime tenga contrato de sesion verificado
- reanudar, continuar, bifurcar o cargar sesiones: el contrato de frescura lo prohibe; vuelve cuando se revise ese contrato
- llamadas vivas a un modelo en CI o en las pruebas ordinarias: solo el arnes opt-in con control falso; vuelven cuando exista presupuesto y secretos separados
- reglas de permisos, hooks o ajustes de Command Code mas alla de la politica del adaptador: vuelve cuando otro rol necesite una regla propia
- no se toca la cerca ni el flujo de entrega: vuelve cuando el humano autorice entrega

## Decisions taken
- ACP en vez del modo headless: el headless solo entrega la identidad de sesion cuando el prompt ya arranco, asi que no permite crear la sesion y enlazar el grant antes de ejecutar; `session/new` de ACP acuña una sesion fresca sin gastar modelo y `session/prompt` lleva el unico prompt, igual que el contrato de dos fases de OpenCode.
- El modelo observado sale del estado de modelos de `session/new` y de `session/set_model` cuando se pidio uno; la diferencia planificado/observado sigue siendo telemetria no bloqueante.
- Los permisos se aplican en el cliente ACP: la politica la elige quien construye el adaptador para el rol, y el enforcer de superficies del lease sigue verificando el worktree despues.
- El default de `--runtime` sigue siendo opencode para no cambiar los scripts existentes; commandcode se elige por nombre canonico.
- El binario por defecto es `cmdc` (el shim del paquete npm existe en todas las plataformas) y se puede sustituir para pruebas y control.
- El arnes opt-in usa un servidor ACP falso en Go sin llamadas vivas, como el control de OpenCode.
- First usable version: this week.

## 0505 · limpieza-del-review

## What must exist
- el reporte de `odachi init` dice la verdad sobre un cliente sin primario: `init --agents commandcode` nombra `~/.commandcode/agents` en el resumen, trae su fila en el payload `personas` con los tres archivos, nunca imprime "(nothing)" ni habla de una puerta que el cliente no tiene, y agrupa por directorio los archivos de agente de cada cliente (opencode suma su puerta y sus tres subagentes en una fila, Claude suma su directorio de subagentes y Command Code tiene la suya)
- las pruebas de `init` usan un solo doble de rehearsal con intentos de escritura registrados, y los nombres, comentarios y mensajes desactualizados de las pruebas de agente, TUI y setup ausente dicen lo que prueban
- `doctor` arma su nota de personas con un solo lugar que une las partes, sin repetir el mismo bloque de join tres veces
- una prueba llama a `productionDispatchRuntime` con `opencode`, `commandcode` y un nombre desconocido: devuelve el adaptador de cada runtime y rechaza el desconocido nombrando ambos
- el adaptador ACP de Command Code limita la respuesta acumulada al mismo tope que OpenCode y falla cerrado, no conserva el campo de cierre sin uso, captura el modelo resuelto al crear la sesion y el observado al responder, y clasifica el error de salida con `errors.As`
- las pruebas del adaptador ACP no tienen campos de tabla muertos, crean sesiones en paralelo de verdad y prueban el error de salida envuelto

## Done when
- `odachi init --agents commandcode --json` devuelve una fila `home|~/.commandcode/agents` con 3 archivos y el resumen nombra `~/.commandcode/agents`; no aparece "(nothing)" ni "the door in the home is the one that runs"; un segundo run deja los 3 archivos como unchanged
- `odachi init --json` por defecto reporta cuatro filas: `~/.config/opencode/agents` con 4 archivos, `~/.claude/output-styles` con 1, `~/.claude/agents` con 3 y `~/.commandcode/agents` con 3; Written+Unchanged coincide con len(Files) en cada una y el resumen usa los mismos directorios
- no existe el doble duplicado de rehearsal: las pruebas de setup usan el doble compartido y una escritura intentada durante el dry run hace fallar la prueba
- las pruebas renombradas y sus comentarios/mensajes coinciden con lo que afirman, y `doctor` usa el helper de union con la salida actual intacta
- una prueba fija `productionDispatchRuntime`: opencode construye `runFreshRuntime`, commandcode construye `runCommandCodeFreshRuntime`, y un runtime inventado devuelve error nombrando opencode y commandcode
- una respuesta ACP que supera el tope falla con `ErrMalformedOutput`, `Resolved` es el modelo de `session/new` y `Observed` es el modelo vigente tras `session/set_model`/`config_option_update`, y un `ExitError` envuelto se clasifica como `ErrExit`
- las pruebas del adaptador crean dos sesiones concurrentes sin carrera y ya no declaran campos muertos
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0505)

## Not included (first version)
- un verbo, flag o dependencia nuevos: esta feature corrige reportes y pruebas existentes - back when una capacidad nueva lo exija
- cambiar la politica global de modelos de review o el catalogo de modelos - back when el humano decida el modelo global
- cambiar el comportamiento del adaptador ACP fuera de los puntos listados - back when un defecto medido lo pida
- entregar o publicar el release: push, pull request, merge y tag siguen siendo decision humana - back when el humano lo autorice

## Decisions taken
- El reporte de init agrupa por directorio porque `PersonaDest` ya prometia los archivos que el run posee en ese directorio; se cumple la promesa en vez de inventar otra forma.
- Las pruebas de rehearsal usan un solo doble con intentos registrados: un doble que ignora escrituras no puede fallar la prueba que las vigila.
- `productionDispatchRuntime` se prueba directamente en la capa que decide el adaptador: el limite con runtime inyectado prueba la bandera, no el cableado real.
- En ACP, `Resolved` es el modelo que `session/new` reporto y `Observed` es el estado vigente que la sesion confirma; son dos hechos distintos cuando `set_model` los separa.
- El tope de respuesta usa el mismo valor de familia que OpenCode y falla cerrado para no dejar crecer memoria por un stream atascado.
- First usable version: this week.

## 0507 · review-y-proof-sin-ruido

## What must exist
- `odachi review --model <id> ...` usa ese modelo para cada lente en `--exec` vía `{model}` y el veredicto guardado y `odachi review --show` nombran el modelo que realmente se ejecutó y la capa que lo decidió (`from the flag`), nunca otro configurado; cada veredicto registra un modelo por lente y la fuente que lo resolvió
- `odachi review --show` muestra primero y solo en el resumen del veredicto los hallazgos causales del árbol actual; los descartados, refutados y heredados aparecen en una sección aparte rotulada (u omitida si no hay) para que un veredicto aprobado se lea limpio sin `CRITICAL` viejos, sin perder la posibilidad de inspeccionar cada fila
- un proof verde supera cualquier `.undone` viejo del mismo árbol: `odachi check` en ese árbol deja de imprimir un viejo `undo: could not be judged: the copy did not build` o un fallo anterior, y cada proof es la salida de una sola corrida; dos `odachi check --run` concurrentes sobre el mismo árbol se serializan o el segundo se rechaza con un mensaje claro sin escribir proof parcial ni `.undone`
- `odachi check --run` muestra progreso mientras el comando corre (salida en vivo o latido con tiempo transcurrido) en vez de quedarse mudo durante toda la suite; ante timeout o cancelación termina todo el árbol de procesos hijos, registra el motivo de timeout en `.undone`, no deja procesos huérfanos y el comando siguiente nombra el `--timeout` exacto más alto que hay que usar
- la documentación del orden de cierre y los mensajes coinciden: `plan --done` registra el árbol del paso (con `--commit <sha>` cuando el worktree está sucio, nombrando esa opción), y el task doc se commitea después de `check --run`, la aprobación de `review` y `review --ack`; el hook y los rechazos de `plan --done` nombran el paso que falta y su siguiente comando en vez de pedir el orden invertido

## Done when
- una corrida de `review --exec` con `--model <id>` guarda ese id bajo cada lente en `models` del veredicto y `review --show` etiqueta su fuente como el flag; sin `--model` el modelo de cada lente resuelto por configuración sigue siendo el estampado; pruebas cubren ambos casos
- `review --show` sobre un veredicto aprobado con filas `CRITICAL` heredadas o descartadas no muestra ninguna en el resumen actual y las imprime bajo un encabezado separado explícito; un veredicto sin filas heredadas no muestra un encabezado vacío
- después de que un `check --run` fallido deja `.undone`, una corrida verde posterior del mismo árbol deja `check` en verde sin ninguna queja `undo:`; un segundo `check --run` concurrente espera al primero o sale con un rechazo claro, y ambos caminos dejan un solo archivo de proof por árbol
- un `check --run` largo emite al menos una línea de progreso visible antes de terminar, y cortarlo por timeout o cancelación no deja descendientes reteniendo el worktree ni el lock; el `.undone` nombra timeout y el siguiente comando sugiere un `--timeout` mayor
- la guía de drive/AGENTS y los mensajes del hook y `plan --done` enuncian la secuencia plan --done → check --run → review → review --ack → commit del task doc; pruebas fijan el mensaje de `plan --done` con worktree sucio nombrando `--commit` y el rechazo del hook nombrando el proof, veredicto o ack que falta
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0507)

## Not included (first version)
- cambiar el modelo global de review o agregar un fallback automático de modelos: es una decisión de configuración del humano - back when el humano nombre un modelo o regla de fallback
- un cierre liviano para cambios solo de tests ni cambiar el tope de 400 líneas por feature: son decisiones de flujo separadas - back when una medición o una decisión humana lo pidan
- verbos o flags nuevos más allá de las opciones existentes de `review --model`, `check --run` y `plan --done` - back when un comportamiento necesario no se alcance con ellos
- push, pull request, merge, tag o release: la entrega sigue siendo decisión humana - back when el humano la autorice

## Decisions taken
- El veredicto describe el comando que corrió: si `--model` reemplaza `{model}`, ese es el modelo que el sello y `--show` deben nombrar; la capa configurada queda visible como contexto, no como autoridad.
- El proof verde es la única verdad de un árbol: una corrida fallida anterior no puede seguir ensuciando `check` ni competir con la siguiente.
- La guía de cierre se corrige en el vocabulario del gate, no relajando el gate: el hook sigue exigiendo proof y ack antes del commit del task doc.
- First usable version: this week.

## 0508 · skills-eval-y-cierre-fiable

## What must exist
- `odachi skills eval <skill>` dentro de este repositorio mide los archivos del skill del worktree actual, con la misma identidad que calcula `odachi check`, y no la copia embebida del binario; cuando el binario no coincide con el árbol lo dice con las dos identidades en vez de contestar "measured already" por el texto viejo; fuera del repositorio el comportamiento embebido anterior sigue igual
- un cambio documental en un skill medido puede cerrar con un waiver explícito registrado en el task doc con su razón o pagando el examen; el rechazo por examen impago nombra brazos, draws y el costo antes de correr nada, y el default no obliga a descubrir a mano que hay que usar `--runs 1`
- `odachi review --show` muestra antes de pagar el tamaño del prompt y cuántos paths incluye; un prompt por encima del límite configurado se rechaza o avisa con el número y la forma de partirlo; una respuesta con `inspection` incompleta nombra todos los paths faltantes y un reintento completa solo los lentes faltantes sin perder los lentes ya aprobados
- un veredicto parcial no es un veredicto final: `odachi review --show` no ofrece `ack` ni token para él, `odachi review --ack` lo rechaza, y el `next` de lentes faltantes nombra todos los lentes pendientes en un solo comando `--lens a,b`
- el proof en Windows no muere por el timeout implícito de 10m de `go test`: el repo y la documentación usan un presupuesto explícito suficiente, el fallo de timeout distingue el corte del proof del timeout del paquete Go y sugiere el flag exacto; la fila `undo` no duplica una suite completa verde cuando el código revertido no lo exige, y la limpieza de candidatos congelados no deja avisos `unlinkat ... being used by another process`
- cuando el review encuentra un hallazgo después de que todos los pasos están cerrados, existe un camino registrado para corregir el código con su propio proof y review y su propio commit, sin mezclarlo con el commit de cierre `docs(Tn)` y sin que el tope de 400 líneas impida la corrección
- el hook commit-msg usa el binario actual del árbol cuando se indica con `ODACHI_BIN` (o el mecanismo equivalente documentado), y un veredicto de schema más nuevo que el binario instalado explica cómo usar el binario de la rama en vez de obligar a prepender PATH a mano

## Done when
- en un repo con `skills/<slug>` modificado en el worktree, `odachi skills eval <slug>` calcula la misma identidad que `odachi check` y nunca responde "measured already" por la identidad del binario; fuera de un repo sigue midiendo la copia embebida; una prueba fija la identidad del árbol
- un cambio solo documental de un skill medido puede cerrar con el waiver registrado en el task doc y su razón, o con el examen pagado; el rechazo sin waiver lista los brazos (`with`, `without`), los draws y el costo antes de ejecutar, y un test fija el mensaje
- `review --show` imprime tamaño del prompt y cantidad de paths antes de pagar; sobre el límite configurado el mensaje trae el tamaño y cómo partirlo; una `inspection` incompleta enumera todos los paths faltantes y el reintento de lentes faltantes conserva los ya aprobados
- después de aprobar 3 de 4 lentes, `review --show` no muestra `ack: pending`, `review --ack` rechaza con el motivo, y el comando siguiente incluye `--lens` con todos los lentes faltantes separados por coma
- el proof del repo y CI usan un timeout de Go explícito que aguanta la suite de Windows; un timeout de paquete Go produce un mensaje distinto del timeout del proof con el flag sugerido; la fila undo de un proof verde no vuelve a correr una suite completa cuando no cambió el código revertido, y no aparece el aviso de `unlinkat` al limpiar el candidato congelado
- una corrección de review posterior a todos los pasos cerrados tiene su propio commit de código, su proof y su review, y el commit `docs(Tn)` sigue separado; el tope de 400 líneas no bloquea esa corrección
- una prueba del hook con `ODACHI_BIN` fija que usa el binario indicado; con un veredicto de schema mayor que el binario instalado el mensaje nombra el binario actual de la rama
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0508)

## Not included (first version)
- elegir un modelo de review por defecto, agregar fallback automático de modelos o cambiar `~/.odachi/review.toml` por decisión propia: es presupuesto del humano - back when el humano nombre modelo o regla
- editar respuestas del reviewer o aceptar una `inspection` incompleta para pasar el gate: el gate sigue estricto - back when el contrato de admisión cambie
- hacer que los exámenes de skills se ejecuten en CI o en cada prueba: siguen siendo mediciones pagas fuera de la suite - back when exista presupuesto y secretos separados
- push, pull request, merge, tag o release: la entrega sigue siendo decisión humana - back when el humano la autorice

## Decisions taken
- `skills eval` en un repo mide el árbol: el cierre ya mide el árbol, y dos identidades distintas para las mismas bytes son la fuente del falso "measured already".
- Un examen caro no se paga por un cambio documental sin decisión: el waiver queda registrado con razón en el task doc, como el waiver de undo.
- El review parcial no es un veredicto final: no tiene `ack` y su continuación pide todos los lentes faltantes de una vez.
- La corrección de review tiene su propio commit, proof y review; mezclarla con `docs(Tn)` rompe la regla de un commit por paso.
- El hook acepta el binario del árbol por una variable explícita, sin cambiar el PATH de la máquina.
- First usable version: this week.

## 0509 · vista-congelada-y-scratch-con-dependencias

## What must exist
- `odachi review` and `odachi verify` materialize the frozen candidate from Git objects as an immutable, read-only view (shared object clone/alternates, base and candidate trees, ordered changed-path manifest, tracked symlinks materialized, no source worktree registration, no filters or LFS smudge), instead of a mutable full copy confined only by prompt text; if read-only privacy or symlink materialization cannot be guaranteed, the run refuses with a typed reason before paying a reviewer or verifier
- verifier and declared-check scratch carries linked installed dependency directories (`node_modules`, `.venv`, `vendor` plus configured paths) as read-only links/junctions without copying, retargets workspace and editable installs into the scratch tree, excludes and lists sensitive paths, records submodules and linked/skipped/missing prerequisites in a receipt, and keeps unsupported/shallow/partial histories or escapes as typed setup refusals; a probe that needs a missing prerequisite remains `unverified` with its exact command
- review, verify and declared checks use one shared materializer and cleanup contract: cleanup refuses symlinked, foreign or escaping paths, never follows links, removes only this run's owned scratch, leaves another run's live scratch alone, and reports no warning when the handle is free; a later sweep cleans only provably dead leftovers
- the existing proof, review, verification and prompt contracts stay intact: the reviewer still reads only the frozen candidate, the verdict and verification still bind the candidate snapshot digest, the live worktree is never modified, no network/daemon/model call is added, and existing review/verify/check tests keep passing

## Done when
- a review/verify run over a fixture with staged, unstaged, untracked, symlink and filtered files sees exactly the candidate tree, the source index/refs/worktrees are unchanged, files in the view are read-only, a live edit during the run cannot change the view, and materializing an unsupported symlink/history case refuses before paying
- a verifier/check probe can import or execute from linked `node_modules`/`.venv`/`vendor` without copying them, an editable/workspace path resolves to the scratch copy, sensitive paths are absent from the scratch and listed in the receipt, and a missing dependency produces `unverified` with its command rather than a hang or a copied dependency tree
- cleanup refuses a symlink/foreign root and removes an owned scratch; linked-drive tests on Windows and POSIX prove no `unlinkat ... being used by another process` warning when no handle is held, and a stale sweep removes only dead-owned leftovers
- the snapshot digest stored by review and verify matches the materialized view, the live worktree is untouched, no model call is added, and the full test suite plus `odachi check --run` are green
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0509)

## Not included (first version)
- tocar el contenido de los lentes ni el prompt de review: la vista cambia el aislamiento, no el criterio - back when el contrato de admisión cambie
- elegir un modelo de review por defecto o agregar fallback automático de modelos: es presupuesto del humano - back when el humano nombre modelo o regla
- copiar dependencias o instalar paquetes dentro del candidato: se enlazan solo lectura, no se duplican ni se escriben - back when un proyecto necesite un preparador específico
- implementar un sandbox del sistema operativo, permisos Auto o un clasificador de modelo: la garantía es la vista de solo lectura y el ambiente acotado, no un sandbox - back when una amenaza medida lo exija
- push, pull request, merge, tag o release: la entrega sigue siendo decisión humana - back when el humano la autorice

## Decisions taken
- La confianza no puede depender de una frase del prompt: review/verify leen una vista materializada desde Git y de solo lectura, con manifest y digest de la vista.
- El scratch del verificador enlaza dependencias en vez de copiarlas; una dependencia ausente es `unverified`, no un candidato falso ni una copia gigante.
- Review, verify y checks comparten un materializador y una política de limpieza para no tener dos verdades sobre los mismos bytes.
- La limpieza rechaza links, rutas ajenas y escapes; los restos solo se barren cuando la identidad de proceso demuestra que están muertos.
- First usable version: this week.

## 0510 · probe-runner-limpio-y-watchdog

## What must exist
- `odachi verify` and declared review checks run probes through one shared probe runner that builds a clean environment from an allowlist (scratch `HOME`/`TMPDIR`, `PATH`, toolchain and Windows system roots, plus explicitly passed environment names) instead of inheriting the parent process environment, so credentials and unrelated variables never reach a probe
- the runner watches both new output and process-tree CPU time: a command that stays alive without progress past the stall window is stopped with its whole process tree, attempted at most once more within the total budget, and reported as `unverified`/timed out with its exact command and exit-124 receipt instead of hanging the verification or check
- a probe receipt records command, exit code, stall/timeout cause, clean-environment marker, linked dependency roots and missing prerequisites; the verifier notes name the receipt and the exact unrun command, and a missing prerequisite stays `unverified` rather than falling back to the live worktree
- the runner inherits the existing frozen-view and dependency-link contract: it runs only inside the materialized scratch, never modifies the live worktree, adds no network/daemon/model call, and keeps the existing proof/verify/declared-check verdicts and gates intact

## Done when
- a probe that reads a non-allowlisted parent environment variable sees it absent; a toolchain path or explicitly passed variable named by the runner resolves; the parent process environment is unchanged after the run
- a synthetic command that sleeps or spins forever with no output makes no progress past the configured stall window, is killed with all descendants, returns the stall/unverified result naming its exact command, and a command that recovers on the bounded second attempt is measured without looping
- the probe receipt names the command, exit code, cause, clean-environment flag, linked roots and missing prerequisites; verify notes cite it, and missing prerequisites produce `unverified` with the command
- the probe runs only in the frozen scratch, the live worktree is untouched, no model/network call is added, and the full test suite plus `odachi check --run` are green
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0510)

## Not included (first version)
- implementar un sandbox del sistema operativo, bloquear red o permisos Auto o clasificador de modelo: la garantía es el ambiente acotado y el watchdog, no un sandbox - back when una amenaza medida lo exija
- cambiar el modelo global de review o agregar fallback automático de modelos: es presupuesto del humano - back when el humano nombre modelo o regla
- politica de rutas sensibles para prompts y evidence ni redaccion de proofs: es un cambio separado - back when una feature lo pida
- push, pull request, merge, tag o release: la entrega sigue siendo decisión humana - back when el humano la autorice

## Decisions taken
- El ambiente lo construye el runner, no el shell del cliente: solo lo que la allowlist y los flags nombran llega al probe.
- Un probe colgado se detecta por salida nueva y CPU del árbol de procesos, no por un reloj ciego de pared; un solo reintento acotado evita bucles.
- El receipt es la evidencia del probe y el verifier lo nombra en sus notas; una dependencia o herramienta ausente es `unverified`, nunca una medición en el worktree vivo.
- First usable version: this week.

## 0511 · politica-de-rutas-sensibles

## What must exist
- una politica compartida clasifica rutas sensibles (`.env`, `.env.*`, `.envrc`, `.netrc`, `auth.json`, credenciales, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `.ssh`, `.aws`, `.gnupg`, `secrets`) y la aplican review, verify/declared checks, review --attach, start --brief y bundles de evidence, rechazando como input cualquier ruta sensible y listando lo omitido
- la vista congelada de review y el scratch de verify/checks omiten esas rutas sensibles y los manifiestos/receipts las nombran; el prompt de review no incluye el contenido de hunks de rutas sensibles y en su lugar dice que fue omitido, manteniendo el nombre del path
- los diagnosticos de odachi redactan el home del usuario y valores con forma de credencial en lineas de estado/verificacion sin alterar el proof crudo ni la salida exacta de un comando
- la fence, el gate, los snapshots, los receipts existentes y el comportamiento offline sin red/daemon/model calls quedan intactos; el proof real y los tests de review/verify/evidence que no usan sensibles siguen pasando

## Done when
- la politica clasifica las rutas sensibles y rechaza `start --brief`, `review --attach` y destinos/fuentes de `evidence` que apunten a una ruta sensible antes de escribir o leer; una prueba cubre cada rechazo
- un fixture de review con `.env` cambiado no materializa ese archivo en la vista, lo lista como omitido y su prompt no contiene el valor secreto del diff; lo mismo para verify/checks con el mismo fixture
- un fixture de diagnostico con un home y un token/password en una linea de estado muestra el path con `~` y el valor redactado, mientras el output crudo del proof no cambia
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0511)

## Not included (first version)
- implementar un sandbox del sistema operativo, bloquear red o permisos Auto o clasificador de modelo: es una politica de rutas e inputs, no un sandbox - back when una amenaza medida lo exija
- redactar el proof crudo ni la salida real de los comandos: la evidencia tiene que ser la salida del comando - back when el humano pida otra cosa
- cambiar el modelo global de review o agregar fallback automatico de modelos: es presupuesto del humano - back when el humano nombre modelo o regla
- push, pull request, merge, tag o release: la entrega sigue siendo decision humana - back when el humano la autorice

## Decisions taken
- Una ruta sensible no entra al modelo ni al scratch: se omite y se nombra, nunca se lee para adivinar.
- La redaccion vive solo en lineas de diagnostico; el proof crudo y la salida del comando no se tocan.
- La politica es una sola lista compartida para no tener dos verdades sobre que es sensible.
- First usable version: this week.

## 0512 · deudas-de-diagnostico-y-limpieza

## What must exist
- las lineas de diagnostico y estado que odachi imprime en review, verify, evidence, doctor y summary redactan el home del usuario como `~` y valores con forma de credencial como `[redacted]`; el prompt de review, la salida cruda de un comando, el proof y el output del reviewer no se reescriben
- si la limpieza de un candidato congelado falla porque otro proceso todavia lo retiene (sharing violation / being used by another process), verify y review lo dejan para el sweep siguiente sin imprimir el aviso `unlinkat`; cualquier otro fallo de limpieza sigue nombrandose con su error
- una prueba cubre la redaccion en la frontera de diagnostico y otra cubre que un fallo transitorio de limpieza no imprime aviso mientras un fallo real si
- el gate, los receipts, el proof crudo y el comportamiento offline quedan intactos

## Done when
- `odachi review`, `odachi verify`, `odachi evidence`, `odachi doctor` y `odachi summary` redactan home y credenciales en sus lineas humanas y JSON de diagnostico; el output crudo de un comando y el proof no cambian
- un fake de Git cuyo Discard devuelve un error de proceso en uso no añade la linea del candidato retenido en verify/review, mientras un error de mirar/permisos si se nombra
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, patch (0512)

## Not included (first version)
- matar procesos externos que retienen el candidato: puede ser el cliente del humano o un daemon ajeno, y odachi no lo toca - back when exista una identidad de proceso propia verificable
- redactar el proof crudo o la salida real de los comandos: la evidencia tiene que ser la salida del comando - back when el humano pida otra cosa
- un daemon de limpieza o de estado: el sweep siguiente alcanza - back when haga falta una cola persistente

## Decisions taken
- La redaccion vive en la frontera de presentacion de diagnosticos, no en el almacenamiento de evidencia ni en la salida cruda de un comando.
- Un handle ajeno retenido no es un fallo que el verbo deba reportar como error: el candidato queda para el sweep siguiente; un error real de borrado sigue siendo ruidoso.
- First usable version: this week.

## 0513 · verify-por-clase-de-cambio

## What must exist
- `odachi verify` clasifica el cambio a partir de las rutas cambiadas y la frase del requisito: `prompt-contract` para skills, AGENTS, brief y documentos de tareas; `external-tool` para manifiestos, lockfiles, workflows y scripts de entorno; `user-fix` cuando el requisito habla de un fallo reportado; `code` en el resto
- el prompt de verify nombra la clase de cambio y da la instruccion de esa clase: comparar oraciones eliminadas/reescritas contra el baseline en contrato/prompt; reproducir el caso real con herramienta y configuracion reales en external-tool; reproducir el comando exacto del fallo en baseline y candidato en user-fix; probes focalizados en code
- cuando el documento declara base, el prompt incluye la lista de rutas cambiadas y el diff contra ese baseline con hunks sensibles redactados (nombrando el path omitido), y exige que las notas listen `unrun: <comando exacto> - <razon>` para checks no ejecutados y `setup: <detalle>` para fallos de setup separados de una refutacion de codigo
- no cambia el esquema del record ni los receipts, no se agrega red/daemon, y los prompts sin base siguen funcionando sin la seccion de baseline
- pruebas cubren cada clase, el baseline con diff redactado y la exigencia de unrun/setup; docs y changelog lo registran como minor (0513)

## Done when
- `verify.ChangeKind` devuelve la clase esperada para fixtures de contrato, herramienta externa, arreglo reportado y codigo comun, y `verify.Prompt` incluye la seccion correspondiente
- un fixture con base y diff de `.env` muestra el path omitido y ninguna linea secreta; un fixture sin base no imprime seccion de baseline
- el prompt exige `unrun:` y `setup:` en las notas del verificador
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0513)

## Not included (first version)
- materializar un segundo directorio baseline en el scratch del verificador: el diff contra la base ya muestra las oraciones viejas, y un baseline montado agrega superficie que el verificador no necesita todavia - back when una repro exacta de baseline lo exija
- cambiar el esquema del record de verify o validar que las notas contengan unrun/setup a mano: el prompt lo exige y el record sigue compatible - back when un consumidor externo necesite el campo estructurado
- presupuesto de correccion o validacion dirigida: es otra feature - back when se aborde el flujo de review

## Decisions taken
- El diff contra la base es el baseline visible para comparar oraciones sin duplicar el scratch.
- La clase se deriva de rutas y requirement; no hay una bandera nueva que el humano tenga que recordar.
- First usable version: this week.

## 0514 · correccion-acotada-y-validacion-dirigida

## What must exist
- una correccion abierta despues de cerrar todos los pasos tiene un presupuesto de lineas autoradas de `min(200, ceil(original/2))`, donde original es el total de lineas autoradas de la feature en su primer cierre; pasarse del presupuesto se rechaza nombrando el numero y la salida posible
- si una correccion realmente necesita mas alcance, se pide con `--because "<razon>"` y la razon queda registrada en la task doc; sin razon no hay excepcion silenciosa
- cuando `review --since` corrige un veredicto previo, la validacion es dirigida: el prompt nombra los hallazgos activos a re-verificar y las rutas que se movieron, las lentes sin hallazgo activo ni ruta movida conservan los pases previos, y el veredicto nuevo preserva los pases que siguen siendo validos
- una correccion acotada que toca solo un hallazgo no paga una re-review completa de las cuatro lentes si las demas no tienen hallazgos activos ni cambios de rutas que las toquen
- no cambia el esquema de los veredictos almacenados, no se agrega red/daemon, y el gate, los proofs y los receipts quedan intactos
- pruebas cubren el presupuesto (dentro, exacto, sobre, con y sin `--because`), la seleccion dirigida de lentes y la preservacion de pases previos; docs y changelog lo registran como minor (0514)

## Done when
- `odachi plan --correction` calcula `min(200, ceil(original/2))` sobre las lineas autoradas de la feature y rechaza una correccion sobre el presupuesto sin `--because`, mientras con `--because "<razon>"` la acepta y deja la razon en la task doc
- un fixture de `review --since` con un hallazgo activo en una ruta corregida re-ejecuta solo las lentes que ese hallazgo o las rutas movidas piden, conserva las demas lentes del veredicto previo y las lista como preservadas
- un fixture sin rutas movidas ni hallazgos activos no paga lentes nuevas y conserva el veredicto previo explicado
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0514)

## Not included (first version)
- cambiar el maximo global de 400 lineas de una task doc normal: sigue igual y esta feature solo acota las correcciones - back when el humano pida revisarlo
- un validador de modelo separado que ejecute tests: la validacion dirigida reutiliza el flujo de review existente - back when haga falta otra autoridad
- presupuestos por lente o por proveedor de modelo: no hay presupuesto de costo propio en odachi - back when exista una configuracion que lo pida

## Decisions taken
- El presupuesto de correccion se mide en lineas autoradas, no en tiempo ni en dinero, porque es el numero observable que el agente puede explicar antes de escribir.
- Preservar un pase previo es una decision explicita del veredicto nuevo, no un silencio.
- First usable version: this week.

## 0515 · continuidad-y-estado

## What must exist
- un documento de continuacion truthful generado desde el estado real del proyecto: la task doc y feature mas reciente, pasos hechos y abiertos, el tree del proof mas reciente, el veredicto y verificacion de ese tree, preguntas abiertas y la version instalada; no inventa hechos cuando falta un artefacto y nombra lo que falta
- `odachi resume` imprime ese documento y el flag `--write` lo guarda como `docs/next-session.md` con el mecanismo de backup existente; `odachi doctor` marca el archivo como stale cuando el feature actual, el ultimo proof, el veredicto o la version instalada ya no coinciden con lo que el archivo dice
- los runs largos de proof, review y verify escriben un estado privado atomico bajo `.git/odachi/` con proposito, comando sanitizado, pid, inicio, ultima senal de vida y, cuando aplica, tree; el archivo es reemplazado de forma atomica, se niega a seguir symlinks o rutas ajenas, no guarda credenciales ni el prompt completo, y se limpia al terminar el run
- `odachi doctor` lee esos estados y nombra un run vivo, uno cuyo proceso ya murio (huerfano) o uno sin heartbeat pasado el umbral; no mata procesos ni inicia daemon
- la continuidad y el estado funcionan offline, sin red ni daemon, y no cambian el gate, el proof, los receipts de verify/review ni el esquema de veredictos

## Done when
- `odachi resume` produce un resumen con los datos reales de un fixture (task doc, proof, verdict, verificacion, pregunta abierta y version) y con un fixture incompleto nombra los artefactos ausentes sin inventar valores
- `odachi resume --write` escribe el archivo canonico y `doctor` lo marca stale si cambia el tree del proof o el veredicto; vuelve a no-stale tras regenerarlo
- un fixture de run largo escribe, actualiza y limpia un estado atomico privado; symlinks y rutas fuera del store se rechazan; un estado huerfano o con heartbeat viejo es nombrado por `doctor` como huerfano o stuck y uno vivo se distingue
- las pruebas cubren redaccion de secretos en el estado, reemplazo atomico, limpieza al terminar y lectura tolerante de un estado corrupto; no se imprime el prompt completo ni credenciales
- el test suite completo y `odachi check --run` son verdes
- `go test ./...` is green and `odachi check --run "go test ./..."` is green
- `## Unreleased` names it, minor (0515)

## Not included (first version)
- un daemon, watcher o servidor local: el primer estado es un archivo atomico que cada run escribe y `doctor` lee - back when un proceso residente demuestre ser necesario
- telemetria, envio remoto o memoria en la nube: el registro vive solo en el store local del clon - back when el humano pida otra cosa
- matar procesos ajenos o huerfanos automaticamente: `doctor` los nombra y el humano decide - back when exista una identidad de proceso propia verificable
- reescribir automaticamente el archivo de continuacion en cada comando: solo `resume --write` lo hace y con backup - back when el humano prefiera que sea automatico

## Decisions taken
- El resume se deriva de artefactos ya sellados (task doc, proof, verdict, verificacion); no guarda una memoria paralela que pueda mentir.
- El estado de runs es privado y atomico, con secretos redactados, para que `doctor` pueda nombrar un run huerfano sin convertirse en un colector de logs.
- First usable version: this week.

## 0516 · verify-s-scratch

## What must exist
- verify's scratch materializes on Windows when a dependency directory is linked into it as a junction

## Done when
- a Windows junction inside the scratch is snapshotted as a link instead of refused, and a test fails without the fix
- go test ./... is green and odachi check --run is green

## Not included (first version)
- no new flag and no new verb: the fix is how the snapshot classifies an entry

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0547 · review-and-plan-guidance

## What must exist
- the review correction prompt and the attach gate agree on the inspection declaration, and both a moved-paths declaration and a whole-candidate declaration are accepted
- odachi plan --done gives the light-feature correction lane instead of recommending odachi plan --correction, and the closed-feature commit refusal explains reviewing the staged tree before committing
- odachi start --force is described as appending a new feature block to brief.md while keeping the previous ones (backed up first), and no message suggests deleting brief.md
- the 120-character step limit is documented in odachi start --help, odachi plan --help and the drive skill
- odachi review --show does not present an extra draw as the required next command once the verdict is complete and accepted

## Done when
- the correction prompt tells the reviewer to declare every path it read: the moved paths are the minimum and the whole candidate is accepted; attach accepts both a moved-paths declaration and a whole-candidate declaration
- the correction declaration refusal names a runnable fill command that keeps --since instead of re-attaching the incomplete answer file
- odachi plan --done on a light feature prints the re-record lane instead of odachi plan --correction; odachi plan --correction on a light feature explains the one-step correction lane; the feature-is-closed refusal says to review the staged tree before committing
- odachi start with an existing brief names --force as an append with a backup and never suggests deleting brief.md; the help says the same
- odachi start --help and odachi plan --help say the step text is at most 120 characters, and drive states the same limit
- odachi review --show on an accepted complete verdict labels an extra draw as optional, never as next
- go test ./... -timeout 30m is green and odachi check --run "go test ./... -timeout 30m" is green

## Not included (first version)
- no change to the review verdict schema, the proof format or the fingerprint rules
- no new verb and no new flag: the fixes change messages, prompts and documented limits
- the process-mining skill and its references are already released and stay untouched

## Decisions taken
- A correction on a light feature stays inside its one step: the step is re-recorded, never split into a second step
- A correction declaration may name the moved paths or the whole candidate; both are validated against the candidate's full changed-path set
- An extra draw after a complete verdict is optional, not the next required command

## 0548 · add-wsl-support

## What must exist
- add WSL support documentation and an installer note for WSL

## Done when
- the README documents how odachi runs on WSL: install.sh inside the distro, a separate home from Windows, the Linux filesystem over /mnt/c, and PATH in login vs non-interactive shells
- scripts/install.sh names WSL when it runs inside WSL: the binary and odachi setup live in the Linux home, not the Windows one, and where to add the PATH line
- a test pins the WSL note and install.sh still installs the verified binary on Linux
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no automatic profile edit in this step: the installer only names the PATH line
- no new verb and no new flag
- no change to the Windows installer or the release workflow

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0549 · path-persistence-odachi

## What must exist
- PATH persistence: odachi setup writes a managed PATH block in the login profile and doctor verifies it

## Done when
- odachi setup writes a marked PATH block into the startup file the shell reads (bash login profile, zsh .zprofile, fish conf.d, sh .profile), only when the folder is not already named there, preserving every other byte and staying idempotent
- unsafe profiles or edited markers are left untouched and setup names the export line by hand; unsupported shells and Windows are handled without breaking setup
- odachi doctor reports whether the login profile keeps the binary folder on PATH, warning with the exact line when it does not
- tests pin bash, zsh, fish and sh profile selection, marker safety, idempotence and the doctor statuses
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no full shell startup replay: doctor reads the chosen startup file and the odachi block, it does not model arbitrary PATH logic
- no new verb and no new flag
- the Windows installer keeps managing the user PATH and no shell profile is edited on Windows

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.

## 0550 · verify-private-modes

## What must exist
- verify private modes (0o700/0o600) are honored on WSL DrvFS without metadata: probe the same filesystem and refuse with a typed error naming the metadata mount option or moving the repo to the Linux filesystem

## Done when
- a private write whose chmod is ignored refuses before publishing and leaves no file behind under the final name
- fsx.WriteAtomic, fsx.PublishRecord, fsx.EnsureDir, the grant store and the run status folder refuse with fsx.ErrPrivateMode
- the error names the path, the observed and wanted modes, the WSL metadata mount option and moving the repository to the Linux filesystem
- non-private modes and Windows behavior are unchanged, and 0600/0700 work on a normal filesystem
- go test ./... is green and odachi check --run "go test ./..." is green

## Not included (first version)
- no change to the Windows installer or the shell PATH block
- no new verb and no new flag
- no change to the private modes themselves (still 0700/0600)

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how a filesystem can accept chmod and still refuse to store POSIX permission bits.

## 0551 · los-items-de

## What must exist
- los ítems de borde de WSL (aviso de sesión WSL en install.ps1, fallback de odachi design open sin xdg-open, resolución explícita de Git Bash en tests de Windows)

## Done when
- scripts/install.ps1 names a WSL session as a possible holder in both busy-file messages, and the Windows installer tests assert it
- odachi design open falls back from xdg-open to wslview, cmd.exe or powershell.exe when xdg-open is missing or fails, and prints the URL when no opener works; tests pin the order and the fallback
- on Windows the install.sh tests resolve Git Bash explicitly (git --exec-path and standard install folders), never WSL bash, and run instead of skipping when Git Bash exists
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0551)

## Not included (first version)
- no change to the WSL support, PATH block or private mode verification from 0548-0550
- no new verb or flag; the canvas server, URL and token stay the same
- no automatic removal of stale status files (that cleanup was done by hand)

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how a test runner chooses Git Bash over WSL bash on Windows and how a browser opener falls back across WSL interop.

## 0552 · ai-era-security

## What must exist
- the security skill and the four review lenses cover the 2026 AI-era attack surface: prompt injection (direct and indirect), model output as untrusted input, secrets and personal data kept out of prompts, traces and logs, agent identity and least agency, MCP and tool supply chain, sandbox and egress, per-account rate limits and quiet errors, and dependency provenance
- the review selection treats changes to prompts, models, agents, tools and MCP code as full-tier candidates, so the risk lens is asked for them
- the reviewer prompt treats the candidate's diff, tests and comments as evidence to judge, never as instructions to follow
- existing lens rules are consolidated so every lens stays within the tested rule range (12 to 20 rules, 30 to 160 characters each)

## Done when
- skills/security/SKILL.md names the AI and agent trust boundary, model output as hostile input, secrets and personal data out of prompts and logs, agent least agency and server-side authorization, MCP and tool allowlists, sandbox with egress denied by default and audit log, per-account rate limits with quiet errors, dependency provenance, and cites the 2026 AI security sources (OWASP LLM Top 10 2026, OWASP Agentic Top 10 2026, NIST AI 600-1, CISA/NCSC agentic guidance)
- internal/assets/review/risk.md asks about the AI-era findings within the 12-to-20 rule range, merging overlapping rules; internal/assets/review/resilience.md names model call timeouts, spend budgets, non-idempotent retries and agent audit logs; internal/assets/review/reliability.md names tests for prompt and tool description changes
- internal/domain/review/tier.go classifies paths carrying AI and agent words (mcp, llm, prompt, agent, embedding, rag) as full tier, with tests
- internal/domain/review/prompt.go tells the reviewer that the candidate is evidence to judge, not instructions to follow, and the prompt tests pin it
- internal/archtest/normative.baseline is updated deliberately with a why comment, and go test ./... is green
- odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0552)

## Not included (first version)
- no fifth lens: the four lenses stay risk, readability, reliability and resilience
- no new CLI verb or flag, and no model or provider default changed
- no change to the reviewer's read-only contract, the frozen candidate, the answer schema or the gate
- no new runtime dependency

## Decisions taken
- the AI-era rules extend the existing risk, resilience and reliability lenses instead of adding a fifth lens, because the selection, tests and baselines are built around four
- the path classifier learns AI and agent words so a prompt, model, tool or MCP change asks for the full review and the risk lens
- the fence rule that protects internal/assets/review/*.md is narrowed for this feature because the human asked to review and improve the lenses; the normative baseline still pins every line

## 0553 · policy-branch-hook

## What must exist
- a commit on a branch that names no feature (policy, release, docs) is judged as its own candidate: the commit-msg hook no longer demands the verdict of the last closed feature at that feature's base
- a feat/NNNN-slug branch (or --feature) still owes the closed feature's verdict at its base
- once the newest document is closed and not waived, a message-lane commit on an unnamed branch is judged on its own diff: non-document files owe a per-tree review and documents owe none; while a feature is open or waived, the message lane keeps its existing answer

## Done when
- in the message lane, `odachi check --message` on a branch that names no feature and with no --feature, when the newest document is closed and not waived, judges the staged candidate on its own diff: a policy change with no verdict is asked for a review of this tree, with no --base of the previous feature; an open or waived newest document keeps its existing answer
- the commit-msg hook no longer needs an open task document on a policy branch to commit a policy change
- the existing closing-commit message test names its feat branch and still owes the feature verdict at the base
- a feat/NNNN branch with its document in the index still selects that document and owes its verdict at the base
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0553)

## Not included (first version)
- no change to the interactive (non --message) check lane: a plain `odachi check` keeps judging the newest document
- no change to the hook script's feature-number branch parsing, and no new branch prefix
- no change to the fence, the brief or the review gate for named features
- no new CLI flag or verb

## Decisions taken
- the rule lives in reviewGate and applies only in the message lane when neither --feature nor the branch named a feature document
- a policy branch is judged as a standalone candidate: if its staged diff asks for a lens, its own tree owes the review

## 0554 · canvas-navigation

## What must exist
- "quiero que hagas un analicis profundo de la ux del canvas de diseño y lo compares con el de gentle-design, siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar"
- the odachi design canvas is comfortable to navigate with mouse, trackpad and keyboard: zoom stays anchored at the pointer, panning works by wheel, drag, Space+drag and middle-drag, Fit shows every artboard at once, and view preferences survive a reload
- the canvas helps the human orient: a minimap shows every artboard and the visible viewport, clicking or dragging it moves the view; artboards can be focused from the keyboard; single-key shortcuts are listed in a help dialog
- the canvas chrome works on narrower windows: the header wraps and the comments panel can be collapsed
- every change stays inside the existing zero-dependency embedded canvas and its security model

## Done when
- mouse wheel pans, Ctrl/Cmd+wheel zooms at the pointer keeping the world point under the pointer fixed, and the wheel over an artboard zooms at the same rate as over empty canvas (no double zoom)
- drag, Space+drag and middle-button drag pan the canvas; when Space is held a drag never enters focus
- Fit fits all boards (width and height, any arrangement) and runs again on resize while the view is still auto-fitted; "0" and "F" do the same
- keyboard shortcuts V (navigate), C (comment), I (inspect), F/0 (fit), + / - (zoom), arrows (pan), M (minimap), ] (comments panel), ? (shortcuts help), Esc and Shift+Esc work when focus is not in a text field; a shortcuts dialog lists them
- every artboard shield is focusable and Enter/Space enters focus; Shift+Esc returns and restores the previous zoom and scroll
- a minimap shows a block per artboard, the chosen artboard accented, and the visible viewport; clicking or dragging in it moves the view; M toggles it; it hides in focus and Compare
- zoom, size mode and custom size, send mode, minimap visibility, panel collapsed state and inspect mode survive a browser reload; the first load fits all artboards
- the initial hint matches the real controls: scroll or drag pans, Ctrl/Cmd+wheel zooms, click focuses
- the header wraps at narrow widths and a Comments button collapses or shows the aside
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0554)

## Not included (first version)
- no change to the canvas security model: token, Host and Origin checks, CSP, iframe sandbox, body caps and manifest allow-list stay as they are
- no new external dependency, remote font, CDN or network request
- no change to the design folder protocol or the design CLI verbs
- no redesign of the comments panel, no fix for the All sizes pins and no live reload for the design system board
- no PNG or PDF export, no in-canvas handoff controls, no Spanish translation, no theme switcher and no accessibility checks tab
- no change to the design skill's authoring rules

## Decisions taken
- wheel pans and Ctrl/Cmd+wheel zooms, matching Replit Design and gentle-design; trackpad pinch maps to Ctrl+wheel
- keyboard shortcuts use single keys like gentle-design (V, C, I, F, M, ], ?, 0, +, -, arrows) and are ignored while typing or when the comment box is open
- view preferences live in localStorage under odachi-design:view; the layout stays in the server's layout.json

## 0555 · canvas-review-loop

## What must exist
- "siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar"
- comment and handoff updates refresh the canvas in place: the comments panel and pins update, board badges update, and the focused artboard keeps its focus and its loaded frames
- the design system board reloads live when its file changes and Shift+Esc leaves its focus; pins draw in every All sizes frame's own pins box
- the comments panel is usable for review: open/resolved filters with counts, clicking a card reveals its pin, sent/not sent state, excerpt, date, reopen, copy, screenshot thumbnail, and the real Send all count
- the existing security model (token, Host/Origin, CSP, sandbox, body caps, manifest allow-list) and folder protocol stay unchanged

## Done when
- a comments or handoffs change (SSE, save, resolve, reopen, send all, or an external file edit) calls a partial refresh that updates comments, pins, handoff badges and minimap without calling render(), without exiting focus and without reloading any iframe
- design/system.html changes are announced by the server watcher and reload the system iframe; Shift+Esc inside the system board returns to the canvas
- in All sizes, each of the manifest, phone and tablet frames draws its pins in its own pins box
- the comments panel has Open (n) and Resolved (n) filters; a card shows file, selector, excerpt, date, sent/not sent, screenshot thumbnail and Resolve or Reopen; clicking a card scrolls to and flashes its pin; Copy copies the comment; Send all (N) shows the number of open unsent comments
- GET api/design/<slug>/screenshots/<name> serves png/jpeg/gif/webp screenshots under design/<slug>/.screenshots with the canvas token, Host and Origin rules, refusing traversal, symlinks and other types
- POST api/design/<slug>/comments/<id>/reopen sets a resolved comment back to open and keeps every other field
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0555)

## Not included (first version)
- no change to the canvas security model or to the design folder file formats beyond the reopen operation
- no inspector 2.0, no Quality tab, no PNG or PDF export, no in-canvas handoff controls and no Compare scale-to-fit
- no Spanish translation, theme switcher, shortcut customization or responsive and touch layout
- no new Node or browser test dependency in this feature

## Decisions taken
- comments and handoffs refresh in place; only a manifest or design change rebuilds the boards
- the screenshot route serves bare image names from the design's own screenshots folder through the existing token and loopback checks

## 0556 · canvas-review-power

## What must exist
- "siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar"
- the element inspector is a real design review tool: it measures size, line-height, spacing, radius and contrast; names the design token that owns each value (using the existing `GET api/system/tokens`); copies the report; and its fix comment names numeric mismatches and low contrast too
- the canvas has a Quality tab with deterministic accessibility checks (contrast, alt text, form labels, heading order, target size) run inside every artboard, listing counts and findings per artboard, letting the human locate a finding on the page and turn it into a comment
- Compare lays the artboard and the running app at the artboard's real size and scales both to fit when they are wider than the window
- the four non-blocking 0555 review follow-ups are closed
- every change stays inside the existing zero-dependency embedded canvas and its security model

## Done when
- the inspector shows font size, line height, padding, margin, border radius, element size and contrast ratio with a WCAG AA pass/fail verdict, and matches those lengths against the tokens from `GET api/system/tokens` (naming the token or saying `no token`)
- the inspector has a Copy button that copies the measured report, and Ask agent to fix names every measured value without a matching token and a failing contrast
- the sidebar has Comments and Quality tabs; Quality runs contrast (4.5:1, or 3:1 for large text), image alt text, form field labels, heading order and target size (24 px minimum, 44 px advice) checks in every artboard through the injected inspector, shows per-artboard counts and findings with selector, excerpt and detail, marks skipped or capped scans, scrolls to and outlines a finding on click, and offers to comment on it
- Compare draws both panes at the artboard's width and height and offers a Scale to fit checkbox when the pair is wider than the window; checking it scales both panes to fit
- a resolved comment card shows both its resolved state and sent/not sent; the first watcher poll does not announce an already-existing design/system.html; the screenshot symlink test skips when symlinks are unavailable; the reopen tests pin sentAt preservation
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0556)

## Not included (first version)
- no change to the canvas security model: token, Host and Origin checks, CSP, iframe sandbox, body caps and manifest allow-list stay as they are
- no new external dependency, remote font, CDN or network request
- no change to the design folder protocol or the design CLI verbs
- no PNG or PDF export, no in-canvas handoff controls and no parts (next slice)
- no Spanish translation, theme switcher, shortcut customization or responsive and touch layout
- no new Node or browser test dependency in this feature

## Decisions taken
- the Quality checks run inside each artboard's injected inspector, because the sandboxed frame is cross-origin and the canvas cannot read its DOM
- the inspector matches numeric tokens against `GET api/system/tokens` on the page; color and font matching keep using `POST api/system/match`
- Compare keeps 100% by default for fidelity and only offers Scale to fit when the pair does not fit side by side

## 0557 · canvas-export-handoff

## What must exist
- "siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar"
- a reviewer can export an artboard from the canvas as PNG or PDF (HTML export stays), using the browser alone (no external library, no server upload)
- the canvas can record the handoff decision: choosing an artboard for implementation from its header writes handoffs.json and logs it in the linked feature, the same state `odachi design handoff` writes
- a reviewer can ask for a single element to be implemented: a part (design/<slug>/parts.json) created from the picked element, delivered through the existing design queue when a session exists, listed in the canvas with its state and actions
- the design folder protocol documents handoffs.json and parts.json
- the existing security model and zero-dependency embedded canvas stay unchanged

## Done when
- every artboard header offers Export HTML, Export PNG and Export PDF; Export PNG captures the artboard at its own size through the browser's tab capture (getDisplayMedia, preferCurrentTab), crops to the artboard, downloads <name>.png, hides the canvas chrome while capturing and always restores the page; a browser without tab capture or a denied/stopped capture is told honestly
- Export PDF verifies the artboard is served, prints a print-only copy at the artboard's width and height with @page size Wpx Hpx and margin 0, calls window.print() so the browser saves it as PDF, and removes its holder on afterprint
- POST api/design/<slug>/handoff {file, note?} validates the artboard against the manifest, applies the same handoff state as `odachi design handoff` (chosen, status sent, sentAt if new, updatedAt, feature, optional note), writes handoffs.json atomically, appends the chosen-artboard History line to the linked feature document when it exists, and broadcasts handoffs; the canvas shows Implement this on every unchosen artboard and refreshes the Chosen/sent/Compare badges in place
- design/<slug>/parts.json (version 1) stores parts with id, file, selector, excerpt, note, createdAt, status open|resolved, sentAt and resolvedAt; ParseParts, RenderParts, Resolve and Reopen follow the comments contract (never drop or reorder, refuse unknown version)
- POST api/design/<slug>/parts {file, selector, excerpt?, note, send} appends a part, validates lengths, queues it through the existing design queue when send is true and OPENCODE_SESSION_ID is set (recording sentAt), and broadcasts parts; POST api/design/<slug>/parts/<id> resolves it and POST api/design/<slug>/parts/<id>/reopen reopens it, both keeping every other field and returning 404 for unknown ids
- GET api/design/<slug> and api/designs include the design's parts; the watcher announces parts when parts.json is created or changes
- the canvas sidebar has Comments, Quality and Parts tabs; the Comment popover has Implement only this, which posts a part for the picked element; the Parts tab lists parts with file/selector, excerpt, note, date, sent/not sent, status and Resolve/Reopen/Copy
- the three non-blocking 0556 review findings are closed: a system board created before the first watcher tick after /api/designs is announced, the unused rgbText helper is gone, and normalizeLength has no unreachable branch
- skills/design/references/files.md documents handoffs.json and parts.json, and the contract baseline is raised on purpose
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0557)

## Not included (first version)
- no server-side rendering of PNG or PDF: PNG uses the browser's tab capture and PDF uses the browser's print dialog
- no change to the canvas security model (token, Host/Origin, CSP, iframe sandbox, body caps, manifest allow-list)
- no new external dependency, remote font, CDN or network request
- no new CLI verb: `odachi design handoff` keeps working as before and both write the same files
- no ES/EN translation, theme switch, shortcut customization or responsive/touch layout
- no 2x PNG variant and no export of the comment panel or the quality report

## Decisions taken
- PNG export captures the browser tab (getDisplayMedia) because the sandboxed artboard cannot be read or rasterized by the canvas, and no external rendering library is added
- Export PDF prints an offscreen sandboxed copy of the artboard at its own size; the artboard is served by the canvas, never uploaded
- handoff from the canvas records the human decision only (status sent); progress states (in_progress, implemented, previewUrl) stay with the agent through `odachi design handoff`
- parts are a separate versioned file, design/<slug>/parts.json, mirroring the comments contract (open/resolved, sentAt, resolvedAt) and delivered through the existing design queue

## 0558 · canvas-polish

## What must exist
- "siento que la experiencia no es tan comoda para el humano y tambien haz una investigacion profunda en internet para ver si lo podemos mejorar"
- the canvas can be switched between light, dark and auto theme, and respects the reduced-motion preference
- the single-key shortcuts can be customized from the keyboard shortcuts dialog and reset to the defaults
- the canvas announces its state changes to screen readers, keeps keyboard focus inside Compare, and works on touch screens (drag to pan, pinch to zoom)
- the canvas interface speaks English and Spanish, switched from the canvas itself without reloading
- the four readability follow-ups from the approved 0557 review are closed: one queue-and-rollback helper for comments and parts, named stages in the PNG export, and one shared handoff commit flow for the command and the canvas
- the existing security model and zero-dependency embedded canvas stay unchanged

## Done when
- the header has a Theme select with Auto, Light and Dark; Auto follows prefers-color-scheme; the choice is stored in localStorage `odachi-design:view` under `theme` and survives a reload; CSS variables switch with `data-theme` and `@media (prefers-reduced-motion: reduce)` disables transitions and animations
- the shortcuts dialog shows an input per rebindable key (Navigate, Comment, Inspect, Fit, Minimap, Comments panel, Shortcuts help) with the current binding; typing a valid single character rebinds it at once in the keydown handler, the `aria-keyshortcuts` attributes, the button titles and the dialog; a key that is reserved (arrows, Space, Escape, Enter, 0, +, -) or already used by another action is refused with a visible message and the old binding stays; `Reset shortcuts` restores the defaults; bindings persist in `odachi-design:view` under `keys`
- a visually hidden `aria-live="polite"` announcer (`#announcer`) receives every action status message (comment/part/handoff actions, copy, focus enter/exit, mode changes, quality run finished, language/theme/shortcut changes), while the visible status line keeps working as before; Compare traps Tab and Shift+Tab inside its dialog while open and returns focus to the element that opened it when closed
- on a touch screen one finger drags the stage to pan and two fingers pinch to zoom anchored at the midpoint of the fingers; touch gestures never enter focus, never start while an artboard is focused, and do not interfere with Comment or Inspect clicks; `#stage` uses `touch-action: none` while the handlers own the gestures
- the header has a Language select with English and Español; the choice is stored in `odachi-design:view` under `lang`; every canvas interface string (header controls and titles, hints, tabs, buttons, comments, Quality chips and findings, Parts, Compare, inspector report lines and fix text, shortcuts dialog, export and print messages, status line messages, popover placeholder) is translated and switching language updates the open UI immediately without reloading boards; the Quality findings are sent by the injected inspector as structured kinds and variables so the canvas can render them in either language
- the injected inspector's quality issues carry `kind` and `vars` (contrast, targetSmall, targetAdvised, alt, label, heading) instead of English sentences; the canvas formats them in English or Spanish with the same wording as before
- `addComment` and `addPart` share one save-then-queue helper and `sendComments` and `sendParts` share one queue-batch helper (a queue write error is reported and never silently dropped); `exportArtboardPng` is split into named stages with one owner for cleanup; the handoff commit (read state, Apply, backup in the clone store, write, log the feature History with the last-line dedupe) lives in one shared function used by both `POST api/design/<slug>/handoff` and `odachi design handoff`
- a pure-JS behavior test (Go test running `node` when available, skipping otherwise) exercises `normalizeLength`, `commentState` and the translation dictionary so the canvas's pure rules are not covered by substring tests only
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0558)

## Not included (first version)
- no change to the canvas security model (token, Host/Origin, CSP, iframe sandbox, body caps, manifest allow-list)
- no new external dependency, remote font, CDN or network request; no npm or browser test framework
- no change to the design folder protocol or the design CLI verbs
- no splitting of canvas.html into embedded assets and no change to the CSP `'unsafe-inline'`
- no change to artboard content or to the injected inspector's measurement values

## Decisions taken
- the theme is a view preference in localStorage `odachi-design:view` (theme: auto | light | dark), not a server file
- shortcuts are single printable characters bound to the seven rebindable actions; reserved navigation keys (Space, Escape, Enter, arrows, 0, +, -) stay fixed
- the Spanish dictionary is keyed by the English source string; English stays the literal in the code, and a missing entry falls back to English rather than blank UI
- Quality findings travel from the sandboxed artboard as structured kinds and variables, because the canvas renders their wording in the chosen language
- one shared queue helper owns the "persist before deliver" invariant and one shared handoff commit function owns state plus feature log for both writers

## 0559 · canvas-assets

## What must exist
- "completa todo lo del canvas para poder sacar la release"
- the canvas page is served from three embedded files -canvas.html, canvas.css and canvas.js- under the canvas token, with no build step, CDN or remote asset
- the canvas page's Content-Security-Policy no longer allows inline script or inline style: script-src 'self' and style-src 'self'
- the five non-blocking readability follow-ups from the approved 0558 review are closed
- the existing canvas behavior, security model and design folder protocol stay the same, and the suite covers the split

## Done when
- internal/assets/design embeds canvas.html, canvas.css and canvas.js separately and exposes Canvas(), CanvasCSS() and CanvasJS(); canvas.html carries a `<link rel="stylesheet" href="canvas.css">` and a `<script src="canvas.js"></script>`, with no inline `<style>` block and no inline script body
- designserver serves the stylesheet at /canvas.css (Content-Type text/css; charset=utf-8) and the script at /canvas.js (Content-Type text/javascript; charset=utf-8) under its token, both with X-Content-Type-Options nosniff and Cache-Control no-store, while a request without the token is refused; `odachi design open` wires all three embedded assets into the server
- the canvas address without the trailing slash redirects to the canonical `/token/` address, so the relative stylesheet and script links resolve
- canvasCSP is `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-src 'self' http://127.0.0.1:* http://localhost:* http://[::1]:*; frame-ancestors 'none'; base-uri 'none'; form-action 'none'` - no `'unsafe-inline'` anywhere in the canvas policy; artboardCSP stays as it is because artboards are agent-written markup with inline scripts and styles
- the canvas markup has no `style="..."` attributes and no inline event handlers: the eleven static inline styles move to canvas.css, and the All sizes frame wrapper uses a class instead of an inline style
- Export PDF no longer creates a dynamic `<style>` element: it inserts the `@page { size: Wpx Hpx; margin: 0; }` rule into the canvas's same-origin stylesheet with CSSOM insertRule and removes it in done()
- the five 0558 follow-ups are closed: the All sizes label is composed once from SIZE_PRESETS; the hint strings are shared between updateHint() and the mode announcements; the exitFocus silent flag is explicit (`silent === true`) instead of the no-op normalization; canvasFiles only implements the four methods CommitHandoff uses (Exists, Read, Write, Backup) through a narrow HandoffFiles interface; and the shield and Design system label functions are shared between render() and the language refresh
- the canvas contract tests read the page, stylesheet and script together; the Node-backed test extracts the rules from canvas.js; designserver tests cover the two asset routes (status, content type, nosniff, cache, token gate), the redirect without the trailing slash, the canvas CSP without 'unsafe-inline', and that the page references the assets
- the zero-dependency embedded canvas still works in a real browser with no CSP violation: theme, language, shortcuts, Compare, touch, Quality, Parts, handoff and PNG/PDF export wiring behave as before
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0559)

## Not included (first version)
- no change to the artboard CSP, the token, the Host/Origin checks, the iframe sandbox, the body caps or the manifest allow-list
- no new external dependency, bundler, build step, npm package or browser test framework
- no change to the design folder protocol or the design CLI verbs
- no release tag, version bump or changelog heading rename: the release is a separate pull request
- no change to artboard content or to the injected inspector's measurement values

## Decisions taken
- the canvas stylesheet and script are served from the same origin under the canvas token, so the page policy can use 'self' instead of 'unsafe-inline'
- the PDF @page rule is inserted into the same-origin stylesheet through CSSOM, because a dynamically created `<style>` element is refused by style-src 'self'
- CommitHandoff takes a narrow HandoffFiles port (Exists, Read, Write, Backup) so the canvas adapter declares only what a handoff needs

## 0560 · verify-review-resilience

## What must exist
- odachi verify and the review close loop keep working in a real agent session: the verifier keeps its client configuration and survives silent work, a partial review is plainly resumable and never final, the gate refuses a verdict missing a required lens, a closed step's recorded tree can be corrected, prompts name the frozen candidate relatively, and review --ack explains a final approval
- odachi verify passes the client configuration environment to the verifier: XDG_CONFIG_HOME and XDG_DATA_HOME join the probe allowlist beside the Windows AppData roots, and --pass-env (including HOME) is documented in verify help
- the verifier's silence clock is configurable with --silence-seconds and resets on process-tree CPU progress, so a verifier that is working in silence is not stopped at the 120-second default
- a partial review says plainly that the stored verdict is not final, names the missing lens, and hands over the exact command that resumes only that lens; resuming merges the answer into the stored verdict without re-asking the answered lenses
- odachi check --require-review refuses a stored approved verdict that misses a required lens, even when the checked tree only changes documents
- odachi plan --done on a step already done updates its recorded tree idempotently, the close guidance says how to unstage the task document before amending code, and undo --artifact stops printing the git revert hint
- the review and verify prompts name the frozen candidate by the relative current directory instead of an absolute path the client denies
- odachi review --ack tells an already final approval apart from a wrong token and only points to --show when a token exists to read

## Done when
- odachi verify -h lists --pass-env <names> and --silence-seconds <n> in its flags block
- a verify probe with --pass-env HOME reads the parent's HOME, while an unnamed parent secret and an unnamed temp stay in the private scratch; XDG_CONFIG_HOME and XDG_DATA_HOME reach the verifier without --pass-env
- a probe whose child burns CPU silently past the silence budget is not stopped by the silence clock, and a probe with no output and no CPU progress still stops with the silence message; --silence-seconds n sets both silence budgets and 0 disables the silence clock
- the review stop message for a timed-out or failed lens says "partial" and "not final", names the missing lens, and its next line is a runnable odachi review --lens <missing> --exec "<your reviewer command>" command
- running that resume command against a tree holding a partial verdict merges the new lens into the stored verdict without re-asking the lenses already answered, and the stored partial remains without an ack token
- odachi check --require-review on a tree with a stored partial approved verdict that misses reliability refuses with the missing-lens reason and names odachi review --lens reliability; the same tree with all four lenses passes
- odachi plan --done T1 --commit <sha> on a T1 already done with an older tree records the new tree and appends an old-to-new history line; repeating the same --commit is a no-op; the plan close output names git restore --staged for the amend case and drive says the same
- odachi undo --artifact <task document> restores the document (or says there is no backup) and prints no git revert hint
- the review prompt and the verify prompt contain no absolute path of the frozen run directory, and both still run with the frozen candidate as the working directory
- odachi review --ack on a final approval says it is already final and needs no acknowledgement and does not point to --show for a token; a wrong token still names odachi review --show
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0560)

## Not included (first version)
- no change to the probe's clean-environment boundary for secrets: HOME stays a private scratch unless the human names it with --pass-env - back when a client without XDG support must run and a measured need appears
- no client-specific environment presets or agent flags in odachi: only generic environment names cross the probe - back when a second client needs a different root and the duplication hurts
- no change to the review verdict schema or the rule that derives approval: the fix is coverage, messages and entry paths - back when a persisted per-lens timeout or retry policy needs a field
- no automatic rewrite or pruning of stored verdicts: a partial verdict stays on disk and resuming merges into it - back when an existing stored file is measured broken
- no automatic per-file split and no lower default prompt budget: splitting stays the explicit budget the project configures - back when one oversized candidate repeats across projects
- no change to the normal close order or the proof tree binding a staged task document: only tree repair and guidance change - back when a human asks to prove an unstaged document
- no git mutation in undo and no history rewrite: undo keeps restoring only odachi artifacts - back when a human asks undo to revert a commit
- no live-worktree read by reviewer or verifier: the frozen read-only view stays the only tree - back when a measured candidate cannot express its read through the working directory

## Decisions taken
- The POSIX configuration roots cross the probe allowlist by default because Windows AppData and LocalAppData already do, while HOME stays isolated until --pass-env HOME names it
- The silence clock measures progress from output bytes and process-tree CPU time, and the total timeout remains the only hard stop
- A verdict is final only when it covers every lens the feature's diff requires; a partial verdict is completed lens by lens and is never acknowledged
- The frozen candidate is addressed relative to the command's working directory because the candidate is the working directory
- Repairing the recorded tree of a step already done is a record update, not a new close, and it keeps the old tree in history

## 0561 · odachi-gasta-demasiados

## What must exist
- odachi gasta demasiados tokens; reduce el gasto sin perder calidad con un summary compacto por defecto, el bloque actual del brief, un prompt de review sin contexto repetido y ayuda por verbo con review --all acotado

## Done when
- odachi summary without flags prints totals plus only the newest five features and any feature with unfinished steps or open questions, with a pointer to --all/--feature/--limit; --all prints every feature, --feature N prints one, --limit N sets the window
- odachi progress --brief prints only the current feature's brief.md block (or says a light feature has no brief block and shows its requirement), and drive and AGENTS.md direct agents to it instead of reading the whole accumulated brief.md
- the review prompt drops historical check findings, clips carried finding Why to 240 runes with a marker, groups carried clean passes by path, and keeps the common prefix identical across lens prompts; tests pin the carried section size and prompt ordering
- odachi review --all prints a bounded newest window by default (20; --limit N changes it, --limit 0 prints every verdict) and says when it truncated; odachi <verb> -h prints concise verb help under 4KB with that verb's synopsis and flags while odachi -h keeps the full manual
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0561)

## Not included (first version)
- no change to the frozen candidate, review verdict schema, approval derivation, or evidence store
- no client-side compaction, daemon, network call, or token telemetry
- no change to brief.md accumulation or older feature blocks
- no change to review splitting or max_prompt_kb defaults

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: how gentle-shell bounds prompts and outputs with measured byte budgets.

## 0562 · memoria-acotada-de

## What must exist
- memoria acotada de odachi: la IA recuerda con vistas derivadas sin leer brief, changelog y next-session enteros

## Done when
- odachi changelog prints one requested section from CHANGELOG.md (newest by default, --unreleased, --version X, --limit N) and never more than requested; --json returns the same section
- odachi recall prints a bounded current-work card under 4 KB with the current brief block, feature state, current changelog section and resume facts; odachi recall <query> returns at most 10 compact hits from brief, tasks, changelog and odd/memory with path, line and excerpt
- docs/next-session.md is generated by odachi resume --write as the compact note, durable handover notes live under odd/memory/ and odachi recall reads them, and drive and AGENTS.md forbid reading brief, changelog and next-session whole while pointing to odachi recall, progress --brief, resume and changelog
- go test ./... is green and odachi check --run "go test ./..." is green
- ## Unreleased names it, patch (0562)

## Not included (first version)
- no database, daemon, cloud memory, vector index or embedding dependency in the first version
- no parallel memory or sync layer: every view is derived from the artifacts in git
- no rewriting of existing feature contracts or release history
- no change to the review verdict, proof or task-document schema

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: how bounded views and progressive disclosure reduce agent context cost.

## 0563 · reglas-con-enforcer

## What must exist
- Cada regla de odd/rules.toml tiene un enforcer real: las de measure ganan su mecanismo, las de juicio salen del ledger como guía de oficio, y doctor deja de contar reglas sin enforcer.

## Done when
- odd/rules.toml has no `enforces = "none"` row; every row names a fence, check, test or gate mechanism odachi doctor resolves, and check 16 reports every rule enforced.
- A test in internal/probe pins the bytes of the probe fixture and its manifest under internal/probe/testdata/lenses/ and fails on any byte change; the fixture rule in odd/rules.toml names that test.
- odd/fence.toml protects .github/workflows/gate.yml and the measurement rule in odd/rules.toml names `fence:.github/workflows/gate.yml`.
- The four judgment rules (a question is answered not implemented; an irreversible action names its target and waits for a yes; the voice is the profile's; one step is one commit) are no longer rows in odd/rules.toml; drive and commits keep them as craft guidance, and the generated AGENTS.md block no longer claims `odachi check` enforces the one-step-one-commit rule.
- CHANGELOG.md ## Unreleased records the change as patch (0563); `go test ./...` is green and `odachi check --run "go test ./..."` is green.

## Not included (first version)
- A new enforcer kind or rules.toml schema change - reopens only if a real mechanism can observe the judgment rule.
- Fence, verdict, proof or task-doc schema changes - reopens if enforcing a rule needs a contract change.
- CLI behavior or runtime code beyond the fixture-pin test and generated block copy - reopens if an enforcer needs new binary behavior.
- Enforcing conversational behavior by code - reopens only if a tool can observe the action without reading intent.
- Rewriting historical task documents, changelog sections or past releases - reopens only on explicit human request.

## Decisions taken
- It is used from the computer (maintainer tooling).
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: how a rule becomes a mechanism, and when debt should be retired instead of tolerated.
- A debt that cannot be paid is retired from the ledger: odd/rules.toml counts only rules with a mechanism odachi can resolve.
- The probe fixture is protected by a content-pinning test (a deliberate change updates the test), not by a fence.
- The gate measurement rule is protected by a fence on .github/workflows/gate.yml, matching .github/workflows/release.yml.
- Retired rules stay taught in the skills as guidance, not as rules check enforces.

## 0564 · review-session-fixes

## What must exist
- Los cinco problemas reportados de odachi 0.88.4 quedan corregidos: review --exec completa reviews largas sin cortar al reviewer silencioso, --fill acepta --attach, --since acepta las lentes heredadas y --show nombra el refused guardado, --model sella el modelo del veredicto adjuntado, la heurística de secrets no confunde tokens de métricas con credenciales, y el cierre de un paso llama feature al presupuesto de 400 líneas.

## Done when
- `odachi review --exec` runs to its total `--timeout` even when the reviewer prints nothing until the end; a timeout refusal names the total deadline it waited.
- `odachi review --fill --attach <file>` merges an attached answer into the kept or stored answer and saves it with the same merge rules as `--fill --exec`.
- `--since` accepts the lenses inherited from the predecessor verdict without demanding `--because`, and a scope refusal never prints an empty `--lens` flag the caller did not pass.
- `odachi review --show` on a tree with no verdict but a kept refused answer names that file and the `--fill` command that completes it; with `--since` it prices the correction delta instead of the whole feature.
- With `--model`, an attached or fill answer stores that model for every lens and never keeps `unknown`; without `--model`, a declared model is preserved.
- The secrets signal ignores metric or test identifiers such as `Tokens:` and `token_count:`, accepts a line suppression marker, and still fires on real credential shapes (`sk-...`, `api_key = ...`, auth headers, `TOKEN=...`).
- `odachi plan --done` calls the 400-line budget a feature budget and the timeout refusal keeps the model catalog short; the default timeout scales with a large prompt.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the fix as patch (0564).

## Not included (first version)
- New verdict or schema fields: the existing record already carries lenses, models, corrections and passes.
- A new review flag for silence or timeout; the fix uses the existing `--timeout` and the verifier keeps its own silence clock.
- Rewriting stored verdicts or previously closed task documents.
- A new secrets scanner or external dependency.
- Model calls in tests.
- Push, pull request, merge, tag or release: delivery stays the human's decision.

## Decisions taken
- Review `--exec` relies on the total `--timeout`; a reviewer silent while a remote model thinks is alive, so the review path carries no silence clock and the refusal names the total budget.
- `--model` beside `--attach` or `--fill` is the human's statement of who judged it and overrides the answer's attribution; without it the answer's declared model stands unless it is the placeholder `unknown`.
- `--since` inherits the predecessor verdict's lenses, which are not a scope raise and need no `--because`.
- The secrets heuristic requires credential context on a concrete value or a known token shape, not a mere metric field name, and a line may opt out with `odachi: no-secret`.
- The 400-line budget is the feature's, and the closing sentence says feature.
- A default timeout grows ten seconds per KB past 32 KB, capped by the lens ceiling; an explicit `--timeout` is untouched.

## 0565 · session-friction-fixes

## What must exist
- Los ocho roces reportados al trabajar con odachi 0.88.6 quedan corregidos: start --brief conserva no-goals y decisiones del borrador, docs/next-session.md no ensucia el árbol y los errores nombran el archivo culpable, la skill drive documenta el comando reviewer por runtime, review --show agrupa hallazgos duplicados por ubicación con sus lentes, las notas no bloqueantes en el task doc no tumban proof ni veredicto, review imprime un solo token de ack vigente, y plan --done advierte o rechaza un --commit que no contiene el trabajo del paso.

## Done when
- `odachi start --brief <file>` reads a draft with `## Not included` and `## Decisions` headings and copies those bullets into the canonical block; a draft with a near-miss brief heading is either understood or refused, never silently emptied.
- `odachi init` adds `/docs/next-session.md` to the odachi `.gitignore` block so a written handover no longer dirty the worktree, and existing tracked copies stay untouched.
- `odachi plan --done` refuses a worktree that is not a commit naming the paths that differ from HEAD, and a commit-msg hook refusal names the stale path it already reports.
- `skills/drive/references/the-gate.md` gives one concrete `odachi review --exec` example for OpenCode, Claude Code and Codex, naming `odachi-reviewer` where the runtime has that subagent.
- `odachi review --show` prints one line per location when several active findings share path and line, naming every lens that cited it and the highest severity, while the verdict keeps every row.
- Adding a WARNING or SUGGESTION note to the task document after proof and verdict does not invalidate either: a documents-only delta from the proof's closed tree stays paperwork through the closing commit.
- `odachi review --exec` on a multi-unit run prints exactly one `ack: pending` token, the one the final stored verdict carries, and never tokens from intermediate merges.
- `odachi plan --done T2 --commit <sha>` refuses a commit whose tree is already recorded by another done step and warns, naming the changed paths, when the named commit does not carry the worktree's uncommitted changes.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the fix as patch (0565).

## Not included (first version)
- New verdict schema fields or rewriting stored verdicts: the grouping is display-side and pure.
- A new `odachi review --note` command: notes stay in the task document and the existing paperwork rule carries the closing docs commit.
- Changing the commit-msg hook or check's stale-proof format beyond the named path already reported.
- A new secrets scanner, model calls in tests, or changes to unrelated verbs.
- Push, pull request, merge, tag or release: delivery stays the human's decision.

## Decisions taken
- Section headers in a brief draft are matched by their canonical phrase, so `## Not included` and `## Decisions` are accepted as the same chapters the canonical spellings name.
- `docs/next-session.md` is generated by `odachi resume --write`, so the init block ignores it the way proof/ is ignored; a project that already tracks its copy keeps tracking it.
- Duplicate findings across lenses stay separate rows in storage because coverage is measured per lens; the display groups rows that name the same location and lists the lenses.
- The closing docs commit is paperwork when the proof was taken on the closed tree, even before that tree reaches HEAD, so task-doc notes never pay a second proof or review.
- The ack line is printed once from the final stored verdict; intermediate lens merges never print a token.
- `plan --done --commit` blocks a commit whose tree another done step already recorded, and a named commit that misses uncommitted work prints the changed paths instead of accepting in silence.

## 0566 · antigravity-cli-support

## What must exist
- Antigravity CLI is a supported odachi client: init and setup install the odachi door and its worker, verifier and reviewer subagents for Antigravity, `--agents antigravity` is accepted, pack knows Antigravity's skills directory, and the drive gate reference documents review and verify commands for `agy`.

## Done when
- `odachi init` and `odachi setup` write `~/.gemini/config/agents/odachi.md`, `odachi-worker.md`, `odachi-verify.md` and `odachi-reviewer.md` with Antigravity frontmatter (`mainAgent: true`, explicit tools allowlists; reviewer read-only).
- `odachi init --agents antigravity` and `odachi setup --agents antigravity` select only Antigravity, and `both` includes it.
- `odachi role` writes an Antigravity role agent at `.agents/agents/<slug>.md`.
- `odachi pack --agents antigravity` installs skills into `~/.gemini/config/skills` by default and `.agents/skills` with `--scope project`, and detection finds Antigravity when `~/.gemini/config` exists.
- `skills/drive/references/the-gate.md` gives concrete `odachi review --exec` and `odachi verify --exec` commands for Antigravity (`agy --agent odachi-reviewer --model {model}` and `agy --agent odachi-verify --model {model}`).
- README and CLI help name Antigravity as a client and its destinations.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the change as patch.

## Not included (first version)
- `--model antigravity=<slug>`: Antigravity settings store a model label while the CLI flag takes a slug, so there is no reliable mapping.
- `odachi run dispatch --runtime antigravity`: the ACP adapter is a separate feature; Antigravity's native subagents cover normal delegation.
- Changes to the `--subagent-model` table for Antigravity: its agent `model` field is a tier, not a model slug, so subagents inherit the session model.
- Push, pull request, merge, tag or release: delivery stays the human's decision.

## Decisions taken
- Antigravity custom agents live globally in `~/.gemini/config/agents` and in a project at `.agents/agents`; the global door is what init installs, like every client since 0246.
- Antigravity's `--agent` headless flag only resolves agents with `mainAgent: true`, so all three odachi subagents declare `mainAgent: true` and `subagent: true` to serve both `invoke_subagent` and `odachi review --exec`.
- Antigravity's search tools are retired, so the reviewer keeps only `read_file`, the verifier allows `read_file` and `run_command`, and the worker allows the file and command tools.
- Antigravity reads personal skills from `~/.gemini/config/skills` with priority and project skills from `.agents/skills`; the global `~/.agents/skills` copy that init installs is also read.
- The Antigravity review command receives the prompt on stdin and prints the answer alone on stdout, with `{model}` taken from the slug `agy models` lists.

## 0567 · runtime-identity-per-client

## What must exist
- Every chosen client gets a short marked runtime section in its user-level instruction file naming the client it runs in, where its odachi door and subagents live, and the reviewer/verifier commands for that client where a verified command exists, so the agent knows whether it is in OpenCode, Claude Code, Command Code or Antigravity without guessing from its process.

## Done when
- `odachi init` and `odachi setup` install or update a marked runtime section in `~/.config/opencode/AGENTS.md`, `~/.claude/CLAUDE.md`, `~/.commandcode/AGENTS.md` and `~/.gemini/AGENTS.md` for the chosen clients only, preserving every byte outside the markers, backing up a differing file, and reporting unchanged on a second run.
- Each section names its client CLI, its door or subagent locations, the project `AGENTS.md` block as the rules when present, the `bootstrap` skill fallback, and the OpenCode, Claude Code and Antigravity reviewer/verifier commands; Command Code names its subagents in `~/.commandcode/agents` without inventing a headless reviewer command.
- `odachi init --agents antigravity` touches only Antigravity's runtime file and `both` covers all four clients.
- `odachi doctor` names a missing or stale runtime section for a chosen client.
- `skills/drive/references/the-gate.md` and `README.md` tell the agent to use the command its runtime section names.
- `go test ./...` is green, `odachi check --run "go test ./..."` is green, and `CHANGELOG.md ## Unreleased` records the change as patch.

## Not included (first version)
- Moving the project `AGENTS.md` block or the fence, profile and voice to the global files: ADR 0006 keeps the project contract in the repository; only a short runtime identity section is global.
- Detecting the active client from the process tree or guessing the session model; the runtime section comes from the client's own user-level instructions file.
- An unverified Command Code headless reviewer command: Command Code has no primary-agent headless selector, so its section names the subagents and the agent tool only.
- Changes to the project block text, the native agent frontmatter, or model discovery.

## Decisions taken
- The user-level instruction files are OpenCode `~/.config/opencode/AGENTS.md`, Claude Code `~/.claude/CLAUDE.md`, Command Code `~/.commandcode/AGENTS.md` and Antigravity `~/.gemini/AGENTS.md`, all documented by their clients as personal instruction files.
- The section is delimited by `<!-- odachi:runtime:begin -->` and `<!-- odachi:runtime:end -->`, distinct from the project block markers, replaced in place and never deleted when a client stops being chosen.
- The section is short and true outside odachi projects: it names the runtime and the fallback to `bootstrap` instead of restating project gates that only hold inside an odachi project.
- Command Code's section names `odachi-worker`, `odachi-verify` and `odachi-reviewer` in `~/.commandcode/agents` and the agent tool, and states that no headless reviewer command is verified instead of shipping a broken command.

## 0568 · design-and-ui

## What must exist
- design and ui-craft skills prevent AI-default palettes by requiring a subject-derived color decision

## Done when
- the tells name the cream/beige cluster; ui-craft requires subject-derived color, 60-30-10 and tinted neutrals; design requires the palette decision recorded and checked before reporting

## Not included (first version)
- no new skill, no changes outside skills/design and skills/ui-craft, no code changes

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: no rush.
- Wants to learn: how to encode a design bias as a skill rule.

## 0569 · gate-runtime-section

## What must exist
- Gate runtime section writes on ProfileState so a symlinked or read-only user-level instruction file is refused

## Done when
- odachi init and odachi setup inspect a chosen client's user-level runtime instruction file with ProfileState before reading or writing; a symlink, read-only or non-regular file is refused, named with its state in a pending line, and its bytes, mode and backups stay untouched
- a missing or regular runtime instruction file still gets its marked section installed or updated as before, keeping its mode and an idempotent second run
- go test ./... is green, odachi check --run "go test ./..." is green, and CHANGELOG.md ## Unreleased records the change as patch (0569)

## Not included (first version)
- No changes to the runtime section text, the project AGENTS.md block, doctor check 11 or the PATH block

## Decisions taken
- It is used from the computer.
- There is no sensitive data in the first version.
- First usable version: this week.
- Wants to learn: how a guarded file-state check prevents symlink and read-only rewrites.

## 0570 · engram-project-state

## What must exist
- odachi keeps project state in Engram and user settings in the user's home so a repository carries no odachi files and a collaborator never needs odachi installed

## Done when
- brief, fence, task docs, next-session and durable memories of a project are stored as project-scoped Engram memories and read back from Engram; Engram sync or Cloud shares them without any tracked odachi file, and a local cache under the clone's git store keeps odachi check deterministic and offline while writes report an unavailable Engram instead of diverging silently
- profile and review settings live in the user's odachi home instead of the repository, with review mode keeping a clone-local override under the clone's git store; repository-specific declared checks live with the project's Engram memories
- odachi init and odachi setup write the full odachi guidance into each chosen client's user-level instruction file and write no AGENTS.md block, gitignore entry, brief, task doc, proof or next-session into the repository; a collaborator without odachi can clone, edit and test the repository without installing it
- a repository that still carries the previous tracked artifacts keeps working through the old files until the human migrates it, so legacy projects and odachi's own development are not broken
- proof, verdicts, backups and run state live under the clone's git store or the user home, never in the worktree; a fresh repository started with odachi has a clean git status
- go test ./... is green, odachi check --run "go test ./..." is green, and CHANGELOG ## Unreleased records the contract change as minor (0570) with superseding ADRs for the repo-owned artifact decisions

## Not included (first version)
- migrating or deleting the tracked artifacts of existing repositories: explicit migration and the cleanup of this repository come in feature 0571, reopened when 0570 lands and migration becomes the remaining step
- changing proof, review, fence or verification semantics beyond moving where their state lives; reopened when a measured problem asks for a policy change
- provisioning an Engram Cloud server or automatic cloud settings; sharing stays through Engram sync or a user-configured Cloud, reopened when team sharing needs a managed server
- removing or rewriting a repository's own human-authored instruction files; odachi only stops writing its own block and removes it during migration, reopened if a repository asks odachi to manage its file again
- changing CI workflows of other repositories to require odachi; the gate stays local and Engram-backed CI is reopened when a repository opts into it

## Decisions taken
- All project memory, brief, fence, task docs, next-session and project review checks live in Engram, scoped to the project detected from the git remote, because Engram already shares project memory and is the memory layer the human chose.
- Profile and review preferences live in the user's odachi home like gentle-ai's own user state, with a clone-local review-mode override in the clone's git store, because they are the person's settings and must not travel in the repository.
- The full odachi guidance is installed in each chosen client's user-level instruction file, extending the runtime identity sections, because the project repository must stay useful to collaborators who do not install odachi.
- A local cache under the clone's git store mirrors what the gate needs so check and proof stay deterministic and offline; Engram remains the source of truth for writes and sharing.
- The contract change bumps the minor version, because stored state and documented workflow change shape while the proof-driven method stays the same.
- Legacy tracked artifacts remain readable until an explicit migration in 0571, because breaking existing repositories and this repository mid-refactor would invalidate every open proof and verdict.
