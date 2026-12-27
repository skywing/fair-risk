package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/data"
	refdata "fairtui/reference-data"
)

// savedText is the text a scenario keeps a field's tags in and the mark between
// them, or nil for the regulated field, which is saved as a list.
func savedText(sc *data.Scenario, field string) (text *string, mark string) {
	switch field {
	case scenMotive:
		return &sc.Threat.Motive, "·"
	case scenControls:
		return &sc.Threat.Controls, ","
	}
	return nil, ""
}

// scenTags are the tags in a tag field of a scenario.
func scenTags(sc data.Scenario, field string) []string {
	if text, mark := savedText(&sc, field); text != nil {
		return splitTags(*text, mark)
	}
	return sc.Asset.Regulated
}

func (m *Model) setScenTags(field string, tags []string) {
	switch text, mark := savedText(&m.scenario, field); {
	case text == nil:
		m.scenario.Asset.Regulated = tags
	case mark == ",":
		*text = strings.Join(tags, ", ")
	default:
		*text = strings.Join(tags, " "+mark+" ")
	}
}

// splitTags cuts text at each mark, except inside brackets, so that
// "EDR (Windows, Mac)" is one tag. Brackets that are left open do not count.
func splitTags(text, mark string) []string {
	parts := strings.Split(text, mark)
	var tags []string
	var open string // a tag whose bracket is not closed yet
	for i, p := range parts {
		if open != "" {
			p = open + mark + p
			open = ""
		}
		if strings.Count(p, "(") > strings.Count(p, ")") && strings.Contains(strings.Join(parts[i+1:], ""), ")") {
			open = p
			continue
		}
		if p = strings.TrimSpace(p); p != "" {
			tags = append(tags, p)
		}
	}
	return tags
}

// oneTag is typed text as a single tag. A mark that would split it when it is read
// back becomes a slash.
func oneTag(field, text string) string {
	if _, mark := savedText(&data.Scenario{}, field); mark != "" {
		return strings.Join(splitTags(text, mark), " / ")
	}
	return strings.TrimSpace(text)
}

// tagPicker is the open tag box of a tag field: a list to tick, with a text box
// that filters it and can add a tag that is not on it. Every change is saved at
// once.
type tagPicker struct{ list lookup }

// newTagPicker offers the field's reference list, then the user's own tags from
// this and every other scenario.
func newTagPicker(m Model, field string) *tagPicker {
	table, _ := fieldList(field)
	l := newLookup(table, field, category)
	l.own = "Add this as your own tag"
	l.search.Prompt = "tag ▸ "
	l.search.Focus()
	l.addOwn(m)
	return &tagPicker{list: *l}
}

// at selects row i, or the nearest one there is. There is always a row.
func (p *tagPicker) at(i int) {
	rows := p.list.items()
	p.list.sel = rows[min(max(i, 0), len(rows)-1)]
}

func tagIndex(tags []string, tag string) int {
	return slices.IndexFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) })
}

func (p tagPicker) key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p.list.note = ""
	m.popup = &p // a copy, because older Models still point at the original
	if next, ok := p.list.ownKey(m, msg.String()); ok {
		return next, nil
	}
	row, tags := slices.Index(p.list.items(), p.list.sel), scenTags(m.scenario, p.list.field)
	switch msg.String() {
	case "up":
		p.at(row - 1)
		return m, nil
	case "down":
		p.at(row + 1)
		return m, nil
	case "pgup":
		p.at(row - lookupPage)
		return m, nil
	case "pgdown":
		p.at(row + lookupPage)
		return m, nil
	case "enter":
		tag := oneTag(p.list.field, p.list.sel.Category)
		if tag == "" {
			return m, nil
		}
		if p.list.find(tag) < 0 {
			m.popup = newOwnForm(m, p.list, &p, refdata.Item{Category: tag})
			return m, nil
		}
		if i := tagIndex(tags, tag); i >= 0 {
			return p.set(m, slices.Delete(slices.Clone(tags), i, i+1), tag)
		}
		return p.set(m, append(slices.Clone(tags), tag), tag)
	case "backspace":
		if n := len(tags); p.list.search.Value() == "" {
			if n == 0 {
				return m, nil
			}
			return p.set(m, slices.Clone(tags[:n-1]), tags[n-1])
		}
	case "esc":
		if p.list.search.Value() == "" {
			m.popup = nil
			return m, nil
		}
		p.clear()
		return m, nil
	}
	before := p.list.typed()
	var cmd tea.Cmd
	p.list.search, cmd = p.list.search.Update(msg)
	if t := p.list.typed(); t == "" {
		p.clear()
	} else if t != before {
		p.at(0)
	}
	return m, cmd
}

// clear lists every row again. A new tag that was not added loses its row.
func (p *tagPicker) clear() {
	p.list.search.Reset()
	if !slices.Contains(p.list.table.Items, p.list.sel) {
		p.at(0)
	}
}

// set saves the tags and selects the one that changed.
func (p tagPicker) set(m Model, tags []string, changed string) (tea.Model, tea.Cmd) {
	p.list.offer(changed)
	p.list.sel = p.list.table.Items[p.list.find(changed)]
	p.list.search.Reset()
	m.popup = &p
	m.setScenTags(p.list.field, tags)
	m.syncViewport()
	return m, m.persistCmd()
}

func (p tagPicker) view(m Model) string {
	tags := scenTags(m.scenario, p.list.field)
	noun := "tags"
	if len(tags) == 1 {
		noun = "tag"
	}
	hint := "type to find or add · enter add/remove · bksp remove last · esc close"
	if p.list.typed() != "" {
		hint = "↑↓ row · enter add/remove · esc show all"
	} else if p.list.isOwn(p.list.sel) {
		hint = "enter add/remove · ctrl+e edit · ctrl+d delete · esc close"
	}
	return p.list.box(m, fmt.Sprintf("%s · %d %s", p.list.table.Title, len(tags), noun), hint, p.list.items(),
		func(it refdata.Item) string {
			if it.Category != "" && tagIndex(tags, it.Category) >= 0 {
				return "✓ "
			}
			return "  "
		})
}
