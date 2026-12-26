package charts

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"fairtui/engine"
)

func TestPad_CountsCharactersNotBytes(t *testing.T) {
	tests := []struct{ name, got, want string }{
		{"right pads", padRight("██", 4), "██  "},
		{"right keeps full width", padRight("████", 4), "████"},
		{"right truncates", padRight("█████", 4), "████"},
		{"left pads", padLeft("██", 4), "  ██"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestTornado_BarLengthsAreProportional(t *testing.T) {
	const width = 24 // 12 cells either side of the axis
	rows := []engine.SensRow{{Name: "A", Corr: 0.4}, {Name: "B", Corr: -0.2}, {Name: "C", Corr: 0.1}}
	want := []int{12, 6, 3}
	lines := strings.Split(strings.TrimRight(Tornado(rows, width, "#ffffff", "#ffffff", "#ffffff"), "\n"), "\n")
	if len(lines) != len(rows) {
		t.Fatalf("got %d lines, want %d", len(lines), len(rows))
	}
	for i, l := range lines {
		if got := strings.Count(l, "█"); got != want[i] {
			t.Errorf("%s: bar is %d cells, want %d: %q", rows[i].Name, got, want[i], l)
		}
		if got := lipgloss.Width(l); got != lipgloss.Width(lines[0]) {
			t.Errorf("%s: line width %d differs from first line %d", rows[i].Name, got, lipgloss.Width(lines[0]))
		}
	}
}
