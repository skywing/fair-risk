package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	refdata "fairtui/reference-data"
)

const (
	lookupMaxRows = 20
	lookupPage    = 10
)

// lookup is the open list of a reference-data table. Changes are made on a copy
// because older Models still point at the original.
type lookup struct {
	table  refdata.Table
	field  string       // the scenario field it sets
	sel    refdata.Item // kept while a search hides it
	search textinput.Model
}

// newLookup starts on the item that value was picked from, or on the first.
func newLookup(t refdata.Table, field, value string) *lookup {
	i := slices.IndexFunc(t.Items, func(it refdata.Item) bool { return it.Label() == value })
	search := textinput.New()
	search.Prompt = "search ▸ "
	search.CharLimit = 40
	return &lookup{table: t, field: field, sel: t.Items[max(0, i)], search: search}
}

// items are the rows whose category contains the search text, in any case.
func (l *lookup) items() []refdata.Item {
	q := strings.ToLower(strings.TrimSpace(l.search.Value()))
	if q == "" {
		return l.table.Items
	}
	var out []refdata.Item
	for _, it := range l.table.Items {
		if strings.Contains(strings.ToLower(it.Category), q) {
			out = append(out, it)
		}
	}
	return out
}

// at returns the list with row i, or the nearest one there is, selected.
func (l lookup) at(i int) *lookup {
	if items := l.items(); len(items) > 0 {
		l.sel = items[min(max(i, 0), len(items)-1)]
	}
	return &l
}

// nextType is the first row after the selected type, or the last row.
func (l *lookup) nextType() int {
	items := l.items()
	for i := slices.Index(items, l.sel); i < len(items); i++ {
		if items[i].Type != l.sel.Type {
			return i
		}
	}
	return len(items) - 1
}

// prevType is the first row of the type before the selected one.
func (l *lookup) prevType() int {
	items := l.items()
	i := slices.Index(items, l.sel)
	for i > 0 && items[i].Type == l.sel.Type {
		i--
	}
	return slices.IndexFunc(items, func(it refdata.Item) bool { return it.Type == items[i].Type })
}

func (l *lookup) key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	row, k := slices.Index(l.items(), l.sel), msg.String()
	switch k { // the same with and without a search
	case "up":
		m.popup = l.at(row - 1)
		return m, nil
	case "down":
		m.popup = l.at(row + 1)
		return m, nil
	case "pgup":
		m.popup = l.at(row - lookupPage)
		return m, nil
	case "pgdown":
		m.popup = l.at(row + lookupPage)
		return m, nil
	case "enter":
		if row < 0 { // nothing matches the search
			return m, nil
		}
		return m.pick(l.field, l.sel.Label())
	}
	if l.search.Focused() {
		return l.searchKey(m, msg)
	}
	switch k {
	case "k":
		m.popup = l.at(row - 1)
	case "j":
		m.popup = l.at(row + 1)
	case "left", "h":
		m.popup = l.at(l.prevType())
	case "right", "l":
		m.popup = l.at(l.nextType())
	case "/":
		c := *l
		cmd := c.search.Focus()
		m.popup = &c
		return m, cmd
	case "backspace":
		return m.pick(l.field, "")
	case "esc":
		m.popup = nil
	}
	return m, nil
}

// searchKey edits the search text. Esc ends the search and lists every row.
func (l lookup) searchKey(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" {
		l.search.Reset()
		l.search.Blur()
		m.popup = &l
		return m, nil
	}
	before := l.search.Value()
	var cmd tea.Cmd
	l.search, cmd = l.search.Update(msg)
	m.popup = &l
	if q := l.search.Value(); q != before && strings.TrimSpace(q) != "" {
		m.popup = l.at(0)
	}
	return m, cmd
}

func (l *lookup) view(m Model) string {
	items := l.items()
	title := fmt.Sprintf("%s · %d of %d", l.table.Title, slices.Index(items, l.sel)+1, len(items))
	hint := "↑↓ row · ←→ type · / search · bksp clear · enter pick · esc cancel"
	if l.search.Focused() {
		hint = "type part of a category · ↑↓ row · enter pick · esc show all"
	}
	return l.box(m, title, hint, items, func(refdata.Item) string { return "" })
}

// box draws items as the rows of the table. mark is shown before each row and
// always has the same width.
func (l *lookup) box(m Model, title, hint string, items []refdata.Item, mark func(refdata.Item) string) string {
	pal := m.pal()
	sel := slices.Index(items, l.sel)     // -1 when nothing matches the search
	inner := min(max(m.width-4, 40), 170) // border and padding take 4
	typeW, catW := 0, 0
	for _, it := range l.table.Items {
		typeW, catW = max(typeW, ansi.StringWidth(it.Type)), max(catW, ansi.StringWidth(it.Category))
	}
	typeW = min(typeW, inner/5)
	noMark := mark(refdata.Item{})
	room := inner - typeW - 8 - ansi.StringWidth(noMark) // the cursor and three gaps take 8
	catW = min(catW, room*4/10)
	refW := min(66, (room-catW)*4/10)
	descW := room - catW - refW
	row := func(cursor, typ, cat, desc, ref string) string {
		cell := func(s string, w int) string { return padR(clip(s, w), w) }
		return cursor + cell(typ, typeW) + "  " + cell(cat, catW) + "  " + cell(desc, descW) + "  " + cell(ref, refW)
	}

	title = m.fgb(pal["mauve"], title)
	if l.search.Focused() {
		title = ansi.Truncate(title+"  "+l.search.View(), inner, "")
	}
	lines := []string{
		title,
		m.fg(pal["subtext"], row("  "+noMark, "type", "category", "description", "reference")),
	}
	rows := min(max(m.vp.Height-9, 3), lookupMaxRows, len(l.table.Items)) // the other lines take 9
	first := max(min(sel-rows/2, len(items)-rows), 0)
	for _, it := range items[first:min(first+rows, len(items))] {
		if it == l.sel {
			lines = append(lines, m.selCell(row("▸ "+mark(it), it.Type, it.Category, it.Description, it.Reference), true, ""))
		} else {
			lines = append(lines, m.fg(pal["text"], row("  "+mark(it), it.Type, it.Category, it.Description, it.Reference)))
		}
	}
	var it refdata.Item // the selected row in full, because columns can be cut
	if sel >= 0 {
		it = l.sel
	} else {
		lines = append(lines, m.fg(pal["overlay"], padR("  no category matches this search", inner)))
	}
	for len(lines) < rows+2 { // keep the box the same size while searching
		lines = append(lines, "")
	}
	detail := lipgloss.NewStyle().Width(inner).Height(2).MaxHeight(2).Foreground(lipgloss.Color(pal["yellow"]))
	lines = append(lines,
		m.fg(pal["surface2"], strings.Repeat("─", inner)),
		detail.Render(it.Description),
		m.fg(pal["subtext"], clip(it.Reference, inner)),
		m.fg(pal["overlay"], clip(hint, inner)))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["mauve"])).Padding(0, 1).
		Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
