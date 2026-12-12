package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui"
)

func main() {
	th, err := theme.Get(theme.Default)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dashy: %v\n", err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(ui.NewApp(th)).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "dashy: %v\n", err)
		os.Exit(1)
	}
}
