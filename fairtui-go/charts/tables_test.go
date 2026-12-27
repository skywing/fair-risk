package charts

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
)

// risk has a fixed loss event frequency and loss per event.
func risk(name string, events, loss float64) Risk {
	fixed := func(v float64) data.Factor { return data.Factor{Min: v, Mode: v, Max: v} }
	return Risk{Name: name, Inputs: data.Inputs{TEF: fixed(events), Vuln: fixed(1), Primary: fixed(loss), Lambda: 4}}
}

// cells returns the trimmed columns of the table line that contains label.
func cells(t *testing.T, view, label string) []string {
	t.Helper()
	for _, l := range strings.Split(view, "\n") {
		if strings.Contains(l, label) && strings.Contains(l, "│") {
			parts := strings.Split(strings.Trim(l, "│"), "│")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			return parts
		}
	}
	t.Fatalf("no row %q in\n%s", label, view)
	return nil
}

func TestHeatmap_PlacesRiskByFrequencyAndLoss(t *testing.T) {
	tests := []struct {
		events, loss float64
		row          string
		col          int
	}{
		{0.09, 99_000, "Minor", 1},
		{0.1, 100_000, "Moderate", 2},
		{0.99, 999_000, "Moderate", 2},
		{1, 1_000_000, "Major", 3},
		{9.9, 9_900_000, "Major", 3},
		{10, 10_000_000, "Severe", 4},
		{50, 50_000, "Minor", 4},
	}
	for _, tc := range tests {
		view := Heatmap([]Risk{risk("a", tc.events, tc.loss)}, 80, data.Themes["mocha"].Colors)
		if got := cells(t, view, tc.row+" │")[tc.col]; got != "1" {
			t.Errorf("%v events of %v: %s column %d = %q; want 1 in\n%s", tc.events, tc.loss, tc.row, tc.col, got, view)
		}
	}
}

func TestHeatmap_NumbersMatchTheTable(t *testing.T) {
	pal := data.Themes["mocha"].Colors
	risks := []Risk{risk("small", 0.05, 50_000), risk("large", 20, 20_000_000)}
	table := RegisterTable(risks, 120, pal)
	if got := cells(t, table, "large")[0]; got != "1" {
		t.Errorf("large is number %q; want 1", got)
	}
	if got := cells(t, table, "small")[0]; got != "2" {
		t.Errorf("small is number %q; want 2", got)
	}
	grid := Heatmap(risks, 80, pal)
	if got := cells(t, grid, "Severe │")[4]; got != "1" {
		t.Errorf("Severe/Likely = %q; want 1", got)
	}
	if got := cells(t, grid, "Minor │")[1]; got != "2" {
		t.Errorf("Minor/Rare = %q; want 2", got)
	}
}

func TestRegisterTable_ShowsLossPerEventAndALE(t *testing.T) {
	r := Risk{Name: "Example", Owner: "Park", Inputs: data.DefaultInputs()}
	got := cells(t, RegisterTable([]Risk{r}, 120, data.Themes["mocha"].Colors), "Example")
	// 60k + 0.65*250k, 280k + 0.65*1.1M, 1.4M + 0.65*6.5M
	want := []string{"1", "Example", "$222.5k", "$995.0k", "$5.62M", "$342.9k", "Park"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("row = %q; want %q", got, want)
	}
}

func TestRegisterTable_FitsWidth(t *testing.T) {
	r := risk(strings.Repeat("long name ", 12), 2, 999e6)
	r.Owner = strings.Repeat("owner ", 8)
	for _, w := range []int{76, 96, 156} {
		if got := lipgloss.Width(RegisterTable([]Risk{r}, w, data.Themes["mocha"].Colors)); got > w {
			t.Errorf("width %d: table is %d wide", w, got)
		}
	}
}

func TestHeatmap_FillsTheWidth(t *testing.T) {
	var risks []Risk
	for range 12 {
		risks = append(risks, risk("a", 0.5, 2e6))
	}
	for width := 74; width <= 240; width++ {
		grid := strings.Split(ansi.Strip(Heatmap(risks, width, data.Themes["mocha"].Colors)), "\n")
		if got := lipgloss.Width(grid[0]); got != width {
			t.Fatalf("width %d: the grid is %d wide", width, got)
		}
		cols := strings.Split(strings.Trim(grid[0], "╭╮"), "┬")
		if len(cols) != 5 {
			t.Fatalf("width %d: %d columns", width, len(cols))
		}
		narrow, wide := width, 0
		for _, c := range cols[1:] {
			narrow, wide = min(narrow, lipgloss.Width(c)), max(wide, lipgloss.Width(c))
		}
		if wide-narrow > 1 {
			t.Errorf("width %d: the frequency columns are %d to %d wide", width, narrow, wide)
		}
	}
}

func TestRegisterTable_FillsTheWidth(t *testing.T) {
	short := Risk{Name: "Short", Owner: "Kim", Inputs: data.DefaultInputs()}
	long := Risk{Name: strings.Repeat("long name ", 9) + "end", Owner: "Head of Infrastructure", Inputs: data.DefaultInputs()}
	huge := short
	huge.Inputs.Primary.Max = 999.9e12
	for name, risks := range map[string][]Risk{"short": {short}, "long": {short, long}, "huge": {huge}} {
		for width := 74; width <= 240; width++ {
			view := ansi.Strip(RegisterTable(risks, width, data.Themes["mocha"].Colors))
			for _, l := range strings.Split(view, "\n") {
				if got := lipgloss.Width(l); got != width {
					t.Fatalf("%s, width %d: a line is %d wide:\n%s", name, width, got, view)
				}
			}
			if lines := strings.Count(view, "\n") + 1; lines != len(risks)+4 {
				t.Fatalf("%s, width %d: a row wraps:\n%s", name, width, view)
			}
			if width >= 200 && name == "long" && !(strings.Contains(view, "name end ") && strings.Contains(view, "Head of Infrastructure")) {
				t.Fatalf("width %d: text is cut although there is room:\n%s", width, view)
			}
		}
	}
}
