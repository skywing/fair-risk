package store

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	refdata "fairtui/reference-data"
)

func item(typ, name, desc, ref string) refdata.Item {
	return refdata.Item{Type: typ, Category: name, Description: desc, Reference: ref}
}

func TestList_SaveLoadDelete(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "reference-data") // made by the first save
	if got, err := LoadList(dir, "control"); err != nil || len(got) != 0 {
		t.Fatalf("no file: %v, %v", got, err)
	}
	badge := item("Protect", "Badge check", "Staff: show a \"badge\" # at the door", "Policy 4.2")
	for _, it := range []refdata.Item{item("", "Guard dog", "", ""), item("Protect", "badge CHECK", "old", ""), badge} {
		if err := SaveItem(dir, "control", it); err != nil {
			t.Fatal(err)
		}
	}
	want := []refdata.Item{item("", "Guard dog", "", ""), badge} // the same name in another case is replaced
	if got, err := LoadList(dir, "control"); err != nil || !slices.Equal(got, want) {
		t.Errorf("list = %q, %v; want %q", got, err, want)
	}
	if got, _ := LoadList(dir, "motive"); len(got) != 0 {
		t.Errorf("another list has %q", got)
	}
	for range 2 { // deleting twice is fine
		if err := DeleteItem(dir, "control", "guard dog"); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := LoadList(dir, "control"); !slices.Equal(got, want[1:]) {
		t.Errorf("after deleting: %q", got)
	}
	for path, mode := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "control.yaml"): 0o600} {
		if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != mode {
			t.Errorf("%s: %v, %v; want %v", path, fi.Mode().Perm(), err, mode)
		}
	}
}

func TestList_CleansText(t *testing.T) {
	dir := t.TempDir()
	if err := SaveItem(dir, "control", item(" a\tb ", "x\x1b[31m", "one\ntwo", "\u202eref")); err != nil {
		t.Fatal(err)
	}
	got, err := LoadList(dir, "control")
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
	if it := got[0]; it.Type != "a b" || strings.ContainsAny(it.Category+it.Reference, "\x1b\u202e") || it.Description != "one two" {
		t.Errorf("item = %q", it)
	}
	if err := SaveItem(dir, "control", item("a", " \n", "", "")); err == nil {
		t.Error("an item without a name was saved")
	}
}

// A file the app cannot use must be reported and never overwritten.
func TestList_KeepsAFileItCannotRead(t *testing.T) {
	for name, text := range map[string]string{
		"not yaml":      "items: [",
		"unknown field": "items:\n  - {category: A, notes: mine}\n",
		"no name":       "items:\n  - {type: A}\n",
		"same name":     "items:\n  - {category: A}\n  - {category: a}\n",
		"two documents": "items:\n  - {category: A}\n---\nitems:\n  - {category: B}\n",
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "control.yaml")
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		_, loadErr := LoadList(dir, "control")
		if saveErr := SaveItem(dir, "control", item("", "B", "", "")); loadErr == nil || saveErr == nil {
			t.Errorf("%s: load: %v, save: %v; want errors", name, loadErr, saveErr)
		}
		if err := DeleteItem(dir, "control", "A"); err == nil {
			t.Errorf("%s: delete worked", name)
		}
		if b, _ := os.ReadFile(path); string(b) != text {
			t.Errorf("%s: the file was changed to %q", name, b)
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "control.yaml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveItem(dir, "control", item("", "B", "", "")); err != nil {
		t.Errorf("an empty file: %v", err)
	}
}
