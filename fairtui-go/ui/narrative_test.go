package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// openNarrative starts editing the narrative in a window of the given size.
func openNarrative(t *testing.T, text string, w, h int) Model {
	t.Helper()
	m := scenarioModel(text)
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	m = next.(Model)
	m.tab, m.scenario.Narrative = tabScenario, text
	for i, f := range m.scenarioFields() {
		if f.kind == scNarr {
			m.sel = i
		}
	}
	return press(m, "enter")
}

// csi delivers a key sequence that Bubble Tea has no name for.
type csi []byte

func TestNarrative_Keys(t *testing.T) {
	for name, tc := range map[string]struct {
		keys []string
		want string
	}{
		"new line":                 {[]string{"alt+enter", "two", "enter"}, "one\ntwo"},
		"ctrl+j":                   {[]string{"ctrl+j", "two", "enter"}, "one\ntwo"},
		"blank line":               {[]string{"alt+enter", "alt+enter", "two", "enter"}, "one\n\ntwo"},
		"edit the line above":      {[]string{"alt+enter", "two", "up", "!", "enter"}, "one!\ntwo"},
		"join lines":               {[]string{"alt+enter", "backspace", "enter"}, "one"},
		"line breaks at the end":   {[]string{"alt+enter", "alt+enter", "enter"}, "one"},
		"shortcuts are text":       {[]string{"alt+enter", "q?1", "enter"}, "one\nq?1"},
		"esc":                      {[]string{"alt+enter", "two", "esc"}, "one"},
		"pasted lines, any length": {[]string{"\n" + strings.Repeat("x\n", 150) + "end", "enter"}, "one\n" + strings.Repeat("x\n", 150) + "end"},
	} {
		m := press(openNarrative(t, "one", 160, 60), tc.keys...)
		if m.scenario.Narrative != tc.want || m.editing {
			t.Errorf("%s: narrative = %q, editing = %v", name, m.scenario.Narrative, m.editing)
		}
	}
}

func TestNarrative_ShiftEnter(t *testing.T) {
	for _, seq := range []string{"\x1b[27;2;13~", "\x1b[13;2u"} {
		m := openNarrative(t, "one", 160, 60)
		next, _ := m.Update(csi(seq))
		if m = press(next.(Model), "two", "enter"); m.scenario.Narrative != "one\ntwo" {
			t.Errorf("%q: narrative = %q", seq, m.scenario.Narrative)
		}
		// It must not act as enter anywhere else.
		next, _ = m.Update(csi(seq))
		if next.(Model).editing {
			t.Errorf("%q opened the editor", seq)
		}
	}
}

// boxHeights are the heights of the two columns, without the hint line.
func boxHeights(m Model) (left, right int) {
	lines := strings.Split(ansi.Strip(m.viewScenario()), "\n")
	for i, l := range lines {
		r := []rune(l)
		if r[0] == '╰' {
			left = i + 1
		}
		if strings.HasSuffix(strings.TrimRight(l, " "), "╯") && len(r) > m.width/2 {
			right = i + 1
		}
	}
	return left, right
}

func TestNarrative_BoxIsAsTallAsTheRightColumn(t *testing.T) {
	for _, w := range []int{80, 120, 160} {
		for _, text := range []string{"", "one\ntwo"} {
			m := openNarrative(t, text, w, 60)
			if l, r := boxHeights(m); l != r {
				t.Errorf("width %d, editing: left %d, right %d", w, l, r)
			}
			m = press(m, "esc")
			if l, r := boxHeights(m); l != r {
				t.Errorf("width %d: left %d, right %d", w, l, r)
			}
		}
	}
	// A longer narrative is shown whole.
	m := press(openNarrative(t, strings.Repeat("line\n", 60)+"the end", 120, 60), "esc")
	assertView(t, ansi.Strip(m.viewScenario()), "the end")
}

func TestNarrative_CursorStaysInView(t *testing.T) {
	m := openNarrative(t, strings.Repeat("word ", 200)+"LAST", 80, 24)
	assertView(t, ansi.Strip(m.vp.View()), "LAST", "shift+enter new line")
	m = press(m, "alt+enter", "alt+enter", "NEXT")
	assertView(t, ansi.Strip(m.vp.View()), "NEXT")
	for _, l := range strings.Split(m.View(), "\n") {
		if lipgloss.Width(l) > 80 {
			t.Fatalf("a line is %d wide", lipgloss.Width(l))
		}
	}
	if m = press(m, "esc"); m.vp.YOffset != 0 {
		t.Errorf("scrolled to %d after editing", m.vp.YOffset)
	}
}
