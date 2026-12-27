package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"fairtui/content"
	"fairtui/data"
	"fairtui/store"
)

// writeClipboard is replaced in tests, so they leave the user's clipboard alone.
var writeClipboard = clipboard.WriteAll

// copiedMsg reports a finished copy.
type copiedMsg struct {
	what string
	err  error
}

// loadSettings reads what applies to every scenario.
func (m *Model) loadSettings() {
	if m.homeDir != "" {
		m.settings, m.settingsErr = store.LoadSettings(m.homeDir)
	}
}

// briefs are every role's brief; nil without a run.
func (m Model) briefs() []content.Brief {
	if m.run == nil {
		return nil
	}
	return content.Briefs(content.BriefInput{
		Scenario: m.scenario, Inputs: m.inputs, Run: m.run, Drivers: m.tornado,
		Plan: m.plan(), Limit: m.settings.RiskLimit, Outdated: m.runInputs != m.inputs,
	})
}

func (m Model) handleBriefKey(k string) (tea.Model, tea.Cmd, bool) {
	switch k {
	case "up", "k", "down", "j":
		if m.allRoles {
			return m, nil, false // scroll
		}
		if k == "up" || k == "k" {
			m.role = max(m.role-1, 0)
		} else {
			m.role = min(m.role+1, len(content.Roles())-1)
		}
		m.vp.GotoTop()
	case "a":
		m.allRoles = !m.allRoles
		m.vp.GotoTop()
	case "e":
		m.popup = newDecisionForm(m)
	case "c", "s":
		what, name, text := m.briefDocument()
		if text == "" {
			m.notice = "There is no brief yet. Press ctrl+R to run a simulation"
			return m, nil, true
		}
		if k == "c" {
			return m, func() tea.Msg { return copiedMsg{what, writeClipboard(text)} }, true
		}
		m.saveBrief(name, text)
	default:
		return m, nil, false
	}
	m.syncViewport()
	return m, nil, true
}

// briefDocument is what the tab shows as Markdown, with a name for messages and
// one for a file.
func (m Model) briefDocument() (what, name, text string) {
	briefs := m.briefs()
	if len(briefs) == 0 {
		return "", "", ""
	}
	if !m.allRoles {
		b := briefs[m.role]
		return "the " + b.Role.Short + " brief", b.Role.ID, b.Markdown()
	}
	docs := make([]string, len(briefs))
	for i, b := range briefs {
		docs[i] = b.Markdown()
	}
	return fmt.Sprintf("all %d briefs", len(docs)), "all-roles", strings.Join(docs, "\n---\n\n")
}

func (m *Model) saveBrief(name, text string) {
	err := errNoListDir
	path := ""
	if m.homeDir != "" {
		path, err = store.SaveBrief(filepath.Join(m.homeDir, "briefings"),
			content.Or(m.activeID, "scenario")+"-"+name+"-"+time.Now().Format(time.DateOnly), text)
	}
	if err != nil {
		m.notice = "Not saved: " + err.Error()
		return
	}
	if home, err := os.UserHomeDir(); err == nil {
		if rel, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
			path = "~/" + rel
		}
	}
	m.done = "saved " + path
}

func (m *Model) copied(msg copiedMsg) {
	if msg.err != nil {
		m.notice = "not copied, press s to save instead: " + msg.err.Error()
		return
	}
	m.done = "copied " + msg.what
}

// ── view ─────────────────────────────────────────────────────────────────────

const roleListInner = 22

func (m Model) viewComms() string {
	pal := m.pal()
	briefs := m.briefs()
	if m.allRoles {
		return m.viewAllBriefs(briefs)
	}

	var list []string
	for i, r := range content.Roles() {
		if i == m.role {
			list = append(list, m.selCell(padR("▸ "+r.Short, roleListInner-2), true, ""))
		} else {
			list = append(list, "  "+m.fg(pal["text"], r.Short))
		}
	}
	list = append(list, m.fg(pal["surface2"], strings.Repeat("─", roleListInner-2)))
	for _, h := range [][2]string{{"↑↓", "role"}, {"a", "all roles"}, {"e", "decision, limit"}, {"c", "copy"}, {"s", "save"}} {
		list = append(list, m.fg(pal["peach"], padR(h[0], 4))+m.fg(pal["overlay"], h[1]))
	}

	r := content.Roles()[m.role]
	inner := max(m.width-roleListInner-7, 30) // two borders, the gap and the margin
	title, body := r.Glyph+" "+r.Name, m.fg(pal["overlay"], "no run yet — press ctrl+R")
	if briefs != nil {
		body = m.wrap(pal["overlay"], r.Audience+"\nfocus "+r.Focus, inner-2) + "\n\n" + m.briefBody(briefs[m.role], inner-2)
	}
	roles := strings.Join(list, "\n")
	left := m.panel("◆ briefs", roles, roleListInner, pal["peach"])
	right := m.panelOf(lipgloss.Height(left), title, body, inner, pal[r.Accent])
	left = m.panelOf(lipgloss.Height(right), "◆ briefs", roles, roleListInner, pal["peach"])
	return lipgloss.JoinHorizontal(lipgloss.Top, m.gapRight(left), right)
}

// viewAllBriefs is one page with the foundation statement and every brief.
func (m Model) viewAllBriefs(briefs []content.Brief) string {
	pal, inner := m.pal(), m.width-4
	f := content.Foundation(m.run)
	intro := m.wrap(pal["text"], fmt.Sprintf("In an average year, %s is expected to lose %s to %s (threat: %s, %s records). "+
		"In any given year: P(any loss) %s · VaR95 %s.",
		content.Or(m.scenario.Asset.Name, "an unspecified asset"), f["ale"], strings.ToLower(m.scenario.Name),
		strings.ToLower(content.Or(m.scenario.Threat.Community, "unspecified")),
		content.FmtRecords(m.scenario.Asset.Records), f["pAny"], f["p95"]), inner-2)
	if content.UsesExampleInputs(m.inputs) {
		intro = m.wrap(pal["yellow"], content.ExampleNotice, inner-2) + "\n\n" + intro
	}
	blocks := []string{
		m.fg(pal["overlay"], clip("a one role · ↑↓ scroll · e decision, limit · c copy all · s save all", m.width)),
		m.panel("◆ foundation risk statement · canonical FAIR", intro+"\n\n"+m.foundationGrid(f), inner, pal["peach"]),
	}
	for _, b := range briefs {
		r := b.Role
		title := m.wrap(pal[r.Accent], r.Glyph+"  "+r.Name+"   "+r.Audience, inner-2)
		blocks = append(blocks, lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color(pal[r.Accent])).
			PaddingLeft(1).Width(inner).
			Render(title+"\n"+m.wrap(pal["overlay"], "focus "+r.Focus, inner-2)+"\n\n"+m.briefBody(b, inner-2)), "")
	}
	return lipgloss.JoinVertical(lipgloss.Left, blocks...)
}

func (m Model) briefBody(b content.Brief, w int) string {
	pal := m.pal()
	accent := pal[b.Role.Accent]
	var out []string
	for _, n := range b.Notices {
		out = append(out, m.wrap(pal["yellow"], n, w))
	}
	if m.settingsErr != nil {
		out = append(out, m.wrap(pal["red"], "The risk limit could not be read from "+m.settingsErr.Error(), w))
	}
	if len(out) > 0 {
		out = append(out, "")
	}
	section := func(title string, lines ...string) {
		out = append(out, m.fgb(accent, title))
		out = append(out, append(lines, "")...)
	}
	text := func(s string) string { return m.wrap(pal["text"], s, w) }
	// item hangs the text of a list entry under its first word.
	item := func(mark, s, color string) string {
		mw := lipgloss.Width(mark)
		return lipgloss.JoinHorizontal(lipgloss.Top, m.fg(pal["overlay"], mark), m.wrap(color, s, w-mw))
	}

	ask := []string{text(b.Ask)}
	for _, d := range b.Decision {
		ask = append(ask, item(padR(strings.ToLower(d.Label), 10), d.Value, pal["yellow"]))
	}
	if len(b.Decision) == 0 {
		ask = append(ask, m.wrap(pal["overlay"], content.NoDecision, w))
	}
	section("decision needed", ask...)
	section("the risk", text(b.Risk))

	labelW := 0
	for _, n := range b.Numbers {
		labelW = max(labelW, lipgloss.Width(n.Label)+2)
	}
	var numbers, options []string
	for _, n := range b.Numbers {
		numbers = append(numbers, item(padR(n.Label, labelW), n.Value, accent))
	}
	section("key numbers", numbers...)
	for i, o := range b.Options {
		options = append(options, item(fmt.Sprintf("%d. ", i+1), o, pal["text"]))
	}
	section("options", options...)
	out = append(out, m.fgb(accent, "confidence"), m.wrap(pal["subtext"], b.Confidence, w))
	return strings.Join(out, "\n")
}

// ── decision form ────────────────────────────────────────────────────────────

// The inputs of a decisionForm.
const (
	decisionNeeded = iota
	decisionOwner
	decisionDue
	decisionLimit
	decisionCompanyLimit
)

// decisionForm is the open form for what the briefs ask for and the risk limits.
type decisionForm struct {
	textForm
	err string
}

func newDecisionForm(m Model) *decisionForm {
	amount := func(v float64) string { // the exact value, so closing without a change keeps it
		if v == 0 {
			return ""
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	d := m.scenario.Decision
	return &decisionForm{textForm: newTextForm(m, decisionNeeded,
		formField{label: "decision needed", value: d.Needed, limit: 200},
		formField{label: "owner", value: d.Owner, limit: 80},
		formField{label: "due date", value: d.Due, limit: 10},
		formField{label: "limit, this scenario", value: amount(d.Limit), limit: 24},
		formField{label: "limit, every scenario", value: amount(m.settings.RiskLimit), limit: 24},
	)}
}

func (f decisionForm) key(m Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	f.err = ""
	switch msg.String() {
	case "esc":
		m.popup = nil
		return m, nil
	case "enter":
		if err := f.save(&m); err != nil {
			f.err = "Not saved: " + err.Error()
			m.popup = &f
			return m, nil
		}
		m.popup = nil
		m.syncViewport()
		return m, m.persistCmd()
	}
	var cmd tea.Cmd
	f.textForm, cmd = f.update(msg)
	m.popup = &f
	return m, cmd
}

func (f decisionForm) save(m *Model) error {
	d := data.Decision{
		Needed: strings.TrimSpace(f.value(decisionNeeded)),
		Owner:  strings.TrimSpace(f.value(decisionOwner)),
		Due:    strings.TrimSpace(f.value(decisionDue)),
	}
	if d.Due != "" && d.Due != m.scenario.Decision.Due {
		if _, err := time.Parse(time.DateOnly, d.Due); err != nil {
			return errors.New("the due date must be a date like 2027-01-31")
		}
	}
	var err error
	if d.Limit, err = parseLimit(f.value(decisionLimit)); err != nil {
		return err
	}
	company, err := parseLimit(f.value(decisionCompanyLimit))
	if err != nil {
		return err
	}
	if company != m.settings.RiskLimit {
		if m.homeDir == "" {
			return errNoListDir
		}
		s := m.settings
		s.RiskLimit = company
		if err := store.SaveSettings(m.homeDir, s); err != nil {
			return err
		}
		m.settings, m.settingsErr = s, nil
	}
	m.scenario.Decision = d
	return nil
}

// parseLimit reads an amount; blank is 0, which means not set.
func parseLimit(s string) (float64, error) {
	if strings.TrimSpace(s) == "" {
		return 0, nil
	}
	v, ok := parseNum(s)
	if !ok || v <= 0 || strings.Contains(s, "%") {
		return 0, fmt.Errorf("a limit must be an amount like 500k, not %q", s)
	}
	return v, nil
}

func (f decisionForm) view(m Model) string {
	return f.textForm.view(m, "◆ decision and risk limit",
		"average yearly loss you accept · this scenario's limit comes first", f.err,
		"all optional · tab next · enter save · esc cancel")
}
