package data

import "testing"

func TestDefaultInputs_Invariants(t *testing.T) {
	in := DefaultInputs()

	check := func(name string, f Factor) {
		t.Helper()
		if f.Min < 0 {
			t.Errorf("%s.Min < 0: %v", name, f.Min)
		}
		if f.Min > f.Mode {
			t.Errorf("%s.Min > Mode: %v > %v", name, f.Min, f.Mode)
		}
		if f.Mode > f.Max {
			t.Errorf("%s.Mode > Max: %v > %v", name, f.Mode, f.Max)
		}
		if f.Label == "" {
			t.Errorf("%s.Label is empty", name)
		}
	}

	check("TEF", in.TEF)
	check("Vuln", in.Vuln)
	check("Primary", in.Primary)
	check("Secondary", in.Secondary)

	if in.PSE < 0 || in.PSE > 1 {
		t.Errorf("PSE = %v; want in [0,1]", in.PSE)
	}
	if in.Lambda < 1 {
		t.Errorf("Lambda = %v; want >= 1", in.Lambda)
	}
}

func TestDefaultDrivers_Invariants(t *testing.T) {
	d := DefaultDrivers()
	drivers := []struct {
		name string
		drv  Driver
	}{
		{"Contact", d.Contact},
		{"PoA", d.PoA},
		{"TCap", d.TCap},
		{"RS", d.RS},
	}
	for _, td := range drivers {
		if td.drv.Min > td.drv.Mode {
			t.Errorf("%s.Min > Mode: %v > %v", td.name, td.drv.Min, td.drv.Mode)
		}
		if td.drv.Mode > td.drv.Max {
			t.Errorf("%s.Mode > Max: %v > %v", td.name, td.drv.Mode, td.drv.Max)
		}
		if td.drv.Label == "" {
			t.Errorf("%s.Label is empty", td.name)
		}
	}
}

func TestDefaultScenario_Fields(t *testing.T) {
	sc := DefaultScenario()
	if sc.ID == "" {
		t.Error("Scenario.ID is empty")
	}
	if sc.Name == "" {
		t.Error("Scenario.Name is empty")
	}
	if sc.Asset.Records <= 0 {
		t.Errorf("Scenario.Asset.Records = %d; want > 0", sc.Asset.Records)
	}
	if len(sc.Asset.Regulated) == 0 {
		t.Error("Scenario.Asset.Regulated is empty")
	}
	if len(sc.Readiness) == 0 {
		t.Error("Scenario.Readiness is empty")
	}
	if sc.Horizon == "" {
		t.Error("Scenario.Horizon is empty")
	}
}

func TestRegister_NonEmpty(t *testing.T) {
	rows := Register()
	if len(rows) == 0 {
		t.Fatal("Register() returned no rows")
	}
	for _, r := range rows {
		if r.ID == "" {
			t.Errorf("RiskRow has empty ID: %+v", r)
		}
		if r.Name == "" {
			t.Errorf("RiskRow %s has empty Name", r.ID)
		}
		if r.ALE < 0 {
			t.Errorf("RiskRow %s has negative ALE: %v", r.ID, r.ALE)
		}
	}
}

func TestThemes_Complete(t *testing.T) {
	for _, name := range ThemeOrder {
		th, ok := Themes[name]
		if !ok {
			t.Errorf("ThemeOrder entry %q not in Themes map", name)
			continue
		}
		requiredColors := []string{"bg", "text", "blue", "green", "red"}
		for _, c := range requiredColors {
			if th.Colors[c] == "" {
				t.Errorf("theme %q missing color %q", name, c)
			}
		}
	}
}
