package ui

import (
	"reflect"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// narrativeTop is the line of the Scenario tab with the narrative's label: the
// border, the title, five fields and a blank line come before it.
const narrativeTop = 8

// namedKey gives shift+enter a key name. Bubble Tea passes on the two sequences
// terminals send for it as an unexported type. It becomes alt+enter, which some
// terminals send instead. Others send a plain enter, so ctrl+j works too.
func namedKey(msg tea.Msg) tea.Msg {
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Slice || v.Type().Elem().Kind() != reflect.Uint8 {
		return msg
	}
	switch string(v.Bytes()) {
	case "\x1b[27;2;13~", "\x1b[13;2u":
		return tea.KeyMsg{Type: tea.KeyEnter, Alt: true}
	}
	return msg
}

func (m Model) editingNarrative() bool {
	fields := m.scenarioFields()
	return m.editing && m.tab == tabScenario && m.sel < len(fields) && fields[m.sel].kind == scNarr
}

func (m *Model) startNarrative() {
	ed := textarea.New()
	ed.Prompt = ""
	ed.ShowLineNumbers = false
	ed.CharLimit, ed.MaxHeight = 0, 0 // no limits
	ed.KeyMap.InsertNewline = key.NewBinding(key.WithKeys("alt+enter", "ctrl+j"))
	ed.FocusedStyle = textarea.Style{Text: lipgloss.NewStyle().Foreground(lipgloss.Color(m.pal()["text"]))}
	ed.SetValue(m.scenario.Narrative)
	ed.Focus()
	m.narrative, m.narrativeScroll = ed, m.vp.YOffset
}

// fitNarrative gives the editor the rest of the box, or of the window if that is
// less, and keeps its cursor in view.
func (m *Model) fitNarrative() {
	m.narrative.SetWidth(m.colInner(2) - 2)
	box := lipgloss.Height(m.scenarioRight()) - narrativeTop - 2 // the label and the border
	m.narrative.SetHeight(max(min(box, m.vp.Height-1), 1))
	m.narrative.View() // it scrolls by the lines it last drew
	m.narrative, _ = m.narrative.Update(nil)
}

// showNarrative scrolls the tab to the editor.
func (m *Model) showNarrative() {
	last := narrativeTop + m.narrative.Height()
	m.vp.SetYOffset(min(max(m.vp.YOffset, last+1-m.vp.Height), narrativeTop))
}

func (m Model) narrativeLabel(inner int) string {
	hint := "shift+enter new line · enter save · esc cancel"
	if !m.editingNarrative() {
		return m.fgb(m.pal()["subtext"], "narrative")
	}
	return m.fgb(m.pal()["subtext"], "narrative") + m.fg(m.pal()["overlay"], clip(" · "+hint, inner-11))
}

func (m Model) narrativeText() string {
	return strings.TrimRight(m.narrative.Value(), " \n")
}
