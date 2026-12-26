package ui

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/content"
	"fairtui/data"
	"fairtui/engine"
)

// Field positions that exist only while the future state is being edited.
const (
	selControl = 14
	selCost    = 15
)

// editedInputs is the state the Inputs tab is showing.
func (m *Model) editedInputs() *data.Inputs {
	if m.editFuture {
		return &m.future.Inputs
	}
	return &m.inputs
}

// fields lists the editable rows of the state being shown.
func (m Model) fields() []fieldRef {
	fs := inputFields()
	if m.editFuture {
		fs = append(fs,
			fieldRef{"control", "", "control", "text", 0},
			fieldRef{"cost", "", "yearly cost", "dollars", 5000})
	}
	return fs
}

// copyFuture keeps the live future state separate from records that are being
// saved in the background.
func copyFuture(f *data.FutureState) *data.FutureState {
	if f == nil {
		return nil
	}
	c := *f
	return &c
}

// toggleFuture switches the Inputs tab between the two states, creating the
// future one as a copy of current the first time.
func (m *Model) toggleFuture() tea.Cmd {
	m.editFuture = !m.editFuture
	if !m.editFuture {
		m.sel = min(m.sel, len(m.fields())-1)
		return nil
	}
	if m.future != nil {
		return nil
	}
	m.future = &data.FutureState{Inputs: m.inputs}
	return m.persistCmd()
}

// removeFuture asks on the first press and removes on the second.
func (m *Model) removeFuture() tea.Cmd {
	if m.armed != "x" {
		m.armed = "x"
		return nil
	}
	m.armed = ""
	m.toggleFuture()
	m.future = nil
	return m.persistCmd()
}

// resetInputs asks on the first press. On the second it restores the state being
// shown: future to a copy of current, and current to the example estimates.
func (m *Model) resetInputs() tea.Cmd {
	if m.armed != "ctrl+e" {
		m.armed = "ctrl+e"
		return nil
	}
	m.armed = ""
	if m.editFuture {
		m.future = &data.FutureState{Inputs: m.inputs}
	} else {
		m.inputs = data.DefaultInputs()
		m.drivers = data.DefaultDrivers()
	}
	return m.persistCmd()
}

// differsFromCurrent reports whether a future value was changed.
func (m Model) differsFromCurrent(sel int) bool {
	if !m.editFuture || sel >= selControl {
		return false
	}
	f := inputFields()[sel]
	cur := m
	cur.editFuture = false
	return m.getField(f) != cur.getField(f)
}

func (m Model) stateLine() string {
	pal := m.pal()
	switch {
	case m.armed == "ctrl+e" && m.editFuture:
		return m.fgb(pal["yellow"], "press ctrl+e again to set Future back to a copy of Current")
	case m.armed == "ctrl+e":
		return m.fgb(pal["yellow"], "press ctrl+e again to replace these estimates with the examples")
	case m.armed == "x":
		return m.fgb(pal["yellow"], "press x again to remove the future state")
	case m.editFuture:
		return m.fgb(pal["yellow"], "state: Future") +
			m.fg(pal["overlay"], " · f back to Current · x remove · * differs from Current")
	default:
		return m.fgb(pal["text"], "state: Current") + m.fg(pal["overlay"], " · f plan a future state")
	}
}

// planRows are the control's name and yearly cost, shown under λ.
func (m Model) planRows(inner int) string {
	if !m.editFuture {
		return ""
	}
	name := m.future.Control
	if strings.TrimSpace(name) == "" {
		name = "enter a name"
	}
	cost := fmtField(m.fields()[selCost], m.future.AnnualCost)
	return "\n" + m.scalarRow(selControl, "control", clip(name, max(8, inner-14))) +
		"\n" + m.scalarRow(selCost, "yearly cost", cost)
}

// comparison is nil unless both states' inputs are the ones that were run.
func (m Model) comparison() *content.Comparison {
	if m.future == nil || m.runFutureInputs == nil ||
		m.runInputs != m.inputs || *m.runFutureInputs != m.future.Inputs {
		return nil
	}
	return content.Compare(m.inputs, m.run, m.future, m.futureRun)
}

// plan is what the exports and briefings report; nil without a future state.
func (m Model) plan() *content.Plan {
	if m.future == nil {
		return nil
	}
	return &content.Plan{Future: *m.future, Comparison: m.comparison()}
}

// signed formats a rounded change with an explicit sign, and none for zero.
func signed(v float64, unit string) string {
	r := math.Round(v)
	if r == 0 {
		return "0" + unit
	}
	return fmt.Sprintf("%+.0f%s", r, unit)
}

func signedMoney(v float64) string {
	if v > 0 {
		return "+" + engine.FmtMoney(v)
	}
	return engine.FmtMoney(v)
}

func (m Model) comparisonPanel(inner int) string {
	pal := m.pal()
	name := content.Or(m.future.Control, "planned control")
	title := "◆ current vs future · " + clip(name, max(8, inner-26))
	c := m.comparison()
	if c == nil {
		return m.panel(title, m.fg(pal["yellow"], content.StaleNotice), inner, pal["teal"])
	}

	row := func(label, cur, fut, change string) string {
		return m.fg(pal["subtext"], padR(label, 14)) + m.fg(pal["text"], padL(cur, 10)+padL(fut, 11)) +
			"   " + m.fg(pal["teal"], change)
	}
	aleChange := signedMoney(-c.ALEReduction)
	if cut, ok := c.CutPercent(); ok {
		aleChange += " (" + signed(-cut, "%") + ")"
	}
	pct := func(p float64) float64 { return math.Round(100 * p) }
	prob := func(p float64) string { return fmt.Sprintf("%.0f%%", pct(p)) }
	money := engine.FmtMoney

	outcome, amount := c.Net()
	color := pal["green"]
	if c.NetBenefit < 0 {
		color = pal["red"]
	}
	body := strings.Join([]string{
		m.fg(pal["overlay"], padR("", 14)+padL("current", 10)+padL("future", 11)+"   change"),
		row("ALE", money(c.Current.ALE), money(c.Future.ALE), aleChange),
		row("VaR95", money(c.Current.P95), money(c.Future.P95), signedMoney(c.Future.P95-c.Current.P95)),
		row("P(any loss)", prob(c.Current.PAny), prob(c.Future.PAny), signed(pct(c.Future.PAny)-pct(c.Current.PAny), " pts")),
		row("control cost", "", money(c.AnnualCost)+" / yr", ""),
		m.fg(pal["subtext"], padR(outcome, 14)) + m.fgb(color, padL(money(amount)+" / yr", 21)),
		m.wrap(pal["overlay"], content.ComparisonNote, inner-2),
	}, "\n")
	return m.panel(title, body, inner, pal["teal"])
}
