package ui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/content"
	"fairtui/data"
	"fairtui/store"
)

var keyTypes = map[string]tea.KeyType{
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"enter": tea.KeyEnter, "ctrl+u": tea.KeyCtrlU, "ctrl+e": tea.KeyCtrlE, "ctrl+d": tea.KeyCtrlD,
	"esc": tea.KeyEsc, "backspace": tea.KeyBackspace, "tab": tea.KeyTab, "pgdown": tea.KeyPgDown, "pgup": tea.KeyPgUp, "shift+tab": tea.KeyShiftTab,
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if t, ok := keyTypes[k]; ok {
			msg = tea.KeyMsg{Type: t}
		}
		next, _ := m.handleKey(msg)
		m = next.(Model)
	}
	return m
}

func inputsModel() Model {
	return Model{tab: tabInputs, width: 160, inputs: data.DefaultInputs(), input: newInput(), saves: newSaver()}
}

// enterValue replaces the selected field's value by typing.
func enterValue(m Model, text string) Model {
	return press(m, "enter", "ctrl+u", text, "enter")
}

func at(m Model, sel int) Model {
	m.sel = sel
	return m
}

func TestFuture_FirstSwitchCopiesCurrent(t *testing.T) {
	m := press(inputsModel(), "f")
	if !m.editFuture || m.future == nil || m.future.Inputs != m.inputs {
		t.Fatalf("f did not open a copy of current: %+v", m.future)
	}
	m = press(m, "f")
	if m.editFuture || m.future == nil {
		t.Error("second f should return to current and keep the future")
	}
}

func TestFuture_EditsLeaveCurrentAlone(t *testing.T) {
	m := press(inputsModel(), "f", "right")
	if m.inputs != data.DefaultInputs() || m.future.Inputs.TEF.Min == m.inputs.TEF.Min {
		t.Errorf("current %v, future %v", m.inputs.TEF, m.future.Inputs.TEF)
	}
}

func TestCurrent_EditsLeaveFutureAlone(t *testing.T) {
	m := press(inputsModel(), "f", "f", "right")
	if m.future.Inputs != data.DefaultInputs() || m.inputs == data.DefaultInputs() {
		t.Errorf("current %v, future %v", m.inputs.TEF, m.future.Inputs.TEF)
	}
}

func TestFuture_CostEntry(t *testing.T) {
	m := enterValue(at(press(inputsModel(), "f"), 15), "52,500")
	if m.future.AnnualCost != 52500 || !strings.Contains(m.viewInputs(), "$52,500") {
		t.Errorf("cost = %v", m.future.AnnualCost)
	}
	if m = press(m, "enter", "enter"); m.future.AnnualCost != 52500 {
		t.Errorf("reopening the editor changed the cost to %v", m.future.AnnualCost)
	}
	if m = enterValue(m, "abc"); m.future.AnnualCost != 52500 {
		t.Errorf("junk changed the cost to %v", m.future.AnnualCost)
	}
	if m = enterValue(m, "-5"); m.future.AnnualCost != 0 {
		t.Errorf("negative cost accepted: %v", m.future.AnnualCost)
	}
}

func TestFuture_ControlName(t *testing.T) {
	m := enterValue(at(press(inputsModel(), "f"), 14), "hardware keys")
	before := *m.future
	m = press(m, "left", "right")
	if m.future.Control != "hardware keys" || *m.future != before {
		t.Errorf("future = %+v", *m.future)
	}
}

func TestFuture_LeavingClampsSelection(t *testing.T) {
	if m := press(at(press(inputsModel(), "f"), 15), "f"); m.sel > 13 {
		t.Errorf("sel = %d is past the last current field", m.sel)
	}
}

func TestFuture_Reset(t *testing.T) {
	m := press(inputsModel(), "right", "f", "right")
	m.future.Control, m.future.AnnualCost = "keys", 10
	cur := m.inputs
	m = press(m, "ctrl+e", "ctrl+e")
	if m.inputs != cur || *m.future != (data.FutureState{Inputs: cur}) {
		t.Errorf("reset in future: current %+v, future %+v", m.inputs, *m.future)
	}
	if m = press(m, "f", "ctrl+e", "ctrl+e"); m.inputs != data.DefaultInputs() || m.future.Inputs != cur {
		t.Error("reset in current should leave future alone")
	}
}

func TestFuture_RemoveNeedsSecondX(t *testing.T) {
	m := press(inputsModel(), "f")
	if got := press(m, "x", "down", "x"); got.future == nil {
		t.Error("removed without two x presses in a row")
	}
	if got := press(m, "x", "4", "3", "x"); got.future == nil {
		t.Error("changing tabs did not disarm removal")
	}
	if got := press(m, "x"); got.future == nil || !strings.Contains(got.viewInputs(), "press x again to remove the future state") {
		t.Error("first x should only ask")
	}
	if got := press(m, "x", "x"); got.future != nil || got.editFuture {
		t.Error("second x did not remove the future state")
	}
	if got := press(m, "f", "x", "x"); got.future == nil {
		t.Error("x in current removed the future state")
	}
}

func TestFuture_RecordIsACopy(t *testing.T) {
	m := press(inputsModel(), "f")
	m.activeID = "a"
	rec := m.activeRecord()
	m.future.AnnualCost = 99
	if rec.Future == nil || rec.Future.AnnualCost != 0 {
		t.Error("a record being saved shares memory with the live future state")
	}
	m.loadRecord(rec)
	m.future.AnnualCost = 99
	if rec.Future.AnnualCost != 0 {
		t.Error("the loaded future state shares memory with its record")
	}
}

func TestLoadRecord_StartsInCurrent(t *testing.T) {
	m := press(inputsModel(), "f")
	m.loadRecord(store.Record{ID: "b", Inputs: data.DefaultInputs()})
	if m.editFuture || m.future != nil {
		t.Error("the previous scenario's future state is still open")
	}
}

func TestVulnerability_LimitedToOne(t *testing.T) {
	m := enterValue(at(inputsModel(), 5), "55")
	if m.inputs.Vuln.Max != 1 {
		t.Errorf("Vuln max = %v", m.inputs.Vuln.Max)
	}
}

func TestParseNum_RejectsNonFinite(t *testing.T) {
	for _, s := range []string{"nan", "inf", "-inf", "1e308k", "-1e308m"} {
		if v, ok := parseNum(s); ok {
			t.Errorf("parseNum(%q) = %v; a non-finite value cannot be saved", s, v)
		}
	}
}

func TestFuture_ViewMarksChanges(t *testing.T) {
	m := press(inputsModel(), "f", "down", "right")
	if v := m.viewInputs(); !strings.Contains(v, "[0.30]*") || !strings.Contains(v, "* differs from Current") {
		t.Errorf("changed value is not marked:\n%s", v)
	}
	if v := press(m, "f").viewInputs(); strings.Contains(v, "*") {
		t.Errorf("current shows change marks:\n%s", v)
	}
}

// ── running both states ──────────────────────────────────────────────────────

// plannedModel has the example inputs and a plan that lowers the most likely
// vulnerability from 55% to 35%.
func plannedModel(cost float64) Model {
	m := press(inputsModel(), "f")
	m.activeID = "a"
	m.future.Control, m.future.AnnualCost = "hardware keys", cost
	m.future.Inputs.Vuln.Mode = 0.35
	return m
}

func ran(m Model) Model {
	next, _ := m.Update(m.simCmd(1000)())
	return next.(Model)
}

func TestSim_RunsBothStates(t *testing.T) {
	msg := plannedModel(0).simCmd(1000)().(simDoneMsg)
	if msg.run.Stats.N != 1000 || msg.futureRun == nil || msg.futureRun.Stats.N != 1000 {
		t.Errorf("current N %d, future %v", msg.run.Stats.N, msg.futureRun)
	}
	if msg := inputsModel().simCmd(1000)().(simDoneMsg); msg.futureRun != nil {
		t.Error("ran a future state that does not exist")
	}
}

func TestSim_IdenticalStatesShowNoChange(t *testing.T) {
	c := ran(press(inputsModel(), "f")).comparison()
	if c == nil || c.Current != c.Future {
		t.Errorf("identical inputs show a change: %+v", c)
	}
}

func TestSim_LateResultForAnotherScenarioIsDropped(t *testing.T) {
	late := plannedModel(0).simCmd(1000)()
	m := inputsModel()
	m.activeID, m.running = "b", true
	next, cmd := m.Update(late)
	if got := next.(Model); got.run != nil || cmd != nil || !got.running {
		t.Errorf("late result: run %v, saved %v, running %v", got.run, cmd != nil, got.running)
	}
}

func TestComparison_HiddenAfterEdit(t *testing.T) {
	m := ran(plannedModel(50_000))
	if m.comparison() == nil {
		t.Fatal("no comparison after a run")
	}
	if press(at(m, 0), "right").comparison() != nil {
		t.Error("comparison still shown after editing future")
	}
	m = ran(plannedModel(50_000))
	if press(m, "f", "right").comparison() != nil {
		t.Error("comparison still shown after editing current")
	}
	m = ran(plannedModel(50_000))
	m.future.Control, m.future.AnnualCost = "other", 1
	if c := m.comparison(); c == nil || c.Control != "other" || c.AnnualCost != 1 {
		t.Errorf("name and cost need no new run: %+v", c)
	}
}

func assertView(t *testing.T, view string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(view, s) {
			t.Errorf("missing %q in\n%s", s, view)
		}
	}
}

func TestResults_ComparisonPanel(t *testing.T) {
	assertView(t, ran(plannedModel(50_000)).viewResults(),
		"current vs future", "hardware keys", "-$81.9k", "(-24%)", "$50.0k / yr", "net benefit", "$31.9k / yr")
	assertView(t, ran(plannedModel(100_000)).viewResults(), "net cost", "$18.1k / yr")
}

func TestResults_UnnamedControl(t *testing.T) {
	m := plannedModel(0)
	m.future.Control = ""
	assertView(t, ran(m).viewResults(), "planned control")
}

func TestResults_StaleComparison(t *testing.T) {
	v := press(at(ran(plannedModel(0)), 0), "right").viewResults()
	assertView(t, v, "Inputs changed since the last run. Press ctrl+R to compare.")
	if strings.Contains(v, "net benefit") {
		t.Error("stale figures are still shown")
	}
}

func TestResults_NoFuture(t *testing.T) {
	if v := ran(inputsModel()).viewResults(); strings.Contains(v, "current vs future") {
		t.Error("comparison shown without a future state")
	}
}

func TestResults_PointChangeMatchesShownPercentages(t *testing.T) {
	m := ran(plannedModel(0))
	m.run.Stats.N, m.run.Stats.Zeros = 1000, 815             // 18.5%, shown as 19%
	m.futureRun.Stats.N, m.futureRun.Stats.Zeros = 1000, 859 // 14.1%, shown as 14%
	assertView(t, m.viewResults(), "19%", "14%", "-5 pts")
}

func TestResults_ExplainsExactAndSimulated(t *testing.T) {
	assertView(t, ran(plannedModel(0)).viewResults(), content.ComparisonNote)
}

func TestStalePlan_ShownInExportsAndBriefing(t *testing.T) {
	m := press(at(ran(plannedModel(0)), 0), "right")
	m.width = 400 // wide enough that nothing is wrapped
	assertView(t, m.viewExport(), "## current vs future", content.StaleNotice)
	assertView(t, m.viewComms(), "its effect is not known yet")
}

func TestHelp_SaysWhatResetDoesToAPlan(t *testing.T) {
	assertView(t, inputsModel().helpView(), "future: back to current")
}

// A number too large to calculate with must not stop the scenario from saving.
func TestHugeNumber_ScenarioStillSaves(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for name, tc := range map[string]struct {
		sel  int
		text string
	}{
		"cost with suffix":  {15, "1e308k"},
		"loss with suffix":  {8, "1e308k"},
		"loss, no suffix":   {8, "1e308"},
		"loss, squares big": {8, "1e200"},
	} {
		m := plannedModel(50_000)
		m = ran(enterValue(at(m, tc.sel), tc.text))
		if msg := m.persistCmd()().(savedMsg); msg.err != nil {
			t.Errorf("%s: %s: %v", name, tc.text, msg.err)
		}
		if m.future.AnnualCost != 50_000 {
			t.Errorf("%s: cost changed to %v", name, m.future.AnnualCost)
		}
		m = press(m, "f") // the same value typed into Current
		if tc.sel == 8 {
			m = ran(enterValue(at(m, tc.sel), tc.text))
			if msg := m.persistCmd()().(savedMsg); msg.err != nil {
				t.Errorf("%s in current: %s: %v", name, tc.text, msg.err)
			}
		}
	}
}

func TestParseNum_AcceptsLargeRealAmounts(t *testing.T) {
	if v, ok := parseNum("$900,000,000m"); !ok || v != 9e14 {
		t.Errorf("got %v, %v", v, ok)
	}
}

// Opening a scenario starts its run, and deleting it leaves nothing to wait for.
func TestRunning_FollowsTheActiveScenario(t *testing.T) {
	m := inputsModel()
	m.loadRecord(store.Record{ID: "a", Inputs: data.DefaultInputs()})
	if !m.running {
		t.Error("opening a scenario does not show its run")
	}
	m = registerModel(t, "a")
	m.loadRecord(m.records[0])
	if m = press(m, "d", "d"); m.running || m.activeID != "" {
		t.Error("still waiting for a deleted scenario's run")
	}
}

func TestRecordBeingSaved_SharesNoScenarioData(t *testing.T) {
	sc := data.DefaultScenario()
	stored := store.Record{ID: "a", Scenario: sc, Inputs: data.DefaultInputs()}
	ok, tag := sc.Readiness[0].OK, sc.Asset.Regulated[len(sc.Asset.Regulated)-1]
	m := inputsModel()
	m.loadRecord(stored)
	saving := m.activeRecord()
	m.toggleReadiness("0")
	m.popup = newTagPicker(m, scenRegulated)
	m = press(m, "backspace", "SOX", "enter", "esc")
	for name, rec := range map[string]store.Record{"stored": stored, "being saved": saving} {
		if got := rec.Scenario; got.Readiness[0].OK != ok || got.Asset.Regulated[len(got.Asset.Regulated)-1] != tag {
			t.Errorf("a later edit changed the record %s", name)
		}
	}
	if m.scenario.Readiness[0].OK == ok || !slices.Contains(m.scenario.Asset.Regulated, "SOX") {
		t.Error("the edit was lost")
	}
}

func TestControlName_DoesNotWrapWhileTyping(t *testing.T) {
	for _, width := range []int{80, 100, 160} {
		m := at(press(inputsModel(), "f"), selControl)
		m.width = width
		view := press(m, "enter", "a much longer control name than fits").viewInputs()
		_, below, _ := strings.Cut(view, "control  [")
		if gap := strings.Count(strings.Split(below, "yearly cost")[0], "\n"); gap != 1 {
			t.Errorf("width %d: the name takes %d lines:\n%s", width, gap, view)
		}
	}
}
