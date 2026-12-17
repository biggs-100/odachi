# commandcode-client
Base: 7dd4e7ad0d353dfa02f1df9b36d5faa97bf7318c
Mirror: odd/commandcode-client/tasks

## Requirements (verbatim, from the user)
R1 · "odachi solo le damos soporte a opencode: quiero ahora darle soporte tambien a commandcode como cliente"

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

## Steps
- [x] T1 · Command Code en la tabla de agentes: skills en .commandcode/skills, deteccion y pack propios   R1 · S2 · route:inline · tree:61fb14ef108f8ab68a433ba524cf4f18e5c579ad
- [x] T2 · Los tres subagentes de Command Code con herramientas por rol, sin espejo primario ni puerta   R1 · S3 · route:inline · tree:a38bf3ca77f17a4750eda3da1b2e4f06cc2916ba
- [x] T3 · Seleccion de clientes con Command Code, both sobre los tres y pantalla de clientes de la TUI   R1 · S4 · route:inline · tree:38600a3b6ca595c520ec2034875997e0685d1a1f
- [x] T4 · doctor detecta Command Code y compara sus subagentes sin exigir archivo primario ni puerta   R1 · S5 · route:inline · tree:6ad5c5048d83babfff82752f4737bd4d86f7c64b
- [x] T5 · Modelo de Command Code en la clave model de su archivo de ajustes: init, setup y TUI   R1 · S6 · route:inline · tree:d5545bb8a8a6dd72948eabbfe316613db6b64ee2
- [x] T6 · Ayuda, README y frames de la TUI nombran Command Code; changelog registra 0503 en Unreleased   R1 · S7 · route:inline · tree:aeb2a22b4f32a3ec77729d0b52ed989fef6107da

## History
L1 · "odachi solo le damos soporte a opencode: quiero ahora darle soporte tambien a commandcode como cliente"
