// Package data holds the default FAIR scenario, model inputs, risk register,
// and Catppuccin-style themes, plus the shared model types.
package data

// ── shared model types ──────────────────────────────────────────────────────

// Factor is a PERT-distributed estimate (min / most-likely / max).
type Factor struct {
	Min   float64 `json:"min"`
	Mode  float64 `json:"mode"`
	Max   float64 `json:"max"`
	Label string  `json:"label"`
	Unit  string  `json:"unit"`
}

// Inputs holds every parameter the Monte Carlo engine consumes.
type Inputs struct {
	TEF       Factor  `json:"tef"`
	Vuln      Factor  `json:"vuln"`
	Primary   Factor  `json:"primary"`
	Secondary Factor  `json:"secondary"`
	PSE       float64 `json:"pse"`    // P(secondary | loss event)
	Lambda    float64 `json:"lambda"` // PERT concentration
}

// FutureState is the same scenario with a planned control in place.
type FutureState struct {
	Control    string  `json:"control"`
	AnnualCost float64 `json:"annual_cost"`
	Inputs     Inputs  `json:"inputs"`
}

// Driver is a decomposed FAIR sub-factor (Contact, PoA, TCap, RS).
type Driver struct {
	Min   float64 `json:"min"`
	Mode  float64 `json:"mode"`
	Max   float64 `json:"max"`
	Label string  `json:"label"`
}

type Drivers struct {
	Contact Driver `json:"contact"`
	PoA     Driver `json:"poa"`
	TCap    Driver `json:"tcap"`
	RS      Driver `json:"rs"`
}

type Asset struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Records   int      `json:"records"`
	Regulated []string `json:"regulated"`
}

type Threat struct {
	Community string `json:"community"`
	Motive    string `json:"motive"`
	Access    string `json:"access"`
	Controls  string `json:"controls"`
}

type ReadyItem struct {
	Label string `json:"label"`
	OK    bool   `json:"ok"`
}

type Scenario struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Asset     Asset       `json:"asset"`
	Threat    Threat      `json:"threat"`
	Horizon   string      `json:"horizon"`
	Owner     string      `json:"owner"`
	Reviewed  string      `json:"reviewed"`
	Narrative string      `json:"narrative"`
	Readiness []ReadyItem `json:"readiness"`
}

// RiskRow is one entry in the 4×4 heat-map register.
type RiskRow struct {
	ID, Name              string
	Freq, Impact          int
	Owner                 string
	ALE, Min, MostLikely, Max float64
}

// Theme is a named color palette.
type Theme struct {
	Name   string
	Dark   bool
	Colors map[string]string
}

// ── defaults ─────────────────────────────────────────────────────────────────

func DefaultScenario() Scenario {
	return Scenario{
		ID:   "insider-exfil-2026",
		Name: "Insider data exfiltration",
		Asset: Asset{
			Name:      "Customer PII database (prod)",
			Kind:      "database / tier-2",
			Records:   4_200_000,
			Regulated: []string{"GDPR", "CCPA", "HIPAA-lite"},
		},
		Threat: Threat{
			Community: "Privileged insider",
			Motive:    "Financial gain · resentment",
			Access:    "authenticated, read on PII",
			Controls:  "DLP (partial), UEBA (alerting), MFA, RBAC",
		},
		Horizon:  "12 months",
		Owner:    "CISO · L. Park",
		Reviewed: "2026-04-22",
		Narrative: "A trusted insider with read access to the customer PII database performs " +
			"unauthorized exfiltration over a 12-month horizon. Detection relies on UEBA + partial " +
			"DLP egress filtering. Magnitudes reflect regulatory penalties (GDPR/CCPA), customer " +
			"notification, credit monitoring, and reputational drag on enterprise renewals.",
		Readiness: []ReadyItem{
			{"scope agreed with risk owner", true},
			{"calibrated experts confirmed", true},
			{"control baseline documented", true},
			{"independent review", false},
			{"data classification confirmed", true},
		},
	}
}

// NewScenario is a blank scenario: only the readiness checklist is carried
// over, with every item unticked.
func NewScenario(id, name string) Scenario {
	ready := DefaultScenario().Readiness
	for i := range ready {
		ready[i].OK = false
	}
	return Scenario{ID: id, Name: name, Horizon: "12 months", Readiness: ready}
}

func DefaultInputs() Inputs {
	return Inputs{
		TEF:       Factor{0.05, 0.25, 1.20, "Threat Event Frequency", "events/yr"},
		Vuln:      Factor{0.30, 0.55, 0.85, "Vulnerability", "P(loss|threat)"},
		Primary:   Factor{60_000, 280_000, 1_400_000, "Primary Loss", "USD / event"},
		Secondary: Factor{250_000, 1_100_000, 6_500_000, "Secondary Loss", "USD / event"},
		PSE:       0.65,
		Lambda:    4,
	}
}

func DefaultDrivers() Drivers {
	return Drivers{
		Contact: Driver{6, 12, 36, "Contact Frequency"},
		PoA:     Driver{0.01, 0.04, 0.12, "Probability of Action"},
		TCap:    Driver{0.45, 0.65, 0.90, "Threat Capability"},
		RS:      Driver{0.30, 0.55, 0.80, "Resistance Strength"},
	}
}

func Register() []RiskRow {
	return []RiskRow{
		{"R-001", "Insider PII exfil", 2, 3, "Park", 842_000, 120_000, 780_000, 3_200_000},
		{"R-002", "Ransomware (file svc)", 1, 3, "Kobashi", 1_240_000, 250_000, 1_100_000, 5_800_000},
		{"R-003", "Public S3 bucket", 3, 1, "Diaz", 196_000, 18_000, 140_000, 620_000},
		{"R-004", "Stolen laptop · exec", 2, 1, "Park", 88_000, 8_000, 65_000, 280_000},
		{"R-005", "Vendor SaaS breach", 1, 2, "Park", 312_000, 40_000, 260_000, 1_100_000},
		{"R-006", "Phishing → cred theft", 3, 2, "Kobashi", 540_000, 60_000, 420_000, 1_800_000},
		{"R-007", "DDoS · checkout", 1, 1, "Diaz", 70_000, 6_000, 55_000, 240_000},
		{"R-008", "Privilege escalation", 0, 3, "Park", 412_000, 80_000, 340_000, 1_600_000},
		{"R-009", "BEC · finance", 2, 2, "Kobashi", 285_000, 25_000, 220_000, 950_000},
	}
}

var HorizonOptions = []string{"3 months", "6 months", "12 months", "24 months", "36 months"}

// ── Catppuccin-ish palettes ──────────────────────────────────────────────────

var ThemeOrder = []string{"mocha", "frappe", "tokyonight", "latte"}

var Themes = map[string]Theme{
	"mocha": {Name: "Mocha", Dark: true, Colors: map[string]string{
		"bg": "#1e1e2e", "mantle": "#181825", "crust": "#11111b",
		"surface0": "#313244", "surface1": "#45475a", "surface2": "#585b70",
		"overlay": "#6c7086", "text": "#cdd6f4", "subtext": "#a6adc8",
		"lavender": "#b4befe", "blue": "#89b4fa", "sapphire": "#74c7ec",
		"teal": "#94e2d5", "green": "#a6e3a1", "yellow": "#f9e2af",
		"peach": "#fab387", "maroon": "#eba0ac", "red": "#f38ba8",
		"mauve": "#cba6f7", "pink": "#f5c2e7",
	}},
	"frappe": {Name: "Frappé", Dark: true, Colors: map[string]string{
		"bg": "#303446", "mantle": "#292c3c", "crust": "#232634",
		"surface0": "#414559", "surface1": "#51576d", "surface2": "#626880",
		"overlay": "#737994", "text": "#c6d0f5", "subtext": "#b5bfe2",
		"lavender": "#babbf1", "blue": "#8caaee", "sapphire": "#85c1dc",
		"teal": "#81c8be", "green": "#a6d189", "yellow": "#e5c890",
		"peach": "#ef9f76", "maroon": "#ea999c", "red": "#e78284",
		"mauve": "#ca9ee6", "pink": "#f4b8e4",
	}},
	"tokyonight": {Name: "Tokyo Night", Dark: true, Colors: map[string]string{
		"bg": "#1a1b26", "mantle": "#16161e", "crust": "#0f0f17",
		"surface0": "#24283b", "surface1": "#2f334d", "surface2": "#414868",
		"overlay": "#565f89", "text": "#c0caf5", "subtext": "#9aa5ce",
		"lavender": "#bb9af7", "blue": "#7aa2f7", "sapphire": "#7dcfff",
		"teal": "#73daca", "green": "#9ece6a", "yellow": "#e0af68",
		"peach": "#ff9e64", "maroon": "#f7768e", "red": "#f7768e",
		"mauve": "#bb9af7", "pink": "#ff007c",
	}},
	"latte": {Name: "Latte", Dark: false, Colors: map[string]string{
		"bg": "#eff1f5", "mantle": "#e6e9ef", "crust": "#dce0e8",
		"surface0": "#ccd0da", "surface1": "#bcc0cc", "surface2": "#acb0be",
		"overlay": "#9ca0b0", "text": "#4c4f69", "subtext": "#5c5f77",
		"lavender": "#7287fd", "blue": "#1e66f5", "sapphire": "#209fb5",
		"teal": "#179299", "green": "#40a02b", "yellow": "#df8e1d",
		"peach": "#fe640b", "maroon": "#e64553", "red": "#d20f39",
		"mauve": "#8839ef", "pink": "#ea76cb",
	}},
}
