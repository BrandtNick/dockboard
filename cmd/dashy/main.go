package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/ui"
)

func main() {
	if _, err := tea.NewProgram(ui.NewApp()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "dashy: %v\n", err)
		os.Exit(1)
	}
}
