package content

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"strconv"
	"strings"
	"text/template"

	"go.yaml.in/yaml/v3"

	"fairtui/data"
	"fairtui/engine"
)

// The wording of the briefs is in roles: one YAML file per role, in file name
// order, and common.tmpl for what they share. Values are text/template texts
// over facts. To add a role, add a file.
//
//go:embed roles
var roleFiles embed.FS

// Role is one audience of the briefs.
type Role struct {
	ID         string   `yaml:"-"` // the file name without its number
	Name       string   `yaml:"name"`
	Short      string   `yaml:"short"` // for lists; Name when it is not given
	Audience   string   `yaml:"audience"`
	Glyph      string   `yaml:"glyph"`
	Accent     string   `yaml:"accent"` // a palette key
	Focus      string   `yaml:"focus"`
	Ask        string   `yaml:"ask"`
	Risk       string   `yaml:"risk"`
	Numbers    []Number `yaml:"numbers"` // one with an empty value is left out
	Options    []string `yaml:"options"` // an empty one is left out
	Confidence string   `yaml:"confidence"`
}

// Number is a labelled figure.
type Number struct {
	Label string `yaml:"label"`
	Value string `yaml:"value"`
}

// Brief is a role's page for one scenario, ready to show.
type Brief struct {
	Role       Role
	Scenario   string
	Notices    []string // reasons not to rely on the figures
	Ask        string
	Decision   []Number // what is recorded about the decision; may be empty
	Risk       string
	Numbers    []Number
	Options    []string
	Confidence string
}

// NoDecision stands in for a decision that has not been recorded.
const NoDecision = "No decision, owner or due date is recorded yet."

// OutdatedNotice labels figures from estimates that have changed.
const OutdatedNotice = "The estimates changed since the last simulation, so these figures are out of date."

// BriefInput is everything the briefs are made from.
type BriefInput struct {
	Scenario data.Scenario
	Inputs   data.Inputs
	Run      *engine.RunResult // required
	Drivers  []engine.SensRow  // strongest first
	Plan     *Plan
	Limit    float64 // accepted average loss a year for any scenario; 0 when not set
	Outdated bool    // Inputs are not the ones that were run
}

var roles, common = mustLoadRoles()

// Roles lists the audiences in order.
func Roles() []Role { return roles }

// mustLoadRoles panics on a bad file, which only a change to roles can cause.
func mustLoadRoles() ([]Role, *template.Template) {
	shared, err := template.ParseFS(roleFiles, "roles/common.tmpl")
	if err != nil {
		panic(err)
	}
	files, err := fs.Glob(roleFiles, "roles/*.yaml")
	if err != nil {
		panic(err)
	}
	var out []Role
	for _, f := range files {
		b, err := roleFiles.ReadFile(f)
		if err != nil {
			panic(err)
		}
		r, err := parseRole(b)
		if err == nil {
			_, err = r.brief(shared, facts{})
		}
		if err != nil {
			panic(fmt.Errorf("content/%s: %w", f, err))
		}
		_, r.ID, _ = strings.Cut(strings.TrimSuffix(path.Base(f), ".yaml"), "-")
		out = append(out, r)
	}
	return out, shared
}

func parseRole(b []byte) (Role, error) {
	var r Role
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&r); err != nil {
		return r, err
	}
	if r.Name == "" || r.Ask == "" || r.Risk == "" || r.Confidence == "" || len(r.Numbers) == 0 || len(r.Options) == 0 {
		return r, errors.New("name, ask, risk, numbers, options and confidence are required")
	}
	r.Short = Or(r.Short, r.Name)
	return r, nil
}

// Briefs writes every role's brief.
func Briefs(in BriefInput) []Brief {
	f := newFacts(in)
	var notices []string
	if UsesExampleInputs(in.Inputs) {
		notices = append(notices, ExampleNotice)
	}
	if in.Outdated {
		notices = append(notices, OutdatedNotice)
	}
	var decision []Number
	d := in.Scenario.Decision
	for _, n := range []Number{{"Decision", d.Needed}, {"Owner", d.Owner}, {"Due", d.Due}} {
		if strings.TrimSpace(n.Value) != "" {
			decision = append(decision, n)
		}
	}
	out := make([]Brief, 0, len(roles))
	for _, r := range roles {
		b, err := r.brief(common, f)
		if err != nil { // the tests run every branch of every template
			b.Risk = "This brief could not be written: " + err.Error()
		}
		b.Role, b.Scenario, b.Notices, b.Decision = r, f.Name, notices, decision
		out = append(out, b)
	}
	return out
}

func (r Role) brief(shared *template.Template, f facts) (Brief, error) {
	var firstErr error
	fill := func(text string) string {
		t, err := shared.Clone()
		if err == nil {
			t, err = t.New("text").Parse(text)
		}
		var b strings.Builder
		if err == nil {
			err = t.Execute(&b, f)
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
		return strings.Join(strings.Fields(b.String()), " ")
	}
	b := Brief{Ask: fill(r.Ask), Risk: fill(r.Risk), Confidence: fill(r.Confidence)}
	for _, n := range r.Numbers {
		if v := fill(n.Value); v != "" {
			b.Numbers = append(b.Numbers, Number{fill(n.Label), v})
		}
	}
	for _, o := range r.Options {
		if s := fill(o); s != "" {
			b.Options = append(b.Options, s)
		}
	}
	return b, firstErr
}

// Markdown is the brief as a document of its own.
func (b Brief) Markdown() string {
	var s strings.Builder
	fmt.Fprintf(&s, "# %s\n\nRisk brief for %s\n", b.Scenario, b.Role.Name)
	for _, n := range b.Notices {
		fmt.Fprintf(&s, "\n> %s\n", n)
	}
	fmt.Fprintf(&s, "\n## Decision needed\n\n%s\n\n", b.Ask)
	for _, n := range b.Decision {
		fmt.Fprintf(&s, "- %s: %s\n", n.Label, n.Value)
	}
	if len(b.Decision) == 0 {
		s.WriteString(NoDecision + "\n")
	}
	fmt.Fprintf(&s, "\n## The risk\n\n%s\n\n## Key numbers\n\n", b.Risk)
	for _, n := range b.Numbers {
		fmt.Fprintf(&s, "- %s: **%s**\n", n.Label, n.Value)
	}
	s.WriteString("\n## Options\n\n")
	for i, o := range b.Options {
		fmt.Fprintf(&s, "%d. %s\n", i+1, o)
	}
	fmt.Fprintf(&s, "\n## Confidence\n\n%s\n", b.Confidence)
	return s.String()
}

// facts are what the templates can use. Figures are already formatted, so a
// template cannot calculate one. An empty string means there is none.
type facts struct {
	Name, Threat, Asset, Controls, Regulated, Records, Reviewed string
	Open                                                        string // unticked readiness items

	N, ALE, StdDev, CoV, P50, P90, P95, PAny string
	HasTenYear, HasBadYear                   bool   // P90, P95 is above zero
	TypicalLossYear, SevereLossYear          string // among the years with a loss

	Limit, LimitScope string
	OverLimit         bool

	LEF, Vuln, Lambda, PSecondary, SecondaryShare   string
	TEFRange, VulnRange, PrimaryMode, SecondaryMode string
	Driver, DriverPlain                             string // the factor that matters most

	// What a lower Vulnerability would do.
	TargetVuln, TargetCut, TargetALE string

	Planned, Compared                       bool // Compared: its figures are up to date
	Control, PlanCost, PlanEffect           string
	PlanNow, PlanAfter, NetLabel, NetAmount string
}

var plainDrivers = map[string]string{
	"TEF":            "how often the threat acts",
	"Vulnerability":  "how often an attempt succeeds",
	"Primary Loss":   "the direct cost of an event",
	"Secondary Loss": "the follow-on cost of an event",
}

func newFacts(in BriefInput) facts {
	sc, est, s, money := in.Scenario, in.Inputs, in.Run.Stats, engine.FmtMoney
	head := Foundation(in.Run)
	f := facts{
		Name:      Or(sc.Name, "this scenario"),
		Threat:    Or(sc.Threat.Community, "An unspecified threat"),
		Asset:     Or(sc.Asset.Name, "an unspecified asset"),
		Controls:  Or(sc.Threat.Controls, "none recorded"),
		Regulated: Or(strings.Join(sc.Asset.Regulated, ", "), "no recorded framework"),
		Records:   FmtRecords(sc.Asset.Records),
		Reviewed:  strings.TrimSpace(sc.Reviewed),

		N: engine.CommaInt(s.N), ALE: head["ale"], StdDev: head["stddev"], P50: head["p50"], P90: head["p90"],
		P95: head["p95"], PAny: head["pAny"], HasTenYear: s.P90 > 0, HasBadYear: s.P95 > 0,
		CoV: fmt.Sprintf("%.2f", s.Stddev/math.Max(1, s.Mean)),

		Vuln: pct(est.Vuln.Mode), Lambda: strconv.FormatFloat(est.Lambda, 'g', -1, 64), PSecondary: pct(est.PSE),
		TEFRange:    fmt.Sprintf("%g/%g/%g", est.TEF.Min, est.TEF.Mode, est.TEF.Max),
		VulnRange:   fmt.Sprintf("%.0f/%.0f/%.0f%%", est.Vuln.Min*100, est.Vuln.Mode*100, est.Vuln.Max*100),
		PrimaryMode: money(est.Primary.Mode), SecondaryMode: money(est.Secondary.Mode),
	}
	f.LEF = fmt.Sprintf("%.2f", engine.LossEventFrequency(est))
	if lef := engine.LossEventFrequency(est); lef > 0 && lef < 0.01 {
		f.LEF = "less than 0.01"
	}
	var open []string
	for _, r := range sc.Readiness {
		if !r.OK {
			open = append(open, r.Label)
		}
	}
	f.Open = strings.Join(open, ", ")
	if typical, ok := in.Run.LossYearPercentile(50); ok {
		severe, _ := in.Run.LossYearPercentile(90)
		f.TypicalLossYear, f.SevereLossYear = money(typical), money(severe)
	}

	limit := in.Limit
	f.LimitScope = "for one scenario"
	if own := sc.Decision.Limit; own > 0 {
		limit, f.LimitScope = own, "for this scenario"
	}
	if limit > 0 {
		f.Limit, f.OverLimit = money(limit), s.Mean > limit
	}

	primary := engine.PertMean(est.Primary, est.Lambda)
	secondary := est.PSE * engine.PertMean(est.Secondary, est.Lambda)
	f.SecondaryShare = "0%"
	if primary+secondary > 0 {
		f.SecondaryShare = pct(secondary / (primary + secondary))
	}
	if len(in.Drivers) > 0 && !in.Outdated && math.Abs(in.Drivers[0].Corr) >= 0.01 {
		f.Driver = in.Drivers[0].Name
		f.DriverPlain = plainDrivers[f.Driver]
	}

	// Mean loss scales with mean Vulnerability, so the effect of moving its mode
	// is exact and needs no second simulation.
	target := est.Vuln
	target.Mode = max(target.Min, target.Mode-0.20)
	if now, then := engine.PertMean(est.Vuln, est.Lambda), engine.PertMean(target, est.Lambda); now > 0 && then < now {
		f.TargetVuln, f.TargetCut, f.TargetALE = pct(target.Mode), pct(1-then/now), money(s.Mean*then/now)
	}

	if in.Plan != nil {
		f.Planned, f.Control = true, Or(in.Plan.Future.Control, "not named")
		if c := in.Plan.Comparison; c != nil {
			label, amount := c.Net()
			f.Compared, f.PlanEffect, f.PlanCost = true, planEffect(*c), money(c.AnnualCost)
			f.PlanNow, f.PlanAfter = money(c.Current.ALE), money(c.Future.ALE)
			f.NetLabel, f.NetAmount = label, money(amount)
		}
	}
	return f
}

func pct(p float64) string { return fmt.Sprintf("%.0f%%", 100*p) }

// FmtRecords shortens a record count from a million up.
func FmtRecords(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	return engine.CommaInt(n)
}
