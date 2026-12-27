package content

import (
	"encoding/json"
	"strings"
	"testing"

	"fairtui/data"
	"fairtui/engine"
)

func makeRun(n int) *engine.RunResult {
	return &engine.RunResult{
		Losses: make([]float64, n),
		Stats: engine.Stats{
			N: n, Mean: 500_000, Median: 450_000,
			P10: 50_000, P25: 150_000,
			P75: 700_000, P90: 900_000, P95: 1_100_000, P99: 2_000_000,
			Min: 0, Max: 5_000_000, Stddev: 200_000,
			Zeros: 100,
		},
	}
}

// ── Foundation ────────────────────────────────────────────────────────────────

func TestFoundation_NilRun(t *testing.T) {
	f := Foundation(nil)
	for k, v := range f {
		if v != "—" {
			t.Errorf("Foundation(nil)[%q] = %q; want '—'", k, v)
		}
	}
}

func TestFoundation_WithRun(t *testing.T) {
	f := Foundation(makeRun(1000))
	for k, v := range f {
		if v == "—" {
			t.Errorf("Foundation(run)[%q] = '—'; want a real value", k)
		}
	}
	if f["ale"] == "" {
		t.Error("ale should not be empty")
	}
	if !strings.HasSuffix(f["pAny"], "%") {
		t.Errorf("pAny = %q; should end with %%", f["pAny"])
	}
}

// ── ExportMarkdown ────────────────────────────────────────────────────────────

func TestExportMarkdown_NoRun(t *testing.T) {
	sc := data.DefaultScenario()
	md := ExportMarkdown(sc, data.DefaultInputs(), nil, nil)
	if !strings.Contains(md, "# FAIR risk report") {
		t.Error("markdown should have H1 header")
	}
	if !strings.Contains(md, "_no simulation_") {
		t.Error("markdown with nil run should contain '_no simulation_'")
	}
}

func TestExportMarkdown_WithRun(t *testing.T) {
	sc := data.DefaultScenario()
	md := ExportMarkdown(sc, data.DefaultInputs(), makeRun(1000), nil)
	if !strings.Contains(md, "ALE") {
		t.Error("markdown with run should contain ALE")
	}
	if strings.Contains(md, "_no simulation_") {
		t.Error("markdown with run should NOT contain '_no simulation_'")
	}
	if !strings.Contains(md, sc.Name) {
		t.Error("markdown should contain scenario name")
	}
}

// ── ExportJSON ────────────────────────────────────────────────────────────────

func TestExportJSON_Valid(t *testing.T) {
	sc := data.DefaultScenario()
	in := data.DefaultInputs()
	s := ExportJSON(sc, in, nil, nil)
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(s), &obj); err != nil {
		t.Errorf("ExportJSON returned invalid JSON: %v\n%s", err, s)
	}
	if obj["results"] != nil {
		t.Error("results should be null when no run")
	}
}

func TestExportJSON_WithRun(t *testing.T) {
	sc := data.DefaultScenario()
	in := data.DefaultInputs()
	s := ExportJSON(sc, in, makeRun(500), nil)
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(s), &obj); err != nil {
		t.Errorf("ExportJSON (with run) returned invalid JSON: %v", err)
	}
	if obj["results"] == nil {
		t.Error("results should not be null when run is provided")
	}
}

// ── ExportCSV ─────────────────────────────────────────────────────────────────

func TestExportCSV_NilRun(t *testing.T) {
	if got := ExportCSV(nil); got != "(run first)" {
		t.Errorf("ExportCSV(nil) = %q; want '(run first)'", got)
	}
}

func TestExportCSV_WithRun(t *testing.T) {
	run := makeRun(100)
	csv := ExportCSV(run)
	if !strings.HasPrefix(csv, "iter,annual_loss") {
		t.Error("CSV should start with header")
	}
	if !strings.Contains(csv, "... (truncated)") {
		t.Error("CSV should contain truncation note")
	}
}
