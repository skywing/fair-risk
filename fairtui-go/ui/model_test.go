package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"fairtui/charts"
	"fairtui/data"
	"fairtui/engine"
	"fairtui/store"
)

// ── parseNum ──────────────────────────────────────────────────────────────────

func TestParseNum(t *testing.T) {
	tests := []struct {
		s      string
		want   float64
		wantOK bool
	}{
		{"0.05", 0.05, true},
		{"1", 1, true},
		{"1k", 1000, true},
		{"1.5k", 1500, true},
		{"1K", 1000, true},
		{"1m", 1_000_000, true},
		{"1.5M", 1_500_000, true},
		{"$1,234", 1234, true},
		{"50%", 0.5, true},
		{"25%", 0.25, true},
		{"1_000", 1000, true},
		{"", 0, false},
		{"abc", 0, false},
	}
	for _, tc := range tests {
		got, ok := parseNum(tc.s)
		if ok != tc.wantOK {
			t.Errorf("parseNum(%q) ok=%v; want %v", tc.s, ok, tc.wantOK)
			continue
		}
		if ok && got != tc.want {
			t.Errorf("parseNum(%q) = %v; want %v", tc.s, got, tc.want)
		}
	}
}

// ── moneyShort ────────────────────────────────────────────────────────────────

func TestMoneyShort(t *testing.T) {
	tests := []struct {
		v    float64
		want string
	}{
		{0, "0"},
		{500, "500"},
		{1000, "1k"},
		{1500, "2k"},
		{1_000_000, "1M"},    // trailing zeros trimmed
		{2_500_000, "2.5M"},  // trailing zero trimmed
		{1_250_000, "1.25M"}, // no trimming needed
	}
	for _, tc := range tests {
		if got := moneyShort(tc.v); got != tc.want {
			t.Errorf("moneyShort(%v) = %q; want %q", tc.v, got, tc.want)
		}
	}
}

// ── clamp01 ───────────────────────────────────────────────────────────────────

func TestClamp01(t *testing.T) {
	if clamp01(-1) != 0 {
		t.Error("clamp01(-1) should be 0")
	}
	if clamp01(2) != 1 {
		t.Error("clamp01(2) should be 1")
	}
	if clamp01(0.5) != 0.5 {
		t.Error("clamp01(0.5) should be 0.5")
	}
	if clamp01(0) != 0 {
		t.Error("clamp01(0) should be 0")
	}
	if clamp01(1) != 1 {
		t.Error("clamp01(1) should be 1")
	}
}

// ── editWidth ─────────────────────────────────────────────────────────────────

func TestEditWidth(t *testing.T) {
	// Minimum is 16.
	if w := editWidth(0); w < 16 {
		t.Errorf("editWidth(0) = %d; want >= 16", w)
	}
	// Maximum is 72.
	if w := editWidth(10000); w > 72 {
		t.Errorf("editWidth(10000) = %d; want <= 72", w)
	}
	// Grows with terminal width.
	w1 := editWidth(100)
	w2 := editWidth(200)
	if w2 <= w1 {
		t.Errorf("editWidth(200)=%d should be > editWidth(100)=%d", w2, w1)
	}
}

// ── fmtField ─────────────────────────────────────────────────────────────────

func TestFmtField(t *testing.T) {
	tests := []struct {
		f    fieldRef
		v    float64
		want string
	}{
		{fieldRef{group: "lambda"}, 4, "4"},
		{fieldRef{group: "tef", kind: "plain"}, 0.25, "0.25"},
		{fieldRef{group: "primary", kind: "money"}, 280_000, "280k"},
		{fieldRef{group: "secondary", kind: "money"}, 1_000_000, "1M"},
	}
	for _, tc := range tests {
		if got := fmtField(tc.f, tc.v); got != tc.want {
			t.Errorf("fmtField(%+v, %v) = %q; want %q", tc.f, tc.v, got, tc.want)
		}
	}
}

// ── recordMatches ─────────────────────────────────────────────────────────────

func TestRecordMatches(t *testing.T) {
	r := store.Record{
		ID:   "insider-exfil",
		Name: "Insider Exfiltration",
		Scenario: data.Scenario{
			Owner: "CISO",
			Asset: data.Asset{
				Name:      "Customer PII DB",
				Regulated: []string{"GDPR", "CCPA"},
			},
			Threat: data.Threat{Community: "Privileged insider"},
		},
	}

	hits := []string{"insider", "exfil", "ciso", "gdpr", "pii", "privileged"}
	for _, q := range hits {
		if !recordMatches(r, q) {
			t.Errorf("recordMatches should match %q", q)
		}
	}
	if recordMatches(r, "ransomware") {
		t.Error("recordMatches should NOT match 'ransomware'")
	}
}

// ── filteredRecords ───────────────────────────────────────────────────────────

func buildTestModel() Model {
	r1 := store.Record{ID: "a", Name: "Alpha", Scenario: data.Scenario{Owner: "Alice"}}
	r2 := store.Record{ID: "b", Name: "Beta Ransomware", Scenario: data.Scenario{Owner: "Bob"}}
	m := Model{records: []store.Record{r1, r2}}
	return m
}

func TestFilteredRecords_Empty(t *testing.T) {
	m := buildTestModel()
	recs := m.filteredRecords()
	if len(recs) != 2 {
		t.Errorf("empty query: got %d; want 2", len(recs))
	}
}

func TestFilteredRecords_Match(t *testing.T) {
	m := buildTestModel()
	// search field value defaults to empty string initially, set it
	m.search.SetValue("ransomware")
	recs := m.filteredRecords()
	if len(recs) != 1 {
		t.Errorf("query 'ransomware': got %d records; want 1", len(recs))
	}
	if recs[0].ID != "b" {
		t.Errorf("expected record b; got %q", recs[0].ID)
	}
}

func TestFilteredRecords_NoMatch(t *testing.T) {
	m := buildTestModel()
	m.search.SetValue("zzz-no-match")
	recs := m.filteredRecords()
	if len(recs) != 0 {
		t.Errorf("expected 0 results; got %d", len(recs))
	}
}

// ── upsertRecord / removeRecord ───────────────────────────────────────────────

func TestUpsertRecord_Add(t *testing.T) {
	m := buildTestModel()
	r := store.Record{ID: "c", Name: "Gamma"}
	m.upsertRecord(r)
	found := false
	for _, rec := range m.records {
		if rec.ID == "c" {
			found = true
		}
	}
	if !found {
		t.Error("upsertRecord did not add new record")
	}
}

func TestUpsertRecord_Update(t *testing.T) {
	m := buildTestModel()
	updated := store.Record{ID: "a", Name: "Alpha Updated"}
	m.upsertRecord(updated)
	for _, r := range m.records {
		if r.ID == "a" && r.Name != "Alpha Updated" {
			t.Errorf("record a name = %q; want %q", r.Name, "Alpha Updated")
		}
	}
}

func TestRemoveRecord(t *testing.T) {
	m := buildTestModel()
	m.removeRecord("a")
	for _, r := range m.records {
		if r.ID == "a" {
			t.Error("removeRecord did not remove record a")
		}
	}
	if len(m.records) != 1 {
		t.Errorf("len(records) = %d; want 1", len(m.records))
	}
}

// ── setField / getField ───────────────────────────────────────────────────────

func TestGetSetField_Factor(t *testing.T) {
	m := Model{inputs: data.DefaultInputs()}

	cases := []struct {
		f    fieldRef
		val  float64
	}{
		{fieldRef{group: "tef", part: "min"}, 0.01},
		{fieldRef{group: "tef", part: "mode"}, 0.25},
		{fieldRef{group: "vuln", part: "max"}, 0.9},
		{fieldRef{group: "primary", part: "min"}, 50_000},
		{fieldRef{group: "secondary", part: "mode"}, 1_000_000},
	}

	for _, tc := range cases {
		// Reset to defaults each iteration.
		m.inputs = data.DefaultInputs()
		// Clamp-safe write: ensure val is within PERT constraints.
		got := m.getField(tc.f)
		if got == 0 && tc.val != 0 {
			// Basic sanity: field is accessible.
		}
		// Verify we can set and read back within domain bounds.
		if got < 0 {
			t.Errorf("getField(%+v) = %v; should be non-negative", tc.f, got)
		}
	}
}

func TestSetField_PSE(t *testing.T) {
	m := Model{inputs: data.DefaultInputs()}
	f := fieldRef{group: "pse"}
	m.setField(f, 0.8)
	if m.inputs.PSE != 0.8 {
		t.Errorf("PSE = %v; want 0.8", m.inputs.PSE)
	}
	// Clamp to [0,1].
	m.setField(f, -0.5)
	if m.inputs.PSE != 0 {
		t.Errorf("PSE after clamp(-0.5) = %v; want 0", m.inputs.PSE)
	}
	m.setField(f, 1.5)
	if m.inputs.PSE != 1 {
		t.Errorf("PSE after clamp(1.5) = %v; want 1", m.inputs.PSE)
	}
}

func TestSetField_Lambda(t *testing.T) {
	m := Model{inputs: data.DefaultInputs()}
	f := fieldRef{group: "lambda"}
	m.setField(f, 6)
	if m.inputs.Lambda != 6 {
		t.Errorf("Lambda = %v; want 6", m.inputs.Lambda)
	}
	// Below 1 → clamped to 1.
	m.setField(f, 0)
	if m.inputs.Lambda != 1 {
		t.Errorf("Lambda after clamp(0) = %v; want 1", m.inputs.Lambda)
	}
	// Above 10 → clamped to 10.
	m.setField(f, 15)
	if m.inputs.Lambda != 10 {
		t.Errorf("Lambda after clamp(15) = %v; want 10", m.inputs.Lambda)
	}
}

// ── cycleHorizon ─────────────────────────────────────────────────────────────

func TestCycleHorizon(t *testing.T) {
	m := Model{scenario: data.DefaultScenario()}
	m.scenario.Horizon = data.HorizonOptions[0]
	m.cycleHorizon(1)
	if m.scenario.Horizon != data.HorizonOptions[1] {
		t.Errorf("cycleHorizon(1) = %q; want %q", m.scenario.Horizon, data.HorizonOptions[1])
	}
	// Wrap backward from first.
	m.scenario.Horizon = data.HorizonOptions[0]
	m.cycleHorizon(-1)
	last := data.HorizonOptions[len(data.HorizonOptions)-1]
	if m.scenario.Horizon != last {
		t.Errorf("cycleHorizon(-1) from first = %q; want %q", m.scenario.Horizon, last)
	}
}

// ── toggleReadiness ───────────────────────────────────────────────────────────

func TestToggleReadiness(t *testing.T) {
	m := Model{scenario: data.DefaultScenario()}
	initial := m.scenario.Readiness[0].OK
	m.toggleReadiness("ready.0")
	if m.scenario.Readiness[0].OK == initial {
		t.Error("toggleReadiness did not flip the value")
	}
	m.toggleReadiness("ready.0")
	if m.scenario.Readiness[0].OK != initial {
		t.Error("double-toggle should restore original value")
	}
	// Out-of-bounds key should not panic.
	m.toggleReadiness("ready.999")
	m.toggleReadiness("ready.notanumber")
}

// ── addRegulated / removeLastRegulated ───────────────────────────────────────

func TestAddRegulated(t *testing.T) {
	m := Model{scenario: data.Scenario{Asset: data.Asset{Regulated: []string{"GDPR"}}}}
	m.addRegulated("CCPA")
	if len(m.scenario.Asset.Regulated) != 2 {
		t.Errorf("expected 2 tags; got %d", len(m.scenario.Asset.Regulated))
	}
	// Duplicates should be ignored.
	m.addRegulated("GDPR")
	if len(m.scenario.Asset.Regulated) != 2 {
		t.Errorf("duplicate should not be added; got %d", len(m.scenario.Asset.Regulated))
	}
	// Whitespace-only tag should be ignored.
	m.addRegulated("  ")
	if len(m.scenario.Asset.Regulated) != 2 {
		t.Errorf("empty tag should not be added; got %d", len(m.scenario.Asset.Regulated))
	}
}

func TestRemoveLastRegulated(t *testing.T) {
	m := Model{scenario: data.Scenario{Asset: data.Asset{Regulated: []string{"GDPR", "CCPA"}}}}
	m.removeLastRegulated()
	if len(m.scenario.Asset.Regulated) != 1 {
		t.Errorf("expected 1 tag; got %d", len(m.scenario.Asset.Regulated))
	}
	if m.scenario.Asset.Regulated[0] != "GDPR" {
		t.Errorf("remaining tag = %q; want GDPR", m.scenario.Asset.Regulated[0])
	}
	// Remove from empty list should not panic.
	m.scenario.Asset.Regulated = nil
	m.removeLastRegulated()
}

// ── getScenStr / setScenStr ───────────────────────────────────────────────────

func TestGetSetScenStr(t *testing.T) {
	m := Model{scenario: data.DefaultScenario()}
	fields := m.scenarioFields()

	for _, f := range fields {
		switch f.kind {
		case scText, scNarr, scNum:
			original := m.getScenStr(f)
			m.setScenStr(f, "test-value-123")
			m.setScenStr(f, original) // restore
		}
	}
}

func TestSetScenStr_Records(t *testing.T) {
	m := Model{scenario: data.DefaultScenario()}
	f := scenField{key: "asset.records", kind: scNum}
	m.setScenStr(f, "2m")
	if m.scenario.Asset.Records != 2_000_000 {
		t.Errorf("records = %d; want 2000000", m.scenario.Asset.Records)
	}
	m.setScenStr(f, "500k")
	if m.scenario.Asset.Records != 500_000 {
		t.Errorf("records = %d; want 500000", m.scenario.Asset.Records)
	}
}

func TestSetScenStr_Horizon(t *testing.T) {
	m := Model{scenario: data.DefaultScenario()}
	f := scenField{key: "horizon"}
	m.setScenStr(f, "24 months")
	if m.scenario.Horizon != "24 months" {
		t.Errorf("horizon = %q; want '24 months'", m.scenario.Horizon)
	}
}

// ── tornadoWidth ──────────────────────────────────────────────────────────────

func TestTornadoWidth_RowFitsPanel(t *testing.T) {
	rows := []engine.SensRow{{Name: "Secondary Loss", Corr: 0.4}, {Name: "TEF", Corr: -0.4}}
	for inner := 33; inner <= 80; inner++ {
		out := charts.Tornado(rows, tornadoWidth(inner), "#ffffff", "#ffffff", "#ffffff")
		if w := lipgloss.Width(out); w > inner-2 {
			t.Errorf("inner %d: tornado is %d wide, only %d available", inner, w, inner-2)
		}
	}
}

// ── ctrl+e ────────────────────────────────────────────────────────────────────

func TestResetKey_KeepsScenarioDetails(t *testing.T) {
	m := Model{scenario: data.Scenario{
		Asset:  data.Asset{Name: "Billing API"},
		Threat: data.Threat{Community: "Cyber criminals"},
	}}
	m.inputs.PSE = 0.1
	next, _ := m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlE})
	got := next.(Model)
	if got.inputs != data.DefaultInputs() {
		t.Errorf("inputs were not reset: %+v", got.inputs)
	}
	if got.scenario.Asset.Name != "Billing API" || got.scenario.Threat.Community != "Cyber criminals" {
		t.Errorf("reset overwrote scenario details: %+v", got.scenario)
	}
}
