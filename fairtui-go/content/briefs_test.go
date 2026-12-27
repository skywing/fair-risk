package content

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"fairtui/data"
	"fairtui/engine"
)

func TestRoles(t *testing.T) {
	var ids []string
	for _, r := range Roles() {
		ids = append(ids, r.ID)
		if _, ok := data.Themes["mocha"].Colors[r.Accent]; !ok {
			t.Errorf("%s: %q is not a palette color", r.ID, r.Accent)
		}
		if n := len([]rune(r.Short)); n == 0 || n > 16 {
			t.Errorf("%s: short name %q does not fit the list", r.ID, r.Short)
		}
	}
	want := []string{"ceo", "cfo", "coo", "cio", "director", "manager", "risk-analyst", "control-owner"}
	if !slices.Equal(ids, want) {
		t.Errorf("roles = %v, want %v", ids, want)
	}
}

func TestParseRole_RefusesBadFiles(t *testing.T) {
	good := "name: A\nask: b\nrisk: c\nnumbers: [{label: d, value: e}]\noptions: [f]\nconfidence: g\n"
	if _, err := parseRole([]byte(good)); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"unknown field": good + "extra: x\n",
		"no ask":        strings.Replace(good, "ask: b\n", "", 1),
		"not yaml":      "name: [",
	} {
		if _, err := parseRole([]byte(text)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, bad := range []string{"{{.Missing}}", "{{", `{{template "missing" .}}`} {
		if _, err := (Role{Risk: bad}).brief(common, facts{}); err == nil {
			t.Errorf("template %s: accepted", bad)
		}
	}
}

var holes = regexp.MustCompile(`<no value>|could not be written|\{\{|—|  |\(\)| [.,;:]|\.\.|: \*\*\*\*|: $|\$0 or more`)

// Every template branch must run and leave no gaps, whatever is known.
func TestBriefs_EverySituation(t *testing.T) {
	noLoss := &engine.RunResult{Losses: []float64{0, 0}, Stats: engine.Stats{N: 2, Zeros: 2}}
	drivers := []engine.SensRow{{Name: "TEF", Corr: 0.2}}
	low := data.DefaultInputs()
	low.Vuln = data.Factor{}
	full := data.DefaultScenario()
	full.Decision = data.Decision{Needed: "Fund hardware keys", Owner: "Kim", Due: "2027-01-31", Limit: 1e6}

	for sn, sc := range map[string]data.Scenario{"blank": {}, "default": data.DefaultScenario(), "decided": full} {
		for rn, run := range map[string]*engine.RunResult{"losses": mostlyZeroRun(), "no losses": noLoss} {
			for pn, plan := range map[string]*Plan{"none": nil, "outdated": {Future: *examplePlan(0)}, "gain": planOf(exampleComparison(50_000)), "cost": planOf(exampleComparison(100_000))} {
				for _, in := range []data.Inputs{data.DefaultInputs(), low, {}} {
					for _, limit := range []float64{0, 1000, 1e9} {
						for _, d := range [][]engine.SensRow{nil, drivers} {
							bs := Briefs(BriefInput{Scenario: sc, Inputs: in, Run: run, Plan: plan, Limit: limit, Drivers: d})
							for _, b := range bs {
								if md := b.Markdown(); holes.MatchString(md) {
									t.Fatalf("%s, %s, plan %s: %q in\n%s", sn, rn, pn, holes.FindString(md), md)
								}
								if len(b.Options) == 0 || len(b.Numbers) == 0 {
									t.Fatalf("%s: no options or numbers", b.Role.ID)
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestBriefs_RiskLimit(t *testing.T) {
	run := mostlyZeroRun() // average 400k
	for _, tc := range []struct {
		company, own float64
		want         string
	}{
		{0, 0, "No risk limit is set"},
		{500_000, 0, "within our limit of $500.0k a year for one scenario"},
		{400_000, 0, "within our limit"},
		{300_000, 0, "above our limit of $300.0k a year for one scenario"},
		{500_000, 100_000, "above our limit of $100.0k a year for this scenario"},
		{0, 1_000_000, "within our limit of $1.00M a year for this scenario"},
	} {
		sc := data.DefaultScenario()
		sc.Decision.Limit = tc.own
		bs := Briefs(BriefInput{Scenario: sc, Inputs: data.DefaultInputs(), Run: run, Limit: tc.company})
		for _, id := range []string{"ceo", "cfo", "director"} {
			assertHas(t, brief(t, bs, id), tc.want)
		}
		for _, s := range []string{"manageable", "material", "significant"} {
			if strings.Contains(briefsText(bs), s) {
				t.Errorf("a brief still judges the risk as %q", s)
			}
		}
	}
}

func TestBriefs_Decision(t *testing.T) {
	sc := data.DefaultScenario()
	assertHas(t, brief(t, briefs(sc, mostlyZeroRun(), data.DefaultInputs(), nil), "ceo"), NoDecision)
	sc.Decision = data.Decision{Needed: "Fund hardware keys", Due: "2027-01-31"}
	md := brief(t, briefs(sc, mostlyZeroRun(), data.DefaultInputs(), nil), "ceo")
	assertHas(t, md, "- Decision: Fund hardware keys", "- Due: 2027-01-31")
	if strings.Contains(md, NoDecision) || strings.Contains(md, "- Owner") {
		t.Errorf("brief = %s", md)
	}
}

func TestBriefs_Notices(t *testing.T) {
	in := BriefInput{Scenario: data.DefaultScenario(), Inputs: data.DefaultInputs(), Run: mostlyZeroRun(), Outdated: true,
		Drivers: []engine.SensRow{{Name: "TEF", Corr: 0.2}}}
	for _, b := range Briefs(in) {
		assertHas(t, b.Markdown(), "> "+ExampleNotice, "> "+OutdatedNotice)
		if strings.Contains(b.Markdown(), "depends most on") {
			t.Error("an outdated driver is reported")
		}
	}
	in.Outdated, in.Inputs.TEF.Mode = false, 0.3
	assertHas(t, brief(t, Briefs(in), "ceo"), "depends most on how often the threat acts")
	if md := briefsText(Briefs(in)); strings.Contains(md, "> ") {
		t.Error("a notice is shown for up-to-date estimates of the user's own")
	}
}

func TestBriefs_ScenarioTextIsNotATemplate(t *testing.T) {
	sc := data.DefaultScenario()
	sc.Name = `{{.ALE}} {{template "x"}}`
	assertHas(t, brief(t, briefs(sc, mostlyZeroRun(), data.DefaultInputs(), nil), "ceo"), `"{{.ALE}} {{template "x"}}"`)
}

func TestFoundation_SmallChanceIsNotZero(t *testing.T) {
	run := &engine.RunResult{Stats: engine.Stats{N: 20_000, Zeros: 19_999}}
	if got := Foundation(run)["pAny"]; got != "less than 1%" {
		t.Errorf("P(any) = %q", got)
	}
}
