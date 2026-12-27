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
	field  string                    // the scenario field it sets
	value  func(refdata.Item) string // what the field stores for an item
	own    string                    // describes typed text that can be picked; "" when only listed items can
	sel    refdata.Item              // kept while a search hides it
	search textinput.Model

	builtIn []refdata.Item
	note    string // shown in place of the key hint until the next key
}

func category(it refdata.Item) string { return it.Category }

func newLookup(t refdata.Table, field string, value func(refdata.Item) string) *lookup {
	search := textinput.New()
	search.Prompt = "search ▸ "
	search.CharLimit = 40
	return &lookup{table: t, field: field, value: value, sel: t.Items[0], search: search, builtIn: t.Items}
}

// newFieldLookup is the list for a scenario field, starting on its value.
func newFieldLookup(m Model, f scenField) *lookup {
	l := newLookup(refdata.AssetKinds, f.key, refdata.Item.Label)
	if f.key == scenCommunity {
		l = newLookup(refdata.ThreatCommunities, f.key, category)
		l.own = "Use this as your own value"
		l.addOwn(m)
	}
	l.start(m.getScenStr(f))
	return l
}

// start selects the item that value came from, or the first.
func (l *lookup) start(value string) {
	i := slices.IndexFunc(l.table.Items, func(it refdata.Item) bool { return strings.EqualFold(l.value(it), value) })
	l.sel = l.table.Items[max(0, i)]
}

// find is the place of a category in the whole list, in any case, or -1.
func (l *lookup) find(name string) int {
	return slices.IndexFunc(l.table.Items, func(it refdata.Item) bool { return strings.EqualFold(it.Category, name) })
}

func (l *lookup) typed() string { return strings.TrimSpace(l.search.Value()) }

// items are the rows whose category contains the search text, in any case, then
// the text itself when it can be picked and is not listed.
func (l *lookup) items() []refdata.Item {
	text := l.typed()
	if text == "" {
		return l.table.Items
	}
	var out []refdata.Item
	for _, it := range l.table.Items {
		if strings.Contains(strings.ToLower(it.Category), strings.ToLower(text)) {
			out = append(out, it)
		}
	}
	if l.own != "" && l.find(text) < 0 {
		out = append(out, refdata.Item{Type: "New", Category: text, Description: l.own})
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

func (l lookup) key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	l.note = ""
	m.popup = &l // a copy, because older Models still point at the original
	row, k := slices.Index(l.items(), l.sel), msg.String()
	if next, ok := l.ownKey(m, k); ok {
		return next, nil
	}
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
		if l.find(l.sel.Category) < 0 {
			m.popup = newOwnForm(m, l, &l, l.sel)
			return m, nil
		}
		return m.pick(l.field, l.value(l.sel))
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
		return m, l.search.Focus()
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
		l.keepListed(m)
		m.popup = &l
		return m, nil
	}
	before := l.typed()
	var cmd tea.Cmd
	l.search, cmd = l.search.Update(msg)
	m.popup = &l
	if text := l.typed(); text == "" {
		l.keepListed(m)
	} else if text != before {
		m.popup = l.at(0)
	}
	return m, cmd
}

// keepListed goes back to the field's value when the selected row was text that
// is no longer typed.
func (l *lookup) keepListed(m Model) {
	if !slices.Contains(l.table.Items, l.sel) {
		l.start(m.getScenStr(scenField{key: l.field}))
	}
}

func (l *lookup) view(m Model) string {
	items := l.items()
	title := fmt.Sprintf("%s · %d of %d", l.table.Title, slices.Index(items, l.sel)+1, len(items))
	find := "/ search"
	if l.own != "" {
		find = "/ search or add"
	}
	hint := "↑↓ row · ←→ type · " + find + " · bksp clear · enter pick · esc cancel"
	if l.search.Focused() {
		hint = "type part of a category · ↑↓ row · enter pick · esc show all"
	} else if l.own != "" && l.isOwn(l.sel) {
		hint = "enter pick · ctrl+e edit · ctrl+d delete · bksp clear · esc cancel"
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

	hintColor := pal["overlay"]
	if l.note != "" {
		hint, hintColor = l.note, pal["red"]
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
		m.fg(hintColor, clip(hint, inner)))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["mauve"])).Padding(0, 1).
		Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
