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
		if it := l.table.Items[i]; l.sel != it || !strings.Contains(ansi.Strip(l.view(m)), "▸ "+it.Type) {
			t.Fatalf("row %d (%s) is not visible", i, it.Label())
		}
		m = press(m, "down")
	}
}

func TestAssetKind_Search(t *testing.T) {
	for name, tc := range map[string]struct {
		keys []string
		want string // the kind after the keys, starting from Database / Server
		open bool
	}{
		"picks the first match":        {[]string{"/", "mail", "enter"}, "Mail / Server", false},
		"any case, spaces trimmed":     {[]string{"/", " MAIL ", "enter"}, "Mail / Server", false},
		"middle of the category":       {[]string{"/", "repos", "enter"}, "Code repository / Server", false},
		"moves within the matches":     {[]string{"/", "unknown", "down", "enter"}, "Unknown / Network", false},
		"stops at the last match":      {[]string{"/", "mail", "down", "pgdown", "enter"}, "Mail / Server", false},
		"letters are text, not keys":   {[]string{"/", "l", "l", "m", "enter"}, "LLM application / Server", false},
		"backspace edits the search":   {[]string{"/", "mailx", "backspace", "enter"}, "Mail / Server", false},
		"no match cannot be picked":    {[]string{"/", "zzz", "down", "up", "pgdown", "pgup", "enter"}, "Database / Server", true},
		"type is not searched":         {[]string{"/", "public terminal", "enter"}, "Database / Server", true},
		"empty search changes nothing": {[]string{"/", "backspace", "enter"}, "Database / Server", false},
		"esc leaves only the search":   {[]string{"/", "mail", "esc"}, "Database / Server", true},
		"esc keeps the match selected": {[]string{"/", "mail", "esc", "up", "enter"}, "Log / Server", false},
		"esc after no match":           {[]string{"/", "zzz", "esc", "enter"}, "Database / Server", false},
		"second esc cancels":           {[]string{"/", "mail", "esc", "esc"}, "Database / Server", false},
	} {
		m := press(openKinds(t, "Database / Server"), tc.keys...)
		if m.scenario.Asset.Kind != tc.want || (m.popup != nil) != tc.open {
			t.Errorf("%s: kind = %q, open = %v; want %q, %v", name, m.scenario.Asset.Kind, m.popup != nil, tc.want, tc.open)
		}
	}
}

// The list must keep its size while the user types, or it would jump around.
func TestAssetKind_SearchView(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}} {
		m := openKinds(t, "")
		m.width, m.height = size[0], size[1]
		m.vp.Width, m.vp.Height = m.width, m.height-3
		box := func() string { return ansi.Strip(m.popup.view(m)) }
		w, h := lipgloss.Size(box())
		assertView(t, box(), "/ search", "esc cancel")
		m = press(m, "/", "mail")
		assertView(t, box(), "1 of 1", "mail", "▸ Server", "esc show all")
		if strings.Contains(box(), "Disk drive") {
			t.Errorf("%v: a row that does not match is listed", size)
		}
		m = press(m, strings.Repeat("z", 60))
		assertView(t, box(), "no category matches")
		if w2, h2 := lipgloss.Size(box()); w2 != w || h2 != h {
			t.Errorf("%v: the box went from %dx%d to %dx%d", size, w, h, w2, h2)
		}
	}
}
