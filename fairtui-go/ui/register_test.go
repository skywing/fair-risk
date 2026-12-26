package ui

import (
	"os"
	"path/filepath"
	"testing"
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
