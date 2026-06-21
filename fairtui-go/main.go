// Command fairtui is a terminal user interface for FAIR cyber-risk
// quantification, built with Bubble Tea. Run with: go run .
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"fairtui/ui"
)

func main() {
	p := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
