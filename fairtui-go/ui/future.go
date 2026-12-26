package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/data"
)

// Field positions that exist only while the future state is being edited.
const (
	selControl = 14
	selCost    = 15
)

// editedInputs is the state the Inputs tab is showing.
func (m *Model) editedInputs() *data.Inputs {
	if m.editFuture {
		return &m.future.Inputs
	}
	return &m.inputs
}

// fields lists the editable rows of the state being shown.
func (m Model) fields() []fieldRef {
	fs := inputFields()
	if m.editFuture {
		fs = append(fs,
			fieldRef{"control", "", "control", "text", 0},
			fieldRef{"cost", "", "yearly cost", "dollars", 5000})
	}
	return fs
}

// copyFuture keeps the live future state separate from records that are being
// saved in the background.
func copyFuture(f *data.FutureState) *data.FutureState {
	if f == nil {
		return nil
	}
	c := *f
	return &c
}

// limitVuln keeps a probability at or below 1; older files may hold more.
func limitVuln(in *data.Inputs) {
	in.Vuln.Min = min(in.Vuln.Min, 1)
	in.Vuln.Mode = min(in.Vuln.Mode, 1)
	in.Vuln.Max = min(in.Vuln.Max, 1)
}

// toggleFuture switches the Inputs tab between the two states, creating the
// future one as a copy of current the first time.
func (m *Model) toggleFuture() tea.Cmd {
	m.editFuture = !m.editFuture
	if !m.editFuture {
		m.sel = min(m.sel, len(m.fields())-1)
		return nil
	}
	if m.future != nil {
		return nil
	}
	m.future = &data.FutureState{Inputs: m.inputs}
	return m.persistCmd()
}

// removeFuture asks on the first press and removes on the second.
func (m *Model) removeFuture() tea.Cmd {
	if !m.futureDeleteArmed {
		m.futureDeleteArmed = true
		return nil
	}
	m.futureDeleteArmed = false
	m.toggleFuture()
	m.future = nil
	return m.persistCmd()
}

// resetInputs restores the state being edited: future goes back to a copy of
// current, and current goes back to the example estimates.
func (m *Model) resetInputs() {
	if m.tab == tabInputs && m.editFuture {
		m.future = &data.FutureState{Inputs: m.inputs}
		return
	}
	m.inputs = data.DefaultInputs()
	m.drivers = data.DefaultDrivers()
}

// differsFromCurrent reports whether a future value was changed.
func (m Model) differsFromCurrent(sel int) bool {
	if !m.editFuture || sel >= selControl {
		return false
	}
	f := inputFields()[sel]
	cur := m
	cur.editFuture = false
	return m.getField(f) != cur.getField(f)
}

func (m Model) stateLine() string {
	pal := m.pal()
	switch {
	case m.futureDeleteArmed:
		return m.fgb(pal["yellow"], "press x again to remove the future state")
	case m.editFuture:
		return m.fgb(pal["yellow"], "state: Future") +
			m.fg(pal["overlay"], " · f back to Current · x remove · * differs from Current")
	default:
		return m.fgb(pal["text"], "state: Current") + m.fg(pal["overlay"], " · f plan a future state")
	}
}

// planRows are the control's name and yearly cost, shown under λ.
func (m Model) planRows(inner int) string {
	if !m.editFuture {
		return ""
	}
	name := m.future.Control
	if strings.TrimSpace(name) == "" {
		name = "enter a name"
	}
	cost := fmtField(m.fields()[selCost], m.future.AnnualCost)
	return "\n" + m.scalarRow(selControl, "control", clip(name, max(8, inner-14))) +
		"\n" + m.scalarRow(selCost, "yearly cost", cost)
}
