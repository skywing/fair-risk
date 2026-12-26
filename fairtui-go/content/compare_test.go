package content

import (
	"encoding/json"
	"math"
	"strings"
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

func assertHas(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(text, s) {
			t.Errorf("missing %q in\n%s", s, text)
		}
	}
}

func TestMarkdown_Comparison(t *testing.T) {
	sc, in := data.DefaultScenario(), data.DefaultInputs()
	assertHas(t, ExportMarkdown(sc, in, makeRun(10), planOf(exampleComparison(50_000))),
		"## current vs future", "hardware keys", "$342.9k", "$261.0k", "$50.0k", "net benefit", "$31.9k")
	assertHas(t, ExportMarkdown(sc, in, makeRun(10), planOf(exampleComparison(100_000))), "net cost", "$18.1k")
	if md := ExportMarkdown(sc, in, makeRun(10), nil); strings.Contains(md, "current vs future") {
		t.Error("report has a comparison without a future state")
	}
}

func TestJSON_Comparison(t *testing.T) {
	var got struct {
		Comparison *Comparison `json:"comparison"`
	}
	sc, in, want := data.DefaultScenario(), data.DefaultInputs(), exampleComparison(50_000)
	if err := json.Unmarshal([]byte(ExportJSON(sc, in, makeRun(10), planOf(want))), &got); err != nil {
		t.Fatal(err)
	}
	if got.Comparison == nil || *got.Comparison != *want {
		t.Errorf("comparison = %+v, want %+v", got.Comparison, want)
	}
	if s := ExportJSON(sc, in, makeRun(10), nil); strings.Contains(s, "comparison") {
		t.Error("payload has a comparison key without a future state")
	}
}

func planOf(c *Comparison) *Plan {
	return &Plan{Future: *examplePlan(c.AnnualCost), Comparison: c}
}

func director(t *testing.T, c *Comparison) Card {
	return card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), planOf(c)), "Director")
}

func TestDirector_UsesPlan(t *testing.T) {
	c := director(t, exampleComparison(50_000))
	assertHas(t, c.Statement, "hardware keys", "cut", "24%", "$50.0k", "net benefit of $31.9k")
	assertHas(t, c.MetricValue, "$342.9k → $261.0k")
	if strings.Contains(c.Statement, "from 55% to 35%") {
		t.Errorf("generic example shown beside a real plan: %s", c.Statement)
	}
}

func TestDirector_PlanThatCostsMore(t *testing.T) {
	assertHas(t, director(t, exampleComparison(100_000)).Statement, "net cost of $18.1k")

	worse := examplePlan(0)
	worse.Control = ""
	worse.Inputs.Vuln.Mode = 0.75
	run := &engine.RunResult{Stats: engine.Stats{N: 1}}
	s := director(t, Compare(data.DefaultInputs(), run, worse, run)).Statement
	assertHas(t, s, "The planned control", "raise")
	if strings.Contains(s, "cut") {
		t.Errorf("a plan that raises ALE is called a cut: %s", s)
	}
}

func TestDirector_PlanWithNoEffect(t *testing.T) {
	plan := &data.FutureState{Control: "policy", Inputs: data.DefaultInputs()}
	run := &engine.RunResult{Stats: engine.Stats{N: 1}}
	assertHas(t, director(t, Compare(data.DefaultInputs(), run, plan, run)).Statement, "would not change ALE")
}

func TestStalePlan_IsReportedNotDropped(t *testing.T) {
	sc, in, stale := data.DefaultScenario(), data.DefaultInputs(), &Plan{Future: *examplePlan(0)}
	assertHas(t, ExportMarkdown(sc, in, makeRun(10), stale), "## current vs future", "hardware keys", StaleNotice)
	assertHas(t, ExportJSON(sc, in, makeRun(10), stale), `"comparison_status": "`+StaleNotice)
	c := card(t, Cards(sc, mostlyZeroRun(), in, stale), "Director")
	assertHas(t, c.Statement, "hardware keys", StaleNotice)
	if strings.Contains(c.Statement, "from 55% to 35%") {
		t.Errorf("a different proposal is shown while the plan is out of date: %s", c.Statement)
	}
}

func TestMarkdown_ExplainsExactAndSimulated(t *testing.T) {
	assertHas(t, ExportMarkdown(data.DefaultScenario(), data.DefaultInputs(), makeRun(10), planOf(exampleComparison(0))), ComparisonNote)
}

func TestJSON_IncludesFutureEstimates(t *testing.T) {
	sc, in, future := data.DefaultScenario(), data.DefaultInputs(), examplePlan(50_000)
	for name, plan := range map[string]*Plan{
		"compared":    {Future: *future, Comparison: exampleComparison(50_000)},
		"out of date": {Future: *future},
	} {
		var got struct {
			Future *data.FutureState `json:"future"`
		}
		if err := json.Unmarshal([]byte(ExportJSON(sc, in, makeRun(10), plan)), &got); err != nil {
			t.Fatal(err)
		}
		if got.Future == nil || *got.Future != *future {
			t.Errorf("%s: future = %+v, want %+v", name, got.Future, future)
		}
	}
	if s := ExportJSON(sc, in, makeRun(10), nil); strings.Contains(s, `"future"`) {
		t.Error("payload has a future key without a future state")
	}
}

func TestDirector_TinyChange(t *testing.T) {
	for mode, verb := range map[float64]string{0.549: "cut", 0.551: "raise"} {
		plan := examplePlan(0)
		plan.Inputs.Vuln.Mode = mode
		run := &engine.RunResult{Stats: engine.Stats{N: 1}}
		s := director(t, Compare(data.DefaultInputs(), run, plan, run)).Statement
		assertHas(t, s, verb+" ALE by less than 1%")
	}
}
