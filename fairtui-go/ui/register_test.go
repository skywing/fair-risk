package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/data"
	"fairtui/store"
)

func TestRegister_NamesUnreadableFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".fairtui", "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "test-1.json"), []byte(`{"name":"cut o`), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New()
	m.width = 160
	assertView(t, m.viewRegister(), "could not read", "test-1.json", "Insider data exfiltration")
}

func TestHeatmap_FollowsSavedScenarios(t *testing.T) {
	saved := func(id, name string) store.Record {
		return store.Record{ID: id, Name: name, Inputs: data.DefaultInputs()}
	}
	update := func(m Model, msg tea.Msg) Model {
		next, _ := m.Update(msg)
		return next.(Model)
	}
	m := Model{width: 160, records: []store.Record{saved("a", "Alpha")}}
	assertView(t, m.viewHeatmap(), "Alpha", "$342.9k")

	b := saved("b", "Beta")
	m = update(m, savedMsg{rec: b})
	assertView(t, m.viewHeatmap(), "Alpha", "Beta")

	b.Inputs.TEF = data.Factor{} // no events, so no loss
	m = update(m, savedMsg{rec: b})
	assertView(t, m.viewHeatmap(), "$0")

	m = update(m, deletedMsg{id: "b"})
	if strings.Contains(m.viewHeatmap(), "Beta") {
		t.Error("a deleted scenario is still on the heatmap")
	}
	m = update(m, deletedMsg{id: "a"})
	assertView(t, m.viewHeatmap(), "No scenarios yet")
}
