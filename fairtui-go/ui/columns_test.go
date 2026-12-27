package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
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
