package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// popup is a picker drawn over the current tab. While one is open it gets every
// key except ctrl+c. It closes by setting m.popup to nil or by calling m.pick.
type popup interface {
	key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd)
	view(m Model) string
}

// pick closes the popup and saves its value in a scenario field.
func (m Model) pick(field, value string) (tea.Model, tea.Cmd) {
	m.popup = nil
	m.setScenStr(scenField{key: field}, value)
	m.syncViewport()
	return m, m.persistCmd()
}

// overlay centers box over body, which is dimmed.
func (m Model) overlay(body, box string) string {
	lines, boxLines := strings.Split(ansi.Strip(body), "\n"), strings.Split(box, "\n")
	w := lipgloss.Width(box)
	x, y := max(0, (m.width-w)/2), max(0, (len(lines)-len(boxLines))/2)
	dim := m.pal()["surface2"]
	for i, line := range lines {
		if i < y || i >= y+len(boxLines) {
			lines[i] = m.fg(dim, line)
			continue
		}
		left := ansi.Truncate(line, x, "")
		room := max(0, ansi.StringWidth(line)-x-w)
		right := []rune(strings.TrimPrefix(line, ansi.Truncate(line, x+w, "")))
		for ansi.StringWidth(string(right)) > room { // a wide character half under the box
			right = right[1:]
		}
		lines[i] = m.fg(dim, padR(left, x)) + boxLines[i-y] + m.fg(dim, padL(string(right), room))
	}
	return strings.Join(lines, "\n")
}
