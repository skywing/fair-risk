package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/data"
	"fairtui/store"
)

// registerModel lists saved scenarios, the last name given on top.
func registerModel(t *testing.T, names ...string) Model {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	m := inputsModel()
	m.tab, m.search, m.nameInput = tabRegister, newInput(), newInput()
	for _, n := range names {
		r, err := store.Save(store.NewRecord(n, nil))
		if err != nil {
			t.Fatal(err)
		}
		m.records = append([]store.Record{r}, m.records...)
	}
	return m
}

func update(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func pressCmd(m Model, key string) (Model, tea.Msg) {
	next, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	if cmd == nil {
		return next.(Model), nil
	}
	return next.(Model), cmd()
}

// resort makes the bottom scenario the most recently edited one.
func resort(t *testing.T, m Model) Model {
	t.Helper()
	r := m.records[len(m.records)-1]
	r.Scenario.Owner = "edited"
	r, err := store.Save(r)
	if err != nil {
		t.Fatal(err)
	}
	return update(m, savedMsg{rec: r})
}

func TestDelete_HitsTheScenarioThatWasAskedAbout(t *testing.T) {
	m := registerModel(t, "gamma", "beta", "alpha")
	m = press(m, "down", "d")
	assertView(t, m.viewRegister(), "press d again to delete 'beta'")
	m = resort(t, m)
	assertView(t, m.viewRegister(), "press d again to delete 'beta'")
	if _, msg := pressCmd(m, "d"); msg != (deletedMsg{id: "beta"}) {
		t.Errorf("second d gave %+v; want beta deleted", msg)
	}
}

func TestDelete_DisarmedByAnyOtherKey(t *testing.T) {
	for _, k := range []string{"tab", "shift+tab", "?", "ctrl+t", "2"} {
		m := press(registerModel(t, "alpha"), "d", k)
		m.showHelp, m.tab = false, tabRegister
		if _, msg := pressCmd(m, "d"); msg != nil {
			t.Errorf("d, %s, d deleted the scenario: %+v", k, msg)
		}
	}
}

func TestRename_HitsTheScenarioThatWasShown(t *testing.T) {
	m := registerModel(t, "gamma", "beta", "alpha")
	m = resort(t, press(m, "down", "r"))
	m = press(m, "ctrl+u", "Renamed")
	_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if msg, ok := cmd().(savedMsg); !ok || msg.err != nil || msg.rec.ID != "beta" || msg.rec.Name != "Renamed" {
		t.Errorf("renamed %+v", msg.rec)
	}
}

func TestRename_KeepsALongName(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := New()
	long := strings.Repeat("long name ", 8) + "end"
	m.records[0].Name = long
	m = press(m, "r")
	if got := m.nameInput.Value(); got != long {
		t.Errorf("the prompt holds %q", got)
	}
}

func TestCreate_SelectsTheNewScenario(t *testing.T) {
	m := registerModel(t, "alpha", "beta")
	m = press(m, "down")
	r, err := store.Save(store.NewRecord("new", nil))
	if err != nil {
		t.Fatal(err)
	}
	m = update(m, savedMsg{rec: r})
	if got := m.records[m.regSel].ID; got != "new" {
		t.Errorf("selected %q", got)
	}
}

func TestSaves_AnOlderSaveNeverReplacesANewerOne(t *testing.T) {
	m := registerModel(t, "alpha")
	m.loadRecord(m.records[0])
	m.scenario.Owner = "older"
	older := m.persistCmd()
	m.scenario.Owner = "newer"
	newer := m.persistCmd()
	newer()
	older()
	if r, err := store.Load("alpha"); err != nil || r.Scenario.Owner != "newer" {
		t.Errorf("owner on disk = %q, %v", r.Scenario.Owner, err)
	}
}

func TestDelete_ARunFinishingMeanwhileDoesNotBringItBack(t *testing.T) {
	m := registerModel(t, "alpha")
	m.loadRecord(m.records[0])
	run := m.simCmd(100)
	m = press(m, "d")
	next, del := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	next, save := next.(Model).Update(run())
	del()
	if save != nil {
		save()
	}
	if next.(Model).running {
		t.Error("still waiting for the deleted scenario's run")
	}
	if _, err := store.Load("alpha"); err == nil {
		t.Error("the deleted scenario is back on disk")
	}
}

func TestQuit_WritesPendingEdits(t *testing.T) {
	m := registerModel(t, "alpha")
	m.loadRecord(m.records[0])
	m.scenario.Owner = "last edit"
	m.persistCmd() // quitting can end the app before this runs
	if err := m.Flush(); err != nil {
		t.Fatal(err)
	}
	if r, _ := store.Load("alpha"); r.Scenario.Owner != "last edit" {
		t.Errorf("owner on disk = %q", r.Scenario.Owner)
	}
}

func TestSaveError_ShownOnEveryTabUntilASaveWorks(t *testing.T) {
	m := registerModel(t, "alpha")
	m.height, m.ready = 40, true
	m = update(m, savedMsg{rec: m.records[0], err: os.ErrPermission})
	other := store.Record{ID: "other"}
	m = update(update(m, savedMsg{rec: other, err: os.ErrPermission}), savedMsg{rec: other})
	for m.tab = range tabs {
		if !strings.Contains(m.footerView(), "not saved") {
			t.Errorf("tab %s does not show the failed save", tabs[m.tab])
		}
	}
	m = update(m, savedMsg{rec: m.records[0]})
	if strings.Contains(m.footerView(), "not saved") {
		t.Error("the error is still shown after a save worked")
	}
}

func TestSaveError_ShowsTheReasonNotThePath(t *testing.T) {
	m := inputsModel()
	m = update(m, savedMsg{rec: store.Record{ID: "a"}, err: &os.PathError{Op: "open", Path: strings.Repeat("/long", 40), Err: os.ErrPermission}})
	assertView(t, m.footerView(), "a not saved: "+os.ErrPermission.Error())
}

func TestEnter_KeepsTheExactEstimate(t *testing.T) {
	for sel, v := range map[int]float64{0: 0.004, 1: 0.1234567, 6: 1500, 8: 1_234_567} {
		m := at(inputsModel(), sel)
		f := m.fields()[sel]
		m.inputs.TEF, m.inputs.Primary = data.Factor{Mode: 0.5, Max: 1}, data.Factor{Mode: 2000, Max: 2e6}
		m.setField(f, v)
		if got := press(m, "enter", "enter"); got.getField(f) != v {
			t.Errorf("%s: Enter twice changed %v to %v", f.label, v, got.getField(f))
		}
	}
}

func TestSmallValues_AreNotShownAsZero(t *testing.T) {
	tef := fieldRef{group: "tef", kind: "plain"}
	for v, want := range map[float64]string{0.004: "0.004", 0.0123: "0.0123", 0.05: "0.05", 0.3: "0.30", 1.2: "1.20", 0: "0.00", 0.05 + 0.05 + 0.05: "0.15"} {
		if got := fmtField(tef, v); got != want {
			t.Errorf("%v shown as %q; want %q", v, got, want)
		}
	}
}

func TestReset_OnlyOnInputsAndOnlyWhenConfirmed(t *testing.T) {
	changed := data.DefaultInputs()
	changed.TEF.Mode = 0.9
	for tab := range tabs {
		m := inputsModel()
		m.tab, m.inputs = tab, changed
		if press(m, "ctrl+e").inputs != changed {
			t.Errorf("tab %s: one ctrl+e erased the estimates", tabs[tab])
		}
		if press(m, "ctrl+e", "right", "left", "ctrl+e").inputs == data.DefaultInputs() {
			t.Errorf("tab %s: another key did not cancel the reset", tabs[tab])
		}
		if got := press(m, "ctrl+e", "ctrl+e").inputs; (got == data.DefaultInputs()) != (tab == tabInputs) {
			t.Errorf("tab %s: inputs after ctrl+e twice = %v", tabs[tab], got.TEF)
		}
	}
	m := inputsModel()
	m.inputs = changed
	assertView(t, press(m, "ctrl+e").viewInputs(), "press ctrl+e again")
}

func TestCtrlC_QuitsFromEverywhere(t *testing.T) {
	m := registerModel(t, "alpha")
	for name, m := range map[string]Model{
		"help": press(m, "?"), "search": press(m, "/"), "prompt": press(m, "n"), "editing": press(inputsModel(), "enter"),
	} {
		_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd == nil || cmd() != tea.Quit() {
			t.Errorf("%s: ctrl+c does not quit", name)
		}
	}
}

func TestRejectedNumber_SaysSo(t *testing.T) {
	m := enterValue(inputsModel(), "1.5b")
	assertView(t, m.footerView(), "1.5b", "not a number")
	if strings.Contains(press(m, "down").footerView(), "1.5b") {
		t.Error("the message stays after the next key")
	}
}

// Opening and launching run the simulation, which must not look like an edit
// or replace a full run with a smaller one.
func TestLaunch_KeepsModifiedAndRunSize(t *testing.T) {
	m := registerModel(t, "alpha")
	before := m.records[0].ModifiedAt
	time.Sleep(5 * time.Millisecond)
	m = New()
	_, save := m.Update(m.Init()())
	save()
	r, err := store.Load("alpha")
	if err != nil || !r.ModifiedAt.Equal(before) || r.Results == nil || r.Results.N != 20000 {
		t.Errorf("modified %v (was %v), results %+v, %v", r.ModifiedAt, before, r.Results, err)
	}
}

func TestLaunch_CopiedFileLeavesTheOriginalAlone(t *testing.T) {
	registerModel(t, "original")
	dir, err := store.Dir()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "original.json"))
	if err != nil {
		t.Fatal(err)
	}
	newer := strings.Replace(strings.ReplaceAll(string(b), `"name": "original"`, `"name": "theirs"`), `"modified_at": "20`, `"modified_at": "21`, 1)
	if err := os.WriteFile(filepath.Join(dir, "copy.json"), []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}
	m := New()
	_, save := m.Update(m.Init()())
	save()
	if m.activeID != "copy" {
		t.Fatalf("opened %q", m.activeID)
	}
	if after, _ := os.ReadFile(filepath.Join(dir, "original.json")); string(after) != string(b) {
		t.Error("launching with a copied file changed the original")
	}
}
