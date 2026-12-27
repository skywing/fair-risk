package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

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
				lines := strings.Split(strings.TrimSpace(ansi.Strip(m.viewInputs())), "\n")
				if last := lines[len(lines)-1]; strings.Count(last, "╰") != 2 || strings.Count(last, "╯") != 2 {
					t.Errorf("the columns do not end on the same row:\n%s", strings.Join(lines, "\n"))
				}
			})
		}
	}
}
