package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fairtui/data"
)

// rawRecord is a valid scenario file with some fields replaced.
func rawRecord(t *testing.T, change func(m map[string]any)) string {
	t.Helper()
	b, err := json.Marshal(NewRecord("Valid", nil))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(m)
	}
	if b, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func setID(id string) func(map[string]any) {
	return func(m map[string]any) { m["id"] = id }
}

func TestList_FileNameIsTheID(t *testing.T) {
	useTempHome(t)
	for file, id := range map[string]string{"original.json": "original", "copy.json": "original", "evil.json": "../../important", "none.json": ""} {
		writeRaw(t, file, rawRecord(t, setID(id)))
	}
	recs, unreadable, err := List()
	if err != nil || len(unreadable) > 0 || len(recs) != 4 {
		t.Fatalf("got %d records, unreadable %q, err %v", len(recs), unreadable, err)
	}
	seen := map[string]bool{}
	for _, r := range recs {
		seen[r.ID] = true
		if one, err := Load(r.ID); err != nil || one.ID != r.ID {
			t.Errorf("Load(%q) = ID %q, %v", r.ID, one.ID, err)
		}
	}
	for _, id := range []string{"original", "copy", "evil", "none"} {
		if !seen[id] {
			t.Errorf("no record with ID %q", id)
		}
	}
}

func TestStore_RefusesIDsThatLeaveTheFolder(t *testing.T) {
	home := useTempHome(t)
	outside := filepath.Join(home, "important.json")
	if err := os.WriteFile(outside, []byte("precious"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"../../important", "", ".", "..", "a/b", outside} {
		r := NewRecord("X", nil)
		r.ID = id
		if _, err := Save(r); err == nil {
			t.Errorf("Save accepted ID %q", id)
		}
		if _, err := Load(id); err == nil {
			t.Errorf("Load accepted ID %q", id)
		}
		if err := Delete(id); err == nil {
			t.Errorf("Delete accepted ID %q", id)
		}
	}
	if b, _ := os.ReadFile(outside); string(b) != "precious" {
		t.Error("a file outside the scenario folder was changed")
	}
}

func TestList_RejectsValuesTheSimulationCannotRun(t *testing.T) {
	inputs := func(m map[string]any) map[string]any { return m["inputs"].(map[string]any) }
	factor := func(name string, mn, mode, mx float64) func(map[string]any) {
		return func(m map[string]any) {
			inputs(m)[name] = map[string]any{"min": mn, "mode": mode, "max": mx}
		}
	}
	for name, change := range map[string]func(map[string]any){
		"lambda":       func(m map[string]any) { inputs(m)["lambda"] = -1e18 },
		"no lambda":    func(m map[string]any) { delete(inputs(m), "lambda") },
		"pse":          func(m map[string]any) { inputs(m)["pse"] = 2 },
		"huge range":   factor("tef", -1e308, 1, 1e308),
		"huge loss":    factor("primary", 1, 1e300, 1e300),
		"negative":     factor("secondary", -5, 1, 2),
		"out of order": factor("primary", 5, 1, 2),
		"future": func(m map[string]any) {
			m["future"] = map[string]any{"inputs": map[string]any{"lambda": -1}}
		},
		"future cost": func(m map[string]any) {
			m["future"] = map[string]any{"inputs": m["inputs"], "annual_cost": 1e300}
		},
		"newer version": func(m map[string]any) { m["schema_version"] = schemaVersion + 1 },
	} {
		t.Run(name, func(t *testing.T) {
			useTempHome(t)
			path := writeRaw(t, "bad.json", rawRecord(t, change))
			before, _ := os.ReadFile(path)
			recs, unreadable, err := List()
			if err != nil || len(recs) != 0 || len(unreadable) != 1 || !strings.HasPrefix(unreadable[0], "bad.json (") {
				t.Errorf("records %d, unreadable %q, err %v", len(recs), unreadable, err)
			}
			if after, _ := os.ReadFile(path); string(after) != string(before) {
				t.Error("the file was changed")
			}
		})
	}
}

// Earlier versions let a vulnerability above 1 be typed and saved.
func TestLoad_LimitsVulnerabilityToOne(t *testing.T) {
	useTempHome(t)
	writeRaw(t, "old.json", rawRecord(t, func(m map[string]any) {
		m["inputs"].(map[string]any)["vuln"].(map[string]any)["max"] = 55
		m["future"] = map[string]any{"inputs": m["inputs"]}
	}))
	r, err := Load("old")
	if err != nil || r.Inputs.Vuln.Max != 1 || r.Future.Inputs.Vuln.Max != 1 {
		t.Errorf("vuln = %v, err = %v", r.Inputs.Vuln, err)
	}
}

func TestLoad_RemovesControlCharacters(t *testing.T) {
	useTempHome(t)
	const evil = "a\x1b]52;c;ZXZpbA==\x07b\u009bc\u202ed\x7f\ne"
	const want = "a]52;c;ZXZpbA==bcd e"
	writeRaw(t, "evil.json", rawRecord(t, func(m map[string]any) {
		m["name"] = evil
		sc := m["scenario"].(map[string]any)
		sc["id"], sc["owner"], sc["narrative"] = evil, evil, evil
		sc["asset"] = map[string]any{"name": evil, "regulated": []string{evil}}
		sc["readiness"] = []any{map[string]any{"label": evil}}
		m["future"] = map[string]any{"control": evil, "inputs": m["inputs"]}
	}))
	r, err := Load("evil")
	if err != nil {
		t.Fatal(err)
	}
	for field, got := range map[string]string{
		"name": r.Name, "id": r.Scenario.ID, "owner": r.Scenario.Owner, "asset": r.Scenario.Asset.Name,
		"tag": r.Scenario.Asset.Regulated[0], "readiness": r.Scenario.Readiness[0].Label, "control": r.Future.Control,
	} {
		if got != want {
			t.Errorf("%s = %q; want %q", field, got, want)
		}
	}
	if got := r.Scenario.Narrative; got != strings.Replace(want, " e", "\ne", 1) {
		t.Errorf("narrative = %q; its line breaks should stay", got)
	}
}

func TestList_CleansUnreadableFileNames(t *testing.T) {
	useTempHome(t)
	writeRaw(t, "x\x1b]0;owned\x07.json", "{")
	if _, unreadable, _ := List(); len(unreadable) != 1 || strings.ContainsAny(unreadable[0], "\x1b\x07") {
		t.Errorf("unreadable = %q", unreadable)
	}
}

func TestStore_LimitsFileSize(t *testing.T) {
	useTempHome(t)
	big := NewRecord("Big", nil)
	big.Scenario.Narrative = strings.Repeat("x", maxFileSize)
	if _, err := Save(big); err == nil {
		t.Error("Save wrote a file that could not be opened again")
	}
	writeRaw(t, "huge.json", rawRecord(t, func(m map[string]any) { m["name"] = strings.Repeat("x", maxFileSize) }))
	if recs, unreadable, _ := List(); len(recs) != 0 || len(unreadable) != 1 {
		t.Errorf("records %d, unreadable %q", len(recs), unreadable)
	}
}

func TestStore_FilesArePrivate(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, ".fairtui", "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil { // as earlier versions created it
		t.Fatal(err)
	}
	r, err := Save(NewRecord("Private", nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{dir, filepath.Join(dir, r.ID+".json")} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s: mode %v, err %v; others can read it", filepath.Base(p), fi.Mode().Perm(), err)
		}
	}
}

func TestSave_ModifiedAtMeansEdited(t *testing.T) {
	useTempHome(t)
	first, err := Save(NewRecord("Edited", nil))
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	first.Results = &Summary{N: 1000, Mean: 5}
	run, err := Save(first)
	if err != nil || !run.ModifiedAt.Equal(first.ModifiedAt) {
		t.Errorf("a new run moved ModifiedAt from %v to %v (%v)", first.ModifiedAt, run.ModifiedAt, err)
	}
	if got, _ := Load(first.ID); got.Results == nil || got.Results.Mean != 5 {
		t.Error("the new results were not saved")
	}
	run.Future = &data.FutureState{Inputs: run.Inputs}
	if edited, err := Save(run); err != nil || !edited.ModifiedAt.After(run.ModifiedAt) {
		t.Errorf("an edit did not advance ModifiedAt (%v)", err)
	}
}
