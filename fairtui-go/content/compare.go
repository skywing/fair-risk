package content

import (
	"fmt"
	"math"

	"fairtui/data"
	"fairtui/engine"
)

// Side is one state's yearly figures. ALE is exact; P95 and PAny are simulated.
type Side struct {
	ALE  float64 `json:"ale"`
	P95  float64 `json:"p95"`
	PAny float64 `json:"p_any"`
}

// Comparison sets the current state against the planned one.
type Comparison struct {
	Control      string  `json:"control"`
	Current      Side    `json:"current"`
	Future       Side    `json:"future"`
	AnnualCost   float64 `json:"annual_cost"`
	ALEReduction float64 `json:"ale_reduction"`
	NetBenefit   float64 `json:"net_benefit"`
}

// Plan is the scenario's future state as reported outside Results. Comparison
// is nil while the inputs have changed since the last run.
type Plan struct {
	Future     data.FutureState
	Comparison *Comparison
}

// StaleNotice stands in for comparison figures that no longer apply.
const StaleNotice = "Inputs changed since the last run. Press ctrl+R to compare."

// ComparisonNote explains how the comparison's figures differ in kind.
const ComparisonNote = "ALE here is exact, so it can differ slightly from the simulated ALE. " +
	"VaR95 and P(any loss) are simulated, so small changes can be chance."

// Compare returns nil unless both states exist and have been run.
func Compare(cur data.Inputs, curRun *engine.RunResult, f *data.FutureState, futRun *engine.RunResult) *Comparison {
	if curRun == nil || f == nil || futRun == nil {
		return nil
	}
	c := &Comparison{
		Control:    f.Control,
		Current:    side(cur, curRun.Stats),
		Future:     side(f.Inputs, futRun.Stats),
		AnnualCost: f.AnnualCost,
	}
	c.ALEReduction = c.Current.ALE - c.Future.ALE
	c.NetBenefit = c.ALEReduction - c.AnnualCost
	return c
}

func side(in data.Inputs, s engine.Stats) Side {
	return Side{ALE: engine.ExactALE(in), P95: s.P95, PAny: 1 - float64(s.Zeros)/float64(s.N)}
}

// CutPercent is the ALE reduction as a percentage of the current ALE. ok is
// false when the current ALE is zero.
func (c Comparison) CutPercent() (pct float64, ok bool) {
	if c.Current.ALE == 0 {
		return 0, false
	}
	return 100 * c.ALEReduction / c.Current.ALE, true
}

// Net names the outcome and gives its size: a plan that costs more than it
// saves is a net cost.
func (c Comparison) Net() (label string, amount float64) {
	if c.NetBenefit < 0 {
		return "net cost", -c.NetBenefit
	}
	return "net benefit", c.NetBenefit
}

func directorPlan(c Comparison) (metric, statement string) {
	cur, fut := engine.FmtMoney(c.Current.ALE), engine.FmtMoney(c.Future.ALE)
	effect := "would not change ALE (" + cur + ")"
	if c.ALEReduction != 0 {
		verb := "cut"
		if c.ALEReduction < 0 {
			verb = "raise"
		}
		by := ""
		if pct, ok := c.CutPercent(); ok {
			by = " by less than 1%"
			if r := math.Round(math.Abs(pct)); r >= 1 {
				by = fmt.Sprintf(" by about %.0f%%", r)
			}
		}
		effect = fmt.Sprintf("would %s ALE%s, from %s to %s", verb, by, cur, fut)
	}
	label, amount := c.Net()
	return cur + " → " + fut, fmt.Sprintf("Own the plan for this scenario. The planned control (%s) %s. "+
		"At %s a year, that is a %s of %s a year. Review metrics monthly with Risk, and re-run this model "+
		"quarterly with refreshed calibrated estimates.",
		Or(c.Control, "not named"), effect, engine.FmtMoney(c.AnnualCost), label, engine.FmtMoney(amount))
}

func comparisonMarkdown(p *Plan) string {
	if p == nil {
		return ""
	}
	head := "\n## current vs future (per year)\n- control     : " + Or(p.Future.Control, "planned control") + "\n"
	c := p.Comparison
	if c == nil {
		return head + "\n" + StaleNotice + "\n"
	}
	label, amount := c.Net()
	money := engine.FmtMoney
	return head + fmt.Sprintf("- ALE         : %s → %s\n"+
		"- p95         : %s → %s\n- P(any loss) : %.0f%% → %.0f%%\n- cost        : %s\n- %-11s : %s\n\n%s\n",
		money(c.Current.ALE), money(c.Future.ALE),
		money(c.Current.P95), money(c.Future.P95), 100*c.Current.PAny, 100*c.Future.PAny,
		money(c.AnnualCost), label, money(amount), ComparisonNote)
}
