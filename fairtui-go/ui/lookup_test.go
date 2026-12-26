package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func openKinds(t *testing.T, kind string) Model {
	t.Helper()
	m := scenarioModel("")
	m.sel = 7 // the asset kind row
	m.scenario.Asset.Kind = kind
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m = press(m, "enter")
	if m.popup == nil {
		t.Fatal("enter on the asset kind did not open the list")
	}
	return m
}

func TestAssetKind_PicksFromTheList(t *testing.T) {
	many := func(k string, n int) []string { return strings.Split(strings.Repeat(k+" ", n)+"enter", " ") }
	for name, tc := range map[string]struct {
		kind string
		keys []string
		want string
	}{
		"first":                 {"", []string{"enter"}, "Disk drive / Media"},
		"down":                  {"", []string{"down", "down", "enter"}, "Documents / Media"},
		"starts on the value":   {"Database / Server", []string{"enter"}, "Database / Server"},
		"up":                    {"Database / Server", []string{"up", "enter"}, "Code repository / Server"},
		"next type":             {"", []string{"right", "enter"}, "Access reader / Network"},
		"previous type":         {"Database / Server", []string{"left", "enter"}, "Auditor / People"},
		"stops at the top":      {"", []string{"up", "left", "pgup", "enter"}, "Disk drive / Media"},
		"stops at the end":      {"", many("pgdown", 20), "Other / Other"},
		"next type at the end":  {"", many("right", 20), "Other / Other"},
		"old text starts top":   {"database / tier-2", []string{"enter"}, "Disk drive / Media"},
		"esc keeps old text":    {"database / tier-2", []string{"down", "esc"}, "database / tier-2"},
		"clear":                 {"Database / Server", []string{"backspace"}, ""},
		"other keys do nothing": {"Database / Server", []string{"q", "1", "?", "tab", "enter"}, "Database / Server"},
	} {
		m := press(openKinds(t, tc.kind), tc.keys...)
		if m.popup != nil || m.tab != tabScenario || m.scenario.Asset.Kind != tc.want {
			t.Errorf("%s: kind = %q, still open = %v, tab %d; want %q", name, m.scenario.Asset.Kind, m.popup != nil, m.tab, tc.want)
		}
	}
}

func TestAssetKind_ListShowsEveryColumn(t *testing.T) {
	const kind = "Configuration or patch management / Server"
	for _, size := range [][2]int{{160, 45}, {80, 24}} {
		m := openKinds(t, kind)
		m.width, m.height = size[0], size[1]
		m.vp.Width, m.vp.Height = m.width, m.height-3
		m.syncViewport()
		view := ansi.Strip(m.View())
		// The selected row's text is given in full even when its columns are cut.
		assertView(t, strings.Join(strings.Fields(view), " "), "type", "category", "description", "reference", "of 100",
			"Database", `"S - Configuration or patch management"`, "enter pick", "esc cancel")
		if h := lipgloss.Height(view); h != m.height {
			t.Errorf("%v: the screen is %d lines", size, h)
		}
		for i, l := range strings.Split(view, "\n") {
			if w := ansi.StringWidth(l); w > m.width {
				t.Errorf("%v: line %d is %d wide", size, i, w)
			}
		}
	}
}

// The selected row must be on screen wherever it is in the list.
func TestAssetKind_ListScrolls(t *testing.T) {
	m := openKinds(t, "")
	m.height, m.vp.Height = 24, 21
	for i := range 100 {
		l := m.popup.(*lookup)
		if label := l.table.Items[l.sel].Category; l.sel != i || !strings.Contains(ansi.Strip(l.view(m)), "▸ "+padR(l.table.Items[i].Type, 5)) {
			t.Fatalf("row %d (%s) is not visible", i, label)
		}
		m = press(m, "down")
	}
}
