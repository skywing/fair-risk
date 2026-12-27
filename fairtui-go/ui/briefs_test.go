package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/content"
	"fairtui/data"
	"fairtui/store"
)

// briefModel is on the Communication tab after a run, with its own folder and
// clipboard.
func briefModel(t *testing.T, w, h int) (Model, *string) {
	t.Helper()
	copied := new(string)
	old := writeClipboard
	writeClipboard = func(s string) error { *copied = s; return nil }
	t.Cleanup(func() { writeClipboard = old })
	m := ran(inputsModel())
	m.homeDir = t.TempDir()
	m.scenario, m.activeID, m.tab = data.DefaultScenario(), "a", tabComms
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(Model), copied
}

// send presses one key and delivers what its command returns.
func send(t *testing.T, m Model, k string) Model {
	t.Helper()
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	next, cmd := m.handleKey(msg)
	if cmd != nil {
		next, _ = next.(Model).Update(cmd())
	}
	return next.(Model)
}

func TestBriefs_PickARole(t *testing.T) {
	m, _ := briefModel(t, 160, 60)
	view := ansi.Strip(m.viewComms())
	for _, r := range content.Roles() {
		assertView(t, view, r.Short)
	}
	assertView(t, view, "▸ CEO", "decision needed", "the risk", "key numbers", "options", "confidence")
	for range 9 {
		m = press(m, "down")
	}
	assertView(t, ansi.Strip(m.viewComms()), "▸ Control Owner", "Show that the controls work")
	m = press(m, "up", "k", "8", "7")
	assertView(t, ansi.Strip(m.viewComms()), "▸ Manager")
	for range 9 {
		m = press(m, "up")
	}
	assertView(t, ansi.Strip(m.viewComms()), "▸ CEO")
}

func TestBriefs_AllRoles(t *testing.T) {
	m, _ := briefModel(t, 160, 60)
	m = press(m, "a")
	view := ansi.Strip(m.viewComms())
	assertView(t, view, "foundation risk statement")
	for _, r := range content.Roles() {
		assertView(t, view, r.Name, r.Focus)
	}
	if m = press(m, "down"); m.vp.YOffset != 1 {
		t.Error("down does not scroll the page of all roles")
	}
	if m = press(m, "a"); strings.Contains(ansi.Strip(m.viewComms()), "foundation") || m.vp.YOffset != 0 {
		t.Error("a does not go back to one role")
	}
}

func TestBriefs_Layout(t *testing.T) {
	for _, w := range []int{80, 100, 160, 200} {
		m, _ := briefModel(t, w, 30)
		m.scenario.Name = strings.Repeat("a long name ", 10)
		for range content.Roles() {
			assertLevel(t, m.viewComms())
			for _, l := range strings.Split(m.viewComms(), "\n") {
				if lipgloss.Width(l) > w {
					t.Fatalf("width %d: a line is %d wide: %s", w, lipgloss.Width(l), ansi.Strip(l))
				}
			}
			m = press(m, "down")
		}
	}
}

func TestBriefs_Copy(t *testing.T) {
	m, copied := briefModel(t, 160, 60)
	m = send(t, press(m, "down"), "c")
	assertView(t, *copied, "# Insider data exfiltration", "Risk brief for CFO")
	assertView(t, ansi.Strip(m.footerView()), "copied the CFO brief")
	if strings.Contains(*copied, "Risk brief for CEO") || strings.Contains(*copied, "\x1b") {
		t.Error("copied more than the brief shown")
	}
	m = send(t, press(m, "a"), "c")
	if n := strings.Count(*copied, "Risk brief for "); n != 8 {
		t.Errorf("copied %d briefs, want 8", n)
	}
	assertView(t, ansi.Strip(m.footerView()), "copied all 8 briefs")

	writeClipboard = func(string) error { return errors.New("no clipboard here") }
	assertView(t, ansi.Strip(send(t, m, "c").footerView()), "not copied", "no clipboard here")
}

func TestBriefs_Save(t *testing.T) {
	m, _ := briefModel(t, 160, 60)
	m = press(m, "s")
	assertView(t, ansi.Strip(m.footerView()), "saved", "a-ceo-")
	m = press(m, "s", "a", "s")
	files, _ := filepath.Glob(filepath.Join(m.homeDir, "briefings", "*.md"))
	if len(files) != 3 {
		t.Fatalf("files = %v", files)
	}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		want := 1
		if strings.Contains(f, "all-roles") {
			want = 8
		}
		if n := strings.Count(string(b), "Risk brief for "); n != want {
			t.Errorf("%s holds %d briefs, want %d", f, n, want)
		}
	}
}

func TestBriefs_NoRun(t *testing.T) {
	m, copied := briefModel(t, 160, 60)
	m.run = nil
	assertView(t, ansi.Strip(m.viewComms()), "ctrl+R")
	m = press(send(t, m, "c"), "s")
	if files, _ := os.ReadDir(m.homeDir); *copied != "" || len(files) != 0 {
		t.Error("a brief without figures was copied or saved")
	}
	assertView(t, ansi.Strip(m.footerView()), "simulation")
}

func TestBriefs_Outdated(t *testing.T) {
	m, copied := briefModel(t, 160, 60)
	m.inputs.TEF.Mode = 0.3
	assertView(t, ansi.Strip(m.viewComms()), "out of date")
	send(t, m, "c")
	assertView(t, *copied, content.OutdatedNotice)
}

func TestDecisionForm(t *testing.T) {
	m, _ := briefModel(t, 160, 60)
	m = press(m, "e")
	assertView(t, popupText(m), "decision needed", "owner", "due date", "limit, this scenario", "limit, every scenario")
	m = press(m, "Fund hardware keys", "tab", "Kim", "down", "2027-01-31", "tab", "tab", "$500k", "enter")
	want := data.Decision{Needed: "Fund hardware keys", Owner: "Kim", Due: "2027-01-31"}
	if m.popup != nil || m.scenario.Decision != want {
		t.Fatalf("decision = %+v, open = %v", m.scenario.Decision, m.popup != nil)
	}
	if s, err := store.LoadSettings(m.homeDir); err != nil || s.RiskLimit != 500_000 {
		t.Errorf("settings = %+v, %v", s, err)
	}
	assertView(t, ansi.Strip(m.viewComms()), "Fund hardware keys", "Kim", "2027-01-31", "within our limit of $500.0k")

	m = press(m, "e", "up", "up", "100k", "enter") // round to this scenario's limit
	assertView(t, ansi.Strip(m.viewComms()), "above our limit of $100.0k a year for this scenario")
	m = press(m, "e", "tab", "tab", "tab", "ctrl+u", "tab", "ctrl+u", "enter") // clear both
	_, _, text := m.briefDocument()                                            // the tab wraps this sentence
	assertView(t, text, "No risk limit is set")
}

func TestDecisionForm_RefusesBadValues(t *testing.T) {
	for name, keys := range map[string][]string{
		"date":     {"tab", "tab", "31/01/2027"},
		"no date":  {"tab", "tab", "2027-02-30"},
		"limit":    {"up", "lots"},
		"negative": {"up", "-5"},
		"percent":  {"up", "50%"},
	} {
		m, _ := briefModel(t, 160, 60)
		m = press(press(m, append([]string{"e", "text", "down", "up"}, keys...)...), "enter")
		if m.popup == nil || m.scenario.Decision != (data.Decision{}) {
			t.Errorf("%s: saved %+v", name, m.scenario.Decision)
			continue
		}
		assertView(t, popupText(m), "Not saved")
		if m = press(m, "esc"); m.popup != nil || m.scenario.Decision != (data.Decision{}) {
			t.Errorf("%s: esc did not cancel", name)
		}
	}
}

func TestDecisionForm_DamagedSettingsAreKept(t *testing.T) {
	m, _ := briefModel(t, 160, 60)
	path := filepath.Join(m.homeDir, "settings.yaml")
	if err := os.WriteFile(path, []byte("risk_limit: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	m.loadSettings()
	assertView(t, ansi.Strip(m.viewComms()), "settings.yaml")
	if got := press(m, "e", "decide", "enter"); got.popup != nil || got.scenario.Decision.Needed != "decide" {
		t.Error("a damaged settings file blocks the decision")
	}
	m = press(m, "e", "up", "5", "enter")
	assertView(t, popupText(m), "Not saved", "settings.yaml")
	if b, _ := os.ReadFile(path); string(b) != "risk_limit: [" {
		t.Errorf("the file was changed to %q", b)
	}
}
