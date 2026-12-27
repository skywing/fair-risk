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

func openMotive(t *testing.T, motive string, others ...string) Model {
	t.Helper()
	m := scenarioModel("")
	m.listDir = t.TempDir()
	m.sel = slices.IndexFunc(m.scenarioFields(), func(f scenField) bool { return f.key == "threat.motive" })
	m.scenario.Threat.Motive = motive
	for _, o := range others {
		m.records = append(m.records, store.Record{Scenario: data.Scenario{Threat: data.Threat{Motive: o}}})
	}
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m = press(m, "enter")
	if m.popup == nil {
		t.Fatal("enter on the motive did not open the list")
	}
	return m
}

func TestMotive_Tags(t *testing.T) {
	const old = "Financial gain · resentment"
	for name, tc := range map[string]struct {
		from string
		keys []string
		want string
	}{
		"first tag":                  {"", []string{"enter"}, "Financial gain"},
		"adds to old text":           {old, []string{"fun", "enter"}, old + " · Fun, curiosity or pride"},
		"removes an old value":       {old, []string{"resentment", "enter"}, "Financial gain"},
		"unticks a listed value":     {old, []string{"financial", "enter"}, "resentment"},
		"own value":                  {"", []string{"Boredom", "enter", "enter"}, "Boredom"},
		"separator cannot be typed":  {"", []string{"a · b", "enter", "enter"}, "a / b"},
		"backspace removes the last": {old, []string{"backspace"}, "Financial gain"},
		"removing the only one":      {"Boredom", []string{"backspace"}, ""},
		"looking changes nothing":    {" one·  two ·", []string{"down", "esc"}, " one·  two ·"},
		"uneven old text":            {" one·  two ·", []string{"fun", "enter"}, "one · two · Fun, curiosity or pride"},
	} {
		m := press(openMotive(t, tc.from), tc.keys...)
		if got := m.scenario.Threat.Motive; got != tc.want {
			t.Errorf("%s: motive = %q; want %q", name, got, tc.want)
		}
	}
}

// The two tag fields must not write to or suggest from each other.
func TestMotive_IsSeparateFromRegulated(t *testing.T) {
	m := openMotive(t, "", "Boredom")
	tags := slices.Clone(m.scenario.Asset.Regulated)
	m = press(m, "boredom", "enter", "esc")
	if m.scenario.Threat.Motive != "Boredom" || !slices.Equal(m.scenario.Asset.Regulated, tags) {
		t.Errorf("motive = %q, regulated = %q", m.scenario.Threat.Motive, m.scenario.Asset.Regulated)
	}
	m.sel -= 2 // regulated
	m = press(m, "enter", "boredom")
	assertView(t, ansi.Strip(m.popup.view(m)), "Regulated", "New")
}

func TestMotive_View(t *testing.T) {
	m := openMotive(t, "Financial gain · resentment")
	assertView(t, ansi.Strip(m.popup.view(m)), "Motive · 2 tags", "▸ ✓ Gain", "✓ Your own", "resentment", "esc close")
	m = press(m, "esc")
	assertView(t, ansi.Strip(m.viewScenario()), "[Financial gain] [resentment]", "+ add")
	m.sel, m.scenario.Threat.Motive = 0, ""
	assertView(t, ansi.Strip(m.viewScenario()), "(none)")
}

// Tags that need more than one line stay whole and lined up, and the box keeps
// its width.
func TestTags_WrapWhole(t *testing.T) {
	tags := []string{"Financial gain", "Grudge or revenge", "Fun, curiosity or pride", "Fear or coercion", strings.Repeat("long ", 30)}
	for _, width := range []int{80, 100, 160} {
		m := openMotive(t, strings.Join(tags, " · "))
		m = press(m, "esc")
		m.width = width
		view := ansi.Strip(m.viewScenario())
		assertView(t, view, "[Financial gain]", "[Grudge or revenge]", "[Fear or coercion]", "…]", "+ add")
		if width > 80 { // too long for the narrowest window, where it is cut
			assertView(t, view, "[Fun, curiosity or pride]")
		}
		var col int
		for _, l := range strings.Split(view, "\n") {
			if n := ansi.StringWidth(strings.TrimRight(l, " ")); n > width {
				t.Errorf("width %d: a line is %d wide: %s", width, n, l)
			}
			for _, s := range []string{"[Financial gain]", "[Fear or coercion]"} {
				if i := strings.Index(l, s); i >= 0 && s == "[Financial gain]" {
					col = ansi.StringWidth(l[:i])
				} else if i >= 0 && ansi.StringWidth(l[:i]) < col {
					t.Errorf("width %d: %s starts left of the first tag", width, s)
				}
			}
		}
		m.scenario.Threat.Motive = ""
		if a, b := lipgloss.Width(view), lipgloss.Width(ansi.Strip(m.viewScenario())); a != b {
			t.Errorf("width %d: the tab is %d wide with tags and %d without", width, a, b)
		}
	}
}
