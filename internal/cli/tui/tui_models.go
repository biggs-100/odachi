package tui

import (
	"fmt"
	"github.com/biggs-100/odachi/internal/domain/persona"
	"github.com/biggs-100/odachi/internal/domain/review"
	tea "github.com/charmbracelet/bubbletea"
	"slices"
	"strconv"
	"strings"
)

func (m tuiModel) openModelRow() (tea.Model, tea.Cmd) {
	if list, _ := m.modelList(m.pickerRow()); len(list) > 0 {
		value := m.pickedValue()
		m.pickingModel = true
		m.modelPickCursor = indexOf(m.modelChoices(value), value)
		m.modelFilter = ""
		m.editErr = ""
		return m, nil
	}
	return m.openModelEditor(), nil
}

// openModelEditor is the door that stays: the buffer the screen has always had,
// opened on the value in force, checked on enter by the rule of the row (0337).
func (m tuiModel) openModelEditor() tuiModel {
	return m.openEditor(m.pickedValue())
}

// openEditor opens the shared line editor on a buffer, with the cursor at its
// end: every door -model, limit, review lens and check field- starts there, so
// typing appends until an arrow moves the cursor (0481).
func (m tuiModel) openEditor(buffer string) tuiModel {
	m.editing = true
	m.buffer = buffer
	m.editCursor = len([]rune(buffer))
	m.editErr = ""
	return m
}

// modelCatalog is the host's list when there is one to pick from. An empty or
// failed probe is no list: the picker is not offered and the row keeps the line
// editor as its only door (0338).
func (m tuiModel) modelCatalog() []string {
	if m.probe != catalogReady || len(m.catalog) == 0 {
		return nil
	}
	return m.catalog
}

// pickerRow is the row the picker or the editor was opened on. The models section
// names it by the cursor; the review screen's rows are lenses, which always show
// the host's list, so the empty row says exactly that (0338).
func (m tuiModel) pickerRow() string {
	if m.step == stepModels {
		return m.modelRows()[m.modelsIndex()]
	}
	return ""
}

// modelList answers which list a row shows: the host's catalogue for the verifier,
// the review lenses and the OpenCode client -the host the probe asks is the one
// that serves them-, and Claude Code's declared aliases for a Claude client, which
// the host does not serve. The rule lives here and nowhere else, so a screen never
// branches on which client a row belongs to (0338).
//
// The second answer is the sentence that explains a list that is not the host's; a
// host list has none, and the picker's count line says how long it is.
func (m tuiModel) modelList(row string) ([]string, string) {
	if row == persona.SelectionClaude {
		return claudeModelAliases, claudeAliasNote
	}
	if row == persona.SelectionCommandCode {
		return nil, commandCodeModelNote
	}
	return m.modelCatalog(), ""
}

// catalogNotice is what a model screen says about the probe under its rows: the
// one process still running, the host that could not be asked, or the answer that
// named nothing. A list with entries explains itself in the picker's count, so
// there is nothing to say (0338).
func (m tuiModel) catalogNotice() string {
	switch m.probe {
	case catalogAsking:
		return tuiLook.mutedLine(detectingCatalog)
	case catalogFailed:
		return tuiLook.warningLine(catalogFailedNote)
	case catalogReady:
		if len(m.catalog) == 0 {
			return tuiLook.warningLine(catalogEmptyNote)
		}
	}
	return ""
}

// modelChoices is what the picker shows for the value in force: the row's entries,
// the value first when the list does not carry it -a project may name a model that
// was renamed or retired, and hiding it would invite a change nobody asked for-,
// and the manual door last (0338).
func (m tuiModel) modelChoices(value string) []string {
	list, _ := m.modelList(m.pickerRow())
	choices := make([]string, 0, len(list)+2)
	if !slices.Contains(list, value) {
		choices = append(choices, value)
	}
	choices = append(choices, list...)
	return append(choices, manualModelRow)
}

// pickedValue is the value in force of the row the picker was opened on. The two
// screens share one picker, so the screen says which row it is and the picker only
// reads it (0337, 0338).
func (m tuiModel) pickedValue() string {
	if m.step == stepModels {
		return m.modelValue(m.modelRows()[m.modelsIndex()])
	}
	return m.state.Models[tuiLenses[m.reviewCursor-1]]
}

// withModelFilter is a changed filter: the highlighted index resets to the
// first match, because a position in the filtered list says nothing about
// the position it held before the narrowing (0481).
func (m tuiModel) withModelFilter(filter string) tuiModel {
	if filter == m.modelFilter {
		return m
	}
	m.modelFilter = filter
	m.modelPickCursor = 0
	return m
}

// filteredModelChoices is what the picker shows while a filter is typed: the
// choices whose shown text carries the filter -case-insensitive, because the
// text a person types is not the case the host answers in-, with the manual
// door always last and always there, matched or not. With no filter it is
// the unfiltered list, byte for byte (0481).
func (m tuiModel) filteredModelChoices(value string) []string {
	choices := m.modelChoices(value)
	if m.modelFilter == "" {
		return choices
	}
	needle := strings.ToLower(m.modelFilter)
	matches := make([]string, 0, len(choices))
	for _, choice := range choices {
		if choice == manualModelRow {
			continue
		}
		if strings.Contains(strings.ToLower(shownModel(choice)), needle) {
			matches = append(matches, choice)
		}
	}
	return append(matches, manualModelRow)
}

// modelPickKey drives the host's list. The filter owns the keyboard as soon
// as the list opens: printable runes -j, k and q included- are filter text,
// backspace deletes from it and ctrl+u clears it, while the arrows alone
// navigate the filtered subset. Enter confirms the highlighted entry, which
// the filtered cursor maps back to its real choice. Esc is two-stage: with a
// filter it clears the filter and resets the cursor, and only on an empty
// filter does it close the list -nothing is written before the apply (0338,
// 0481). Ctrl+C remains the global quit, handled in Update before this path.
func (m tuiModel) modelPickKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlU:
		return m.withModelFilter(""), nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.modelFilter)
		if len(runes) > 0 {
			m = m.withModelFilter(string(runes[:len(runes)-1]))
		}
		return m, nil
	case tea.KeyEsc:
		if m.modelFilter != "" {
			return m.withModelFilter(""), nil
		}
		m.pickingModel = false
		m.modelFilter = ""
	case tea.KeyUp:
		choices := m.filteredModelChoices(m.pickedValue())
		m.modelPickCursor = clamp(m.modelPickCursor-1, len(choices))
	case tea.KeyDown:
		choices := m.filteredModelChoices(m.pickedValue())
		m.modelPickCursor = clamp(m.modelPickCursor+1, len(choices))
	case tea.KeyEnter:
		choices := m.filteredModelChoices(m.pickedValue())
		choice := choices[clamp(m.modelPickCursor, len(choices))]
		if choice == manualModelRow {
			m.pickingModel = false
			m.modelFilter = ""
			return m.openModelEditor(), nil
		}
		m = m.keepPickedModel(choice)
		// A refused choice -a client's row kept empty- leaves the list open with
		// the sentence on the screen, so the refusal is not swallowed (0338).
		// Only a kept choice closes -and resets the filter with it (0481).
		if m.editErr == "" {
			m.pickingModel = false
			m.modelFilter = ""
		}
	case tea.KeySpace:
		m = m.withModelFilter(m.modelFilter + " ")
	case tea.KeyRunes:
		m = m.withModelFilter(m.modelFilter + string(msg.Runes))
	}
	return m, nil
}

// keepPickedModel records a value chosen from the host's list. The models
// section ends in the rule its editor already applied; the review screen writes
// the lens table directly, which is what the editor did before there was a list
// (0337, 0338).
func (m tuiModel) keepPickedModel(value string) tuiModel {
	if m.step == stepModels {
		row := m.modelRows()[m.modelsIndex()]
		if isLensRow(row) {
			return m.keepHubLens(row, value)
		}
		if isSubagentRow(row) {
			return m.keepHubSubagent(row, value)
		}
		return m.keepModelValue(row, value)
	}
	return m.keepLens(value)
}

// isLensRow names the rows that are review lenses rather than the verifier or
// a client: the modelRows list ends with them, in the review screen's order,
// and every dispatch -value, keeper, label- asks here instead of comparing
// steps (0490).
func isLensRow(row string) bool {
	return slices.Contains(tuiLenses, row)
}

// isSubagentRow names the rows that are generated subagents: the modelRows
// list ends with them, after the lenses, and every dispatch asks here the
// same way it asks isLensRow (0490).
func isSubagentRow(row string) bool {
	return slices.Contains(tuiSubagents, row)
}

// keepHubLens records a lens kept from the models section. The value lands in
// the same table the review screen reads and writes, so an edit on either
// screen is the other's fact within the run; the mark is what lets the apply
// write that table while the review is off (0490).
func (m tuiModel) keepHubLens(lens, value string) tuiModel {
	m = m.keepLensValue(lens, value)
	if m.editErr == "" {
		m.lensFromHub = true
	}
	return m
}

// keepHubSubagent records a subagent kept from the models section, the lens
// rows' rule carried over: the value lands in the shared table the apply
// writes and regenerates from, and the mark is what lets it run (0490).
func (m tuiModel) keepHubSubagent(name, value string) tuiModel {
	m = m.keepSubagentValue(name, value)
	if m.editErr == "" {
		m.subagentsFromHub = true
	}
	return m
}

// keepSubagentValue records a subagent model in the shared table. An empty
// value removes the assignment, which is the only way a subagent goes back
// to inheriting the session's model (0490).
func (m tuiModel) keepSubagentValue(name, value string) tuiModel {
	m, table := m.keepAssignedModel(m.state.Subagents, name, value)
	m.state.Subagents = table
	return m
}

// modelCount says how many entries the host answered, so a person knows the list
// is the agent's and not the screen's invention (0338).
func modelCount(n int) string {
	if n == 1 {
		return "1 modelo"
	}
	return fmt.Sprintf("%d modelos", n)
}

// modelPicker renders the list under the row that opened it: the window every
// other list uses, the entries in the nested row shape, and the line that explains
// the list. A host list carries its count in the muted voice; a list that is not
// the host's carries the sentence that says what it is. Either line is furniture,
// not a row: it is not selectable. While a filter is typed, its row leads the
// list and a filter with no matches earns the line that names the manual door
// (0338, 0481).
func (m tuiModel) modelPicker(value string) string {
	list, note := m.modelList(m.pickerRow())
	choices := m.filteredModelChoices(value)
	cursor := clamp(m.modelPickCursor, len(choices))
	var out strings.Builder
	// The filter row is drawn only while there is a filter, so an unfiltered
	// picker keeps the bytes it always drew. Its text is middle-truncated
	// keeping both ends, which keeps the trailing cursor in view however
	// long the typing gets (0481).
	if m.modelFilter != "" {
		out.WriteString(tuiLook.mutedLine(middleTruncate("filtro: "+m.modelFilter+"_", m.termWidth()-2)))
	}
	if m.modelFilter != "" && len(choices) == 1 {
		// No matches: only the manual door remains, and the muted line above
		// it names that exit instead of leaving an empty list unexplained
		// (0481).
		out.WriteString(tuiLook.mutedLine(middleTruncate(pickerNoMatches, m.termWidth()-2)))
		out.WriteString(tuiLook.subRow(cursor == 0, middleTruncate(shownModel(choices[0]), m.termWidth()-nestedGutter)))
	} else {
		out.WriteString(tuiLook.windowLines(windowFor(cursor, len(choices), m.nestedRows()), func(i int) string {
			return tuiLook.subRow(i == cursor, middleTruncate(shownModel(choices[i]), m.termWidth()-nestedGutter))
		}))
	}
	if note != "" {
		out.WriteString(tuiLook.mutedLine(note))
	} else if m.modelFilter != "" {
		// While filtering, the count is the matches over the host total -
		// the manual door is not a match (0481).
		out.WriteString(tuiLook.mutedLine(fmt.Sprintf("%d de %s", len(choices)-1, modelCount(len(list)))))
	} else {
		out.WriteString(tuiLook.mutedLine(modelCount(len(list))))
	}
	return out.String()
}

// editPos is the editor cursor clamped into the buffer it indexes, so a
// buffer a test or a keeper shortened under the cursor can never index past
// its end (0481).
func (m tuiModel) editPos() int {
	if m.editCursor < 0 {
		return 0
	}
	if n := len([]rune(m.buffer)); m.editCursor > n {
		return n
	}
	return m.editCursor
}

// bufferWithCursor draws the edited value with "_" at the cursor: at the end
// that is exactly the trailing cursor every editor drew before, and mid-text
// it is the same glyph where the arrows put it (0481).
func (m tuiModel) bufferWithCursor() string {
	runes := []rune(m.buffer)
	pos := m.editPos()
	return string(runes[:pos]) + "_" + string(runes[pos:])
}

// insertAtCursor writes runes where the cursor is and leaves the cursor right
// after them, so typing corrects the text in place instead of at the tail
// (0481).
func (m tuiModel) insertAtCursor(insert []rune) tuiModel {
	if len(insert) == 0 {
		return m
	}
	runes := []rune(m.buffer)
	pos := m.editPos()
	merged := make([]rune, 0, len(runes)+len(insert))
	merged = append(merged, runes[:pos]...)
	merged = append(merged, insert...)
	merged = append(merged, runes[pos:]...)
	m.buffer = string(merged)
	m.editCursor = pos + len(insert)
	return m
}

// editKey edits the row the editor was opened on. The buffer keys are one for
// both editors; what the value means belongs to the screen, so enter hands it to
// the keeper of that screen (0336, 0337). The arrows, Home, End and Delete
// move or erase at the real cursor; a keeper that refuses leaves buffer and
// cursor exactly as they were (0481).
func (m tuiModel) editKey(msg tea.KeyMsg) tuiModel {
	switch msg.Type {
	case tea.KeyEsc:
		m.editing = false
		m.buffer = ""
		m.editCursor = 0
		m.editErr = ""
	case tea.KeyEnter:
		if m.step == stepModels {
			return m.keepModel()
		}
		if m.step == stepLimits {
			return m.keepLimit()
		}
		if m.step == stepChecks {
			return m.keepCheckField()
		}
		return m.keepLens(m.buffer)
	case tea.KeyLeft:
		if pos := m.editPos(); pos > 0 {
			m.editCursor = pos - 1
		}
	case tea.KeyRight:
		if pos := m.editPos(); pos < len([]rune(m.buffer)) {
			m.editCursor = pos + 1
		}
	case tea.KeyHome:
		m.editCursor = 0
	case tea.KeyEnd:
		m.editCursor = len([]rune(m.buffer))
	case tea.KeyDelete:
		runes := []rune(m.buffer)
		if pos := m.editPos(); pos < len(runes) {
			m.buffer = string(append(runes[:pos], runes[pos+1:]...))
			m.editCursor = pos
		}
	case tea.KeyBackspace:
		runes := []rune(m.buffer)
		if pos := m.editPos(); pos > 0 {
			m.buffer = string(append(runes[:pos-1], runes[pos:]...))
			m.editCursor = pos - 1
		}
	case tea.KeySpace:
		m = m.insertAtCursor([]rune{' '})
	case tea.KeyRunes:
		m = m.insertAtCursor(msg.Runes)
	}
	return m
}

// keepModel records the value of the models row the editor was opened on. It is
// the lens screen's rule, checked by the same function and refused with the same
// sentence; an empty value is the verifier's row meaning "no model", which the
// plan reads as a line to remove.
//
// A client's row is not the verifier's: no verb removes that key, and a screen
// that showed the row empty while the file kept its model would be lying about
// what the run wrote. It refuses the empty value and names where the line lives.
func (m tuiModel) keepModel() tuiModel {
	row := m.modelRows()[m.modelsIndex()]
	if isLensRow(row) {
		return m.keepHubLens(row, strings.TrimSpace(m.buffer))
	}
	if isSubagentRow(row) {
		return m.keepHubSubagent(row, strings.TrimSpace(m.buffer))
	}
	return m.keepModelValue(row, strings.TrimSpace(m.buffer))
}

// keepModelValue is the one place a models row's choice is accepted: the editor
// and the picker both end here, so a value typed by hand and a value chosen from
// the host's list cannot disagree about what a row may keep (0338).
func (m tuiModel) keepModelValue(row, value string) tuiModel {
	value = strings.TrimSpace(value)
	// Only a row whose file carries a model is refusing to lose it: a row that
	// already has none has nothing to lie about, and keeping it empty is a no-op
	// (0337).
	if value == "" && row != modelVerifier && m.state.ClientModels[row] != "" {
		m.editErr = clientModelRefusal
		return m
	}
	if value != "" {
		checked, err := review.NormalizeModel(value)
		if err != nil {
			m.editErr = modelRefusal
			return m
		}
		value = checked
	}
	if m.modelPending == nil {
		m.modelPending = map[string]string{}
	}
	m.modelPending[row] = value
	m.editing = false
	m.buffer = ""
	m.editCursor = 0
	m.editErr = ""
	return m
}

// keepLens records the review screen's model for the lens the editor or the
// picker was opened on, through the one keeper both screens share (0490).
func (m tuiModel) keepLens(value string) tuiModel {
	return m.keepLensValue(tuiLenses[m.reviewCursor-1], value)
}

// keepLensValue records a lens model in the shared table. An empty value
// removes the line, which is the only way a lens goes back to the session's
// own model (0337, 0490).
func (m tuiModel) keepLensValue(lens, value string) tuiModel {
	m, table := m.keepAssignedModel(m.state.Models, lens, value)
	m.state.Models = table
	return m
}

// keepAssignedModel is the one rule both model tables obey: the value is
// trimmed, an empty one removes the line, and a value the domain refuses keeps
// the editor open with the sentence. The table comes back because a nil one is
// created here, and the caller is the field that has to keep it (0490).
func (m tuiModel) keepAssignedModel(table map[string]string, name, value string) (tuiModel, map[string]string) {
	value = strings.TrimSpace(value)
	if value == "" {
		delete(table, name)
		m.editing = false
		m.buffer = ""
		m.editCursor = 0
		m.editErr = ""
		return m, table
	}
	checked, err := review.NormalizeModel(value)
	if err != nil {
		m.editErr = modelRefusal
		return m, table
	}
	if table == nil {
		table = map[string]string{}
	}
	table[name] = checked
	m.editing = false
	m.buffer = ""
	m.editCursor = 0
	m.editErr = ""
	return m, table
}

// modelRows is the section's rows: the verifier and each client the hub already
// detected, in the client table's order, then the four review lenses in the
// order the review screen shows them, then the three generated subagents.
// The client rows are the detection, never a second copy of which clients this
// machine runs; the lens and subagent rows are the one vocabularies, never a
// second spelling of them (0337, 0490).
func (m tuiModel) modelRows() []string {
	rows := []string{modelVerifier}
	if _, clients, err := persona.ResolveSelection(m.state.Clients); err == nil {
		for _, client := range clients {
			// Antigravity's model lives in its own CLI settings by label, not in a
			// file odachi writes: the section offers no row it could not write.
			if client.Agent == persona.SelectionAntigravity {
				continue
			}
			rows = append(rows, client.Agent)
		}
	}
	rows = append(rows, tuiLenses...)
	return append(rows, tuiSubagents...)
}

// modelsIndex is the row the cursor is on, clamped to the rows the section shows
// now: the client choice lives in another section, and a row that is gone must
// not be the one the next enter edits (0337).
func (m tuiModel) modelsIndex() int {
	return clamp(m.modelsCursor, len(m.modelRows()))
}

// modelValue is what a row shows: the value chosen in this run, or the one the
// file carries today. A lens row reads the shared lens table, never the
// pending map, so both screens show the one value; a subagent row reads the
// shared subagent table the same way (0490).
func (m tuiModel) modelValue(row string) string {
	if isLensRow(row) {
		return m.state.Models[row]
	}
	if isSubagentRow(row) {
		return m.state.Subagents[row]
	}
	if chosen, ok := m.modelPending[row]; ok {
		return chosen
	}
	if row == modelVerifier {
		return m.state.Verify
	}
	return m.state.ClientModels[row]
}

// shownModel names an empty row the way the file means it: no model at all.
func shownModel(value string) string {
	if value == "" {
		return "(ninguno)"
	}
	return value
}

// modelUnreadable is the reason a client's file could not be read, when the row
// was not edited in this run. The row says it cannot vouch for the value instead
// of showing an empty one, and the reason sits under the list (0337).
func (m tuiModel) modelUnreadable(row string) string {
	reason, bad := m.state.ClientModelErrs[row]
	if !bad {
		return ""
	}
	if _, edited := m.modelPending[row]; edited {
		return ""
	}
	return reason
}

// modelLabel is the name a human reads for a row.
func modelLabel(row string) string {
	switch row {
	case modelVerifier:
		return "verificador"
	case persona.SelectionOpenCode:
		return "OpenCode"
	case persona.SelectionClaude:
		return "Claude"
	case persona.SelectionCommandCode:
		return "Command Code"
	case persona.SelectionAntigravity:
		return "Antigravity"
	}
	return row
}

// viewModels renders the models section: who answers, who answers each client,
// which model judges each lens and which model each generated subagent runs
// with. The values are the file's, and a row that was edited shows the choice
// until it is applied (0337, 0490).
func (m tuiModel) viewModels() string {
	var out strings.Builder
	out.WriteString(m.header("modelos"))
	rows := m.modelRows()
	cursor := clamp(m.modelsCursor, len(rows))
	out.WriteString(tuiLook.windowLines(windowFor(cursor, len(rows), m.listRows()), func(i int) string {
		row := rows[i]
		value := shownModel(m.modelValue(row))
		notice := value == "(ninguno)"
		// An unset lens is the session's model judging it, the same fact the
		// review screen names -not the "none" the verifier and client rows
		// mean- so the hub says it the review screen's way. An unset subagent
		// inherits that same session model, so its row says it too (0490).
		if (isLensRow(row) || isSubagentRow(row)) && m.modelValue(row) == "" {
			value = "(la sesión)"
			notice = false
		}
		if m.modelUnreadable(row) != "" {
			value = "(ilegible)"
			notice = true
		}
		if m.editing && i == cursor {
			value = m.bufferWithCursor()
			notice = false
		}
		// A model id is one token: middle-truncated to what its row leaves,
		// keeping both ends of the cursor-bearing value while editing (0479, 0481).
		value = middleTruncate(value, m.termWidth()-rowColumns)
		var line strings.Builder
		// One cursor at a time: while the picker is open under this row, the
		// nested list is what the keys move, so the row itself drops its glyph
		// (the profile editor already drew it this way) (0338).
		nested := m.pickingModel && i == cursor
		selected := i == cursor && !nested
		if notice {
			line.WriteString(tuiLook.rowNotice(selected, modelLabel(row), value))
		} else {
			line.WriteString(tuiLook.rowValues(selected, modelLabel(row), value))
		}
		if nested {
			line.WriteString(m.modelPicker(m.pickedValue()))
		}
		return line.String()
	}))
	out.WriteString(m.catalogNotice())
	if m.editErr != "" {
		out.WriteString("\n")
		out.WriteString(tuiLook.failureLine(m.editErr))
	}
	if reason := m.modelUnreadable(rows[cursor]); reason != "" {
		out.WriteString("\n")
		out.WriteString(tuiLook.warningLine(reason))
	}
	out.WriteString(tuiLook.helpLine(m.helpKeys("enter cambiar · esc volver · se aplican en el resumen")))
	return out.String()
}

// modelsKey drives the section: the rows, the picker or the editor they open, and
// nothing that touches the disk. What is chosen here is written only by the apply,
// and only when it differs from the file (0337, 0338).
func (m tuiModel) modelsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "q" {
		return m, tea.Quit
	}
	switch msg.String() {
	case "esc":
		m.step = m.backStep()
	case "up", "k":
		m.modelsCursor = clamp(m.modelsCursor-1, len(m.modelRows()))
	case "down", "j":
		m.modelsCursor = clamp(m.modelsCursor+1, len(m.modelRows()))
	case "enter":
		return m.openModelRow()
	}
	return m, nil
}

// limitRows is the section's rows, in the order the file writes them: the prompt
// budget, the two retention lifetimes, the check ceiling and the lens budget.
// The [[check]] array is not among them -it fixes the gate's severity and
// belongs to the file (0342).
func limitRows() []string {
	return []string{limitMaxPromptKB, limitKeepVerdicts, limitKeepPrompts, limitCheckTimeout, limitLensTimeout}
}

// limitLabel is the name a human reads for a row. It carries the unit so a value
// is never an unlabelled number, and it fits the twelve-cell label column the
// other sections use (0342).
func limitLabel(row string) string {
	switch row {
	case limitMaxPromptKB:
		return "prompt KB"
	case limitKeepVerdicts:
		return "veredictos"
	case limitKeepPrompts:
		return "prompts"
	case limitCheckTimeout:
		return "timeout s"
	case limitLensTimeout:
		return "lente s"
	}
	return row
}

// limitDetected is the value the file carried when the wizard read it.
func (m tuiModel) limitDetected(row string) int {
	switch row {
	case limitMaxPromptKB:
		return m.state.MaxPromptKB
	case limitKeepVerdicts:
		return m.state.KeepVerdicts
	case limitKeepPrompts:
		return m.state.KeepPrompts
	case limitCheckTimeout:
		return m.state.CheckTimeout
	case limitLensTimeout:
		return m.state.LensTimeout
	}
	return 0
}

// limitValue is what a row shows: the value chosen in this run, or the one the
// file carries today.
func (m tuiModel) limitValue(row string) int {
	if chosen, ok := m.limitsPending[row]; ok {
		return chosen
	}
	return m.limitDetected(row)
}

// limitsIndex is the row the cursor is on, clamped to the five the section shows.
func (m tuiModel) limitsIndex() int {
	return clamp(m.limitsCursor, len(limitRows()))
}

// viewLimits renders the five scalars in the same dense, label-aligned shape as
// the models section. The values are the file's until a row is edited, and a
// refused value keeps its sentence on the screen (0342).
func (m tuiModel) viewLimits() string {
	var out strings.Builder
	out.WriteString(m.header("límites"))
	rows := limitRows()
	cursor := clamp(m.limitsCursor, len(rows))
	out.WriteString(tuiLook.windowLines(windowFor(cursor, len(rows), m.listRows()), func(i int) string {
		row := rows[i]
		value := strconv.Itoa(m.limitValue(row))
		if m.editing && i == cursor {
			value = m.bufferWithCursor()
		}
		return tuiLook.rowValues(i == cursor, limitLabel(row), middleTruncate(value, m.termWidth()-rowColumns))
	}))
	if m.editErr != "" {
		out.WriteString("\n")
		out.WriteString(tuiLook.failureLine(m.editErr))
	}
	out.WriteString(tuiLook.helpLine(m.helpKeys("enter cambiar · esc volver · se aplican en el resumen")))
	return out.String()
}

// limitsKey drives the section: the five rows and the number editor they open.
// Esc leaves with the file untouched; what is typed here is written only by the
// apply (0342).
