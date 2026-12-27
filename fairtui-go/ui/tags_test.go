package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
	"fairtui/store"
)

func openTags(t *testing.T, tags ...string) Model {
	t.Helper()
	m := scenarioModel("")
	m.listDir = t.TempDir()
	m.sel = slices.IndexFunc(m.scenarioFields(), func(f scenField) bool { return f.key == "asset.regulated" })
	m.scenario.Asset.Regulated = tags
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m = press(m, "enter")
	if m.popup == nil {
		t.Fatal("enter on regulated did not open the list")
	}
	return m
}

func TestRegulated_Tags(t *testing.T) {
	for name, tc := range map[string]struct {
		tags string // before, separated by |
		keys []string
		want string
		open bool
	}{
		"enter adds the row":                {"", []string{"down", "enter"}, "UK GDPR", true},
		"enter again removes it":            {"", []string{"down", "enter", "enter"}, "", true},
		"several in one visit":              {"GDPR", []string{"sox", "enter", "pci", "enter"}, "GDPR|SOX|PCI DSS", true},
		"typing finds a listed tag":         {"", []string{"hip", "enter"}, "HIPAA", true},
		"typing a tag it has":               {"GDPR|SOX", []string{"gdpr", "enter"}, "SOX", true},
		"adds a new value":                  {"GDPR", []string{" Client contract ", "enter", "enter"}, "GDPR|Client contract", true},
		"new value that is part of another": {"", []string{"PCI", "down", "enter", "enter"}, "PCI", true},
		"no second copy in other case":      {"", []string{"acme", "enter", "enter", "ACME", "enter"}, "", true},
		"old tag can be removed":            {"GDPR|HIPAA-lite", []string{"hipaa-lite", "enter"}, "GDPR", true},
		"backspace removes the last":        {"GDPR|SOX", []string{"backspace"}, "GDPR", true},
		"backspace edits text first":        {"GDPR", []string{"x", "backspace"}, "GDPR", true},
		"erasing a new tag leaves a row":    {"", []string{"z", "backspace", "enter"}, "GDPR", true},
		"backspace with no tags":            {"", []string{"backspace"}, "", true},
		"spaces add nothing new":            {"GDPR", []string{"  ", "esc", "esc"}, "GDPR", false},
		"esc clears the text first":         {"GDPR", []string{"sox", "esc"}, "GDPR", true},
		"esc closes and keeps tags":         {"GDPR", []string{"sox", "enter", "esc"}, "GDPR|SOX", false},
		"letters are text, not keys":        {"", []string{"q", "1", "?", "/", "enter", "enter"}, "q1?/", true},
	} {
		var tags []string
		if tc.tags != "" {
			tags = strings.Split(tc.tags, "|")
		}
		m := press(openTags(t, tags...), tc.keys...)
		if got := strings.Join(m.scenario.Asset.Regulated, "|"); got != tc.want || (m.popup != nil) != tc.open {
			t.Errorf("%s: tags = %q, open = %v; want %q, %v", name, got, m.popup != nil, tc.want, tc.open)
		}
	}
}

// A tag typed in one scenario is offered in the others.
func TestRegulated_OffersOwnTags(t *testing.T) {
	m := scenarioModel("")
	m.listDir = t.TempDir()
	m.sel = openTags(t).sel
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m.scenario.Asset.Regulated = nil
	m.records = []store.Record{{Scenario: data.Scenario{Asset: data.Asset{Regulated: []string{"Client contract", "gdpr"}}}}}
	m = press(m, "enter", "client", "enter")
	if got := m.scenario.Asset.Regulated; !slices.Equal(got, []string{"Client contract"}) {
		t.Errorf("tags = %q", got)
	}
}

// Changing tags must not change a record that was already saved or listed.
func TestRegulated_LeavesOtherCopiesAlone(t *testing.T) {
	tags := make([]string, 2, 8)
	copy(tags, []string{"GDPR", "SOX"})
	press(openTags(t, tags...), "gdpr", "enter", "backspace", "zzz", "enter", "enter")
	if !slices.Equal(tags, []string{"GDPR", "SOX"}) || tags[:3][2] != "" {
		t.Errorf("the original list became %q", tags[:3])
	}
}

func TestRegulated_View(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}} {
		m := openTags(t, "GDPR", "HIPAA-lite")
		m.width, m.height = size[0], size[1]
		m.vp.Width, m.vp.Height = m.width, m.height-3
		m.syncViewport()
		box := func() string { return ansi.Strip(m.popup.view(m)) }
		w, h := lipgloss.Size(box())
		assertView(t, box(), "Regulated · 2 tags", "type", "category", "description", "reference", "▸ ✓ Privacy", "GDPR",
			"https://eur-lex.europa.eu/eli/reg/2016/679/oj", "esc close")
		m = press(m, "Acme")
		assertView(t, box(), "New", "Acme", "as your own tag")
		if w2, h2 := lipgloss.Size(box()); w2 != w || h2 != h {
			t.Errorf("%v: the box went from %dx%d to %dx%d", size, w, h, w2, h2)
		}
		m = press(m, "enter", "enter")
		assertView(t, box(), "Regulated · 3 tags", "▸ ✓ Your own")
		m = press(m, "backspace") // the row shows which tag was removed
		assertView(t, box(), "Regulated · 2 tags", "▸   Your own", "Acme")
		for i, l := range strings.Split(ansi.Strip(m.View()), "\n") {
			if n := ansi.StringWidth(l); n > m.width {
				t.Errorf("%v: line %d is %d wide", size, i, n)
			}
		}
	}
}
