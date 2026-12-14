package tui

import (
	"github.com/biggs-100/odachi/internal/cli"
	"github.com/biggs-100/odachi/internal/domain/review"
	tea "github.com/charmbracelet/bubbletea"
	"strconv"
	"strings"
)

func (m tuiModel) limitsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "q" {
		return m, tea.Quit
	}
	switch msg.String() {
	case "esc":
		m.step = m.backStep()
	case "up", "k":
		m.limitsCursor = clamp(m.limitsCursor-1, len(limitRows()))
	case "down", "j":
		m.limitsCursor = clamp(m.limitsCursor+1, len(limitRows()))
	case "enter":
		// A number is replaced, not appended to: the row just showed the value in
		// force, so a fresh buffer makes one short edit enough to change it.
		m = m.openEditor("")
	}
	return m, nil
}

// keepLimit records the value typed into a limits row. The domain owns each
// scalar's rule, so the same normalizer the writer uses decides here what a row
// may keep; a refused value stays in the editor with its sentence (0342).
func (m tuiModel) keepLimit() tuiModel {
	row := limitRows()[m.limitsIndex()]
	value, err := strconv.Atoi(strings.TrimSpace(m.buffer))
	if err != nil {
		m.editErr = limitNumberRefusal
		return m
	}
	switch row {
	case limitMaxPromptKB:
		value, err = review.NormalizeMaxPromptKB(value)
	case limitKeepVerdicts:
		value, err = review.NormalizeKeepVerdicts(value)
	case limitKeepPrompts:
		value, err = review.NormalizeKeepPrompts(value)
	case limitCheckTimeout:
		value, err = review.NormalizeCheckTimeout(value)
	case limitLensTimeout:
		value, err = review.NormalizeLensTimeout(value)
	}
	if err != nil {
		m.editErr = "no se puede fijar " + limitLabel(row) + ": " + err.Error()
		return m
	}
	if m.limitsPending == nil {
		m.limitsPending = map[string]int{}
	}
	m.limitsPending[row] = value
	m.editing = false
	m.buffer = ""
	m.editCursor = 0
	m.editErr = ""
	return m
}

// limitsChoice is the write the apply sends: one pointer per scalar whose chosen
// value differs from what the file carried. A section opened and left alone, or
// a row retyped with its own value, sends nothing at all (0342).
func (m tuiModel) limitsChoice() *limitChoice {
	var choice limitChoice
	changed := false
	for _, row := range limitRows() {
		chosen, ok := m.limitsPending[row]
		if !ok || chosen == m.limitDetected(row) {
			continue
		}
		value := chosen
		switch row {
		case limitMaxPromptKB:
			choice.MaxPromptKB = &value
		case limitKeepVerdicts:
			choice.KeepVerdicts = &value
		case limitKeepPrompts:
			choice.KeepPrompts = &value
		case limitCheckTimeout:
			choice.CheckTimeout = &value
		case limitLensTimeout:
			choice.LensTimeout = &value
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return &choice
}

// detectedCheck is the check the cursor is on as the file declared it. The
// identity is its name: it stays the key even after the human renames the row
// (0346).
func (m tuiModel) detectedCheck() review.Check {
	return m.state.Checks[m.checksIndex()]
}

// checksIndex is the row the cursor is on, clamped to the declared checks.
func (m tuiModel) checksIndex() int {
	return clamp(m.checksCursor, len(m.state.Checks))
}

// checkEdit is the pending edit of a check. Until a field is kept, the values
// shown are the file's; keeping one records all three in this entry so the next
// field opens on the same edit. The identity never moves (0346).
func (m tuiModel) checkEdit(detected review.Check) checkChoice {
	edit, ok := m.checksPending[detected.Name]
	if !ok {
		edit = checkChoice{
			Identity: detected.Name,
			Name:     detected.Name,
			Command:  detected.Command,
			Remedy:   detected.Remedy,
		}
	}
	return edit
}

// checkFieldValue is the value a field shows in the nested list: the pending
// edit once one was kept, otherwise the value the file declared (0346).
func (m tuiModel) checkFieldValue(field int) string {
	edit := m.checkEdit(m.detectedCheck())
	switch field {
	case checkFieldName:
		return edit.Name
	case checkFieldCommand:
		return edit.Command
	case checkFieldRemedy:
		return edit.Remedy
	}
	return ""
}

// keepCheckField records the value typed into an open check's field. The domain
// owns the rule -the same NormalizeChecks a hand-written file obeys- so a blank
// name, command or remedy stays in the editor with the reason and no pending
// edit is written. Severity is copied from the file, never offered to the editor
// (0346).
func (m tuiModel) keepCheckField() tuiModel {
	detected := m.detectedCheck()
	edit := m.checkEdit(detected)
	value := strings.TrimSpace(m.buffer)
	switch m.checkField {
	case checkFieldName:
		edit.Name = value
	case checkFieldCommand:
		edit.Command = value
	case checkFieldRemedy:
		edit.Remedy = value
	}
	candidate := review.Check{
		Name:     edit.Name,
		Command:  edit.Command,
		Severity: detected.Severity,
		Remedy:   edit.Remedy,
	}
	if _, err := review.NormalizeChecks([]review.Check{candidate}); err != nil {
		m.editErr = cli.OneLine(err.Error())
		return m
	}
	if m.checksPending == nil {
		m.checksPending = map[string]checkChoice{}
	}
	m.checksPending[detected.Name] = edit
	m.editing = false
	m.buffer = ""
	m.editCursor = 0
	m.editErr = ""
	return m
}

// viewChecks renders one row per declared check, with the severity it keeps as a
// read-only value beside the name: muted and named fixed, because it comes from
// the file and no key here can touch it (0482). Opening a row reveals its three
// editable fields as a nested list; the help line follows whichever control owns
// the keys (0346).
func (m tuiModel) viewChecks() string {
	var out strings.Builder
	out.WriteString(m.header("checks"))
	rows := m.state.Checks
	if len(rows) == 0 {
		out.WriteString(tuiLook.mutedLine("no hay checks declarados en odd/review.toml"))
	} else {
		cursor := m.checksIndex()
		out.WriteString(tuiLook.windowLines(windowFor(cursor, len(rows), m.listRows()), func(i int) string {
			check := rows[i]
			name := check.Name
			if edit, ok := m.checksPending[check.Name]; ok {
				name = edit.Name
			}
			// The name is one token beside the severity it keeps: it is
			// middle-truncated to what the row leaves for it (0479). The
			// severity names its reason -fijo- in the same text, muted, so
			// it cannot be mistaken for one of the editable fields (0482).
			severity := "severity " + string(check.Severity) + " · fijo"
			name = middleTruncate(name, m.termWidth()-4-1-visibleWidth(severity))
			return tuiLook.rowFixed(i == cursor && !m.checkOpen, name, severity)
		}))
	}
	if m.checkOpen {
		out.WriteString(tuiLook.windowLines(windowFor(m.checkField, checkFieldCount, checkFieldCount), func(i int) string {
			value := m.checkFieldValue(i)
			if m.editing && i == m.checkField {
				value = m.bufferWithCursor()
			}
			// A field value -above all the command- is middle-truncated to
			// what its nested row leaves, keeping both ends (0479).
			label := checkFieldLabel(i) + ": "
			value = middleTruncate(value, m.termWidth()-nestedGutter-visibleWidth(label))
			return tuiLook.subRow(i == m.checkField && !m.editing, label+value)
		}))
	}
	if m.editErr != "" {
		out.WriteString("\n")
		out.WriteString(tuiLook.failureLine(m.editErr))
	}
	out.WriteString(tuiLook.helpLine(m.helpKeys("enter editar · esc volver · se aplican en el resumen")))
	return out.String()
}

// checksKey drives the section: the check rows, the three fields of an open one
// and the buffer of the field being edited. Esc closes the innermost control
// first; only esc on the rows leaves the section, with the file untouched until
// the apply (0346).
func (m tuiModel) checksKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "q" {
		return m, tea.Quit
	}
	if len(m.state.Checks) == 0 {
		if msg.String() == "esc" {
			m.step = m.backStep()
		}
		return m, nil
	}
	if m.checkOpen {
		switch msg.String() {
		case "esc":
			m.checkOpen = false
			m.checkField = 0
			m.editErr = ""
		case "up", "k":
			m.checkField = clamp(m.checkField-1, checkFieldCount)
		case "down", "j":
			m.checkField = clamp(m.checkField+1, checkFieldCount)
		case "enter":
			// A field is replaced, not appended to: the row already showed its
			// value, so a fresh buffer makes one short edit enough to change it.
			m = m.openEditor("")
		}
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.step = m.backStep()
	case "up", "k":
		m.checksCursor = clamp(m.checksCursor-1, len(m.state.Checks))
	case "down", "j":
		m.checksCursor = clamp(m.checksCursor+1, len(m.state.Checks))
	case "enter":
		// The first field opens with the file's value; a pending entry appears
		// only once a field is actually kept (0346).
		m.checkOpen = true
		m.checkField = 0
		m.editErr = ""
	}
	return m, nil
}

// checksChoice is the write the apply sends: one edit per declared check whose
// name, command or remedy differs from what the file carried. A section opened
// and left alone, or a field retyped with its own value, sends nothing (0346).
func (m tuiModel) checksChoice() []checkChoice {
	var edits []checkChoice
	for _, detected := range m.state.Checks {
		edit, ok := m.checksPending[detected.Name]
		if !ok || edit == (checkChoice{Identity: detected.Name, Name: detected.Name, Command: detected.Command, Remedy: detected.Remedy}) {
			continue
		}
		edits = append(edits, edit)
	}
	return edits
}

// checksNeedApproval reports whether any edit changed a field inside the
// fingerprint -the name or the command-. The remedy is advice and is left out of
// the hash, so rewording it alone asks nothing of the human (0346).
func (m tuiModel) checksNeedApproval(edits []checkChoice) bool {
	for _, edit := range edits {
		for _, detected := range m.state.Checks {
			if detected.Name == edit.Identity &&
				(edit.Name != detected.Name || edit.Command != detected.Command) {
				return true
			}
		}
	}
	return false
}

// move changes the cursor of the screen the wizard is on. The detection and the
// summary are not choices.
