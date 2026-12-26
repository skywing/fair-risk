package content

import (
	"strings"
	"testing"

	"fairtui/data"
	"fairtui/engine"
)

func cardsText(cards []Card) string {
	var b strings.Builder
	for _, c := range cards {
		b.WriteString(c.MetricLabel + " " + c.MetricValue + " " + c.Statement + "\n")
	}
	return b.String()
}

func card(t *testing.T, cards []Card, role string) Card {
	t.Helper()
	for _, c := range cards {
		if strings.HasPrefix(c.Role, role) {
			return c
		}
	}
	t.Fatalf("no %s card", role)
	return Card{}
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

func TestCards_FiguresAreAnnualWhateverTheHorizon(t *testing.T) {
	sc := data.DefaultScenario()
	a := cardsText(Cards(sc, mostlyZeroRun(), data.DefaultInputs(), nil))
	sc.Horizon = "36 months"
	if b := cardsText(Cards(sc, mostlyZeroRun(), data.DefaultInputs(), nil)); a != b {
		t.Error("briefings attach one-year figures to the selected horizon")
	}
}

func TestCOO_ReportsLossYears(t *testing.T) {
	c := card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), nil), "COO")
	if strings.Contains(c.Statement, "$0") || !strings.Contains(c.Statement, "$3.00M") {
		t.Errorf("COO statement should use loss-year figures: %s", c.Statement)
	}
}

func TestCOO_NoLossYears(t *testing.T) {
	run := &engine.RunResult{Losses: []float64{0, 0}, Stats: engine.Stats{N: 2, Zeros: 2}}
	c := card(t, Cards(data.DefaultScenario(), run, data.DefaultInputs(), nil), "COO")
	if !strings.Contains(c.Statement, "No simulated year had a loss") {
		t.Errorf("COO statement = %s", c.Statement)
	}
}

func TestDirector_TargetIsCalculated(t *testing.T) {
	in := data.DefaultInputs() // mean Vuln falls from 0.5583 to 0.4250
	c := card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), in, nil), "Director")
	if strings.Contains(c.Statement, "50%") || !strings.Contains(c.Statement, "24%") || !strings.Contains(c.MetricValue, "$304.5k") {
		t.Errorf("Director card = %q %q", c.MetricValue, c.Statement)
	}
	in.Vuln.Mode = in.Vuln.Min // no room left inside the estimated range
	c = card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), in, nil), "Director")
	if strings.Contains(c.MetricValue, "→") {
		t.Errorf("Director card offers an impossible target: %q %q", c.MetricValue, c.Statement)
	}
}

func TestCards_UseTheScenariosOwnControls(t *testing.T) {
	sc := data.DefaultScenario()
	sc.Threat.Controls = "offline backups, EDR"
	text := cardsText(Cards(sc, mostlyZeroRun(), data.DefaultInputs(), nil))
	for _, s := range []string{"DLP", "UEBA", "privileged"} {
		if strings.Contains(text, s) {
			t.Errorf("briefings mention %q, which is not in the scenario", s)
		}
	}
	if !strings.Contains(text, "offline backups, EDR") {
		t.Error("briefings do not mention the scenario's controls")
	}
}

func TestCards_BlankScenarioLeavesNoHoles(t *testing.T) {
	text := cardsText(Cards(data.Scenario{Name: "X"}, nil, data.DefaultInputs(), nil))
	for _, s := range []string{"against .", "under )", "on .", "controls: ."} {
		if strings.Contains(text, s) {
			t.Errorf("blank field leaves a hole: %q in\n%s", s, text)
		}
	}
}

func TestCFO_LeavesReserveAndDisclosureToFinance(t *testing.T) {
	c := card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), nil), "CFO")
	text := c.MetricLabel + " " + c.Statement
	for _, s := range []string{"Reserve at least", "reserve floor", "as the threshold"} {
		if strings.Contains(text, s) {
			t.Errorf("CFO card sets policy: %q in %s", s, text)
		}
	}
}

func TestCFO_SecondaryShareIsCalculated(t *testing.T) {
	in := data.DefaultInputs() // 0.65 x $1.858M secondary against $430k primary
	c := card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), in, nil), "CFO")
	if !strings.Contains(c.Statement, "74%") {
		t.Errorf("CFO statement lacks the secondary share: %s", c.Statement)
	}
	in.PSE = 0
	c = card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), in, nil), "CFO")
	if !strings.Contains(c.Statement, "about 0%") {
		t.Errorf("CFO statement ignores P(secondary)=0: %s", c.Statement)
	}
}

func TestAnalyst_DescribesTheModelAsBuilt(t *testing.T) {
	c := card(t, Cards(data.DefaultScenario(), mostlyZeroRun(), data.DefaultInputs(), nil), "Risk Analyst · FAIR")
	for _, s := range []string{"(90% CI)", "PoA", "TCap", "2×"} {
		if strings.Contains(c.Statement, s) {
			t.Errorf("analyst card refers to %q, which the app does not provide", s)
		}
	}
	if !strings.Contains(c.Statement, "absolute limits") {
		t.Errorf("analyst card does not say how min and max are used: %s", c.Statement)
	}
}
