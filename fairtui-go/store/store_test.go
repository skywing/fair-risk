package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fairtui/data"
	"fairtui/engine"
)

// useTempHome redirects the store to a temp directory for the duration of the
// test by overriding $HOME. Restored automatically via t.Cleanup.
func useTempHome(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	return tmp
}

// ── slug ─────────────────────────────────────────────────────────────────────

func TestSlug(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", "scenario"},
		{"Hello World", "hello-world"},
		{"  Insider PII  ", "insider-pii"},
		{"Ransomware (file svc)", "ransomware-file-svc"},
		{"A / B / C", "a-b-c"},
		{"123", "123"},
	}
	for _, tc := range tests {
		if got := slug(tc.input); got != tc.want {
			t.Errorf("slug(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func TestUniqueSlug_NoConflict(t *testing.T) {
	id := uniqueSlug("My Scenario", nil)
	if id != "my-scenario" {
		t.Errorf("got %q; want %q", id, "my-scenario")
	}
}

func TestUniqueSlug_Dedup(t *testing.T) {
	existing := []Record{
		{ID: "my-scenario"},
		{ID: "my-scenario-2"},
	}
	id := uniqueSlug("My Scenario", existing)
	if id != "my-scenario-3" {
		t.Errorf("got %q; want my-scenario-3", id)
	}
}

// ── SummarizeStats ────────────────────────────────────────────────────────────

func TestSummarizeStats(t *testing.T) {
	s := engine.Stats{
		N: 1000, Mean: 500_000, Median: 450_000,
		P90: 900_000, P95: 1_100_000, P99: 2_000_000, Stddev: 200_000,
	}
	sum := SummarizeStats(s)
	if sum == nil {
		t.Fatal("SummarizeStats returned nil")
	}
	if sum.N != 1000 {
		t.Errorf("N = %d; want 1000", sum.N)
	}
	if sum.Mean != 500_000 {
		t.Errorf("Mean = %v; want 500000", sum.Mean)
	}
	if sum.P95 != 1_100_000 {
		t.Errorf("P95 = %v; want 1100000", sum.P95)
	}
}

// ── NewRecord / SeedFromDefault ───────────────────────────────────────────────

func TestNewRecord(t *testing.T) {
	r := NewRecord("Phishing Test", nil)
	if r.Name != "Phishing Test" {
		t.Errorf("Name = %q; want %q", r.Name, "Phishing Test")
	}
	if r.ID != "phishing-test" {
		t.Errorf("ID = %q; want phishing-test", r.ID)
	}
	if r.SchemaVersion != schemaVersion {
		t.Errorf("SchemaVersion = %d; want %d", r.SchemaVersion, schemaVersion)
	}
	// Inputs should have valid PERT ordering.
	in := r.Inputs
	if in.TEF.Min > in.TEF.Mode || in.TEF.Mode > in.TEF.Max {
		t.Error("NewRecord TEF PERT ordering violated")
	}
}

func TestNewRecord_DoesNotInheritTheExampleScenario(t *testing.T) {
	sc := NewRecord("Phishing Test", nil).Scenario
	if sc.Narrative+sc.Owner+sc.Asset.Name+sc.Threat.Community+sc.Threat.Controls != "" || len(sc.Asset.Regulated) != 0 {
		t.Errorf("new scenario carries example details: %+v", sc)
	}
	if len(sc.Readiness) == 0 {
		t.Error("new scenario has no readiness checklist")
	}
	for _, it := range sc.Readiness {
		if it.OK {
			t.Errorf("readiness item %q is already ticked", it.Label)
		}
	}
}

func TestNewRecord_EmptyName(t *testing.T) {
	r := NewRecord("", nil)
	if r.Name == "" {
		t.Error("empty name should get a default name")
	}
	if r.ID == "" {
		t.Error("record ID should not be empty")
	}
}

func TestSeedFromDefault(t *testing.T) {
	r := SeedFromDefault()
	sc := data.DefaultScenario()
	if r.ID != sc.ID {
		t.Errorf("seed ID = %q; want %q", r.ID, sc.ID)
	}
	if r.Name != sc.Name {
		t.Errorf("seed Name = %q; want %q", r.Name, sc.Name)
	}
	if r.SchemaVersion != schemaVersion {
		t.Errorf("seed SchemaVersion = %d; want %d", r.SchemaVersion, schemaVersion)
	}
}

// ── Save / Load / Delete / List ───────────────────────────────────────────────

func TestSaveAndLoad(t *testing.T) {
	useTempHome(t)

	original := NewRecord("Test Scenario", nil)
	saved, err := Save(original)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if saved.CreatedAt.IsZero() {
		t.Error("CreatedAt not set after Save")
	}
	if saved.ModifiedAt.IsZero() {
		t.Error("ModifiedAt not set after Save")
	}

	loaded, err := Load(saved.ID)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.ID != saved.ID {
		t.Errorf("loaded ID = %q; want %q", loaded.ID, saved.ID)
	}
	if loaded.Name != saved.Name {
		t.Errorf("loaded Name = %q; want %q", loaded.Name, saved.Name)
	}
}

func TestSave_AdvancesModifiedAt(t *testing.T) {
	useTempHome(t)

	r := NewRecord("Timestamps", nil)
	first, _ := Save(r)
	time.Sleep(10 * time.Millisecond)
	second, _ := Save(first)

	if !second.ModifiedAt.After(first.ModifiedAt) {
		t.Error("second Save did not advance ModifiedAt")
	}
	// CreatedAt must be preserved, not overwritten.
	if !second.CreatedAt.Equal(first.CreatedAt) {
		t.Error("Save overwrote CreatedAt on update")
	}
}

func TestSave_CreatesFile(t *testing.T) {
	home := useTempHome(t)

	r := NewRecord("File Check", nil)
	saved, err := Save(r)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	path := filepath.Join(home, ".fairtui", "scenarios", saved.ID+".json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("expected file %q does not exist", path)
	}
}

func TestDelete(t *testing.T) {
	useTempHome(t)

	r := NewRecord("To Delete", nil)
	saved, _ := Save(r)

	if err := Delete(saved.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err := Load(saved.ID)
	if err == nil {
		t.Error("Load after Delete should fail")
	}
}

func TestDelete_MissingFileIsNoError(t *testing.T) {
	useTempHome(t)
	if err := Delete("nonexistent-id"); err != nil {
		t.Errorf("Delete of missing file should return nil, got: %v", err)
	}
}

func TestList_Order(t *testing.T) {
	useTempHome(t)

	a := NewRecord("Alpha", nil)
	b := NewRecord("Beta", nil)
	savedA, _ := Save(a)
	time.Sleep(5 * time.Millisecond)
	savedB, _ := Save(b)

	recs, err := List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("List returned %d records; want 2", len(recs))
	}
	// Newest-modified first.
	if recs[0].ID != savedB.ID {
		t.Errorf("first record = %q; want %q (newest)", recs[0].ID, savedB.ID)
	}
	if recs[1].ID != savedA.ID {
		t.Errorf("second record = %q; want %q", recs[1].ID, savedA.ID)
	}
}

func TestList_EmptyDir(t *testing.T) {
	useTempHome(t)
	recs, err := List()
	if err != nil {
		t.Fatalf("List on empty dir failed: %v", err)
	}
	if len(recs) != 0 {
		t.Errorf("expected 0 records, got %d", len(recs))
	}
}

func TestList_SkipsMalformed(t *testing.T) {
	home := useTempHome(t)
	dir := filepath.Join(home, ".fairtui", "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Write a non-JSON file that should be silently skipped.
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("not json{{{"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := NewRecord("Good", nil)
	Save(r) //nolint

	recs, err := List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(recs) != 1 {
		t.Errorf("expected 1 good record; got %d", len(recs))
	}
}

func TestRecord_FutureRoundTrip(t *testing.T) {
	home := useTempHome(t)
	rec := NewRecord("Plan", nil)
	if _, err := Save(rec); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(home, ".fairtui", "scenarios", "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"future"`) {
		t.Error("a scenario without a future state gained a future key")
	}
	want := data.FutureState{Control: "hardware keys", AnnualCost: 52500, Inputs: data.DefaultInputs()}
	rec.Future = &want
	if _, err := Save(rec); err != nil {
		t.Fatal(err)
	}
	got, err := Load("plan")
	if err != nil {
		t.Fatal(err)
	}
	if got.Future == nil || *got.Future != want {
		t.Errorf("future = %+v, want %+v", got.Future, want)
	}
}
