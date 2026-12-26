package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	refdata "fairtui/reference-data"
)

const (
	lookupMaxRows = 20
	lookupPage    = 10
)

// lookup is the open list of a reference-data table.
type lookup struct {
	table refdata.Table
	field string // the scenario field it sets
	sel   int
}

// newLookup starts on the item that value was picked from, or on the first.
func newLookup(t refdata.Table, field, value string) *lookup {
	i := slices.IndexFunc(t.Items, func(it refdata.Item) bool { return it.Label() == value })
	return &lookup{table: t, field: field, sel: max(0, i)}
}

// at returns the list with item i, or the nearest one there is, selected.
func (l lookup) at(i int) *lookup {
	l.sel = min(max(i, 0), len(l.table.Items)-1)
	return &l
}

// nextType is the first item after the selected type, or the last item.
func (l *lookup) nextType() int {
	items := l.table.Items
	for i := l.sel; i < len(items); i++ {
		if items[i].Type != items[l.sel].Type {
			return i
		}
	}
	return len(items) - 1
}

// prevType is the first item of the type before the selected one.
func (l *lookup) prevType() int {
	items := l.table.Items
	i := l.sel
	for i > 0 && items[i].Type == items[l.sel].Type {
		i--
	}
	return slices.IndexFunc(items, func(it refdata.Item) bool { return it.Type == items[i].Type })
}

func (l *lookup) key(m Model, k string) (tea.Model, tea.Cmd) {
	switch k {
	case "up", "k":
		m.popup = l.at(l.sel - 1)
	case "down", "j":
		m.popup = l.at(l.sel + 1)
	case "pgup":
		m.popup = l.at(l.sel - lookupPage)
	case "pgdown":
		m.popup = l.at(l.sel + lookupPage)
	case "left", "h":
		m.popup = l.at(l.prevType())
	case "right", "l":
		m.popup = l.at(l.nextType())
	case "enter":
		return m.pick(l.field, l.table.Items[l.sel].Label())
	case "backspace":
		return m.pick(l.field, "")
	case "esc":
		m.popup = nil
	}
	return m, nil
}

func (l *lookup) view(m Model) string {
	pal, items := m.pal(), l.table.Items
	inner := min(max(m.width-4, 40), 170) // border and padding take 4
	typeW := 15
	room := inner - typeW - 8 // the marker and three gaps take 8
	catW := min(33, room*3/10)
	refW := min(66, room*3/10)
	descW := room - catW - refW
	row := func(mark, typ, cat, desc, ref string) string {
		cell := func(s string, w int) string { return padR(clip(s, w), w) }
		return mark + cell(typ, typeW) + "  " + cell(cat, catW) + "  " + cell(desc, descW) + "  " + cell(ref, refW)
	}

	lines := []string{
		m.fgb(pal["mauve"], fmt.Sprintf("%s · %d of %d", l.table.Title, l.sel+1, len(items))),
		m.fg(pal["subtext"], row("  ", "type", "category", "description", "reference")),
	}
	rows := min(max(m.vp.Height-9, 3), lookupMaxRows, len(items)) // the other lines take 9
	first := min(max(l.sel-rows/2, 0), len(items)-rows)
	for i, it := range items[first : first+rows] {
		if first+i == l.sel {
			lines = append(lines, m.selCell(row("▸ ", it.Type, it.Category, it.Description, it.Reference), true, ""))
		} else {
			lines = append(lines, m.fg(pal["text"], row("  ", it.Type, it.Category, it.Description, it.Reference)))
		}
	}
	it := items[l.sel] // in full, because columns can be cut
	detail := lipgloss.NewStyle().Width(inner).Height(2).MaxHeight(2).Foreground(lipgloss.Color(pal["yellow"]))
	lines = append(lines,
		m.fg(pal["surface2"], strings.Repeat("─", inner)),
		detail.Render(it.Description),
		m.fg(pal["subtext"], clip(it.Reference, inner)),
		m.fg(pal["overlay"], clip("↑↓ row · ←→ type · bksp clear · enter pick · esc cancel", inner)))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["mauve"])).Padding(0, 1).
		Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
