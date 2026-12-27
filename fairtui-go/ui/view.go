package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"fairtui/charts"
	"fairtui/content"
	"fairtui/data"
	"fairtui/engine"
)

var groupColor = map[string]string{"tef": "blue", "vuln": "sapphire", "primary": "peach", "secondary": "maroon"}

// ── small style helpers ──────────────────────────────────────────────────────

func (m Model) fg(hex, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render(s)
}
func (m Model) fgb(hex, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Bold(true).Render(s)
}
func (m Model) wrap(hex, s string, w int) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Width(w).Render(s)
}

func (m Model) colInner(n int) int {
	w := m.width/n - 5
	if w < 16 {
		w = 16
	}
	return w
}

func (m Model) panel(title, body string, inner int, accent string) string {
	pal := m.pal()
	t := m.fgb(accent, title)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["surface2"])).
		Padding(0, 1).Width(inner).
		Render(t + "\n" + body)
}

// panelOf is a panel that is at least height lines tall.
func (m Model) panelOf(height int, title, body string, inner int, accent string) string {
	p := m.panel(title, body, inner, accent)
	if missing := height - lipgloss.Height(p); missing > 0 {
		p = m.panel(title, body+strings.Repeat("\n", missing), inner, accent)
	}
	return p
}

func (m Model) panelAuto(title, body, accent string) string {
	pal := m.pal()
	t := m.fgb(accent, title)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["surface2"])).
		Padding(0, 1).
		Render(t + "\n" + body)
}

func (m Model) gapRight(s string) string {
	return lipgloss.NewStyle().MarginRight(1).Render(s)
}

func (m Model) kvLine(k, v, color string, kw int) string {
	pal := m.pal()
	return lipgloss.NewStyle().Foreground(lipgloss.Color(pal["subtext"])).Width(kw).Render(k) + m.fg(color, v)
}

// ── chrome ───────────────────────────────────────────────────────────────────

func (m Model) headerView() string {
	pal := m.pal()
	logo := lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).Background(lipgloss.Color(pal["peach"])).Bold(true).Render(" ◆ FAIR ")
	parts := logo +
		m.fg(pal["subtext"], "  cyber risk quant   ") +
		m.fg(pal["mauve"], m.scenario.ID) +
		m.fg(pal["subtext"], "  ·  "+m.scenario.Owner) +
		m.fg(pal["green"], "   ● live")
	return lipgloss.NewStyle().Background(lipgloss.Color(pal["mantle"])).
		Width(m.width).MaxHeight(1).Render(parts)
}

func (m Model) tabBar() string {
	pal := m.pal()
	var b strings.Builder
	for i, name := range tabs {
		label := fmt.Sprintf(" %s %s ", tabGlyphs[i], name)
		if i == m.tab {
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).
				Background(lipgloss.Color(pal["mauve"])).Bold(true).Render(label))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["subtext"])).Render(label))
		}
		b.WriteString(" ")
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(pal["mantle"])).
		Width(m.width).MaxHeight(1).Render(b.String())
}

// alert is what the footer shows in place of the key hints.
func (m Model) alert() string {
	if m.notice != "" {
		return m.notice
	}
	if len(m.saveErrs) == 0 {
		return ""
	}
	id := slices.Min(slices.Collect(maps.Keys(m.saveErrs)))
	err := m.saveErrs[id]
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) { // the path would push the reason off the line
		err = pathErr.Err
	}
	return fmt.Sprintf("%s not saved: %v", id, err)
}

func (m Model) footerView() string {
	pal := m.pal()
	hint := func(k, d string) string {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).Background(lipgloss.Color(pal["surface2"])).Render(" "+k+" ") +
			m.fg(pal["subtext"], " "+d+"  ")
	}
	left := hint("^R", "run") + hint("1-8", "tabs") + hint("^T", "theme") + hint("?", "help") + hint("q", "quit")
	if alert := m.alert(); alert != "" {
		left = m.fgb(pal["red"], " "+clip(alert, max(20, m.width/2)))
	}
	right := ""
	if m.running {
		right = m.fgb(pal["green"], "▶ simulating… ")
	} else if m.run != nil {
		right = m.fg(pal["subtext"], "ALE=") + m.fgb(pal["peach"], engine.FmtMoney(m.run.Stats.Mean)) +
			m.fg(pal["subtext"], "  VaR95=") + m.fgb(pal["maroon"], engine.FmtMoney(m.run.Stats.P95))
	}
	right += m.fg(pal["overlay"], "  "+data.Themes[data.ThemeOrder[m.themeIdx]].Name)
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(pal["mantle"])).Width(m.width).MaxHeight(1).
		Render(left + strings.Repeat(" ", gap) + right)
}

func (m Model) helpView() string {
	pal := m.pal()
	rows := [][2]string{
		{"1 – 8", "jump to tab"}, {"tab / shift+tab", "next / prev tab"},
		{"register: /", "search · n new · r rename · d delete · enter open"},
		{"ctrl+r", "run Monte Carlo simulation"}, {"ctrl+t", "cycle color theme"},
		{"inputs: ctrl+e", "twice resets to examples · future: back to current"},
		{"scenario: ↑↓", "select · enter edit or pick · ←→ horizon · space toggle"},
		{"narrative", "shift+enter or ctrl+j new line · enter save"},
		{"inputs: ↑↓", "select field · ←→ adjust · enter type"},
		{"inputs: f", "current / future state · x twice removes future"},
		{"?", "toggle this help"}, {"q / ctrl+c", "quit"},
	}
	var b strings.Builder
	b.WriteString(m.fgb(pal["text"], "▣ keybindings") + "\n\n")
	for _, r := range rows {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["peach"])).Bold(true).Width(20).Render("  " + r[0]))
		b.WriteString(m.fg(pal["subtext"], r[1]) + "\n")
	}
	b.WriteString("\n" + m.fg(pal["overlay"], "FAIR · Factor Analysis of Information Risk · Go edition"))
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["peach"])).Padding(1, 3).Render(b.String())
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box,
		lipgloss.WithWhitespaceChars(" "))
}

// ── view dispatch ────────────────────────────────────────────────────────────

func (m Model) View() string {
	if !m.ready {
		return "loading…"
	}
	if m.showHelp {
		return m.helpView()
	}
	body := m.vp.View()
	if m.popup != nil {
		body = m.overlay(body, m.popup.view(m))
	}
	return lipgloss.JoinVertical(lipgloss.Left, m.headerView(), m.tabBar(), body, m.footerView())
}

func (m Model) renderTab() string {
	switch m.tab {
	case tabRegister:
		return m.viewRegister()
	case tabScenario:
		return m.viewScenario()
	case tabInputs:
		return m.viewInputs()
	case tabSimulate:
		return m.viewSimulate()
	case tabResults:
		return m.viewResults()
	case tabHeatmap:
		return m.viewHeatmap()
	case tabComms:
		return m.viewComms()
	case tabExport:
		return m.viewExport()
	}
	return ""
}

// ── register ─────────────────────────────────────────────────────────────────

func (m Model) viewRegister() string {
	pal := m.pal()
	inner := m.width - 4
	if inner < 48 {
		inner = 48
	}

	// Search line.
	var searchLine string
	if m.searchFocused {
		searchLine = m.fg(pal["mauve"], m.search.View())
	} else {
		q := strings.TrimSpace(m.search.Value())
		if q == "" {
			searchLine = m.fg(pal["overlay"], "search ▸ (press / to filter)")
		} else {
			searchLine = m.fg(pal["subtext"], "search ▸ ") + m.fg(pal["text"], q) +
				m.fg(pal["overlay"], "   (press / to edit · esc clears focus)")
		}
	}

	recs := m.filteredRecords()

	// Column widths (created/modified share wDate). avail subtracts the panel's
	// horizontal padding (Padding(0,1)) and the 5 inter-column spaces so the row
	// fills the content area exactly without wrapping.
	avail := inner - 2
	wOwner, wThreat, wALE, wDate := 12, 16, 9, 16
	wName := avail - wOwner - wThreat - wALE - wDate*2 - 5
	if wName < 12 {
		wName = 12
	}

	header := m.fg(pal["overlay"], padR("name", wName)+" "+padR("owner", wOwner)+" "+
		padR("threat", wThreat)+" "+padL("ALE", wALE)+" "+padR("created", wDate)+" "+padR("modified", wDate))

	var body string
	if len(recs) == 0 {
		if strings.TrimSpace(m.search.Value()) != "" {
			body = m.fg(pal["overlay"], "no scenarios match this search")
		} else {
			body = m.fg(pal["overlay"], "No scenarios yet — press n to create one.")
		}
	} else {
		var lines []string
		for i, r := range recs {
			name := r.Name
			if r.ID == m.activeID {
				name = "● " + name
			}
			ale := "—"
			if r.Results != nil {
				ale = engine.FmtMoney(r.Results.Mean)
			}
			created := r.CreatedAt.Format("2006-01-02 15:04")
			modified := r.ModifiedAt.Format("2006-01-02 15:04")
			plain := padR(clip(name, wName), wName) + " " + padR(clip(r.Scenario.Owner, wOwner), wOwner) + " " +
				padR(clip(r.Scenario.Threat.Community, wThreat), wThreat) + " " + padL(clip(ale, wALE), wALE) + " " +
				padR(created, wDate) + " " + padR(modified, wDate)
			if i == m.regSel {
				lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).
					Background(lipgloss.Color(pal["lavender"])).Bold(true).Render(plain))
			} else {
				nameCol := pal["text"]
				if r.ID == m.activeID {
					nameCol = pal["green"]
				}
				lines = append(lines,
					m.fg(nameCol, padR(clip(name, wName), wName))+" "+
						m.fg(pal["subtext"], padR(clip(r.Scenario.Owner, wOwner), wOwner))+" "+
						m.fg(pal["subtext"], padR(clip(r.Scenario.Threat.Community, wThreat), wThreat))+" "+
						m.fg(pal["peach"], padL(clip(ale, wALE), wALE))+" "+
						m.fg(pal["overlay"], padR(created, wDate))+" "+
						m.fg(pal["overlay"], padR(modified, wDate)))
			}
		}
		body = strings.Join(lines, "\n")
	}

	parts := []string{searchLine, "", header, body}

	// New / rename prompt.
	if m.regPrompt != "" {
		verb := "New scenario name"
		if m.regPrompt == "rename" {
			verb = "Rename to"
		}
		parts = append(parts, "", m.fgb(pal["mauve"], verb+": ")+m.nameInput.View())
	}

	// Hint + status line.
	hints := m.fg(pal["overlay"], "↑↓ select · enter open · n new · r rename · d delete · / search")
	storeLine := m.fg(pal["overlay"], "store: ~/.fairtui/scenarios · auto-saves on edit")
	parts = append(parts, "", hints, storeLine)
	if len(m.unreadable) > 0 {
		parts = append(parts, m.wrap(pal["red"], "could not read, left unchanged: "+strings.Join(m.unreadable, ", "), avail))
	}
	if m.armed == "d" {
		name := m.armedID
		for _, r := range m.records {
			if r.ID == m.armedID {
				name = r.Name
			}
		}
		parts = append(parts, m.fg(pal["yellow"], "press d again to delete '"+name+"'"))
	} else if m.status != "" {
		parts = append(parts, m.fg(pal["yellow"], m.status))
	}

	return m.panel(fmt.Sprintf("≡ risk register · %d scenarios", len(m.records)),
		strings.Join(parts, "\n"), inner, pal["mauve"])
}

// flow puts cells side by side with a space between them. A cell that would pass
// width starts a new line, indented by indent.
func flow(cells []string, width, indent int) string {
	var b strings.Builder
	used := 0
	for i, c := range cells {
		w := lipgloss.Width(c)
		switch {
		case i == 0:
		case used+1+w > width:
			b.WriteString("\n" + strings.Repeat(" ", indent))
			used = 0
		default:
			b.WriteString(" ")
			used++
		}
		b.WriteString(c)
		used += w
	}
	return b.String()
}

// padR / padL / clip — fixed-width column helpers for the register table.
func padR(s string, n int) string {
	if lipgloss.Width(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-lipgloss.Width(s))
}
func padL(s string, n int) string {
	if lipgloss.Width(s) >= n {
		return s
	}
	return strings.Repeat(" ", n-lipgloss.Width(s)) + s
}
func clip(s string, n int) string {
	if lipgloss.Width(s) <= n {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > n {
		r = r[:len(r)-1]
	}
	if n >= 1 && len(r) > 0 {
		r[len(r)-1] = '…'
	}
	return string(r)
}

// ── scenario (editable form) ─────────────────────────────────────────────────

// scenarioRows renders every field once, keyed by its key, with its global index
// so the selection highlight and inline editor land on the right row.
func (m Model) scenarioRows() map[string]string {
	pal, inner := m.pal(), m.colInner(2)
	fields := m.scenarioFields()
	r := make(map[string]string, len(fields))
	for i, f := range fields {
		labelW := 12
		if strings.HasPrefix(f.key, "asset.") || strings.HasPrefix(f.key, "threat.") {
			labelW = 11
		}
		r[f.key] = m.scenField(f, i, labelW, scenColor(pal, f.key), inner)
	}
	return r
}

// scenarioRight is the right column: the asset, the threat and the readiness list.
func (m Model) scenarioRight() string {
	pal, inner := m.pal(), m.colInner(2)
	fields, r := m.scenarioFields(), m.scenarioRows()

	asset := strings.Join([]string{r["asset.name"], r["asset.kind"], r["asset.records"], r["asset.regulated"]}, "\n")
	threat := strings.Join([]string{r["threat.community"], r["threat.motive"], r["threat.access"], r["threat.controls"]}, "\n")

	var rlines []string
	for _, f := range fields {
		if f.kind == scToggle {
			rlines = append(rlines, r[f.key])
		}
	}
	total, done := len(m.scenario.Readiness), 0
	for _, it := range m.scenario.Readiness {
		if it.OK {
			done++
		}
	}
	status := m.fg(pal["yellow"], fmt.Sprintf("%d/%d complete", done, total))
	if total > 0 && done == total {
		status = m.fgb(pal["green"], "READY · proceed to inputs")
	}
	rlines = append(rlines, m.fg(pal["surface2"], strings.Repeat("─", 18)), status)

	return lipgloss.JoinVertical(lipgloss.Left,
		m.panel("◇ asset", asset, inner, pal["teal"]),
		m.panel("◈ threat community", threat, inner, pal["red"]),
		m.panel("✓ readiness", strings.Join(rlines, "\n"), inner, pal["green"]),
	)
}

func (m Model) viewScenario() string {
	pal, inner := m.pal(), m.colInner(2)
	r, right := m.scenarioRows(), m.scenarioRight()
	left := strings.Join([]string{
		r["id"], r["name"], r["horizon"], r["owner"], r["reviewed"], "",
		m.narrativeLabel(inner), r["narrative"],
	}, "\n")
	leftPanel := m.gapRight(m.panelOf(lipgloss.Height(right), "◆ scenario", left, inner, pal["mauve"]))
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, right)
	hint := m.fg(pal["overlay"], "↑↓ select · enter edit/pick · ←→ horizon · space tick · esc cancel · auto-saves")
	return lipgloss.JoinVertical(lipgloss.Left, body, hint)
}

// scenField renders one scenario field, applying the selection highlight and
// inline editor when this field (global index idx) is active.
func (m Model) scenField(f scenField, idx, labelW int, valColor string, inner int) string {
	pal := m.pal()
	selected := m.tab == tabScenario && m.sel == idx
	editingText := selected && m.editing
	label := m.fg(pal["subtext"], padR(f.label, labelW))
	valW := inner - labelW - 4
	if valW < 8 {
		valW = 8
	}

	switch f.kind {
	case scToggle:
		box, bcol := "[ ]", pal["overlay"]
		if m.readinessOK(f.key) {
			box, bcol = "[x]", pal["green"]
		}
		if selected {
			return m.selCell(box+" "+f.label, true, "")
		}
		return m.fg(bcol, box) + " " + m.fg(pal["text"], f.label)

	case scChips:
		tags := scenTags(m.scenario, f.key)
		var cells []string
		for _, t := range tags {
			cells = append(cells, m.fg(valColor, "["+clip(t, valW)+"]"))
		}
		switch {
		case selected:
			cells = append(cells, m.selCell(" + add ", true, ""))
		case len(tags) == 0:
			cells = append(cells, m.fg(pal["overlay"], "(none)"))
		}
		return label + flow(cells, valW+2, labelW)

	case scSelect:
		val := m.getScenStr(f)
		if selected {
			return label + m.selCell("‹ "+val+" ›", true, "")
		}
		return label + m.fg(valColor, "[ "+val+" ]")

	case scNarr:
		if editingText {
			return m.narrative.View()
		}
		w := inner - 2
		if w < 8 {
			w = 8
		}
		full := m.getScenStr(f)
		if full == "" {
			full = "(empty — press enter to add a narrative)"
			return m.fg(pal["overlay"], full)
		}
		if selected {
			// full-width highlighted block across the wrapped lines
			return lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).
				Background(lipgloss.Color(pal["lavender"])).Width(w).Render(full)
		}
		return m.wrap(valColor, full, w)

	default: // scText, scNum, scDate, scLookup
		if editingText {
			return label + "[" + m.input.View() + "]"
		}
		val := clip(m.getScenStr(f), valW)
		if selected {
			return label + m.selCell("["+val+"]", true, "")
		}
		return label + m.fg(valColor, "["+val+"]")
	}
}

func (m Model) selCell(text string, selected bool, color string) string {
	pal := m.pal()
	if selected {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).
			Background(lipgloss.Color(pal["lavender"])).Bold(true).Render(text)
	}
	if color == "" {
		color = pal["text"]
	}
	return m.fg(color, text)
}

func (m Model) readinessOK(key string) bool {
	i, err := strconv.Atoi(strings.TrimPrefix(key, "ready."))
	if err != nil || i < 0 || i >= len(m.scenario.Readiness) {
		return false
	}
	return m.scenario.Readiness[i].OK
}

func scenColor(pal map[string]string, key string) string {
	switch key {
	case "id", "asset.records":
		return pal["peach"]
	case "reviewed":
		return pal["subtext"]
	case "asset.kind":
		return pal["blue"]
	case scenRegulated:
		return pal["yellow"]
	case "threat.community":
		return pal["maroon"]
	case scenControls:
		return pal["green"]
	}
	return pal["text"]
}

// ── inputs ───────────────────────────────────────────────────────────────────

func (m Model) viewInputs() string {
	pal := m.pal()
	inner := m.colInner(2)
	lef := m.factorBlock(0, "tef", "Threat Event Frequency", "events/yr", "plain", inner) + "\n\n" +
		m.factorBlock(1, "vuln", "Vulnerability", "P(loss|threat)", "plain", inner) + "\n\n" +
		m.fg(pal["overlay"], "↑↓ select · ←→ step · enter type · 0.55 or 55%")
	if content.UsesExampleInputs(m.inputs) {
		lef += "\n" + m.wrap(pal["yellow"], content.ExampleNotice, inner-2)
	}
	lm := m.factorBlock(2, "primary", "Primary Loss", "USD/event", "money", inner) + "\n\n" +
		m.factorBlock(3, "secondary", "Secondary Loss", "USD/event", "money", inner) + "\n\n" +
		m.scalarRow(12, "P(secondary | loss)", fmtField(inputFields()[12], m.editedInputs().PSE)) + "\n" +
		m.scalarRow(13, "PERT concentration λ", fmtField(inputFields()[13], m.editedInputs().Lambda)) +
		m.planRows(inner)
	left := m.panel("◆ loss event frequency · LEF = TEF × Vuln", lef, inner, pal["blue"])
	right := m.panelOf(lipgloss.Height(left), "◇ loss magnitude · LM = Primary + p·Secondary", lm, inner, pal["peach"])
	left = m.gapRight(m.panelOf(lipgloss.Height(right), "◆ loss event frequency · LEF = TEF × Vuln", lef, inner, pal["blue"]))
	return m.stateLine() + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func (m Model) factorBlock(gi int, key, label, unit, kind string, inner int) string {
	pal := m.pal()
	fac := *m.factor(key)
	accent := pal[groupColor[key]]
	head := m.fgb(pal["text"], label) + "  " + m.fg(pal["overlay"], unit)
	tw := inner - 2
	if tw > 28 {
		tw = 28
	}
	if tw < 8 {
		tw = 8
	}
	track := charts.PertTrack(fac.Min, fac.Mode, fac.Max, accent, tw)
	vals := []float64{fac.Min, fac.Mode, fac.Max}
	parts := []string{"min", "mode", "max"}
	cells := make([]string, 3)
	for j := range parts {
		idx := gi*3 + j
		cells[j] = m.valueCell(idx, parts[j], fmtField(fieldRef{group: key, kind: kind}, vals[j]))
	}
	return head + "\n" + track + "\n" + strings.Join(cells, "   ")
}

func (m Model) scalarRow(idx int, label, text string) string {
	pal := m.pal()
	return m.fg(pal["subtext"], label) + "  " + m.valueCell(idx, "", text)
}

func (m Model) valueCell(idx int, tag, text string) string {
	pal := m.pal()
	selected := m.sel == idx && m.tab == tabInputs
	if selected && m.editing {
		t := ""
		if tag != "" {
			t = m.fg(pal["overlay"], tag) + " "
		}
		return t + "[" + m.input.View() + "]"
	}
	body := text
	if tag != "" {
		body = tag + " [" + text + "]"
	} else {
		body = "[" + text + "]"
	}
	color, mark := pal["text"], ""
	if m.differsFromCurrent(idx) {
		color, mark = pal["yellow"], m.fgb(pal["yellow"], "*")
	}
	if selected {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).
			Background(lipgloss.Color(pal["lavender"])).Bold(true).Render(body) + mark
	}
	if tag != "" {
		return m.fg(pal["overlay"], tag) + " " + m.fg(color, "["+text+"]") + mark
	}
	return m.fg(color, body) + mark
}

// ── simulate ─────────────────────────────────────────────────────────────────

func (m Model) viewSimulate() string {
	pal := m.pal()
	leftInner := 30
	rightInner := m.width - 39
	if rightInner < 30 {
		rightInner = 30
	}

	// left config
	var lc []string
	add := func(k, v, c string) { lc = append(lc, m.kvLine(k, v, c, 13)) }
	if m.run != nil {
		s := m.run.Stats
		add("iterations", engineComma(s.N), pal["green"])
		add("sampler", "PERT (Beta)", pal["subtext"])
		add("p95 tail", engine.FmtMoney(s.P95), pal["peach"])
		add("p(any loss)", fmt.Sprintf("%.1f%%", 100-float64(s.Zeros)/float64(s.N)*100), pal["yellow"])
		lc = append(lc, m.fg(pal["surface2"], strings.Repeat("─", 28)))
		lc = append(lc, m.fgb(pal["subtext"], "distribution markers"))
		add("p10", engine.FmtMoney(s.P10), pal["green"])
		add("p50", engine.FmtMoney(s.Median), pal["blue"])
		add("mean", engine.FmtMoney(s.Mean), pal["lavender"])
		add("p90", engine.FmtMoney(s.P90), pal["peach"])
		add("p95", engine.FmtMoney(s.P95), pal["maroon"])
	} else {
		lc = append(lc, m.fg(pal["overlay"], "no run yet"))
	}
	lc = append(lc, m.fg(pal["surface2"], strings.Repeat("─", 28)))
	if m.running {
		lc = append(lc, m.fgb(pal["green"], "▶ simulating…"))
	} else {
		lc = append(lc, lipgloss.NewStyle().Foreground(lipgloss.Color(pal["bg"])).
			Background(lipgloss.Color(pal["green"])).Bold(true).Render(" ⏎ ctrl+R · run simulation "))
	}
	if m.run != nil {
		lc = append(lc, "", m.fgb(pal["subtext"], "converge (running mean)"), charts.Sparkline(m.run.Running, 48, pal["teal"]))
	}
	config := strings.Join(lc, "\n")
	left := m.panel("◆ run monte carlo", config, leftInner, pal["green"])

	// right distribution
	dist := m.fg(pal["overlay"], "press ctrl+R to run a simulation")
	if m.run != nil {
		dist = m.distributionView(rightInner)
	}
	right := m.panelOf(lipgloss.Height(left), "◇ annual loss distribution", dist, rightInner, pal["lavender"])
	left = m.gapRight(m.panelOf(lipgloss.Height(right), "◆ run monte carlo", config, leftInner, pal["green"]))
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func (m Model) distributionView(inner int) string {
	pal := m.pal()
	s := m.run.Stats
	upper := s.P99
	if upper == 0 {
		upper = s.Max
	}
	if upper == 0 {
		upper = 1
	}
	var trimmed []float64
	for _, v := range m.run.Losses {
		if v > 0 && v <= upper {
			trimmed = append(trimmed, v)
		}
	}
	histInput := trimmed
	if len(histInput) < 20 {
		histInput = nil
		for _, v := range m.run.Losses {
			if v <= upper {
				histInput = append(histInput, v)
			}
		}
	}
	bins := inner - 2
	if bins > 56 {
		bins = 56
	}
	if bins < 20 {
		bins = 20
	}
	counts, edges := engine.Histogram(histInput, bins)
	axis := ""
	if len(edges) > 0 {
		lo := engine.FmtMoney(edges[0])
		mid := engine.FmtMoney(edges[len(edges)/2])
		hi := engine.FmtMoney(edges[len(edges)-1])
		axis = m.fg(pal["overlay"], fmt.Sprintf("%-12s%s%12s", lo, centerPad(mid, bins-24), hi))
	}

	raw := engine.Exceedance(m.run.Losses, 80)
	pts := make([]charts.CPoint, len(raw))
	for i, d := range raw {
		pts[i] = charts.CPoint{X: d.X, Y: d.P * 100}
	}
	xmin, xmax := 0.0, 1.0
	if len(pts) > 0 {
		xmin, xmax = pts[0].X, pts[len(pts)-1].X
	}
	fm := func(v float64) string { return fmt.Sprintf("$%.2fM", v/1e6) }
	lw := inner - 6
	if lw > 56 {
		lw = 56
	}
	if lw < 24 {
		lw = 24
	}
	markers := []charts.Marker{
		{X: s.P10, Label: "P10", Color: pal["green"]},
		{X: s.Median, Label: "P50", Color: pal["blue"]},
		{X: s.Mean, Label: "Mean", Color: pal["lavender"]},
		{X: s.P95, Label: "P95", Color: pal["maroon"]},
	}
	lec := charts.BrailleLine(pts, lw, 12, pal["peach"],
		[]string{fm(xmin), fm((xmin + xmax) / 2), fm(xmax)},
		[]string{"100%", "50%", "0%"},
		"Loss Exceeded ($M)", "% of exceeding loss", markers, pal["text"], pal["overlay"])

	return strings.Join([]string{
		m.fgb(pal["subtext"], "histogram · annual loss (truncated p99)"),
		charts.Histogram(counts, 12, pal["lavender"]),
		axis, "",
		m.fgb(pal["subtext"], "loss exceedance curve · P(loss > x)"),
		lec,
	}, "\n")
}

// ── results ──────────────────────────────────────────────────────────────────

// tornadoWidth sizes the tornado bars so a row (16 name + bars + 1 axis +
// 6 value) fits inside a panel with one column of padding on each side.
func tornadoWidth(inner int) int {
	return max(8, min(24, inner-2-23))
}

func (m Model) viewResults() string {
	pal := m.pal()
	if m.run == nil {
		return m.panel("✦ results", m.fg(pal["overlay"], "no run yet — press ctrl+R"), m.width-4, pal["mauve"])
	}
	s := m.run.Stats
	inner3 := m.colInner(3)
	big := func(label, value, color, sub string) string {
		body := m.fgb(color, value) + "\n" + m.fg(pal["overlay"], sub)
		return m.panel(label, body, inner3, color)
	}
	row1 := lipgloss.JoinHorizontal(lipgloss.Top,
		m.gapRight(big("annualized loss expectancy", engine.FmtMoney(s.Mean), pal["peach"],
			fmt.Sprintf("mean · σ %s", engine.FmtMoney(s.Stddev)))),
		m.gapRight(big("value-at-risk (95th)", engine.FmtMoney(s.P95), pal["maroon"], "tail in 5% of years")),
		big("P(zero loss yr)", fmt.Sprintf("%.1f%%", float64(s.Zeros)/float64(s.N)*100), pal["green"],
			fmt.Sprintf("%s of %s", engineComma(s.Zeros), engineComma(s.N))),
	)

	// The rows below end where row1 does. Each panel's border adds 2.
	total := lipgloss.Width(row1)
	pctInner := m.colInner(2) * 9 / 10
	torInner := total - pctInner - 5 // two borders and the gap
	type pr struct {
		label string
		val   float64
		color string
	}
	prs := []pr{
		{"max", s.Max, pal["red"]}, {"p99", s.P99, pal["red"]}, {"p95", s.P95, pal["maroon"]},
		{"p90", s.P90, pal["peach"]}, {"p75", s.P75, pal["lavender"]}, {"p50", s.Median, pal["blue"]},
		{"p25", s.P25, pal["teal"]}, {"p10", s.P10, pal["green"]}, {"min", s.Min, pal["subtext"]},
	}
	barW := min(20, pctInner-2-6-lipgloss.Width(engine.FmtMoney(s.Max))-1) // what the label and value leave
	var plines []string
	for _, p := range prs {
		plines = append(plines, m.fg(pal["subtext"], padRightS(p.label, 4))+" "+
			charts.HBar(p.val, s.Max, barW, p.color, pal["surface1"])+" "+
			m.fgb(p.color, engine.FmtMoney(p.val)))
	}
	pct := m.panel("◆ percentiles", strings.Join(plines, "\n"), pctInner, pal["blue"])

	tor := m.fg(pal["overlay"], "run a simulation")
	if m.tornado != nil {
		tor = charts.Tornado(m.tornado, tornadoWidth(torInner), pal["peach"], pal["blue"], pal["surface1"])
	}
	torP := m.panelOf(lipgloss.Height(pct), "◇ sensitivity · Spearman ρ tornado", tor, torInner, pal["peach"])
	row2 := lipgloss.JoinHorizontal(lipgloss.Top, m.gapRight(pct), torP)
	if m.future != nil {
		return lipgloss.JoinVertical(lipgloss.Left, row1, m.comparisonPanel(total-2), row2)
	}
	return lipgloss.JoinVertical(lipgloss.Left, row1, row2)
}

// ── heatmap ──────────────────────────────────────────────────────────────────

func (m Model) viewHeatmap() string {
	pal := m.pal()
	if len(m.records) == 0 {
		return m.panelAuto("◆ risk register · heatmap",
			m.fg(pal["overlay"], "No scenarios yet — press 1, then n to create one."), pal["red"])
	}
	risks := make([]charts.Risk, len(m.records))
	for i, r := range m.records {
		risks[i] = charts.Risk{Name: r.Name, Owner: r.Scenario.Owner, Inputs: r.Inputs}
	}
	note := m.wrap(pal["overlay"], "Calculated from each scenario's current estimates, so ALE can differ from the "+
		"simulated ALE on other tabs. Min, most likely and max are loss per event.", max(40, min(m.width-4, 90)))
	inner := m.width - 4
	hm := m.panel("◆ risk register · heatmap", charts.Heatmap(risks, inner-2, pal), inner, pal["red"])
	reg := m.panel("◇ register table · sorted by ALE ↓",
		charts.RegisterTable(risks, inner-2, pal)+"\n"+note, inner, pal["peach"])
	return lipgloss.JoinVertical(lipgloss.Left, hm, reg)
}

// ── communication ────────────────────────────────────────────────────────────

func (m Model) viewComms() string {
	pal := m.pal()
	inner := m.width - 4
	f := content.Foundation(m.run)
	recordsM := fmt.Sprintf("%.1fM", float64(m.scenario.Asset.Records)/1_000_000)
	intro := m.wrap(pal["text"], fmt.Sprintf("In an average year, %s is expected to lose %s to %s (threat: %s, %s records). "+
		"In any given year: P(any loss) %s · VaR95 %s.",
		content.Or(m.scenario.Asset.Name, "an unspecified asset"), f["ale"], strings.ToLower(m.scenario.Name),
		strings.ToLower(content.Or(m.scenario.Threat.Community, "unspecified")), recordsM, f["pAny"], f["p95"]), inner)
	if content.UsesExampleInputs(m.inputs) {
		intro = m.fgb(pal["yellow"], content.ExampleNotice) + "\n\n" + intro
	}
	grid := m.foundationGrid(f)
	foundation := m.panel("◆ foundation risk statement · canonical FAIR", intro+"\n\n"+grid, inner, pal["peach"])

	cards := content.Cards(m.scenario, m.run, m.inputs, m.plan())
	blocks := []string{foundation}
	for _, c := range cards {
		accent := pal[c.Accent]
		title := c.Glyph + "  " + c.Role + "   " + m.fg(pal["overlay"], c.Audience)
		body := m.fgb(pal["overlay"], "focus ") + m.fg(pal["subtext"], c.Concern) + "\n\n" +
			m.wrap(pal["text"], c.Statement, inner-2) + "\n\n" +
			m.fg(pal["overlay"], c.MetricLabel+"  ·  ") + m.fgb(accent, c.MetricValue)
		blocks = append(blocks, lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color(accent)).
			PaddingLeft(1).Width(inner).
			Render(m.fgb(accent, title)+"\n"+body))
	}
	return lipgloss.JoinVertical(lipgloss.Left, blocks...)
}

func (m Model) foundationGrid(f map[string]string) string {
	pal := m.pal()
	labels := []string{"ALE", "P50", "P90", "P95", "P(any)", "σ"}
	vals := []string{f["ale"], f["p50"], f["p90"], f["p95"], f["pAny"], f["stddev"]}
	cols := []string{pal["peach"], pal["blue"], pal["peach"], pal["maroon"], pal["yellow"], pal["subtext"]}
	var l, v string
	for i := range labels {
		l += lipgloss.NewStyle().Width(10).Foreground(lipgloss.Color(pal["overlay"])).Render(labels[i])
		v += lipgloss.NewStyle().Width(10).Foreground(lipgloss.Color(cols[i])).Bold(true).Render(vals[i])
	}
	return l + "\n" + v
}

// ── export ───────────────────────────────────────────────────────────────────

func (m Model) viewExport() string {
	pal := m.pal()
	inner := m.colInner(3)
	md := m.gapRight(m.panel("◆ report · markdown", m.wrap(pal["text"], content.ExportMarkdown(m.scenario, m.inputs, m.run, m.plan()), inner), inner, pal["green"]))
	js := m.gapRight(m.panel("◇ payload · JSON", m.wrap(pal["green"], content.ExportJSON(m.scenario, m.inputs, m.run, m.plan()), inner), inner, pal["blue"]))
	csv := m.panel("◇ samples · CSV", m.wrap(pal["subtext"], content.ExportCSV(m.run), inner), inner, pal["mauve"])
	return lipgloss.JoinHorizontal(lipgloss.Top, md, js, csv)
}

// ── tiny helpers ─────────────────────────────────────────────────────────────

func engineComma(n int) string { return engine.CommaInt(n) }
func padRightS(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}
func centerPad(s string, n int) string {
	if n < 0 {
		n = 0
	}
	if len(s) >= n {
		return s
	}
	left := (n - len(s)) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", n-len(s)-left)
}
