package content

import (
	"math"
	"testing"

	"fairtui/data"
	"fairtui/engine"
)

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.4f, want %.4f", name, got, want)
	}
}

// examplePlan lowers the most likely vulnerability from 55% to 35%.
func examplePlan(cost float64) *data.FutureState {
	in := data.DefaultInputs()
	in.Vuln.Mode = 0.35
	return &data.FutureState{Control: "hardware keys", AnnualCost: cost, Inputs: in}
}

func exampleComparison(cost float64) *Comparison {
	cur := &engine.RunResult{Stats: engine.Stats{N: 100, Zeros: 82, P95: 2_600_000}}
	fut := &engine.RunResult{Stats: engine.Stats{N: 100, Zeros: 86, P95: 2_200_000}}
	return Compare(data.DefaultInputs(), cur, examplePlan(cost), fut)
}

func TestCompare_Values(t *testing.T) {
	c := exampleComparison(50_000)
	near(t, "current ALE", c.Current.ALE, 342938.80, 1)
	near(t, "future ALE", c.Future.ALE, 261042.97, 1)
	near(t, "ALE reduction", c.ALEReduction, 81895.83, 1)
	near(t, "net benefit", c.NetBenefit, 31895.83, 1)
	near(t, "current P(any)", c.Current.PAny, 0.18, 1e-9)
	near(t, "future P(any)", c.Future.PAny, 0.14, 1e-9)
	near(t, "current P95", c.Current.P95, 2_600_000, 0)
	near(t, "future P95", c.Future.P95, 2_200_000, 0)
	pct, ok := c.CutPercent()
	if !ok {
		t.Error("CutPercent not available")
	}
	near(t, "cut percent", pct, 23.9, 0.1)
	if c.Control != "hardware keys" || c.AnnualCost != 50_000 {
		t.Errorf("control = %q, cost = %v", c.Control, c.AnnualCost)
	}
}

func TestCompare_NetCost(t *testing.T) {
	near(t, "net benefit", exampleComparison(100_000).NetBenefit, -18104.17, 1)
}

func TestCompare_ZeroCurrentALE(t *testing.T) {
	cur := data.DefaultInputs()
	cur.TEF.Min, cur.TEF.Mode, cur.TEF.Max = 0, 0, 0
	run := &engine.RunResult{Stats: engine.Stats{N: 1, Zeros: 1}}
	if _, ok := Compare(cur, run, examplePlan(0), run).CutPercent(); ok {
		t.Error("CutPercent offered a percentage of a $0 ALE")
	}
}

func TestCompare_MissingParts(t *testing.T) {
	in, run, plan := data.DefaultInputs(), &engine.RunResult{Stats: engine.Stats{N: 1}}, examplePlan(0)
	if Compare(in, nil, plan, run) != nil || Compare(in, run, nil, run) != nil || Compare(in, run, plan, nil) != nil {
		t.Error("Compare returned a result with a part missing")
	}
}
