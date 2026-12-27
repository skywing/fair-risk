package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
	refdata "fairtui/reference-data"
	"fairtui/store"
)

func ownItems(t *testing.T, m Model, list string) []refdata.Item {
	t.Helper()
	items, err := store.LoadList(m.listDir, list)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func popupText(m Model) string { return ansi.Strip(m.popup.view(m)) }

// addBadge adds a control of the user's own with every detail.
func addBadge(m Model) Model {
	return press(m, "Badge check", "enter", "Protect", "tab", "Show a badge", "down", "Policy 4.2", "enter")
}

func TestOwnTag_FormSavesDetails(t *testing.T) {
	m := press(openControls(t, "MFA"), "Badge check", "enter")
	assertView(t, popupText(m), "Controls · new", "category", "Badge check", "type", "description", "reference", "Protect, Detect, Respond, Recover", "enter save", "esc cancel")
	if m.scenario.Threat.Controls != "MFA" {
		t.Error("the tag was added before the form was saved")
	}
	m = addBadge(openControls(t, "MFA"))
	want := refdata.Item{Type: "Protect", Category: "Badge check", Description: "Show a badge", Reference: "Policy 4.2"}
	if got := ownItems(t, m, "control"); !slices.Equal(got, []refdata.Item{want}) {
		t.Errorf("saved %q", got)
	}
	if m.scenario.Threat.Controls != "MFA, Badge check" {
		t.Errorf("controls = %q", m.scenario.Threat.Controls)
	}
	assertView(t, popupText(m), "Controls · 2 tags", "▸ ✓ Protect", "Badge check", "Show a badge", "Policy 4.2", "ctrl+e edit", "ctrl+d delete")
	// It stays on the list, next to the others of its type, when nothing uses it.
	m = press(m, "enter", "esc", "enter")
	text := popupText(m)
	if i, j := strings.Index(text, "Badge check"), strings.Index(text, "EDR"); i < 0 || j < i {
		t.Errorf("not listed with its type:\n%s", text)
	}
}

func TestOwnTag_FormKeys(t *testing.T) {
	for name, tc := range map[string]struct {
		keys []string
		want refdata.Item // what is saved; nothing when it has no category
	}{
		"only the name":     {[]string{"enter"}, refdata.Item{Category: "Badge"}},
		"esc":               {[]string{"Protect", "esc"}, refdata.Item{}},
		"name can be fixed": {[]string{"up", "s", "enter"}, refdata.Item{Category: "Badges"}},
		"round and back":    {[]string{"tab", "tab", "tab", "tab", "X", "shift+tab", "shift+tab", "enter"}, refdata.Item{Category: "Badge", Type: "X"}},
		"letters are text":  {[]string{"q1?", "enter"}, refdata.Item{Category: "Badge", Type: "q1?"}},
		"no name":           {[]string{"up", "ctrl+u", "enter"}, refdata.Item{}},
		"a listed name":     {[]string{"up", "ctrl+u", "mfa", "enter"}, refdata.Item{}},
		"a comma in a name": {[]string{"up", ", b", "enter"}, refdata.Item{Category: "Badge / b"}},
	} {
		m := press(openControls(t, ""), append([]string{"Badge", "enter"}, tc.keys...)...)
		var want []refdata.Item
		if tc.want.Category != "" {
			want = []refdata.Item{tc.want}
		}
		if got := ownItems(t, m, "control"); !slices.Equal(got, want) || m.scenario.Threat.Controls != tc.want.Category {
			t.Errorf("%s: saved %q, controls %q; want %q", name, got, m.scenario.Threat.Controls, want)
		}
		if m.popup == nil {
			t.Errorf("%s: everything closed", name)
		}
	}
	m := press(openControls(t, ""), "Badge", "enter", "up", "ctrl+u", "mfa", "enter")
	assertView(t, popupText(m), "already on the list")
	m = press(m, "esc") // back to the list with the text still typed
	assertView(t, popupText(m), "Badge", "New")
}

func TestOwnTag_Edit(t *testing.T) {
	m := press(addBadge(openControls(t, "")), "ctrl+e")
	assertView(t, popupText(m), "Controls · edit", "Badge check", "Show a badge", "Policy 4.2")
	m = press(m, "ctrl+u", "Detect", "enter")
	if got := ownItems(t, m, "control"); len(got) != 1 || got[0].Type != "Detect" || got[0].Description != "Show a badge" {
		t.Errorf("after editing: %q", got)
	}
	if m.scenario.Threat.Controls != "Badge check" {
		t.Errorf("editing changed the tags to %q", m.scenario.Threat.Controls)
	}
	assertView(t, popupText(m), "▸ ✓ Detect")
	// A tag from before there was a form can be given details.
	m = press(openControls(t, "DLP (partial)"), "partial", "ctrl+e", "Protect", "enter")
	if got := ownItems(t, m, "control"); len(got) != 1 || got[0].Category != "DLP (partial)" || got[0].Type != "Protect" {
		t.Errorf("old tag: %q", got)
	}
	m = press(openControls(t, ""), "ctrl+e") // MFA
	assertView(t, popupText(m), "Only your own")
}

func TestOwnTag_Delete(t *testing.T) {
	m := press(addBadge(openControls(t, "")), "ctrl+d", "ctrl+d")
	assertView(t, popupText(m), "1 scenario uses it")
	if len(ownItems(t, m, "control")) != 1 {
		t.Error("a tag in use was deleted")
	}
	m = press(m, "enter", "ctrl+d") // untick it first
	assertView(t, popupText(m), "again to delete")
	if m = press(m, "up", "down", "ctrl+d"); len(ownItems(t, m, "control")) != 1 {
		t.Error("another key did not cancel the delete")
	}
	if m = press(m, "ctrl+d"); len(ownItems(t, m, "control")) != 0 || strings.Contains(popupText(m), "Badge check") {
		t.Error("it was not deleted")
	}
	m = press(m, "esc", "enter", "ctrl+d", "ctrl+d")
	assertView(t, popupText(m), "Only your own")

	m = addBadge(openControls(t, ""))
	m.activeID = "a"
	for _, id := range []string{"a", "b", "c"} {
		m.records = append(m.records, store.Record{ID: id, Scenario: data.Scenario{Threat: data.Threat{Controls: "badge check"}}})
	}
	m = press(m, "ctrl+d")
	assertView(t, popupText(m), "3 scenarios use it")
}

func TestOwnCommunity(t *testing.T) {
	m := press(openCommunity(t, ""), "/", "Fraud ring", "enter", "External", "tab", "Organized", "enter")
	if m.popup != nil || m.scenario.Threat.Community != "Fraud ring" {
		t.Fatalf("community = %q, open = %v", m.scenario.Threat.Community, m.popup != nil)
	}
	m = press(m, "enter")
	assertView(t, popupText(m), "▸ External", "Fraud ring", "Organized", "ctrl+e edit")
	m = press(m, "ctrl+e", "tab", "tab", "ref", "enter")
	want := refdata.Item{Type: "External", Category: "Fraud ring", Description: "Organized", Reference: "ref"}
	if got := ownItems(t, m, "threat-community"); !slices.Equal(got, []refdata.Item{want}) || m.popup == nil {
		t.Errorf("saved %q", got)
	}
	m = press(m, "up", "enter", "enter", "/", "fraud", "down", "up", "ctrl+d", "ctrl+d")
	if got := ownItems(t, m, "threat-community"); len(got) != 0 || m.popup == nil {
		t.Errorf("not deleted: %q", got)
	}
}

// Each field has its own list.
func TestOwnTag_ListsAreSeparate(t *testing.T) {
	m := press(openMotive(t, ""), "Boredom", "enter", "enter")
	m.sel -= 2 // regulated
	m = press(m, "esc", "enter", "Client contract", "enter", "enter")
	for list, want := range map[string]string{"motive": "Boredom", "regulation": "Client contract"} {
		if got := ownItems(t, m, list); len(got) != 1 || got[0].Category != want {
			t.Errorf("%s: %q", list, got)
		}
	}
}

func TestOwnTag_DamagedFileIsReportedAndKept(t *testing.T) {
	m := press(openControls(t, "MFA"), "esc")
	path := filepath.Join(m.listDir, "control.yaml")
	if err := os.WriteFile(path, []byte("items: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	m = press(m, "enter")
	assertView(t, popupText(m), "control.yaml")
	m = press(m, "Badge", "enter", "enter")
	assertView(t, popupText(m), "Controls · new", "control.yaml")
	if b, _ := os.ReadFile(path); string(b) != "items: [" || m.scenario.Threat.Controls != "MFA" {
		t.Errorf("file %q, controls %q", b, m.scenario.Threat.Controls)
	}
}

func TestOwnForm_FitsTheWindow(t *testing.T) {
	small := openControls(t, "")
	small.width = 80
	assertView(t, popupText(addBadge(small)), "ctrl+e edit", "ctrl+d delete", "esc close")
	for _, width := range []int{80, 160} {
		m := openControls(t, "")
		m.width = width
		m = press(m, "Badge", "enter", strings.Repeat("long ", 30), "tab", strings.Repeat("words ", 60))
		if w := lipgloss.Width(popupText(m)); w > width {
			t.Errorf("width %d: the form is %d wide", width, w)
		}
	}
}
