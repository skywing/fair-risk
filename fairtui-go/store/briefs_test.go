package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".fairtui")
	if s, err := LoadSettings(dir); err != nil || s.RiskLimit != 0 {
		t.Fatalf("no file: %+v, %v", s, err)
	}
	if err := SaveSettings(dir, Settings{RiskLimit: 500_000}); err != nil {
		t.Fatal(err)
	}
	if s, err := LoadSettings(dir); err != nil || s.RiskLimit != 500_000 {
		t.Errorf("loaded %+v, %v", s, err)
	}
	if err := SaveSettings(dir, Settings{RiskLimit: -1}); err == nil {
		t.Error("a negative limit was saved")
	}
	path := filepath.Join(dir, "settings.yaml")
	for _, text := range []string{"risk_limit: [", "risk_limit: -5\n", "risk_limit: .nan\n", "other: 1\n"} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSettings(dir); err == nil {
			t.Errorf("%q was accepted", text)
		}
		if err := SaveSettings(dir, Settings{RiskLimit: 1}); err == nil {
			t.Errorf("%q was overwritten", text)
		}
	}
}

func TestSaveBrief_NeverOverwrites(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "briefings")
	var paths []string
	for _, text := range []string{"one", "two", "three"} {
		p, err := SaveBrief(dir, "a-ceo-2026-12-26", text)
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, filepath.Base(p))
		if b, _ := os.ReadFile(p); string(b) != text {
			t.Errorf("%s holds %q", p, b)
		}
		if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
			t.Errorf("mode %v", fi.Mode())
		}
	}
	if paths[0] != "a-ceo-2026-12-26.md" || paths[1] != "a-ceo-2026-12-26-2.md" || paths[2] != "a-ceo-2026-12-26-3.md" {
		t.Errorf("names = %v", paths)
	}
	for _, name := range []string{"", "../x", "a/b", ".hidden"} {
		if p, err := SaveBrief(dir, name, "x"); err == nil {
			t.Errorf("%q was saved as %s", name, p)
		}
	}
}
