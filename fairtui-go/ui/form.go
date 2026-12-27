package ui

import (
	"slices"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// formField is one text input of a form.
type formField struct {
	label, value string
	limit        int  // the most characters that can be typed; 0 is no limit
	fixed        bool // shown, but cannot be changed
}

// textForm is a column of labelled text inputs for a popup.
type textForm struct {
	fields []formField
	inputs []textinput.Model
	at     int
	labelW int
}

func newTextForm(m Model, at int, fields ...formField) textForm {
	f := textForm{fields: fields, at: at}
	for _, field := range fields {
		f.labelW = max(f.labelW, ansi.StringWidth(field.label)+2)
	}
	for _, field := range fields {
		in := textinput.New()
		in.Prompt = ""
		in.Width = formWidth(m) - f.labelW - 2 // leave room for the cursor
		if len([]rune(field.value)) <= field.limit {
			in.CharLimit = field.limit // or it would cut what is already saved
		}
		in.SetValue(field.value)
		f.inputs = append(f.inputs, in)
	}
	f.inputs[at].Focus()
	return f
}

func formWidth(m Model) int { return min(max(m.width-4, 40), 96) }

func (f textForm) value(i int) string { return f.inputs[i].Value() }

// update moves between the inputs or edits the current one.
func (f textForm) update(msg tea.KeyMsg) (textForm, tea.Cmd) {
	f.inputs = slices.Clone(f.inputs) // older Models still point at the original
	switch msg.String() {
	case "tab", "down":
		f.move(1)
		return f, nil
	case "shift+tab", "up":
		f.move(-1)
		return f, nil
	}
	var cmd tea.Cmd
	f.inputs[f.at], cmd = f.inputs[f.at].Update(msg)
	return f, cmd
}

func (f *textForm) move(by int) {
	n := len(f.inputs)
	f.inputs[f.at].Blur()
	f.at = (f.at + by + n) % n
	for f.fields[f.at].fixed {
		f.at = (f.at + by + n) % n
	}
	f.inputs[f.at].Focus()
}

// view draws the form in a box, with a note and the key hints under it. err takes
// the place of the note.
func (f textForm) view(m Model, title, note, err, hint string) string {
	pal, inner := m.pal(), formWidth(m)
	lines := []string{m.fgb(pal["mauve"], title), ""}
	for i, in := range f.inputs {
		color, value := pal["subtext"], in.View()
		if i == f.at {
			color = pal["yellow"]
		}
		if f.fields[i].fixed {
			value = m.fg(pal["text"], clip(in.Value(), inner-f.labelW))
		}
		lines = append(lines, ansi.Truncate(m.fg(color, padR(f.fields[i].label, f.labelW))+value, inner, ""))
	}
	below := m.fg(pal["subtext"], clip(note, inner))
	if err != "" {
		below = m.fg(pal["red"], clip(err, inner))
	}
	lines = append(lines, "", below, m.fg(pal["overlay"], clip(hint, inner)))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["mauve"])).Padding(0, 1).Width(inner + 2).
		Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
