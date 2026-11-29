# deliver-recoverable-leased
Base: 9409365aa630abf7fb6990d5175e4a17a42aef13
Slice: 3000 - T1 lease recovery uses 2698 authored lines; managed dispatch and output-tree capture move to 0371

## Requirements (verbatim, from the user)
R1 · "Deliver recoverable leased worker execution: stale and orphan lease recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"

## Done when
- stale and orphan leases are recovered without removing live work, and cleanup failure is reported rather than sealed
- go test ./... and odachi check --run are green

## Steps
- [x] T1 · recover stale and orphan leases and clean up safely   R1 · route:delegated/odachi-worker · skills:tests,security,data,use-modern-go · tree:b786ecd2d88d8b6ec7012cb6e3e15ba69c18fd3a
- [x] T2 · move managed dispatch and output-tree capture scope to 0371   R1 · route:inline · tree:b786ecd2d88d8b6ec7012cb6e3e15ba69c18fd3a

## History
L1 · "Deliver recoverable leased worker execution: stale and orphan lease recovery, managed dispatch with fresh grants and sessions, output-tree capture and safe cleanup"
L2 · PREGUNTA P1 · "0370 estima ~2200 lineas en tres pasos: recovery de leases, dispatch gestionado y captura de output. ¿Aceptas Slice: 2400 para cubrir pruebas reales y evitar otro ajuste a mitad de feature?"
L3 · VOS P1 · "Aceptar Slice 2400 - three independently reviewed recoverable leased-worker steps"
L4 · PREGUNTA P2 · "Para recuperar leases sin borrar trabajo vivo, T1 usara el run journal como unica prueba de stale: attempt pendiente o desconocido se deja intacto; attempt terminado permite cleanup. La edad no sera prueba. ¿Aceptas esta regla o prefieres anadir un TTL explicito?"
L5 · VOS P2 · "Aceptar run journal como unica prueba de stale; pending o desconocido se deja intacto y la edad no borra"
L6 · OFICIO · "Use authoritative attempt settlement as the only stale proof; unknown or pending work is preserved and age never authorizes deletion" (porque gentle-ai recovers from authoritative state and cleans only owned paths; our lease record has no heartbeat, so a TTL would infer death without evidence)
L7 · OFICIO · "Unrecorded worktree paths are reported, never deleted, because no run or attempt binding can prove them stale" (porque The accepted run-journal rule fails closed when the lease record is absent; git registry membership alone does not identify a live attempt)
L8 · OFICIO · "Recovery publishes a durable <id>.recovered tombstone instead of an ephemeral marker; the tombstone preserves cleanup authority across crashes and prevents identity reuse" (porque An ephemeral no-replace marker closes concurrent deletion but can strand a settled lease forever after a crash; a strict tombstone can be resumed safely while Create refuses the identity)
L9 · OFICIO · "Split lease recovery into recover.go for API and enumeration plus recover_cleanup.go for tombstone and deletion state transitions" (porque The combined production file exceeds the reviewer prompt budget; separating read-only orchestration from destructive cleanup keeps each immutable review candidate bounded without changing behavior)
L10 · PREGUNTA P3 · "T1 de 0370 esta listo para commit con review, verificacion y proof verde; midio 2698 lineas y la feature va en 2762/2400. ¿Aceptamos Slice: 3000 para cerrar 0370 solo en recovery y abrir 0371 para dispatch y captura de output, o subimos 0370 a Slice: 4000?"
L11 · VOS P3 · "Cerrar 0370 en recovery con Slice 3000 y abrir 0371 para dispatch y captura de output"
L12 · OFICIO · "Close 0370 at authoritative lease recovery and move managed dispatch plus output-tree capture to 0371" (porque T1 measured 2698 authored lines and the human chose a fresh feature boundary instead of raising 0370 to 4000)
L13 · PRUEBA · "T1 reached reviewed and independently verified tree ffc7819e659f88a500852e02c2f0c331df24bc65 with proof/0370-deliver-recoverable-leased.txt before the documentation-only close delta"
L14 · CIERRE · "T1 and the 0371 migration closed at commit 5e4594b and tree b786ecd2d88d8b6ec7012cb6e3e15ba69c18fd3a with approved review, independent verification and full go test ./... proof"
