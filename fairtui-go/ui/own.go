package ui

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/data"
	refdata "fairtui/reference-data"
	"fairtui/store"
)

// ownType is shown for the user's own values that have no type.
const ownType = "Your own"

// fieldList is the built-in list of a field that also takes the user's own
// values, and the name of the file those are kept in.
func fieldList(field string) (refdata.Table, string) {
	switch field {
	case scenCommunity:
		return refdata.ThreatCommunities, "threat-community"
	case scenMotive:
		return refdata.Motives, "motive"
	case scenControls:
		return refdata.Controls, "control"
	}
	return refdata.Regulations, "regulation"
}

// fieldValues are the values a scenario has in such a field.
func fieldValues(sc data.Scenario, field string) []string {
	if field == scenCommunity {
		return []string{sc.Threat.Community}
	}
	return scenTags(sc, field)
}

// newFieldPicker opens the picker of such a field on one of its values.
func newFieldPicker(m Model, field, value string) popup {
	if field == scenCommunity {
		l := newFieldLookup(m, scenField{key: field})
		l.start(value)
		return l
	}
	p := newTagPicker(m, field)
	p.list.start(value)
	return p
}

// addOwn lists the user's saved values, then those that only scenarios have.
func (l *lookup) addOwn(m Model) {
	if m.listDir != "" {
		_, file := fieldList(l.field)
		items, err := store.LoadList(m.listDir, file)
		if err != nil {
			l.note = "Your own values could not be read from " + err.Error()
		}
		for _, it := range items {
			l.add(it)
		}
	}
	l.offer(fieldValues(m.scenario, l.field)...)
	for _, r := range m.records {
		l.offer(fieldValues(r.Scenario, l.field)...)
	}
}

// add puts an item after the others of its type, unless its name is listed.
func (l *lookup) add(it refdata.Item) {
	if strings.TrimSpace(it.Category) == "" || l.find(it.Category) >= 0 {
		return
	}
	if it.Type == "" {
		it.Type = ownType
	}
	items := slices.Clone(l.table.Items)
	at := len(items)
	for i, other := range items {
		if strings.EqualFold(other.Type, it.Type) {
			it.Type, at = other.Type, i+1
		}
	}
	l.table.Items = slices.Insert(items, at, it)
}

// offer lists values that have no details.
func (l *lookup) offer(names ...string) {
	for _, n := range names {
		l.add(refdata.Item{Type: ownType, Category: n, Description: "Added by you"})
	}
}

// isOwn reports whether a listed item is the user's and not built in.
func (l *lookup) isOwn(it refdata.Item) bool {
	return l.find(it.Category) >= 0 && !slices.Contains(l.builtIn, it)
}

// ownKey handles the keys that change the user's own rows.
func (l lookup) ownKey(m Model, k string) (_ tea.Model, handled bool) {
	if l.own == "" || k != "ctrl+e" && k != "ctrl+d" {
		return m, false
	}
	name := l.sel.Category
	uses := l.uses(m, name)
	switch {
	case !l.isOwn(l.sel) || !slices.Contains(l.items(), l.sel):
		l.note = "Only your own rows can be changed or deleted"
	case k == "ctrl+e":
		m.popup = newOwnForm(m, l, m.popup, l.sel)
		return m, true
	case uses == 1:
		l.note = "1 scenario uses it. Remove it there first"
	case uses > 1:
		l.note = fmt.Sprintf("%d scenarios use it. Remove it there first", uses)
	case m.armed != k:
		m.armed = k
		l.note = fmt.Sprintf("Press ctrl+d again to delete %q", name)
	default:
		m.armed = ""
		if err := l.deleteOwn(m, name); err != nil {
			l.note = "Not deleted: " + err.Error()
			break
		}
		items := l.table.Items
		m.popup = newFieldPicker(m, l.field, items[max(l.find(name)-1, 0)].Category)
		return m, true
	}
	m.popup = &l
	if l.field != scenCommunity {
		m.popup = &tagPicker{list: l}
	}
	return m, true
}

func (l *lookup) deleteOwn(m Model, name string) error {
	if m.listDir == "" {
		return errNoListDir
	}
	_, file := fieldList(l.field)
	return store.DeleteItem(m.listDir, file, name)
}

// uses counts the scenarios that have a value, taking the open one as it is now.
func (l *lookup) uses(m Model, name string) int {
	n := 0
	if tagIndex(fieldValues(m.scenario, l.field), name) >= 0 {
		n++
	}
	for _, r := range m.records {
		if r.ID != m.activeID && tagIndex(fieldValues(r.Scenario, l.field), name) >= 0 {
			n++
		}
	}
	return n
}

var errNoListDir = errors.New("there is no folder to save it in")

// The inputs of an ownForm.
const (
	formCategory = iota
	formType
	formDescription
	formReference
)

// ownForm is the open form for the details of one of the user's own values.
type ownForm struct {
	textForm
	list lookup // the list it was opened from
	back popup  // where esc goes
	edit bool   // the value exists, so its category is fixed
	err  string
}

func newOwnForm(m Model, l lookup, back popup, it refdata.Item) *ownForm {
	edit := l.find(it.Category) >= 0
	if it.Type == ownType || !edit {
		it.Type = ""
	}
	if !edit || it.Description == "Added by you" {
		it.Description = ""
	}
	return &ownForm{list: l, back: back, edit: edit, textForm: newTextForm(m, formType,
		formField{label: "category", value: it.Category, limit: 40, fixed: edit},
		formField{label: "type", value: it.Type, limit: 40},
		formField{label: "description", value: it.Description, limit: 200},
		formField{label: "reference", value: it.Reference, limit: 200},
	)}
}

func (f ownForm) key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	f.err = ""
	switch msg.String() {
	case "enter":
		return f.save(m)
	case "esc":
		m.popup = f.back
		return m, nil
	}
	var cmd tea.Cmd
	f.textForm, cmd = f.update(msg)
	m.popup = &f
	return m, cmd
}

// save keeps the details and, for a new value, picks it.
func (f ownForm) save(m Model) (tea.Model, tea.Cmd) {
	field := f.list.field
	it := refdata.Item{
		Category:    strings.TrimSpace(f.value(formCategory)),
		Type:        strings.TrimSpace(f.value(formType)),
		Description: strings.TrimSpace(f.value(formDescription)),
		Reference:   strings.TrimSpace(f.value(formReference)),
	}
	if !f.edit {
		it.Category = oneTag(field, it.Category)
	}
	var err error
	switch _, file := fieldList(field); {
	case it.Category == "":
		err = errors.New("a category is required")
	case !f.edit && f.list.find(it.Category) >= 0:
		err = fmt.Errorf("%q is already on the list", it.Category)
	case m.listDir == "":
		err = errNoListDir
	default:
		err = store.SaveItem(m.listDir, file, it)
	}
	if err != nil {
		f.err = "Not saved: " + err.Error()
		m.popup = &f
		return m, nil
	}
	if f.edit {
		m.popup = newFieldPicker(m, field, it.Category)
		return m, nil
	}
	if field == scenCommunity {
		return m.pick(field, it.Category)
	}
	m.setScenTags(field, append(slices.Clone(scenTags(m.scenario, field)), it.Category))
	m.popup = newFieldPicker(m, field, it.Category)
	m.syncViewport()
	return m, m.persistCmd()
}

func (f ownForm) view(m Model) string {
	title := f.list.table.Title + " · new"
	if f.edit {
		title = f.list.table.Title + " · edit"
	}
	var types []string
	for _, it := range f.list.table.Items {
		if !slices.Contains(types, it.Type) && it.Type != ownType {
			types = append(types, it.Type)
		}
	}
	return f.textForm.view(m, title, "types so far: "+strings.Join(types, ", "), f.err,
		"only the category is required · tab next · enter save · esc cancel")
}
