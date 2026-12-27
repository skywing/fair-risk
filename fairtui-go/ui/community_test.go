package ui

import (
	"slices"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
	"fairtui/store"
)

func openCommunity(t *testing.T, value string, others ...string) Model {
	t.Helper()
	m := scenarioModel("")
	m.listDir = t.TempDir()
	m.sel = slices.IndexFunc(m.scenarioFields(), func(f scenField) bool { return f.key == "threat.community" })
	m.scenario.Threat.Community = value
	for _, o := range others {
		m.records = append(m.records, store.Record{Scenario: data.Scenario{Threat: data.Threat{Community: o}}})
	}
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m = press(m, "enter")
	if m.popup == nil {
		t.Fatal("enter on the threat community did not open the list")
	}
	return m
}

func TestThreatCommunity_PicksOne(t *testing.T) {
	const insider = "Privileged insider"
	for name, tc := range map[string]struct {
		from string
		keys []string
		want string
		open bool
	}{
		"stores only the category":      {"", []string{"enter"}, "Cybercriminal", false},
		"starts on the value":           {insider, []string{"down", "enter"}, "Non-privileged insider", false},
		"starts on it in any case":      {"privileged INSIDER", []string{"enter"}, insider, false},
		"search":                        {"", []string{"/", "hack", "enter"}, "Hacktivist", false},
		"own value":                     {insider, []string{"/", " Fraud ring ", "enter", "enter"}, "Fraud ring", false},
		"own value inside a listed one": {"", []string{"/", "insider", "pgdown", "enter", "enter"}, "insider", false},
		"listed value is not new":       {"", []string{"/", "HACKTIVIST", "down", "enter"}, "Hacktivist", false},
		"old own value is kept":         {"Fraud ring", []string{"enter"}, "Fraud ring", false},
		"esc":                           {"Fraud ring", []string{"up", "esc"}, "Fraud ring", false},
		"esc drops the typed text":      {insider, []string{"/", "zzz", "esc", "enter"}, insider, false},
		"erasing the text":              {insider, []string{"/", "z", "backspace", "enter"}, insider, false},
		"blank text is not a value":     {insider, []string{"/", "  ", "enter"}, insider, false},
		"clear":                         {insider, []string{"backspace"}, "", false},
	} {
		m := press(openCommunity(t, tc.from), tc.keys...)
		if got := m.scenario.Threat.Community; got != tc.want || (m.popup != nil) != tc.open {
			t.Errorf("%s: community = %q, open = %v; want %q, %v", name, got, m.popup != nil, tc.want, tc.open)
		}
	}
}

func TestThreatCommunity_OffersOwnValues(t *testing.T) {
	m := press(openCommunity(t, "", "Fraud ring", "fraud ring", "", "Hacktivist"), "/", "fraud")
	assertView(t, ansi.Strip(m.popup.view(m)), "1 of 2", "Your own", "Fraud ring")
	if m = press(m, "enter"); m.scenario.Threat.Community != "Fraud ring" {
		t.Errorf("community = %q", m.scenario.Threat.Community)
	}
}

func TestThreatCommunity_View(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}} {
		m := openCommunity(t, "Privileged insider")
		m.width, m.height = size[0], size[1]
		m.vp.Width, m.vp.Height = m.width, m.height-3
		box := func() string { return ansi.Strip(m.popup.view(m)) }
		w, h := lipgloss.Size(box())
		assertView(t, box(), "Threat community · 8 of 13", "▸ Internal", "/ search or add", "esc cancel")
		m = press(m, "/", "Fraud ring")
		assertView(t, box(), "▸ New", "Fraud ring", "Use this", "esc show all")
		if w2, h2 := lipgloss.Size(box()); w2 != w || h2 != h || w > m.width {
			t.Errorf("%v: the box went from %dx%d to %dx%d", size, w, h, w2, h2)
		}
	}
}
