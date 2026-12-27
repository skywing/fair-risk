// Package ui implements the Bubble Tea model, update loop, and views.
package ui

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"fairtui/data"
	"fairtui/engine"
	"fairtui/store"
)

var (
	tabs      = []string{"register", "scenario", "inputs", "simulate", "results", "heatmap", "communication", "export"}
	tabGlyphs = []string{"≡", "◆", "◇", "◈", "✦", "▦", "✉", "↗"}
)

// Tab indices, in the order of tabs.
const (
	tabRegister = 0
	tabScenario = 1
	tabInputs   = 2
	tabSimulate = 3
	tabResults  = 4
	tabHeatmap  = 5
	tabComms    = 6
	tabExport   = 7
)

// simDoneMsg is delivered when a Monte Carlo run finishes.
type simDoneMsg struct {
	id      string // the scenario that was run
	inputs  data.Inputs
	run     engine.RunResult
	tornado []engine.SensRow

	futureInputs *data.Inputs // nil when there was no future state
	futureRun    *engine.RunResult
}

// savedMsg / deletedMsg report the outcome of an async store write.
type savedMsg struct {
	rec store.Record
	err error
}
type deletedMsg struct {
	id        string
	wasActive bool
	err       error
}

// Model is the full application state.
type Model struct {
	width, height int
	ready         bool
	tab           int

	scenario data.Scenario
	inputs   data.Inputs
	drivers  data.Drivers

	future     *data.FutureState // planned state; nil when there is none
	editFuture bool              // the Inputs tab is showing the future state

	armed   string // key that must be pressed again to confirm; any other key cancels
	armedID string // the scenario that key acts on
	notice  string // a problem, in the footer until the next key
	done    string // a success, shown the same way

	popup popup // the open picker; nil when none is

	saves    *saver
	saveErrs map[string]error // last failed save by scenario ID; copied, never changed in place

	run     *engine.RunResult
	tornado []engine.SensRow
	running bool

	futureRun       *engine.RunResult
	runInputs       data.Inputs  // the inputs behind run
	runFutureInputs *data.Inputs // the inputs behind futureRun

	themeIdx   int
	iterations int

	sel     int  // selected field index on the inputs / scenario tab
	editing bool // a text/number field is being typed into
	input   textinput.Model

	narrative       textarea.Model // used in place of input for the narrative
	narrativeScroll int            // where the tab was scrolled to before editing it
	vp              viewport.Model
	showHelp        bool

	// risk register (scenario store)
	storeDir      string
	homeDir       string // the app's own folder; "" when there is no home folder
	settings      store.Settings
	settingsErr   error          // why the settings could not be read
	role          int            // the role shown on the Communication tab
	allRoles      bool           // it shows every role instead
	listDir       string         // the user's own lookup lists; "" when there is no home folder
	records       []store.Record // saved scenarios, newest-modified first
	unreadable    []string       // store files that could not be read at startup
	activeID      string         // ID of the scenario currently loaded; "" if none
	regSel        int            // selected row on the register screen
	search        textinput.Model
	searchFocused bool
	nameInput     textinput.Model
	regPrompt     string // "", "new", or "rename"
	renameID      string // the scenario being renamed
	status        string // transient feedback line on the register screen
}

func newInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = "› "
	ti.CharLimit = 0 // no limit — long fields must not truncate
	return ti
}

// New constructs the initial model, loading (or seeding) the scenario store and
// landing on the register screen.
func New() Model {
	ti := newInput()

	search := textinput.New()
	search.Prompt = "search ▸ "
	search.CharLimit = 48

	nameInput := textinput.New()
	nameInput.Prompt = "name ▸ "

	vp := viewport.New(80, 20)

	m := Model{
		iterations: 20000,
		input:      ti,
		search:     search,
		nameInput:  nameInput,
		vp:         vp,
		running:    true,
		saves:      newSaver(),
	}

	if dir, err := store.Dir(); err != nil {
		m.status = "store unavailable: " + err.Error()
	} else {
		m.storeDir = dir
	}
	if dir, err := store.ListDir(); err == nil {
		m.listDir = dir
	}
	if dir, err := store.HomeDir(); err == nil {
		m.homeDir = dir
	}
	m.loadSettings()

	recs, unreadable, err := store.List()
	if err != nil {
		m.status = "store unavailable: " + err.Error()
	}
	m.unreadable = unreadable
	if len(recs) == 0 {
		seed := store.SeedFromDefault()
		if saved, err := store.Save(seed); err == nil {
			recs = []store.Record{saved}
		} else {
			recs = []store.Record{seed}
			m.saveErrs = map[string]error{seed.ID: err}
		}
	}
	m.records = recs

	// Load the most-recent record as the active scenario so the other tabs and
	// the initial simulation have data even though we open on the register.
	m.loadRecord(recs[0])
	m.tab = tabRegister

	return m
}

// Init runs the simulation so every tab has data.
func (m Model) Init() tea.Cmd {
	return m.simCmd(m.iterations)
}

// simCmd runs the active scenario as it is now; later edits do not affect it.
func (m Model) simCmd(n int) tea.Cmd {
	msg := simDoneMsg{id: m.activeID, inputs: m.inputs}
	if m.future != nil {
		in := m.future.Inputs
		msg.futureInputs = &in
	}
	return func() tea.Msg {
		msg.run = engine.RunMonteCarlo(msg.inputs, n)
		msg.tornado = engine.RunSensitivity(msg.inputs, min(5000, n))
		if msg.futureInputs != nil {
			// Unchanged inputs share one run, so chance alone never shows a change.
			fr := msg.run
			if *msg.futureInputs != msg.inputs {
				fr = engine.RunMonteCarlo(*msg.futureInputs, n)
			}
			msg.futureRun = &fr
		}
		return msg
	}
}

func (m Model) pal() map[string]string {
	return data.Themes[data.ThemeOrder[m.themeIdx]].Colors
}

// ── update ───────────────────────────────────────────────────────────────────

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	msg = namedKey(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		h := m.height - 3
		if h < 1 {
			h = 1
		}
		m.vp.Width = m.width
		m.vp.Height = h
		m.syncViewport()
		return m, nil

	case simDoneMsg:
		if msg.id != m.activeID { // another scenario was opened during the run
			return m, nil
		}
		m.running = false
		r := msg.run
		m.run = &r
		m.tornado = msg.tornado
		m.runInputs = msg.inputs
		m.futureRun = msg.futureRun
		m.runFutureInputs = msg.futureInputs
		m.syncViewport()
		// Fold the fresh results into the active record so the register shows ALE.
		return m, m.persistCmd()

	case savedMsg:
		m.setSaveErr(msg.rec.ID, msg.err)
		if msg.err == nil {
			m.upsertRecord(msg.rec)
			m.status = "saved · " + time.Now().Format("15:04:05")
		}
		m.syncViewport()
		return m, nil

	case deletedMsg:
		var cmd tea.Cmd
		if msg.err != nil {
			m.status = "delete failed: " + msg.err.Error()
			if msg.wasActive && m.activeID == "" { // still there, so keep saving it
				m.activeID = msg.id
				cmd = m.persistCmd()
			}
		} else {
			m.setSaveErr(msg.id, nil)
			m.removeRecord(msg.id)
			m.status = "deleted"
		}
		m.syncViewport()
		return m, cmd

	case copiedMsg:
		m.copied(msg)
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	m.notice, m.done = "", ""
	if m.armed != "" && k != m.armed {
		m.armed = ""
		m.syncViewport()
	}

	if m.showHelp {
		if k == "?" || k == "esc" || k == "q" {
			m.showHelp = false
		}
		return m, nil
	}

	if m.popup != nil {
		return m.popup.key(m, msg)
	}

	if m.editing {
		switch k {
		case "enter":
			m.commitActiveEdit()
			m.stopEditing()
			return m, m.persistCmd()
		case "esc":
			m.stopEditing()
			return m, nil
		}
		var cmd tea.Cmd
		if m.editingNarrative() {
			m.narrative, cmd = m.narrative.Update(msg)
		} else {
			m.input, cmd = m.input.Update(msg)
		}
		m.syncViewport() // re-render so the typed text shows live in the cell
		return m, cmd
	}

	// While the register screen is in a text-entry mode (search box or name
	// prompt), keystrokes feed the field instead of triggering global shortcuts.
	if m.tab == tabRegister && (m.regPrompt != "" || m.searchFocused) {
		return m.handleRegisterText(msg)
	}

	switch k {
	case "q":
		return m, tea.Quit
	case "?":
		m.showHelp = true
		return m, nil
	case "1", "2", "3", "4", "5", "6", "7", "8":
		m.tab = int(k[0] - '1')
		m.sel = 0
		m.vp.GotoTop()
		m.syncViewport()
		return m, nil
	case "tab":
		m.tab = (m.tab + 1) % len(tabs)
		m.sel = 0
		m.vp.GotoTop()
		m.syncViewport()
		return m, nil
	case "shift+tab":
		m.tab = (m.tab - 1 + len(tabs)) % len(tabs)
		m.sel = 0
		m.vp.GotoTop()
		m.syncViewport()
		return m, nil
	case "ctrl+r":
		if !m.running {
			m.running = true
			m.tab = tabSimulate
			m.syncViewport()
			return m, m.simCmd(m.iterations)
		}
		return m, nil
	case "ctrl+t":
		m.themeIdx = (m.themeIdx + 1) % len(data.ThemeOrder)
		m.syncViewport()
		return m, nil
	}

	switch m.tab {
	case tabRegister:
		if mm, cmd, handled := m.handleRegisterKey(k); handled {
			return mm, cmd
		}
	case tabScenario:
		if mm, cmd, handled := m.handleScenarioKey(k); handled {
			return mm, cmd
		}
	case tabInputs: // field nav + stepping
		fields := m.fields()
		switch k {
		case "f":
			cmd := m.toggleFuture()
			m.syncViewport()
			return m, cmd
		case "ctrl+e":
			cmd := m.resetInputs()
			m.syncViewport()
			return m, cmd
		case "x":
			if !m.editFuture {
				return m, nil
			}
			cmd := m.removeFuture()
			m.syncViewport()
			return m, cmd
		case "up", "k":
			if m.sel > 0 {
				m.sel--
			}
			m.syncViewport()
			return m, nil
		case "down", "j":
			if m.sel < len(fields)-1 {
				m.sel++
			}
			m.syncViewport()
			return m, nil
		case "left", "h":
			f := fields[m.sel]
			m.setField(f, m.getField(f)-f.step)
			m.syncViewport()
			return m, m.persistCmd()
		case "right", "l":
			f := fields[m.sel]
			m.setField(f, m.getField(f)+f.step)
			m.syncViewport()
			return m, m.persistCmd()
		case "enter":
			f := fields[m.sel]
			m.input.Width = 14
			if f.group == "control" {
				m.input.Width = min(24, max(8, m.colInner(2)-16)) // the rest of the row takes 16
				m.input.SetValue(m.future.Control)
			} else { // the exact value, so closing without a change keeps it
				m.input.SetValue(strconv.FormatFloat(m.getField(f), 'f', -1, 64))
			}
			m.input.Focus()
			m.input.CursorEnd()
			m.editing = true
			m.syncViewport()
			return m, nil
		}
	case tabComms:
		if mm, cmd, handled := m.handleBriefKey(k); handled {
			return mm, cmd
		}
	}

	switch m.tab {
	case tabRegister, tabScenario, tabInputs:
	default: // other tabs: scroll
		switch k {
		case "up", "k":
			m.vp.LineUp(1)
			return m, nil
		case "down", "j":
			m.vp.LineDown(1)
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m *Model) syncViewport() {
	if !m.ready {
		return
	}
	narrative := m.editingNarrative()
	if narrative {
		m.fitNarrative()
	}
	m.vp.SetContent(m.renderTab())
	if narrative {
		m.showNarrative()
	}
}

// stopEditing closes the text input without saving it.
func (m *Model) stopEditing() {
	narrative := m.editingNarrative()
	m.editing = false
	m.input.Blur()
	m.syncViewport()
	if narrative {
		m.vp.SetYOffset(m.narrativeScroll)
	}
}

// ── register screen: state + actions ─────────────────────────────────────────

// filteredRecords applies the current search query (case-insensitive substring
// over name, id, owner, asset, threat community, and regulated tags).
func (m Model) filteredRecords() []store.Record {
	q := strings.ToLower(strings.TrimSpace(m.search.Value()))
	if q == "" {
		return m.records
	}
	var out []store.Record
	for _, r := range m.records {
		if recordMatches(r, q) {
			out = append(out, r)
		}
	}
	return out
}

func recordMatches(r store.Record, q string) bool {
	hay := strings.ToLower(strings.Join([]string{
		r.Name, r.ID, r.Scenario.Owner, r.Scenario.Asset.Name,
		r.Scenario.Threat.Community, strings.Join(r.Scenario.Asset.Regulated, " "),
	}, " "))
	return strings.Contains(hay, q)
}

// handleRegisterText feeds keystrokes to the search box or the new/rename
// prompt while one of them is focused.
func (m Model) handleRegisterText(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if m.regPrompt != "" {
		switch k {
		case "enter":
			return m, m.commitPrompt(strings.TrimSpace(m.nameInput.Value()))
		case "esc":
			m.regPrompt = ""
			m.nameInput.Blur()
			m.syncViewport()
			return m, nil
		}
		var cmd tea.Cmd
		m.nameInput, cmd = m.nameInput.Update(msg)
		m.syncViewport()
		return m, cmd
	}
	// search box focused
	switch k {
	case "enter", "esc":
		m.searchFocused = false
		m.search.Blur()
		m.regSel = 0
		m.syncViewport()
		return m, nil
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	m.regSel = 0
	m.syncViewport()
	return m, cmd
}

// handleRegisterKey processes list navigation and actions on the register
// screen. The bool reports whether the key was consumed.
func (m Model) handleRegisterKey(k string) (tea.Model, tea.Cmd, bool) {
	recs := m.filteredRecords()
	switch k {
	case "/":
		m.searchFocused = true
		m.search.Focus()
		m.search.CursorEnd()
		m.syncViewport()
		return m, nil, true
	case "up", "k":
		if m.regSel > 0 {
			m.regSel--
		}
		m.syncViewport()
		return m, nil, true
	case "down", "j":
		if m.regSel < len(recs)-1 {
			m.regSel++
		}
		m.syncViewport()
		return m, nil, true
	case "enter":
		if m.regSel < len(recs) {
			full, err := m.saves.current(recs[m.regSel].ID)
			if err != nil {
				m.status = "open failed: " + err.Error()
				m.syncViewport()
				return m, nil, true
			}
			m.loadRecord(full)
			m.tab = tabScenario
			m.vp.GotoTop()
			m.syncViewport()
			return m, m.simCmd(m.iterations), true
		}
		return m, nil, true
	case "n":
		m.regPrompt = "new"
		m.nameInput.SetValue("")
		m.nameInput.Focus()
		m.syncViewport()
		return m, nil, true
	case "r":
		if m.regSel < len(recs) {
			m.regPrompt = "rename"
			m.renameID = recs[m.regSel].ID
			m.nameInput.SetValue(recs[m.regSel].Name)
			m.nameInput.Focus()
			m.nameInput.CursorEnd()
			m.syncViewport()
		}
		return m, nil, true
	case "d":
		if m.regSel < len(recs) {
			if m.armed == "d" {
				m.armed = ""
				active := m.armedID == m.activeID
				if active {
					m.activeID = "" // nothing may write the file again
					m.running = false
				}
				m.syncViewport()
				return m, m.deleteCmd(m.armedID, active), true
			}
			m.armed, m.armedID = "d", recs[m.regSel].ID
			m.syncViewport()
		}
		return m, nil, true
	}
	return m, nil, false
}

// loadRecord makes a stored record the active scenario. The caller is expected
// to fire a fresh simulation so the downstream tabs reflect it.
func (m *Model) loadRecord(rec store.Record) {
	m.activeID = rec.ID
	m.running = true
	m.scenario = copyScenario(rec.Scenario)
	m.inputs = rec.Inputs
	m.drivers = rec.Drivers
	m.future = copyFuture(rec.Future)
	m.editFuture = false
	m.run = nil
	m.futureRun = nil
	m.runFutureInputs = nil
	m.tornado = nil
	m.sel = 0
}

// commitPrompt finishes a new/rename name entry.
func (m *Model) commitPrompt(name string) tea.Cmd {
	mode := m.regPrompt
	m.regPrompt = ""
	m.nameInput.Blur()
	if name == "" {
		m.syncViewport()
		return nil
	}
	switch mode {
	case "new":
		rec := store.NewRecord(name, m.records)
		m.loadRecord(rec)
		m.tab = tabScenario
		m.vp.GotoTop()
		m.syncViewport()
		return tea.Batch(m.persistCmd(), m.simCmd(m.iterations))
	case "rename":
		if m.renameID == m.activeID {
			m.scenario.Name = name
			m.syncViewport()
			return m.persistCmd()
		}
		rec, err := m.saves.current(m.renameID)
		if err != nil {
			m.status = "rename failed: " + err.Error()
			break
		}
		rec.Name = name
		rec.Scenario.Name = name
		m.syncViewport()
		return m.saves.queue(rec)
	}
	m.syncViewport()
	return nil
}

// Flush writes edits that are still waiting. Call it after the program ends,
// which can happen before queued saves have run.
func (m Model) Flush() error { return m.saves.flush() }

func (m *Model) setSaveErr(id string, err error) {
	errs := maps.Clone(m.saveErrs)
	if errs == nil {
		errs = map[string]error{}
	}
	delete(errs, id)
	if err != nil {
		errs[id] = err
	}
	m.saveErrs = errs
}

// persistCmd writes the active scenario to disk asynchronously. No-op when no
// scenario is loaded (e.g. just after deleting the active one).
func (m Model) persistCmd() tea.Cmd {
	if m.activeID == "" {
		return nil
	}
	return m.saves.queue(m.activeRecord())
}

// copyScenario keeps the live scenario's lists separate from records that are
// being saved in the background.
func copyScenario(sc data.Scenario) data.Scenario {
	sc.Readiness = slices.Clone(sc.Readiness)
	sc.Asset.Regulated = slices.Clone(sc.Asset.Regulated)
	return sc
}

// activeRecord assembles a store.Record from the current in-memory state,
// preserving the existing CreatedAt/Name from the known record metadata.
func (m Model) activeRecord() store.Record {
	var rec store.Record
	for _, r := range m.records {
		if r.ID == m.activeID {
			rec = r
			break
		}
	}
	rec.ID = m.activeID
	// The register display name tracks the (editable) scenario name.
	if strings.TrimSpace(m.scenario.Name) != "" {
		rec.Name = m.scenario.Name
	} else if rec.Name == "" {
		rec.Name = m.scenario.ID
	}
	rec.Scenario = copyScenario(m.scenario)
	rec.Inputs = m.inputs
	rec.Drivers = m.drivers
	rec.Future = copyFuture(m.future)
	if m.run != nil {
		rec.Results = store.SummarizeStats(m.run.Stats)
	}
	return rec
}

func (m Model) deleteCmd(id string, wasActive bool) tea.Cmd {
	return func() tea.Msg {
		return deletedMsg{id: id, wasActive: wasActive, err: m.saves.delete(id)}
	}
}

// upsertRecord keeps the selection on the same scenario, or moves it to a new one.
func (m *Model) upsertRecord(rec store.Record) {
	selected := m.selectedID()
	if i := slices.IndexFunc(m.records, func(r store.Record) bool { return r.ID == rec.ID }); i < 0 {
		m.records = append(m.records, rec)
		selected = rec.ID
	} else if !rec.ModifiedAt.Before(m.records[i].ModifiedAt) { // save messages can arrive out of order
		m.records[i] = rec
	}
	sort.SliceStable(m.records, func(a, b int) bool { return m.records[a].ModifiedAt.After(m.records[b].ModifiedAt) })
	m.selectID(selected)
}

func (m *Model) removeRecord(id string) {
	selected := m.selectedID()
	m.records = slices.DeleteFunc(m.records, func(r store.Record) bool { return r.ID == id })
	m.selectID(selected)
}

func (m Model) selectedID() string {
	if recs := m.filteredRecords(); m.regSel < len(recs) {
		return recs[m.regSel].ID
	}
	return ""
}

// selectID selects a listed scenario. When it is not listed, the selection stays
// at the same row or the last one.
func (m *Model) selectID(id string) {
	recs := m.filteredRecords()
	if i := slices.IndexFunc(recs, func(r store.Record) bool { return r.ID == id }); i >= 0 {
		m.regSel = i
		return
	}
	m.regSel = max(0, min(m.regSel, len(recs)-1))
}

// ── inputs-tab field model ───────────────────────────────────────────────────

type fieldRef struct {
	group, part string
	label       string
	kind        string
	step        float64
}

func inputFields() []fieldRef {
	return []fieldRef{
		{"tef", "min", "TEF · min", "plain", 0.05},
		{"tef", "mode", "TEF · mode", "plain", 0.05},
		{"tef", "max", "TEF · max", "plain", 0.05},
		{"vuln", "min", "Vuln · min", "plain", 0.05},
		{"vuln", "mode", "Vuln · mode", "plain", 0.05},
		{"vuln", "max", "Vuln · max", "plain", 0.05},
		{"primary", "min", "Primary · min", "money", 10000},
		{"primary", "mode", "Primary · mode", "money", 10000},
		{"primary", "max", "Primary · max", "money", 10000},
		{"secondary", "min", "Secondary · min", "money", 50000},
		{"secondary", "mode", "Secondary · mode", "money", 50000},
		{"secondary", "max", "Secondary · max", "money", 50000},
		{"pse", "", "P(secondary | loss)", "plain", 0.05},
		{"lambda", "", "PERT concentration λ", "plain", 1},
	}
}

func (m *Model) factor(group string) *data.Factor {
	in := m.editedInputs()
	switch group {
	case "tef":
		return &in.TEF
	case "vuln":
		return &in.Vuln
	case "primary":
		return &in.Primary
	case "secondary":
		return &in.Secondary
	}
	return nil
}

func (m *Model) getField(f fieldRef) float64 {
	switch f.group {
	case "pse":
		return m.editedInputs().PSE
	case "lambda":
		return m.editedInputs().Lambda
	case "control":
		return 0
	case "cost":
		return m.future.AnnualCost
	}
	fac := m.factor(f.group)
	switch f.part {
	case "min":
		return fac.Min
	case "mode":
		return fac.Mode
	case "max":
		return fac.Max
	}
	return 0
}

func (m *Model) setField(f fieldRef, v float64) {
	switch f.group {
	case "pse":
		m.editedInputs().PSE = clamp01(v)
		return
	case "control":
		return
	case "cost":
		m.future.AnnualCost = max(0, v)
		return
	case "lambda":
		if v < 1 {
			v = 1
		}
		if v > 10 {
			v = 10
		}
		m.editedInputs().Lambda = math.Round(v)
		return
	}
	fac := m.factor(f.group)
	switch f.part {
	case "min":
		if v > fac.Mode {
			v = fac.Mode
		}
		if v < 0 {
			v = 0
		}
		fac.Min = v
	case "mode":
		if v < fac.Min {
			v = fac.Min
		}
		if v > fac.Max {
			v = fac.Max
		}
		fac.Mode = v
	case "max":
		if v < fac.Mode {
			v = fac.Mode
		}
		if f.group == "vuln" {
			v = min(v, 1)
		}
		fac.Max = v
	}
}

// typedNumber reads the text input, and says so when it is not usable.
func (m *Model) typedNumber() (float64, bool) {
	v, ok := parseNum(m.input.Value())
	if !ok {
		m.notice = fmt.Sprintf("%q is not a number up to %g · value unchanged", m.input.Value(), data.MaxNumber)
	}
	return v, ok
}

func (m *Model) commitEdit() {
	f := m.fields()[m.sel]
	if f.group == "control" {
		m.future.Control = strings.TrimSpace(m.input.Value())
		return
	}
	if v, ok := m.typedNumber(); ok {
		m.setField(f, v)
	}
}

// ── value helpers ────────────────────────────────────────────────────────────

func fmtField(f fieldRef, v float64) string {
	if f.group == "lambda" {
		return strconv.Itoa(int(v))
	}
	if f.kind == "money" {
		return moneyShort(v)
	}
	if f.kind == "dollars" {
		return "$" + engine.CommaInt(int(math.Round(v)))
	}
	return smallNum(v)
}

// smallNum shows two decimals, and three significant digits below 1, so a small
// estimate never looks like zero.
func smallNum(v float64) string {
	a := math.Abs(v)
	if a >= 1 || a == 0 {
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
	if a < 1e-4 {
		return strconv.FormatFloat(v, 'g', 3, 64)
	}
	rounded, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 3, 64), 64)
	s := strconv.FormatFloat(rounded, 'f', -1, 64)
	if _, dec, _ := strings.Cut(s, "."); len(dec) >= 2 {
		return s
	}
	return strconv.FormatFloat(rounded, 'f', 2, 64)
}

func moneyShort(v float64) string {
	a := math.Abs(v)
	switch {
	case a >= 1e6:
		return trimZeros(v/1e6) + "M"
	case a >= 1e3:
		return trimZeros(v/1e3) + "k"
	case a >= 1 || a == 0:
		return trimZeros(v)
	default:
		return smallNum(v)
	}
}

func trimZeros(v float64) string {
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', 2, 64), "0"), ".")
}

func parseNum(s string) (float64, bool) {
	t := strings.ToLower(strings.TrimSpace(s))
	t = strings.NewReplacer("$", "", ",", "", "_", "", " ", "").Replace(t)
	if t == "" {
		return 0, false
	}
	pct := strings.HasSuffix(t, "%")
	if pct {
		t = strings.TrimSuffix(t, "%")
	}
	mult := 1.0
	if strings.HasSuffix(t, "k") {
		mult = 1e3
		t = strings.TrimSuffix(t, "k")
	} else if strings.HasSuffix(t, "m") {
		mult = 1e6
		t = strings.TrimSuffix(t, "m")
	}
	n, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, false
	}
	n *= mult
	if pct {
		n /= 100
	}
	if math.IsNaN(n) || math.Abs(n) > data.MaxNumber {
		return 0, false
	}
	return n, true
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// editWidth sizes the inline text editor's visible window to the scenario
// panel, so a long value scrolls horizontally instead of
// wrapping or blowing out the layout.
func editWidth(termW int) int {
	w := termW/2 - 18
	if w < 16 {
		w = 16
	}
	if w > 72 {
		w = 72
	}
	return w
}

// ── scenario-tab field model ─────────────────────────────────────────────────

type scenKind int

const (
	scText   scenKind = iota // free text, edited via the shared text input
	scNarr                   // long free text (narrative)
	scNum                    // integer with k/M shorthand (records)
	scSelect                 // cycle a fixed option set (horizon)
	scChips                  // tag list, ticked or typed (regulated, motive, controls)
	scToggle                 // [x]/[ ] readiness item
	scDate                   // YYYY-MM-DD, picked from a calendar (reviewed)
	scLookup                 // picked from a reference-data list (asset kind, threat community)
)

// Keys of the fields that are set by a popup.
const (
	scenReviewed  = "reviewed"
	scenAssetKind = "asset.kind"
	scenCommunity = "threat.community"
	scenRegulated = "asset.regulated"
	scenMotive    = "threat.motive"
	scenControls  = "threat.controls"
)

type scenField struct {
	key   string
	label string
	kind  scenKind
}

// scenarioFields lists every editable field on the Scenario tab in tab order:
// the scenario block, then asset, threat, and each readiness item.
func (m Model) scenarioFields() []scenField {
	fs := []scenField{
		{"id", "id", scText},
		{"name", "name", scText},
		{"horizon", "horizon", scSelect},
		{"owner", "owner", scText},
		{scenReviewed, "reviewed", scDate},
		{"narrative", "narrative", scNarr},
		{"asset.name", "name", scText},
		{scenAssetKind, "kind", scLookup},
		{"asset.records", "records", scNum},
		{scenRegulated, "regulated", scChips},
		{scenCommunity, "community", scLookup},
		{scenMotive, "motive", scChips},
		{"threat.access", "access", scText},
		{scenControls, "controls", scChips},
	}
	for i := range m.scenario.Readiness {
		fs = append(fs, scenField{
			key:   "ready." + strconv.Itoa(i),
			label: m.scenario.Readiness[i].Label,
			kind:  scToggle,
		})
	}
	return fs
}

// getScenStr returns the current string value of a text/number/select field
// (used both for display and to pre-fill the editor).
func (m Model) getScenStr(f scenField) string {
	sc := m.scenario
	switch f.key {
	case "id":
		return sc.ID
	case "name":
		return sc.Name
	case "horizon":
		return sc.Horizon
	case "owner":
		return sc.Owner
	case scenReviewed:
		return sc.Reviewed
	case "narrative":
		return sc.Narrative
	case "asset.name":
		return sc.Asset.Name
	case scenAssetKind:
		return sc.Asset.Kind
	case "asset.records":
		return engine.CommaInt(sc.Asset.Records)
	case scenCommunity:
		return sc.Threat.Community
	case scenMotive:
		return sc.Threat.Motive
	case "threat.access":
		return sc.Threat.Access
	case scenControls:
		return sc.Threat.Controls
	}
	return ""
}

func (m *Model) setScenStr(f scenField, val string) {
	switch f.key {
	case "id":
		m.scenario.ID = val
	case "name":
		m.scenario.Name = val
	case "horizon":
		m.scenario.Horizon = val
	case "owner":
		m.scenario.Owner = val
	case "narrative":
		m.scenario.Narrative = val
	case "asset.name":
		m.scenario.Asset.Name = val
	case scenReviewed:
		m.scenario.Reviewed = val
	case scenAssetKind:
		m.scenario.Asset.Kind = val
	case "asset.records":
		if n, ok := parseNum(val); ok {
			m.scenario.Asset.Records = int(n)
		}
	case scenCommunity:
		m.scenario.Threat.Community = val
	case scenMotive:
		m.scenario.Threat.Motive = val
	case "threat.access":
		m.scenario.Threat.Access = val
	case scenControls:
		m.scenario.Threat.Controls = val
	}
}

func (m *Model) cycleHorizon(dir int) {
	opts := data.HorizonOptions
	idx := 0
	for i, o := range opts {
		if o == m.scenario.Horizon {
			idx = i
			break
		}
	}
	m.scenario.Horizon = opts[(idx+dir+len(opts))%len(opts)]
}

func (m *Model) toggleReadiness(key string) {
	i, err := strconv.Atoi(strings.TrimPrefix(key, "ready."))
	if err != nil || i < 0 || i >= len(m.scenario.Readiness) {
		return
	}
	m.scenario.Readiness[i].OK = !m.scenario.Readiness[i].OK
}

// commitActiveEdit writes the shared text input back to whichever tab opened it.
func (m *Model) commitActiveEdit() {
	if m.tab == tabScenario {
		fields := m.scenarioFields()
		if m.sel < len(fields) {
			if fields[m.sel].kind == scNum {
				if _, ok := m.typedNumber(); !ok {
					return
				}
			}
			text := m.input.Value()
			if fields[m.sel].kind == scNarr {
				text = m.narrativeText()
			}
			m.setScenStr(fields[m.sel], text)
		}
		return
	}
	m.commitEdit()
}

// handleScenarioKey drives field navigation and editing on the Scenario tab.
func (m Model) handleScenarioKey(k string) (tea.Model, tea.Cmd, bool) {
	fields := m.scenarioFields()
	if len(fields) == 0 {
		return m, nil, false
	}
	if m.sel >= len(fields) {
		m.sel = len(fields) - 1
	}
	f := fields[m.sel]
	switch k {
	case "up", "k":
		if m.sel > 0 {
			m.sel--
		}
		m.syncViewport()
		return m, nil, true
	case "down", "j":
		if m.sel < len(fields)-1 {
			m.sel++
		}
		m.syncViewport()
		return m, nil, true
	case "left", "h":
		if f.kind == scSelect {
			m.cycleHorizon(-1)
			m.syncViewport()
			return m, m.persistCmd(), true
		}
		return m, nil, true
	case "right", "l":
		if f.kind == scSelect {
			m.cycleHorizon(1)
			m.syncViewport()
			return m, m.persistCmd(), true
		}
		return m, nil, true
	case " ":
		if f.kind == scToggle {
			m.toggleReadiness(f.key)
			m.syncViewport()
			return m, m.persistCmd(), true
		}
		return m, nil, true
	case "enter":
		switch f.kind {
		case scToggle:
			m.toggleReadiness(f.key)
			m.syncViewport()
			return m, m.persistCmd(), true
		case scSelect:
			m.cycleHorizon(1)
			m.syncViewport()
			return m, m.persistCmd(), true
		case scDate:
			m.popup = newCalendar(m.scenario.Reviewed, time.Now())
			return m, nil, true
		case scLookup:
			m.popup = newFieldLookup(m, f)
			return m, nil, true
		case scChips:
			m.popup = newTagPicker(m, f.key)
			return m, nil, true
		case scNarr:
			m.startNarrative()
			m.editing = true
			m.syncViewport()
			return m, nil, true
		default: // scText, scNum
			m.editing = true
			m.input.Width = editWidth(m.width)
			m.input.SetValue(m.getScenStr(f))
			m.input.Focus()
			m.input.CursorEnd()
			m.syncViewport()
			return m, nil, true
		}
	}
	return m, nil, false
}
