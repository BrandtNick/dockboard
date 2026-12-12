package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui"
)

func main() {
	themeName := flag.String("theme", theme.Default, "color theme: "+strings.Join(theme.Names(), ", "))
	flag.Parse()

	th, err := theme.Get(*themeName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dashy: %v\n", err)
		os.Exit(2)
	}
	if _, err := tea.NewProgram(ui.NewApp(th)).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "dashy: %v\n", err)
		os.Exit(1)
	}
}
