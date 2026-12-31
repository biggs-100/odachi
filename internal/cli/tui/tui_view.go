package tui

import (
	"fmt"
	"github.com/biggs-100/odachi/internal/app/configure"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/profile"
	tea "github.com/charmbracelet/bubbletea"
	"sort"
	"strings"
)

func (m tuiModel) move(delta int) tuiModel {
	switch m.step {
	case stepState:
		m.menu = clamp(m.menu+delta, len(tuiMenu))
	case stepScope:
		m.scope = clamp(m.scope+delta, len(tuiScopes))
	case stepClients:
		m.client = clamp(m.client+delta, len(tuiClients))
	case stepSkills:
		m.skills = clamp(m.skills+delta, len(tuiSkills))
	case stepVoice:
		m.voice = clamp(m.voice+delta, len(tuiVoices))
	case stepReview:
		m.reviewCursor = clamp(m.reviewCursor+delta, 1+len(tuiLenses))
	}
	return m
}

// modelPickerHelp names the model picker's keys while it is open: typing
// filters -backspace and ctrl+u edit that filter-, the arrows move inside
// the filtered subset, and esc first clears the filter and only then closes
// (0481).
const modelPickerHelp = "escribir filtra · ↑↓ · enter · ctrl+u limpia · esc"

// helpKeys is the one decision that names the keys in the footer. While a picker
// or an editor owns the keyboard, its keys replace the section's: arrows move the
// nested list, typing fills the buffer, enter keeps the value and esc closes the
// control. With no control open, the section keeps its own keys. The open control
// is state of the machine, not of the screen, so profile, models and limits share
// this one helper instead of each repeating the conditional (0343). The model
// picker is its own case since 0481: it is the one picker that filters, so its
// footer names the filter keys instead of the profile picker's.
func (m tuiModel) helpKeys(section string) string {
	switch {
	case m.helpOpen:
		return "esc o ? volver · ctrl+c salir"
	case m.pickingModel:
		return modelPickerHelp
	case m.picking:
		return "↑↓ elegir · enter cambiar · esc volver · ? ayuda"
	case m.editing:
		return "escribir · enter cambiar · esc volver"
	case m.checkOpen:
		return "↑↓ campo · enter editar · esc cerrar · ? ayuda"
	case m.applying:
		return "aplicando… esc y q no salen"
	default:
		// Navigation names the help key beside its own. The sections whose
		// line ends "se aplican en el resumen" are reworded to "al aplicar"
		// here -their call sites pass that long phrase- so the named key
		// still fits the sixty columns the frames are saved at (0482).
		return strings.Replace(section, "se aplican en el resumen", "al aplicar", 1) + " · ? ayuda"
	}
}

// View renders the screen the wizard is on inside the shared chrome. The copy
// is Spanish because the human reads it; the identifiers and the code stay
// English.
func (m tuiModel) View() string {
	// Every screen is drawn inside the frame, then passed through the width
	// the terminal reported: single-token values are middle-truncated by
	// their own rows, and this pass is the backstop that keeps prose -hub
	// facts, notices, remedies- inside the columns (0479, 0490).
	return m.fitWidth(m.frame())
}

func (m tuiModel) screen() string {
	if m.helpOpen {
		return m.viewHelp()
	}
	switch m.step {
	case stepScope:
		return m.viewChoices("Qué configurar", scopeLabels(), m.scope)
	case stepClients:
		return m.viewChoices("Clientes", clientLabels(), m.client)
	case stepSkills:
		return m.viewChoices("Skills", tuiSkills, m.skills)
	case stepVoice:
		return m.viewChoices("Voz · "+voiceScopeLabels[m.voiceScope], tuiVoices, m.voice)
	case stepReview:
		return m.viewReview()
	case stepSummary:
		return m.viewSummary()
	case stepApply:
		return m.viewApply()
	case stepProfile:
		return m.viewProfile()
	case stepModels:
		return m.viewModels()
	case stepLimits:
		return m.viewLimits()
	case stepChecks:
		return m.viewChecks()
	default:
		return m.viewState()
	}
}

// viewHelp is the complete key list ? opens in navigation: the real keymap
// grouped by context, inventoried from the Update handlers -the global quit,
// the wizard's navigation, the sections and their controls, the filtering
// model picker, the line editor, the checks fields and the apply block. It
// is composed for the smallest designed size, 60x20, so nothing scrolls away
// at twenty rows (0482). The frame lifts its heading into the body it
// replaces and keeps the standing chrome's header and footer around it
// (0490).
func (m tuiModel) viewHelp() string {
	var out strings.Builder
	out.WriteString(tuiLook.titleLine("odachi "+m.state.Version+" · teclas") + "\n\n")
	header := func(text string) { out.WriteString(tuiLook.mutedLine(text)) }
	line := func(text string) { out.WriteString("  " + text + "\n") }

	header("global")
	line("ctrl+c salir siempre · q salir al navegar")
	header("navegación")
	line("↑↓ o j/k elegir · enter seguir/abrir · esc volver")
	line("tab: voz ámbito · review: tab resumen, enter alterna")
	header("perfil · modelos · límites")
	line("↑↓ o j/k elegir · enter abre o elige · esc cierra/vuelve")
	header("filtro de modelos")
	line("escribir filtra (j/k/q incluidos) · ↑↓ · enter confirma")
	line("ctrl+u limpia · backspace borra · esc limpia o cierra")
	header("editor")
	line("escribir inserta · ←→ mueven · inicio/fin · enter guarda")
	line("backspace borra antes · supr borra · esc descarta")
	header("checks")
	line("↑↓ o j/k campo · enter abre o edita · esc cierra o vuelve")
	out.WriteString("  " + tuiLook.factLabel.Render("al aplicar:") + " ni esc ni q abandonan a mitad\n")
	out.WriteString(tuiLook.helpLine("esc o ? volver · ctrl+c salir"))
	return out.String()
}

// viewState is the hub: where the project is, and the sections a person can
// open. It is the screen the wizard comes back to, which is what makes a change of
// mind possible at all (0336).
func (m tuiModel) viewState() string {
	var out strings.Builder
	out.WriteString(m.header("instalación y configuración"))
	out.WriteString(m.facts())
	out.WriteString("\n")
	out.WriteString(tuiLook.windowLines(windowFor(m.menu, len(tuiMenu), m.listRows()), func(i int) string {
		return tuiLook.row(i == m.menu, middleTruncate(tuiMenu[i].label, m.termWidth()-4))
	}))
	out.WriteString(tuiLook.helpLine("↑↓ elegir · enter abrir · q salir · ? ayuda"))
	return out.String()
}

// viewProfile renders the six axes of the profile in force: what each one says
// today, the values it may take, and the row that writes them. The section is a
// map of the file, never a second copy: an empty value means the profile inherits
// it, and a value chosen here is a choice until it is applied (0336).
func (m tuiModel) viewProfile() string {
	var out strings.Builder
	out.WriteString(m.header("perfil " + m.state.Voice))
	axes := len(m.state.Axes)
	out.WriteString(tuiLook.windowLines(windowFor(m.profileCursor, axes+1, m.listRows()), func(i int) string {
		if i == axes {
			return tuiLook.row(m.profileCursor == axes, "aplicar los cambios")
		}
		var row strings.Builder
		axis := m.state.Axes[i]
		// The value column is twelve cells wide by design, so a longer token
		// is middle-truncated to the column it keeps; the allowed list takes
		// what the width leaves after the name and that column, and a name
		// that alone busts the width is middle-truncated instead of pushing
		// the rest of the row off the screen (0479).
		name := axis.Name
		shown := middleTruncate(shownAxis(m.value(axis)), rowWidth)
		used := 4 + max(rowWidth, visibleWidth(name)) + 1 + rowWidth + 1
		allowed := strings.Join(axis.Allowed, " ")
		if used+1 > m.termWidth() {
			name = middleTruncate(name, m.termWidth()-4-1-rowWidth-1)
			allowed = ""
		} else {
			allowed = middleTruncate(allowed, m.termWidth()-used)
		}
		row.WriteString(tuiLook.rowValues(i == m.profileCursor && !m.picking, name,
			fmt.Sprintf("%-*s", rowWidth, shown), allowed))
		if m.picking && i == m.profileCursor {
			row.WriteString(tuiLook.windowLines(windowFor(m.pickCursor, len(axis.Allowed), m.nestedRows()), func(j int) string {
				return tuiLook.subRow(j == m.pickCursor, middleTruncate(axis.Allowed[j], m.termWidth()-nestedGutter))
			}))
		}
		return row.String()
	}))
	if m.fieldMsg != "" {
		out.WriteString("\n")
		switch {
		case strings.HasPrefix(m.fieldMsg, "falló"):
			out.WriteString(tuiLook.failureLine(m.fieldMsg))
		case strings.HasPrefix(m.fieldMsg, "aplicado:"):
			out.WriteString(tuiLook.successLine(m.fieldMsg))
		default:
			out.WriteString(tuiLook.warningLine(m.fieldMsg))
		}
	}
	out.WriteString(tuiLook.helpLine(m.helpKeys("↑↓ elegir · enter cambiar · esc volver · q salir")))
	return out.String()
}

// profileKey drives the editor: the rows, the value picker they open, and the row
// that writes what the human chose. Esc leaves the section and the file alone, so
// nothing reaches the disk before that last row (0336).
func (m tuiModel) profileKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "q" {
		return m, tea.Quit
	}
	if m.picking {
		switch msg.String() {
		case "esc":
			m.picking = false
		case "up", "k":
			m.pickCursor = clamp(m.pickCursor-1, len(m.state.Axes[m.profileCursor].Allowed))
		case "down", "j":
			m.pickCursor = clamp(m.pickCursor+1, len(m.state.Axes[m.profileCursor].Allowed))
		case "enter":
			axis := m.state.Axes[m.profileCursor]
			m.pending[axis.Name] = axis.Allowed[m.pickCursor]
			m.picking = false
		}
		return m, nil
	}

	switch msg.String() {
	case "esc":
		m.step = m.backStep()
	case "up", "k":
		m.profileCursor = clamp(m.profileCursor-1, len(m.state.Axes)+1)
	case "down", "j":
		m.profileCursor = clamp(m.profileCursor+1, len(m.state.Axes)+1)
	case "enter":
		if m.profileCursor == len(m.state.Axes) {
			return m.applyProfile()
		}
		m.picking = true
		m.pickCursor = indexOf(m.state.Axes[m.profileCursor].Allowed, m.value(m.state.Axes[m.profileCursor]))
	}
	return m, nil
}

// value is what a row shows: the value chosen in this run, or what the file says.
func (m tuiModel) value(axis profile.Axis) string {
	if chosen, ok := m.pending[axis.Name]; ok {
		return chosen
	}
	return axis.Value
}

// applyProfile writes the axes the human changed, one at a time, and stops at the
// first failure: a half-written profile is reported, never hidden (0336).
func (m tuiModel) applyProfile() (tea.Model, tea.Cmd) {
	if len(m.pending) == 0 {
		m.fieldMsg = "no hay cambios que aplicar"
		return m, nil
	}
	if m.run == nil {
		return m, nil
	}

	written := make([]string, 0, len(m.pending))
	for _, axis := range m.state.Axes {
		value, ok := m.pending[axis.Name]
		if !ok {
			continue
		}
		if err := m.run.Field(axis.Name, value); err != nil {
			m.fieldMsg = "falló " + axis.Name + ": " + err.Error()
			return m, nil
		}
		written = append(written, axis.Name+"="+value)
		m.state.Axes = withAxisValue(m.state.Axes, axis.Name, value)
		// Recorded per write, not after the loop: an axis that landed before a
		// later failure is still on disk and has to be defended (0336).
		m.edited[axis.Name] = value
	}
	m.pending = map[string]string{}
	m.fieldMsg = "aplicado: " + strings.Join(written, ", ")
	return m, nil
}

// withAxisValue records what was written, so the screen shows the file it just
// produced instead of the one it read at the start.
func withAxisValue(axes []profile.Axis, name, value string) []profile.Axis {
	for i := range axes {
		if axes[i].Name == name {
			axes[i].Value = value
		}
	}
	return axes
}

// shownAxis names an empty value the way the file means it: inherited.
func shownAxis(value string) string {
	if value == "" {
		return "(hereda)"
	}
	return value
}

// viewSummary is the last screen before the apply: the choices as they will be.
func (m tuiModel) viewSummary() string {
	return m.header("resumen") + m.facts() + tuiLook.helpLine("enter aplicar · q salir · ? ayuda")
}

// viewApply renders the outcome of every planned operation. While the chain
// runs, the step in flight carries the cursor glyph and a muted ellipsis -one
// static mark, no animation- and the steps behind it stay plain (0482).
func (m tuiModel) viewApply() string {
	var out strings.Builder
	out.WriteString(m.header("aplicar"))
	for _, step := range m.result.Steps {
		mark := "·"
		switch step.Status {
		case configure.Done:
			mark = "✓"
		case configure.Failed:
			mark = "✗"
		}
		line := mark + " " + step.Label
		if step.Err != nil {
			line += ": " + step.Err.Error()
		}
		switch step.Status {
		case configure.Done:
			out.WriteString(tuiLook.successLine(line))
		case configure.Failed:
			out.WriteString(tuiLook.failureLine(line))
		default:
			out.WriteString("  " + tuiLook.subtitle.Render(line) + "\n")
		}
	}
	if m.applying {
		out.WriteString("  " + tuiLook.cursor.Render(cursorGlyph) + " " +
			tuiLook.subtitle.Render(m.applyCurrent.op.Label+" …") + "\n")
		for _, task := range m.applyQueue {
			out.WriteString("  " + tuiLook.subtitle.Render("· "+task.op.Label) + "\n")
		}
	}
	if m.applied {
		out.WriteString("\n")
		if m.result.Code == configure.CodeBlocked {
			out.WriteString(tuiLook.failureLine(m.result.Message))
		} else {
			out.WriteString(tuiLook.successLine(m.result.Message))
		}
	}
	if m.checkNotice != "" {
		out.WriteString(tuiLook.warningLine(m.checkNotice))
	}
	footer := "q salir · ? ayuda"
	if m.applying {
		footer = "aplicando… esc y q no salen"
	}
	out.WriteString(tuiLook.helpLine(footer))
	return out.String()
}

// viewChoices renders one single-choice screen with its cursor.
func (m tuiModel) viewChoices(title string, options []string, cursor int) string {
	var out strings.Builder
	out.WriteString(m.header(title))
	out.WriteString(tuiLook.windowLines(windowFor(cursor, len(options), m.listRows()), func(i int) string {
		return tuiLook.row(i == cursor, middleTruncate(options[i], m.termWidth()-4))
	}))
	out.WriteString(tuiLook.helpLine("↑↓ elegir · enter seguir · esc volver · q salir · ? ayuda"))
	return out.String()
}

// applyKind is which flow one apply step belongs to. The flows keep the stop
// and continue behaviour the synchronous apply had: a core failure stops the
// core plan, a field failure stops nothing, and the limits and checks writes
// run only while the result is still clean (0482).
type applyKind int

const (
	applyCore applyKind = iota
	applyField
	applyLimits
	applyChecks
)

// applyTask is one step of the apply chain: the operation it draws, the flow
// it belongs to, and the one runner call it makes when its command runs.
type applyTask struct {
	kind         applyKind
	op           configure.Operation
	gateOK       bool // limits and checks: skip while the result is blocked
	needsApprove bool // checks only: a name or command change asks for a fresh approval
	do           func(run tuiRun) error
}

// applyStepMsg is one step's answer, delivered off the key loop the way the
// catalog probe is: the screen never blocks on the runner (0482).
type applyStepMsg struct {
	err error
}

// apply builds the chain the confirm on the summary starts: the configure plan
// first, then the field reaffirm, the limits and the checks writes, in the
// order the synchronous apply ran them. Nothing runs until enter: q before it
// leaves the tree alone, and the first step runs only when its command does.
func (m tuiModel) apply() (tea.Model, tea.Cmd) {
	if m.run == nil {
		return m, nil
	}
	state := configure.State{
		Clients:               m.state.Clients,
		Skills:                m.state.Skills,
		Voice:                 m.state.Voice,
		VoiceScope:            m.state.VoiceScope,
		ReviewMode:            m.state.Review,
		LensModels:            m.state.Models,
		LensModelsFromHub:     m.lensFromHub,
		SubagentModels:        m.state.Subagents,
		SubagentModelsFromHub: m.subagentsFromHub,
		Verify:                m.verifyChoice(),
		ClientModels:          m.clientModelChoices(),
		Project:               m.init,
	}
	m.step = stepApply
	m.applied = false

	var tasks []applyTask
	normalized, problems := configure.Normalized(state)
	if len(problems) > 0 {
		// As configure.Apply left it: no core steps, the problems as the
		// message, and the flows behind the plan still judged by the code.
		m.result = configure.Result{Code: configure.CodeBlocked, Message: strings.Join(problems, "; ")}
	} else {
		m.result = configure.Result{Code: configure.CodeOK}
		for _, op := range configure.Plan(normalized) {
			op := op
			tasks = append(tasks, applyTask{kind: applyCore, op: op, do: func(run tuiRun) error {
				return configure.ApplyOne(normalized, op.ID, run)
			}})
		}
	}
	// The voice op recomputes every field from the builtin, whatever order the run
	// took, so the axes the human wrote here are re-applied after it: an explicit
	// edit is the last word, and a write that landed before a failure is defended
	// too (0336).
	for _, axis := range m.state.Axes {
		value, ok := m.edited[axis.Name]
		if !ok {
			continue
		}
		name, value := axis.Name, value
		tasks = append(tasks, applyTask{
			kind: applyField,
			op:   configure.Operation{ID: "field:" + name, Label: "reafirmar " + name + "=" + value},
			do:   func(run tuiRun) error { return run.Field(name, value) },
		})
	}
	// The limits section writes through the same review app the models section
	// uses: SetConfig changes only the named scalars and renders the rest, so the
	// [[check]] array keeps the gate severity the project declared. A section
	// opened and left alone sends no choice, so nothing is written; a plan that
	// already failed writes nothing either (0342).
	if choice := m.limitsChoice(); choice != nil {
		tasks = append(tasks, applyTask{
			kind:   applyLimits,
			gateOK: true,
			op:     configure.Operation{ID: "limits", Label: "fijar los límites de la revisión"},
			do:     func(run tuiRun) error { return run.Limits(*choice) },
		})
	}
	// The checks section writes through the same review app the other sections
	// use: SetConfig changes only the named entries and keeps each severity the
	// file declared. A name or command is part of the approval fingerprint, so the
	// apply says the clone must approve the list again; a remedy-only edit stays
	// quiet (0346).
	if edits := m.checksChoice(); len(edits) > 0 {
		tasks = append(tasks, applyTask{
			kind:         applyChecks,
			gateOK:       true,
			needsApprove: m.checksNeedApproval(edits),
			op:           configure.Operation{ID: "checks", Label: "editar los checks de la revisión"},
			do:           func(run tuiRun) error { return run.Checks(edits) },
		})
	}
	m.applyQueue = tasks
	m.applying = true
	return m.nextApplyTask()
}

// nextApplyTask puts the next runnable step in flight and returns its command,
// skipping the gated writes a blocked result has already ruled out. With no
// step left the chain is finished: the applied state stands as the synchronous
// apply left it (0482).
func (m tuiModel) nextApplyTask() (tea.Model, tea.Cmd) {
	for len(m.applyQueue) > 0 {
		task := m.applyQueue[0]
		m.applyQueue = m.applyQueue[1:]
		if task.gateOK && m.result.Code != configure.CodeOK {
			continue
		}
		m.applyCurrent = task
		run := m.run
		return m, func() tea.Msg { return applyStepMsg{err: task.do(run)} }
	}
	m.applying = false
	m.applied = true
	m.applyCurrent = applyTask{}
	return m, nil
}

// applyStepResult records the step that just finished and hands back the next
// step's command. A core failure ends the core plan -the steps behind it are
// drawn pending and never invoked- while the field reaffirm behind it still
// runs and a field failure stops nothing: the per-flow behaviour the
// synchronous apply had (0482).
func (m tuiModel) applyStepResult(err error) (tea.Model, tea.Cmd) {
	if !m.applying {
		return m, nil
	}
	task := m.applyCurrent
	step := configure.Step{Operation: task.op, Status: configure.Done, Err: err}
	if err != nil {
		step.Status = configure.Failed
		m.result.Code = configure.CodeBlocked
		m.result.Message = task.op.Label + ": " + err.Error()
	}
	m.result.Steps = append(m.result.Steps, step)
	switch task.kind {
	case applyCore:
		if err != nil {
			var rest []applyTask
			for _, queued := range m.applyQueue {
				if queued.kind == applyCore {
					m.result.Steps = append(m.result.Steps, configure.Step{Operation: queued.op, Status: configure.Pending})
				} else {
					rest = append(rest, queued)
				}
			}
			m.applyQueue = rest
		} else if !hasCoreTask(m.applyQueue) {
			m.result.Message = "la configuración quedó aplicada"
		}
	case applyChecks:
		if err == nil && task.needsApprove {
			m.checkNotice = "nombre o comando cambiados: vuelve a ejecutar odachi review checks approve"
		}
	}
	return m.nextApplyTask()
}

// hasCoreTask reports whether the plan still has a step to run.
func hasCoreTask(tasks []applyTask) bool {
	for _, task := range tasks {
		if task.kind == applyCore {
			return true
		}
	}
	return false
}

// verifyChoice is the verifier's row as the plan reads it: the value the human
// chose and the one the file carried. nil means the row was never edited, and the
// file keeps its line (0337).
func (m tuiModel) verifyChoice() *configure.ModelChoice {
	chosen, ok := m.modelPending[modelVerifier]
	if !ok {
		return nil
	}
	return &configure.ModelChoice{Chosen: chosen, Detected: m.state.Verify}
}

// clientModelChoices is the client rows the human edited, with the value each
// file carried. A row that was not edited is not here at all (0337).
func (m tuiModel) clientModelChoices() map[string]configure.ModelChoice {
	choices := map[string]configure.ModelChoice{}
	for _, row := range m.modelRows() {
		if row == modelVerifier || isLensRow(row) || isSubagentRow(row) {
			continue
		}
		chosen, ok := m.modelPending[row]
		if !ok {
			continue
		}
		choices[row] = configure.ModelChoice{Chosen: chosen, Detected: m.state.ClientModels[row]}
	}
	if len(choices) == 0 {
		return nil
	}
	return choices
}

// viewReview renders the switch and the four lens models. A model row opens the
// host's picker or the editor, and either one shows its state in place: the
// buffer with a cursor, the list with the entry the cursor is on. The error stays
// on the screen until it is fixed (0337, 0338).
func (m tuiModel) viewReview() string {
	var out strings.Builder
	out.WriteString(m.header("Review"))
	labels := append([]string{"modo"}, tuiLenses...)
	out.WriteString(tuiLook.windowLines(windowFor(m.reviewCursor, len(labels), m.listRows()), func(i int) string {
		value := m.state.Review
		if i > 0 {
			lens := tuiLenses[i-1]
			value = m.state.Models[lens]
			// An unset lens is not a blank: it runs with the session's model, and
			// the row says so instead of leaving a column empty (0338).
			if value == "" {
				value = "(la sesión)"
			}
			if m.editing && i == m.reviewCursor {
				value = m.bufferWithCursor()
			}
			// A model id is one token: it is middle-truncated to the width
			// its row leaves, keeping both ends of the cursor-bearing
			// value while editing (0479, 0481).
			value = middleTruncate(value, m.termWidth()-rowColumns)
		}
		var row strings.Builder
		// One cursor at a time, as in the models section: the picker under the row
		// owns the keys while it is open (0338).
		nested := m.pickingModel && i > 0 && i == m.reviewCursor
		row.WriteString(tuiLook.rowValues(i == m.reviewCursor && !nested, labels[i], value))
		if nested {
			row.WriteString(m.modelPicker(m.pickedValue()))
		}
		return row.String()
	}))
	out.WriteString(m.catalogNotice())
	if m.editErr != "" {
		out.WriteString("\n")
		out.WriteString(tuiLook.failureLine(m.editErr))
	}
	// The review screen draws its own footer instead of helpKeys, so the
	// model picker open here names its filter keys the same way the models
	// section does; while the editor owns the keys the footer keeps today's
	// words without naming ? ayuda, because there ? writes text; every other
	// state names the help key (0481, 0482).
	footer := "enter elegir · tab seguir · esc volver · q salir · ? ayuda"
	if m.pickingModel {
		footer = modelPickerHelp
	} else if m.editing {
		footer = "enter elegir · tab seguir · esc volver · q salir"
	}
	out.WriteString(tuiLook.helpLine(footer))
	return out.String()
}

// modelsLine renders the lens table for the summary.
func modelsLine(models map[string]string) string {
	if len(models) == 0 {
		return "ninguno: usa el modelo de la sesión"
	}
	names := make([]string, 0, len(models))
	for lens := range models {
		names = append(names, lens)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, lens := range names {
		parts = append(parts, lens+"="+models[lens])
	}
	return strings.Join(parts, ", ")
}

// header is the line every screen starts with: the name, the cli.Version and the
// section, then the folder it configures when the wizard knows it. The layout
// convention is title, blank line, body, blank line, keys (0338).
func (m tuiModel) header(title string) string {
	line := tuiLook.titleLine("odachi " + m.state.Version + " · " + title)
	if m.dir != "" {
		// The folder is a path, one token: middle-truncated to the width so
		// its head and its tail -the part that names the project- survive (0479).
		line += "\n" + tuiLook.subtitleLine(middleTruncate(m.dir, m.termWidth()))
	}
	return line + "\n\n"
}

// factWidth is the label column of the hub's facts. It fits the longest label, so
// the values never start a column late (0338).
const factWidth = 12

// clientFacts names the client selection the way the screen that chooses it does,
// not as the word the store keeps: the hub is read by a person (0338).
func clientFacts(clients string) string {
	labels := clientLabels()
	if at := indexOf(tuiClients, clients); at >= 0 && at < len(labels) {
		return labels[at]
	}
	return clients
}

// facts renders the state as the rows a human reads.
func (m tuiModel) facts() string {
	project := "no: esta carpeta no tiene el bloque de odachi"
	if m.state.Project {
		project = "sí: el bloque de odachi está en AGENTS.md"
	}

	action := "solo la máquina (setup); la elección no se guarda sin un proyecto"
	skills := "home (la máquina)"
	if m.init {
		action = "inicializar el proyecto (init)"
		skills = m.state.Skills
	}

	rows := [][2]string{
		{"Proyecto", project},
		{"Configurar", action},
		{"Clientes", clientFacts(m.state.Clients)},
		{"Skills", skills},
		{"Voz", m.state.Voice + " · " + voiceScopeLabels[indexOf(tuiVoiceScopes, m.state.VoiceScope)]},
		{"Review", m.state.Review},
		{"Modelos", modelsLine(m.state.Models)},
	}

	var out strings.Builder
	for _, row := range rows {
		// The label column is wide enough for the longest one -"Configurar"- so
		// the values line up; a column that one word breaks is what made the hub
		// read as a dump (0338).
		_, _ = fmt.Fprintf(&out, "  %s %s\n", tuiLook.factLabel.Render(fmt.Sprintf("%-*s", factWidth, row[0])), row[1])
	}
	return out.String()
}

// voiceNames is the profiles the binary ships, read from the one table the
// validation reads. The screen does not carry a second copy of the list.
func voiceNames() []string {
	names := make([]string, 0, len(profile.Builtin()))
	for name := range profile.Builtin() {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// scopeLabels names the two actions a folder that is not a project can take.
func scopeLabels() []string {
	return []string{"configurar la máquina (setup)", "inicializar el proyecto (init)"}
}

// clientLabels names the client choices the way the screen reads them.
func clientLabels() []string {
	labels := make([]string, len(tuiClients))
	for i, value := range tuiClients {
		labels[i] = value
		if value == persona.SelectionBoth {
			labels[i] = "todos (opencode, claude, commandcode y antigravity)"
		}
	}
	return labels
}

// indexOf is the cursor a value sits on, or the first option for a value the
// screen does not offer.
func indexOf(options []string, value string) int {
	for i, option := range options {
		if option == value {
			return i
		}
	}
	return 0
}

// clamp keeps a cursor inside its list.
func clamp(value, length int) int {
	if value < 0 {
		return 0
	}
	if value >= length {
		return length - 1
	}
	return value
}
