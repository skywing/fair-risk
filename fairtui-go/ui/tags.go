package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	refdata "fairtui/reference-data"
)

// tagPicker is the open tag box of the regulated field: a list to tick, with a
// text box that filters it and can add a tag that is not on it. Every change is
// saved at once.
type tagPicker struct{ list lookup }

// newTagPicker offers the reference list, then the user's own tags from this
// and every other scenario.
func newTagPicker(m Model) *tagPicker {
	l := newLookup(refdata.Regulations, "", "")
	l.table.Items = slices.Clone(l.table.Items)
	l.search.Prompt = "tag ▸ "
	l.search.Focus()
	p := &tagPicker{list: *l}
	p.offer(m.scenario.Asset.Regulated)
	for _, r := range m.records {
		p.offer(r.Scenario.Asset.Regulated)
	}
	return p
}

func ownTag(tag string) refdata.Item {
	return refdata.Item{Type: "Your own", Category: tag, Description: "A tag you added"}
}

// offer adds the tags that are not in the list yet.
func (p *tagPicker) offer(tags []string) {
	for _, t := range tags {
		if p.find(t) < 0 {
			p.list.table.Items = append(p.list.table.Items, ownTag(t))
		}
	}
}

// find is the place of a tag in the whole list, in any case, or -1.
func (p *tagPicker) find(tag string) int {
	return slices.IndexFunc(p.list.table.Items, func(it refdata.Item) bool { return strings.EqualFold(it.Category, tag) })
}

func (p *tagPicker) typed() string { return strings.TrimSpace(p.list.search.Value()) }

// rows are the matching items, then the typed text when it is a new tag.
func (p *tagPicker) rows() []refdata.Item {
	items := p.list.items()
	if t := p.typed(); t != "" && p.find(t) < 0 {
		items = append(items, refdata.Item{Type: "New", Category: t, Description: "Add this as your own tag"})
	}
	return items
}

// at selects row i, or the nearest one there is. There is always a row.
func (p *tagPicker) at(i int) {
	rows := p.rows()
	p.list.sel = rows[min(max(i, 0), len(rows)-1)]
}

func tagIndex(tags []string, tag string) int {
	return slices.IndexFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) })
}

func (p tagPicker) key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.popup = &p // a copy, because older Models still point at the original
	row, tags := slices.Index(p.rows(), p.list.sel), m.scenario.Asset.Regulated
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
		tag := p.list.sel.Category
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
	before := p.typed()
	var cmd tea.Cmd
	p.list.search, cmd = p.list.search.Update(msg)
	if t := p.typed(); t == "" {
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
	p.list.table.Items = slices.Clip(p.list.table.Items)
	p.offer([]string{changed})
	p.list.sel = p.list.table.Items[p.find(changed)]
	p.list.search.Reset()
	m.popup = &p
	m.scenario.Asset.Regulated = tags
	m.syncViewport()
	return m, m.persistCmd()
}

func (p tagPicker) view(m Model) string {
	tags := m.scenario.Asset.Regulated
	noun := "tags"
	if len(tags) == 1 {
		noun = "tag"
	}
	hint := "type to find or add · enter add/remove · bksp remove last · esc close"
	if p.typed() != "" {
		hint = "↑↓ row · enter add/remove · esc show all"
	}
	return p.list.box(m, fmt.Sprintf("%s · %d %s", p.list.table.Title, len(tags), noun), hint, p.rows(),
		func(it refdata.Item) string {
			if it.Category != "" && tagIndex(tags, it.Category) >= 0 {
				return "✓ "
			}
			return "  "
		})
}
