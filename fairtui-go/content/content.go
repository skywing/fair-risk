// Package content builds derived text: the briefs for each role, the foundation
// statement, and export previews (Markdown / JSON / CSV).
package content

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"fairtui/data"
	"fairtui/engine"
)

// ExampleNotice labels output that rests on the untouched example estimates.
const ExampleNotice = "Example estimates: replace the Inputs values before using these results."

// UsesExampleInputs reports whether in is still the bundled example.
func UsesExampleInputs(in data.Inputs) bool { return in == data.DefaultInputs() }

// Or returns s, or fallback when s is blank.
func Or(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

// Foundation returns the headline numbers (or em-dashes when no run yet).
func Foundation(run *engine.RunResult) map[string]string {
	m := map[string]string{"ale": "—", "p50": "—", "p90": "—", "p95": "—", "stddev": "—", "pAny": "—"}
	if run == nil {
		return m
	}
	s := run.Stats
	m["ale"] = engine.FmtMoney(s.Mean)
	m["p50"] = engine.FmtMoney(s.Median)
	m["p90"] = engine.FmtMoney(s.P90)
	m["p95"] = engine.FmtMoney(s.P95)
	m["stddev"] = engine.FmtMoney(s.Stddev)
	m["pAny"] = fmt.Sprintf("%.0f%%", 100-float64(s.Zeros)/float64(s.N)*100)
	if lossYears := s.N - s.Zeros; lossYears > 0 && lossYears*200 < s.N {
		m["pAny"] = "less than 1%"
	}
	return m
}

// ── exports ──────────────────────────────────────────────────────────────────

func ExportMarkdown(sc data.Scenario, in data.Inputs, run *engine.RunResult, plan *Plan) string {
	results := "_no simulation_"
	if run != nil {
		s := run.Stats
		results = fmt.Sprintf("- ALE (mean) : %s\n- median     : %s\n- p90        : %s\n- p95        : %s\n- p99        : %s\n- N          : %d",
			engine.FmtMoney(s.Mean), engine.FmtMoney(s.Median), engine.FmtMoney(s.P90),
			engine.FmtMoney(s.P95), engine.FmtMoney(s.P99), s.N)
	}
	notice := ""
	if UsesExampleInputs(in) {
		notice = "\n> " + ExampleNotice + "\n"
	}
	return fmt.Sprintf("# FAIR risk report\n## %s\n- horizon : %s\n- owner   : %s\n- asset   : %s\n%s\n## results (per year)\n%s\n%s",
		sc.Name, sc.Horizon, sc.Owner, sc.Asset.Name, notice, results, comparisonMarkdown(plan))
}

func ExportJSON(sc data.Scenario, in data.Inputs, run *engine.RunResult, plan *Plan) string {
	payload := map[string]interface{}{
		"scenario":  sc,
		"inputs":    in,
		"generated": time.Now().UTC().Format(time.RFC3339),
	}
	if run != nil {
		s := run.Stats
		payload["results"] = map[string]interface{}{
			"N": s.N, "mean": s.Mean, "median": s.Median,
			"p90": s.P90, "p95": s.P95, "p99": s.P99, "stddev": s.Stddev,
		}
	} else {
		payload["results"] = nil
	}
	if plan != nil {
		payload["future"] = plan.Future
		if plan.Comparison != nil {
			payload["comparison"] = plan.Comparison
		} else {
			payload["comparison_status"] = StaleNotice
		}
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "export failed: " + err.Error()
	}
	return string(b)
}

func ExportCSV(run *engine.RunResult) string {
	if run == nil {
		return "(run first)"
	}
	lines := []string{"iter,annual_loss"}
	for i, v := range run.Sample {
		lines = append(lines, fmt.Sprintf("%d,%.2f", i, v))
	}
	lines = append(lines, "... (truncated)")
	return strings.Join(lines, "\n")
}
