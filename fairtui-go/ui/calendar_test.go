package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
)

func scenarioModel(reviewed string) Model {
	m := inputsModel()
	m.tab, m.sel = tabScenario, 4 // the reviewed row
	m.height, m.ready = 45, true
	m.scenario = data.DefaultScenario()
	m.scenario.Reviewed = reviewed
	return m
}

// openCalendar opens it by key, then as if today were 26 December 2026.
func openCalendar(t *testing.T, reviewed string) Model {
	t.Helper()
	m := press(scenarioModel(reviewed), "enter")
	if m.calendar == nil {
		t.Fatal("enter on the reviewed date did not open the calendar")
	}
	m.calendar = newCalendar(reviewed, time.Date(2026, 12, 26, 23, 30, 0, 0, time.Local))
	return m
}

func TestCalendar_PicksADate(t *testing.T) {
	for name, tc := range map[string]struct {
		reviewed string
		keys     []string
		want     string
	}{
		"unchanged":            {"2026-04-22", []string{"enter"}, "2026-04-22"},
		"next day":             {"2026-04-30", []string{"right", "enter"}, "2026-05-01"},
		"day before":           {"2026-01-01", []string{"left", "enter"}, "2025-12-31"},
		"week down":            {"2026-04-22", []string{"down", "enter"}, "2026-04-29"},
		"week up":              {"2026-04-22", []string{"up", "enter"}, "2026-04-15"},
		"next month":           {"2026-04-22", []string{"pgdown", "enter"}, "2026-05-22"},
		"shorter month":        {"2026-01-31", []string{"]", "enter"}, "2026-02-28"},
		"month before":         {"2026-03-31", []string{"[", "enter"}, "2026-02-28"},
		"year back":            {"2026-04-22", []string{"{", "enter"}, "2025-04-22"},
		"year on from 29 Feb":  {"2024-02-29", []string{"}", "enter"}, "2025-02-28"},
		"today":                {"2026-04-22", []string{"t", "enter"}, "2026-12-26"},
		"empty starts today":   {"", []string{"enter"}, "2026-12-26"},
		"text starts today":    {"last spring", []string{"enter"}, "2026-12-26"},
		"stops 3 years back":   {"2026-04-22", []string{"{", "{", "{", "{", "left", "up", "[", "enter"}, "2023-12-26"},
		"stops 1 year ahead":   {"2026-04-22", []string{"}", "}", "}", "right", "down", "]", "enter"}, "2027-12-26"},
		"older date is capped": {"2019-01-01", []string{"enter"}, "2023-12-26"},
		"clear":                {"2026-04-22", []string{"backspace"}, ""},
		"esc":                  {"2026-04-22", []string{"right", "esc"}, "2026-04-22"},
		"esc keeps text":       {"last spring", []string{"right", "esc"}, "last spring"},
		"esc keeps old date":   {"2019-01-01", []string{"right", "esc"}, "2019-01-01"},
	} {
		m := press(openCalendar(t, tc.reviewed), tc.keys...)
		if m.calendar != nil || m.scenario.Reviewed != tc.want {
			t.Errorf("%s: reviewed = %q, still open = %v; want %q", name, m.scenario.Reviewed, m.calendar != nil, tc.want)
		}
	}
}

func TestCalendar_BlocksOtherShortcuts(t *testing.T) {
	m := press(openCalendar(t, "2026-04-22"), "1", "q", "?", "tab", "ctrl+e")
	if m.tab != tabScenario || m.showHelp || m.calendar == nil {
		t.Errorf("tab %d, help %v, calendar open %v", m.tab, m.showHelp, m.calendar != nil)
	}
}

func TestCalendar_ShownOverTheForm(t *testing.T) {
	m := openCalendar(t, "2026-04-22")
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m.syncViewport()
	view := ansi.Strip(m.View())
	// 1 April 2026 is a Wednesday, so three days are blank before it.
	assertView(t, view, "April 2026", "Su Mo Tu We Th Fr Sa", "          1  2  3  4", "19 20 21 22 23 24 25",
		"2023-12-26 to 2027-12-26", "enter pick", "esc cancel", "◆ scenario", "◇ asset")
	closed := press(m, "esc")
	if lipgloss.Height(view) != lipgloss.Height(closed.View()) {
		t.Error("opening the calendar changed the screen height")
	}
	for i, l := range strings.Split(view, "\n") {
		if w := ansi.StringWidth(l); w > m.width {
			t.Errorf("line %d is %d wide; the screen is %d", i, w, m.width)
		}
	}
}

func TestPopup_KeepsWideCharactersInLine(t *testing.T) {
	m := Model{width: 20}
	for _, l := range strings.Split(ansi.Strip(m.popup(strings.Repeat("漢", 10), "[ box ]")), "\n") {
		if w := ansi.StringWidth(l); w != 20 {
			t.Errorf("%q is %d wide; want 20", l, w)
		}
	}
}
