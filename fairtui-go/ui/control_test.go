package ui

import (
	"slices"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
	"fairtui/store"
)

func openControls(t *testing.T, controls string, others ...string) Model {
	t.Helper()
	m := scenarioModel("")
	m.listDir = t.TempDir()
	m.sel = slices.IndexFunc(m.scenarioFields(), func(f scenField) bool { return f.key == "threat.controls" })
	m.scenario.Threat.Controls = controls
	for _, o := range others {
		m.records = append(m.records, store.Record{Scenario: data.Scenario{Threat: data.Threat{Controls: o}}})
	}
	m.vp.Width, m.vp.Height = m.width, m.height-3
	m = press(m, "enter")
	if m.popup == nil {
		t.Fatal("enter on the controls did not open the list")
	}
	return m
}

func TestControls_Tags(t *testing.T) {
	const old = "DLP (partial), UEBA (alerting), MFA, RBAC"
	for name, tc := range map[string]struct {
		from string
		keys []string
		want string
	}{
		"first tag":                    {"", []string{"enter"}, "MFA"},
		"adds to old text":             {old, []string{"siem", "enter"}, old + ", SIEM"},
		"unticks a listed value":       {old, []string{"mfa", "enter"}, "DLP (partial), UEBA (alerting), RBAC"},
		"swaps a note for the control": {old, []string{"dlp (partial)", "enter", "dlp", "enter"}, "UEBA (alerting), MFA, RBAC, DLP"},
		"own value with a note":        {"MFA", []string{"EDR (Windows, Mac)", "enter", "enter"}, "MFA, EDR (Windows, Mac)"},
		"a note keeps its comma":       {"EDR (Windows, Mac), MFA", []string{"backspace"}, "EDR (Windows, Mac)"},
		"comma cannot be typed":        {"", []string{"a, b", "enter", "enter"}, "a / b"},
		"only a comma":                 {"MFA", []string{",", "enter"}, "MFA"},
		"bracket left open":            {"DLP (partial, MFA", []string{"backspace"}, "DLP (partial"},
		"stray closing bracket":        {"a), b (c, d)", []string{"backspace"}, "a)"},
		"looking changes nothing":      {" one,two ,", []string{"down", "esc"}, " one,two ,"},
	} {
		m := press(openControls(t, tc.from), tc.keys...)
		if got := m.scenario.Threat.Controls; got != tc.want {
			t.Errorf("%s: controls = %q; want %q", name, got, tc.want)
		}
	}
}

func TestControls_View(t *testing.T) {
	m := openControls(t, "DLP (partial), MFA", "Badge check", "MFA")
	assertView(t, ansi.Strip(m.popup.view(m)), "Controls · 2 tags", "▸ ✓ Protect", "NIST CSF 2.0 PR.AA", "esc close")
	if m = press(m, "badge", "enter"); m.scenario.Threat.Controls != "DLP (partial), MFA, Badge check" {
		t.Errorf("controls = %q", m.scenario.Threat.Controls)
	}
	m = press(m, "esc")
	assertView(t, ansi.Strip(m.viewScenario()), "[DLP (partial)] [MFA] [Badge check]")
}
