// Package content builds derived text: communication cards, the foundation
// statement, and export previews (Markdown / JSON / CSV).
package content

import (
	"encoding/json"
	"fmt"
	"math"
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

// Card is one audience-tailored risk briefing.
type Card struct {
	Audience, Role, Glyph, Accent string
	Concern                       string
	MetricLabel, MetricValue      string
	Statement                     string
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
	return m
}

// Cards returns the full set of communication cards.
func Cards(sc data.Scenario, run *engine.RunResult, in data.Inputs, plan *Plan) []Card {
	f := Foundation(run)
	ale, p50, p90, p95, stddev, pAny := f["ale"], f["p50"], f["p90"], f["p95"], f["stddev"], f["pAny"]
	recordsM := fmt.Sprintf("%.1fM", float64(sc.Asset.Records)/1_000_000)
	threat := Or(sc.Threat.Community, "An unspecified threat")
	asset := Or(sc.Asset.Name, "an unspecified asset")
	regulated := Or(strings.Join(sc.Asset.Regulated, ", "), "no recorded framework")
	controls := Or(sc.Threat.Controls, "none recorded")
	nameL := strings.ToLower(sc.Name)
	aleNum := 0.0
	nStr := "—"
	cov := "—"
	if run != nil {
		aleNum = run.Stats.Mean
		nStr = fmt.Sprintf("%d", run.Stats.N)
		cov = fmt.Sprintf("%.2f", run.Stats.Stddev/math.Max(1, run.Stats.Mean))
	}
	tier := "manageable"
	if aleNum >= 5_000_000 {
		tier = "material"
	} else if aleNum >= 1_000_000 {
		tier = "significant"
	}
	vulnPct := in.Vuln.Mode * 100
	vulnMean := engine.PertMean(in.Vuln, in.Lambda)
	lef := engine.PertMean(in.TEF, in.Lambda) * vulnMean

	primary := engine.PertMean(in.Primary, in.Lambda)
	secondary := in.PSE * engine.PertMean(in.Secondary, in.Lambda)
	secShare := 0.0
	if primary+secondary > 0 {
		secShare = 100 * secondary / (primary + secondary)
	}

	coo := "Run a simulation to see the chance and size of a loss."
	if run != nil {
		coo = "No simulated year had a loss from this scenario."
		if typical, ok := run.LossYearPercentile(50); ok {
			severe, _ := run.LossYearPercentile(90)
			coo = fmt.Sprintf("The chance of at least one loss event from %s in any given year is %s. A typical "+
				"year with a loss costs %s in total, and 1 in 10 of those years costs %s or more. Exercise "+
				"incident-response runbooks, comms templates, and notification pipelines this quarter.",
				nameL, pAny, engine.FmtMoney(typical), engine.FmtMoney(severe))
		}
	}

	// Mean loss scales with mean Vulnerability, so the effect of moving its mode
	// is exact and needs no second simulation.
	target := in.Vuln
	target.Mode = max(target.Min, target.Mode-0.20)
	cut := 0.0
	if vulnMean > 0 {
		cut = 1 - engine.PertMean(target, in.Lambda)/vulnMean
	}
	directorMetric := ale
	director := fmt.Sprintf("Own the reduction plan for this scenario (ALE %s). The most likely Vulnerability is "+
		"already at the bottom of its estimated range, so re-estimate the range before setting a target.", ale)
	if cut > 0 {
		projected := "—"
		if run != nil {
			projected = engine.FmtMoney(aleNum * (1 - cut))
		}
		directorMetric = ale + " → " + projected
		director = fmt.Sprintf("Own the reduction plan for this scenario. Lowering the most likely Vulnerability from "+
			"%.0f%% to %.0f%% would cut ALE by about %.0f%%, to %s. Review metrics monthly with Risk, and re-run "+
			"this model quarterly with refreshed calibrated estimates.", vulnPct, target.Mode*100, cut*100, projected)
	}

	if plan != nil {
		directorMetric = ale
		director = fmt.Sprintf("A planned control (%s) is recorded for this scenario. %s", Or(plan.Future.Control, "not named"), StaleNotice)
		if plan.Comparison != nil {
			directorMetric, director = directorPlan(*plan.Comparison)
		}
	}

	return []Card{
		{
			Audience: "C-Suite · Strategic", Role: "CEO", Glyph: "◆", Accent: "peach",
			Concern:     "business impact · brand · enterprise risk posture",
			MetricLabel: "Annualized Loss Expectancy", MetricValue: ale,
			Statement: fmt.Sprintf("Our exposure to %s is %s. We expect an average of %s in loss per year from this "+
				"scenario alone, and 1 year in 20 reaches %s or more. This is the FAIR-quantified view that lets us "+
				"decide — at the board level — how much risk we accept, transfer, or remediate.",
				nameL, tier, ale, p95),
		},
		{
			Audience: "C-Suite · Financial", Role: "CFO", Glyph: "$", Accent: "yellow",
			Concern:     "capital reserve · insurance · loss disclosure",
			MetricLabel: "VaR 95% · 1 year in 20", MetricValue: p95,
			Statement: fmt.Sprintf("Plan for an average of %s per year (σ %s). 1 year in 10 reaches %s or more, and "+
				"1 year in 20 reaches %s or more. Compare those two figures with the cyber policy's retention and "+
				"limits. Secondary loss makes up about %.0f%% of the average cost of an event. These figures inform "+
				"reserve and disclosure decisions; Finance and Legal set the thresholds.",
				ale, stddev, p90, p95, secShare),
		},
		{
			Audience: "C-Suite · Operational", Role: "COO", Glyph: "⚙", Accent: "teal",
			Concern:     "service continuity · response capacity · customer trust",
			MetricLabel: "P(any loss in a year)", MetricValue: pAny,
			Statement: coo,
		},
		{
			Audience: "C-Suite · Technical", Role: "CIO", Glyph: "◆", Accent: "blue",
			Concern:     "controls · detection · technical mitigation",
			MetricLabel: "mean loss event frequency", MetricValue: fmt.Sprintf("%.2f loss-events/yr", lef),
			Statement: fmt.Sprintf("%s is the modeled actor against %s. Current controls: %s. The most likely "+
				"estimate is that %.0f%% of threat events become losses, for an average of ~%.2f loss events/yr. "+
				"To compare control options, re-estimate Vulnerability or Threat Event Frequency with each one in place.",
				threat, asset, controls, vulnPct, lef),
		},
		{
			Audience: "One level down · Directors / VPs", Role: "Director · Sec / Risk / IT", Glyph: "▸", Accent: "mauve",
			Concern:     "accountability · roadmap · quarterly delivery",
			MetricLabel: "ALE · projected", MetricValue: directorMetric,
			Statement: director,
		},
		{
			Audience: "Middle management · Managers / Team Leads", Role: "Manager · SecOps / AppSec / IT", Glyph: "⊞", Accent: "sapphire",
			Concern:     "team execution · sprint capacity · control delivery",
			MetricLabel: "scenario ALE", MetricValue: fmt.Sprintf("%s (%s)", ale, tier),
			Statement: fmt.Sprintf("Your team runs the controls behind the %.0f%% most likely Vulnerability on %s. "+
				"Current controls: %s. Start with the largest drivers in the sensitivity tornado, check each control "+
				"for coverage gaps, and turn the gaps into sprint work. Flag capacity gaps before they slip a quarter.",
				vulnPct, asset, controls),
		},
		{
			Audience: "Working level · Quantitative Risk", Role: "Risk Analyst · FAIR Practitioner", Glyph: "∑", Accent: "lavender",
			Concern:     "methodology · calibration · model defensibility",
			MetricLabel: "σ / mean (CoV)", MetricValue: cov,
			Statement: fmt.Sprintf("Model: PERT(min/mode/max, λ=%d) on TEF and Vuln; Primary + Bernoulli(p=%.0f%%)·"+
				"Secondary for magnitude; Monte Carlo, N=%s. Results: ALE %s, σ %s, P50 %s, P90 %s, P95 %s. "+
				"Watchouts — min and max are absolute limits, so no sample falls outside them. If experts gave "+
				"90%% ranges, widen them before sign-off. Re-run and confirm P95 drift < 5%%. The tornado ranks "+
				"factors by Spearman ρ, and years without a loss mute the two loss-size factors.",
				int(in.Lambda), in.PSE*100, nStr, ale, stddev, p50, p90, p95),
		},
		{
			Audience: "Working level · Analysts & Owners", Role: "Risk Analyst · Control Owner · System Manager", Glyph: "◇", Accent: "green",
			Concern:     "evidence · control health · day-to-day operation",
			MetricLabel: "records in scope", MetricValue: recordsM,
			Statement: fmt.Sprintf("Scope: %s (%s records, regulated under %s). Drivers in the model — TEF "+
				"%.2f/%.2f/%.2f events·yr⁻¹; Vuln %.0f/%.0f/%.0f%%; Primary loss mode %s, Secondary %s @ P(sec)=%.0f%%. "+
				"Re-calibrate quarterly with control-health telemetry; flag any control degradation that would shift "+
				"Vuln mode > +10pp.",
				asset, recordsM, regulated,
				in.TEF.Min, in.TEF.Mode, in.TEF.Max,
				in.Vuln.Min*100, in.Vuln.Mode*100, in.Vuln.Max*100,
				engine.FmtMoney(in.Primary.Mode), engine.FmtMoney(in.Secondary.Mode), in.PSE*100),
		},
	}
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
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b)
}

func ExportCSV(run *engine.RunResult) string {
	if run == nil {
		return "(run first)"
	}
	lines := []string{"iter,annual_loss"}
	n := 12
	if len(run.Losses) < n {
		n = len(run.Losses)
	}
	for i := 0; i < n; i++ {
		lines = append(lines, fmt.Sprintf("%d,%.2f", i, run.Losses[i]))
	}
	lines = append(lines, "... (truncated)")
	return strings.Join(lines, "\n")
}
