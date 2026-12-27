package content

import (
	"strings"
	"testing"

	"fairtui/data"
	"fairtui/engine"
)

func briefs(sc data.Scenario, run *engine.RunResult, in data.Inputs, plan *Plan) []Brief {
	return Briefs(BriefInput{Scenario: sc, Inputs: in, Run: run, Plan: plan})
}

func briefsText(bs []Brief) string {
	var b strings.Builder
	for _, x := range bs {
		b.WriteString(x.Markdown() + "\n")
	}
	return b.String()
}

func brief(t *testing.T, bs []Brief, id string) string {
	t.Helper()
	for _, b := range bs {
		if b.Role.ID == id {
			return b.Markdown()
		}
	}
	t.Fatalf("no %s brief", id)
	return ""
}

// mostlyZeroRun is 8 loss-free years and 2 years with losses.
func mostlyZeroRun() *engine.RunResult {
	losses := []float64{0, 0, 0, 0, 0, 0, 0, 0, 1_000_000, 3_000_000}
	return &engine.RunResult{Losses: losses, Stats: engine.Stats{N: 10, Mean: 400_000, Zeros: 8, P95: 3_000_000}}
}

func TestMarkdown_HasNoInventedFindings(t *testing.T) {
	md := ExportMarkdown(data.DefaultScenario(), data.DefaultInputs(), makeRun(10), nil)
	for _, s := range []string{"35–55%", "480k", "3.2", "DLP"} {
		if strings.Contains(md, s) {
			t.Errorf("report contains uncalculated claim %q", s)
		}
	}
}

func TestMarkdown_ExampleEstimatesAreLabelled(t *testing.T) {
	in := data.DefaultInputs()
	if md := ExportMarkdown(data.DefaultScenario(), in, nil, nil); !strings.Contains(md, ExampleNotice) {
		t.Error("report on untouched example estimates is not labelled")
	}
	in.TEF.Mode = 0.3
	if md := ExportMarkdown(data.DefaultScenario(), in, nil, nil); strings.Contains(md, ExampleNotice) {
		t.Error("report on edited estimates is still labelled as an example")
	}
}

func TestBriefs_FiguresAreAnnualWhateverTheHorizon(t *testing.T) {
	sc := data.DefaultScenario()
	a := briefsText(briefs(sc, mostlyZeroRun(), data.DefaultInputs(), nil))
	sc.Horizon = "36 months"
	if b := briefsText(briefs(sc, mostlyZeroRun(), data.DefaultInputs(), nil)); a != b {
		t.Error("briefings attach one-year figures to the selected horizon")
	}
}

func TestCOO_ReportsLossYears(t *testing.T) {
	c := brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), nil), "coo")
	if strings.Contains(c, "$0") || !strings.Contains(c, "$3.00M") {
		t.Errorf("COO statement should use loss-year figures: %s", c)
	}
}

func TestCOO_NoLossYears(t *testing.T) {
	run := &engine.RunResult{Losses: []float64{0, 0}, Stats: engine.Stats{N: 2, Zeros: 2}}
	c := brief(t, briefs(data.DefaultScenario(), run, data.DefaultInputs(), nil), "coo")
	if !strings.Contains(c, "No simulated year had a loss") {
		t.Errorf("COO statement = %s", c)
	}
}

func TestDirector_TargetIsCalculated(t *testing.T) {
	in := data.DefaultInputs() // mean Vuln falls from 0.5583 to 0.4250
	c := brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), in, nil), "director")
	if strings.Contains(c, "50%") || !strings.Contains(c, "24%") || !strings.Contains(c, "$304.5k") {
		t.Errorf("Director brief = %s", c)
	}
	in.Vuln.Mode = in.Vuln.Min // no room left inside the estimated range
	c = brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), in, nil), "director")
	if strings.Contains(c, "With lower Vulnerability") {
		t.Errorf("Director brief offers an impossible target: %s", c)
	}
}

func TestBriefs_UseTheScenariosOwnControls(t *testing.T) {
	sc := data.DefaultScenario()
	sc.Threat.Controls = "offline backups, EDR"
	text := briefsText(briefs(sc, mostlyZeroRun(), data.DefaultInputs(), nil))
	for _, s := range []string{"DLP", "UEBA", "privileged"} {
		if strings.Contains(text, s) {
			t.Errorf("briefings mention %q, which is not in the scenario", s)
		}
	}
	if !strings.Contains(text, "offline backups, EDR") {
		t.Error("briefings do not mention the scenario's controls")
	}
}

func TestBriefs_BlankScenarioLeavesNoHoles(t *testing.T) {
	text := briefsText(briefs(data.Scenario{Name: "X"}, mostlyZeroRun(), data.DefaultInputs(), nil))
	for _, s := range []string{"against .", "under )", "on .", "controls: ."} {
		if strings.Contains(text, s) {
			t.Errorf("blank field leaves a hole: %q in\n%s", s, text)
		}
	}
}

func TestCFO_LeavesReserveAndDisclosureToFinance(t *testing.T) {
	c := brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), nil), "cfo")
	for _, s := range []string{"Reserve at least", "reserve floor", "as the threshold"} {
		if strings.Contains(c, s) {
			t.Errorf("CFO card sets policy: %q in %s", s, c)
		}
	}
}

func TestCFO_SecondaryShareIsCalculated(t *testing.T) {
	in := data.DefaultInputs() // 0.65 x $1.858M secondary against $430k primary
	c := brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), in, nil), "cfo")
	if !strings.Contains(c, "74%") {
		t.Errorf("CFO statement lacks the secondary share: %s", c)
	}
	in.PSE = 0
	c = brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), in, nil), "cfo")
	if !strings.Contains(c, "about 0%") {
		t.Errorf("CFO statement ignores P(secondary)=0: %s", c)
	}
}

func TestAnalyst_DescribesTheModelAsBuilt(t *testing.T) {
	c := brief(t, briefs(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), nil), "risk-analyst")
	for _, s := range []string{"(90% CI)", "PoA", "TCap", "2×"} {
		if strings.Contains(c, s) {
			t.Errorf("analyst card refers to %q, which the app does not provide", s)
		}
	}
	if !strings.Contains(c, "absolute limits") {
		t.Errorf("analyst card does not say how min and max are used: %s", c)
	}
}
