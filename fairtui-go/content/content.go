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
func Cards(sc data.Scenario, run *engine.RunResult, in data.Inputs) []Card {
	f := Foundation(run)
	ale, p50, p90, p95, stddev, pAny := f["ale"], f["p50"], f["p90"], f["p95"], f["stddev"], f["pAny"]
	recordsM := fmt.Sprintf("%.1fM", float64(sc.Asset.Records)/1_000_000)
	threat := sc.Threat.Community
	asset := sc.Asset.Name
	regulated := strings.Join(sc.Asset.Regulated, ", ")
	controls := sc.Threat.Controls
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
	tefM, vulnM := in.TEF.Mode, in.Vuln.Mode
	vulnPct := vulnM * 100

	return []Card{
		{
			Audience: "C-Suite · Strategic", Role: "CEO", Glyph: "◆", Accent: "peach",
			Concern: "business impact · brand · enterprise risk posture",
			MetricLabel: "Annualized Loss Expectancy", MetricValue: ale,
			Statement: fmt.Sprintf("Our exposure to %s is %s. Over the next %s, we expect an average of %s "+
				"in annual loss from this scenario alone, with a 1-in-20 worst-case year reaching %s. This is the "+
				"FAIR-quantified view that lets us decide — at the board level — how much risk we accept, transfer, "+
				"or remediate.", nameL, tier, sc.Horizon, ale, p95),
		},
		{
			Audience: "C-Suite · Financial", Role: "CFO", Glyph: "$", Accent: "yellow",
			Concern: "capital reserve · insurance · loss disclosure",
			MetricLabel: "VaR 95% · loss reserve floor", MetricValue: p95,
			Statement: fmt.Sprintf("Reserve at least %s against this scenario to cover a 95th-percentile year, "+
				"with a working ALE estimate of %s (σ %s). Median outcome is %s; the right tail is driven by "+
				"regulatory and secondary loss. Use %s–%s as the loss-transfer band when negotiating the cyber "+
				"policy and as the threshold for material event disclosure.", p95, ale, stddev, p50, p95, p90),
		},
		{
			Audience: "C-Suite · Operational", Role: "COO", Glyph: "⚙", Accent: "teal",
			Concern: "service continuity · response capacity · customer trust",
			MetricLabel: "P(any loss in horizon)", MetricValue: pAny,
			Statement: fmt.Sprintf("There is a %s chance we will experience at least one %s event in the next %s. "+
				"When it happens, expect a typical operational drag of %s (response, customer notification, "+
				"productivity) — escalating to %s if regulators or class-action plaintiffs engage. Ensure "+
				"incident-response runbooks, comms templates, and notification pipelines are exercised this quarter.",
				pAny, nameL, sc.Horizon, p50, p90),
		},
		{
			Audience: "C-Suite · Technical", Role: "CIO", Glyph: "◆", Accent: "blue",
			Concern: "controls · detection · technical mitigation",
			MetricLabel: "TEF × Vuln (mode)", MetricValue: fmt.Sprintf("%.2f loss-events/yr", tefM*vulnM),
			Statement: fmt.Sprintf("%s is the modeled actor against %s. Current control stack — %s — produces a "+
				"modeled vulnerability of %.0f%% per threat event, for ~%.2f loss events/yr. Highest-leverage moves: "+
				"tighten DLP egress, expand UEBA coverage to the PII tier, and shorten privileged-access TTL.",
				threat, asset, controls, vulnPct, tefM*vulnM),
		},
		{
			Audience: "One level down · Directors / VPs", Role: "Director · Sec / Risk / IT", Glyph: "▸", Accent: "mauve",
			Concern: "accountability · roadmap · quarterly delivery",
			MetricLabel: "ALE · target reduction", MetricValue: ale + " → 50%",
			Statement: fmt.Sprintf("Own the reduction plan for this scenario: target a 50%% cut in ALE (from %s) "+
				"within two quarters. Specifically — drive Vulnerability mode from %.0f%% toward %d%% via DLP/UEBA "+
				"tuning, and ratchet TCap-vs-RS to favor the defender. Monthly metric review with Risk; quarterly "+
				"re-run of this FAIR model with refreshed calibrated estimates.",
				ale, vulnPct, maxi(10, int(vulnPct)-20)),
		},
		{
			Audience: "Middle management · Managers / Team Leads", Role: "Manager · SecOps / AppSec / IT", Glyph: "⊞", Accent: "sapphire",
			Concern: "team execution · sprint capacity · control delivery",
			MetricLabel: "ALE attributable to this team", MetricValue: fmt.Sprintf("%s (%s)", ale, tier),
			Statement: fmt.Sprintf("Your team owns the controls behind %.0f%% modeled Vuln on %s. Translate the "+
				"Director's 50%% ALE-cut target into concrete sprint work this quarter: (1) close the top-3 Spearman-ρ "+
				"drivers from the sensitivity tornado, (2) stand up DLP egress alerting on %s data flows with a 14-day "+
				"MTTR SLO, (3) move privileged-access TTL from days to hours. Report weekly on control-health KPIs; "+
				"flag capacity gaps before they slip a quarter.", vulnPct, asset, regulated),
		},
		{
			Audience: "Working level · Quantitative Risk", Role: "Risk Analyst · FAIR Practitioner", Glyph: "∑", Accent: "lavender",
			Concern: "methodology · calibration · model defensibility",
			MetricLabel: "σ / mean (CoV)", MetricValue: cov,
			Statement: fmt.Sprintf("Model: PERT(min/mode/max, λ=%d) on TEF and Vuln; Primary + Bernoulli(p=%.0f%%)·"+
				"Secondary for magnitude; Monte Carlo, N=%s. Results: ALE %s, σ %s, P50 %s, P90 %s, P95 %s. "+
				"Watchouts — verify calibrated-estimate widths (90%% CI) with subject experts before sign-off; check "+
				"tail stability by re-running at 2× iterations and confirming P95 drift < 5%%; cross-check Spearman-ρ "+
				"tornado against the decomposed drivers (Contact·PoA vs TCap·RS) to ensure the LEF branch isn't "+
				"dominating loss magnitude artifacts.",
				int(in.Lambda), in.PSE*100, nStr, ale, stddev, p50, p90, p95),
		},
		{
			Audience: "Working level · Analysts & Owners", Role: "Risk Analyst · Control Owner · System Manager", Glyph: "◇", Accent: "green",
			Concern: "evidence · control health · day-to-day operation",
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

func ExportMarkdown(sc data.Scenario, run *engine.RunResult) string {
	results := "_no simulation_"
	if run != nil {
		s := run.Stats
		results = fmt.Sprintf("- ALE (mean) : %s\n- median     : %s\n- p90        : %s\n- p95        : %s\n- p99        : %s\n- N          : %d",
			engine.FmtMoney(s.Mean), engine.FmtMoney(s.Median), engine.FmtMoney(s.P90),
			engine.FmtMoney(s.P95), engine.FmtMoney(s.P99), s.N)
	}
	return fmt.Sprintf("# FAIR risk report\n## %s\n- horizon : %s\n- owner   : %s\n- asset   : %s\n\n## results\n%s\n\n"+
		"## recommendation\ndeploy egress DLP + UEBA tuning; expected ALE reduction\n35–55%%. ROI break-even at 3.2 "+
		"quarters at expected\ncontrol cost of $480k/yr.",
		sc.Name, sc.Horizon, sc.Owner, sc.Asset.Name, results)
}

func ExportJSON(sc data.Scenario, in data.Inputs, run *engine.RunResult) string {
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

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}
