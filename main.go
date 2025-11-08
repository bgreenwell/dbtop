package main

import (
	"fmt"
	"os"

	"github.com/bgreenwell/dbtop/model"
	"github.com/charmbracelet/bubbletea"
)

func main() {
	m := model.New()
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
