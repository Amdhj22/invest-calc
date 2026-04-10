package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"investment-calc/model"
)

func main() {
	p := tea.NewProgram(model.New())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error running program:", err)
		os.Exit(1)
	}
}
