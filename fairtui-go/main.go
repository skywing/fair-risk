// Command fairtui is a terminal user interface for FAIR cyber-risk
// quantification, built with Bubble Tea. Run with: go run .
package main

import (
	"errors"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/ui"
)

func main() {
	final, err := tea.NewProgram(ui.New(), tea.WithAltScreen()).Run()
	if m, ok := final.(ui.Model); ok {
		err = errors.Join(err, m.Flush())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
