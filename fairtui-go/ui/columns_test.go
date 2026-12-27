package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
	"fairtui/store"
)

// assertLevel checks that the two columns of a tab end on the same row.
func assertLevel(t *testing.T, view string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(ansi.Strip(view)), "\n")
	if last := lines[len(lines)-1]; strings.Count(last, "╰") != 2 || strings.Count(last, "╯") != 2 {
		t.Errorf("the columns do not end on the same row:\n%s", strings.Join(lines, "\n"))
	}
}

func TestInputs_ColumnsAreTheSameHeight(t *testing.T) {
	for _, width := range []int{80, 100, 120, 160} {
		current := inputsModel()
		edited := current
		edited.inputs.TEF.Min = 0.06 // no longer the examples, so there is no notice
		for name, m := range map[string]Model{
			"example values":       current,
			"own values":           edited,
			"future":               press(current, "f"),
			"future of own values": press(edited, "f"),
			"typing a value":       press(edited, "enter"),
		} {
			m.width = width
			t.Run(fmt.Sprintf("%s, %d wide", name, width), func(t *testing.T) {
				assertLevel(t, m.viewInputs())
			})
		}
	}
}

func TestSimulate_ColumnsAreTheSameHeight(t *testing.T) {
	none := inputsModel()
	noLoss := none
	noLoss.inputs.TEF = data.Factor{}
	running := ran(none)
	running.running = true
	for name, m := range map[string]Model{"no run": none, "run": ran(none), "running again": running, "no losses": ran(noLoss)} {
		for _, width := range []int{80, 120, 160} {
			m.width = width
			t.Run(fmt.Sprintf("%s, %d wide", name, width), func(t *testing.T) {
				assertLevel(t, m.viewSimulate())
			})
		}
	}
}

// edges are the columns where the panels of a row end, from its top border.
func edges(line string) (ends []int) {
	for i, r := range []rune(line) {
		if r == '╮' {
			ends = append(ends, i)
		}
	}
	return ends
}

func TestResults_RowsLineUp(t *testing.T) {
	for name, m := range map[string]Model{"current": ran(inputsModel()), "with a future state": ran(plannedModel(50_000))} {
		for width := 80; width <= 200; width += 7 {
			m.width = width
			t.Run(fmt.Sprintf("%s, %d wide", name, width), func(t *testing.T) {
				view := ansi.Strip(m.viewResults())
				assertLevel(t, view)
				var rows [][]int
				for _, l := range strings.Split(view, "\n") {
					if e := edges(l); len(e) > 0 {
						rows = append(rows, e)
					}
				}
				first, last := rows[0], rows[len(rows)-1]
				for _, r := range rows {
					if r[len(r)-1] != first[len(first)-1] {
						t.Errorf("the rows end at different columns %v:\n%s", rows, view)
					}
				}
				left, right := last[0]+1, last[1]-last[0]-1
				if ratio := float64(left) / float64(right); ratio < 0.76 || ratio > 0.90 {
					t.Errorf("panels are %d and %d wide, want about 9 to 11", left, right)
				}
				for _, l := range strings.Split(view, "\n") {
					if strings.HasPrefix(l, "│ p99 ") && !strings.Contains(l[:strings.LastIndex(l, "│")], "$") {
						t.Errorf("a percentile wraps:\n%s", view)
					}
				}
			})
		}
	}
}

func TestResults_PercentilesRunFromMaxToMin(t *testing.T) {
	view := ansi.Strip(ran(inputsModel()).viewResults())
	last := -1
	for _, label := range []string{"max", "p99", "p95", "p90", "p75", "p50", "p25", "p10", "min"} {
		at := strings.Index(view, "│ "+label+" ")
		if at <= last {
			t.Fatalf("%s is missing or out of order in\n%s", label, view)
		}
		last = at
	}
}

func TestHeatmap_PanelsFillTheWindow(t *testing.T) {
	m := inputsModel()
	m.records = []store.Record{{ID: "a", Name: strings.Repeat("a long name ", 8), Inputs: data.DefaultInputs(), Scenario: data.DefaultScenario()}}
	for width := 80; width <= 200; width += 7 {
		m.width = width
		var ends []int
		lines := strings.Split(ansi.Strip(m.viewHeatmap()), "\n")
		for _, l := range lines {
			if strings.HasPrefix(l, "╭") || strings.HasPrefix(l, "╰") {
				ends = append(ends, lipgloss.Width(strings.TrimRight(l, " ")))
			}
			if lipgloss.Width(l) > width {
				t.Fatalf("width %d: a line is %d wide", width, lipgloss.Width(l))
			}
		}
		if want := []int{width - 2, width - 2, width - 2, width - 2}; !slices.Equal(ends, want) {
			t.Errorf("width %d: the panels end at %v, want %v", width, ends, want)
		}
	}
}
