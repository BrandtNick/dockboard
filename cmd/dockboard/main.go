package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/dockboard/internal/config"
	"github.com/BrandtNick/dockboard/internal/docker"
	"github.com/BrandtNick/dockboard/internal/theme"
	"github.com/BrandtNick/dockboard/internal/ui"
)

func main() {
	themeFlag := flag.String("theme", "", "color theme: "+strings.Join(theme.Names(), ", ")+" (default from config, else "+theme.Default+")")
	flag.Parse()

	cfgPath, err := config.Path()
	if err != nil {
		fail(2, err)
	}
	readPath, err := config.ReadPath()
	if err != nil {
		fail(2, err)
	}
	cfg, err := config.Load(readPath)
	if err != nil {
		fail(2, fmt.Errorf("config: %w", err))
	}
	th, err := theme.Get(pickTheme(*themeFlag, cfg))
	if err != nil {
		if *themeFlag == "" {
			err = fmt.Errorf("%s: %w", readPath, err)
		}
		fail(2, err)
	}

	client, err := docker.New()
	if err != nil {
		fail(1, err)
	}
	saveTheme := func(name string) error {
		cfg.Theme = name
		return config.Save(cfgPath, cfg)
	}
	_, err = tea.NewProgram(ui.NewApp(th, client, ui.WithThemeSaver(saveTheme))).Run()
	_ = client.Close()
	if err != nil {
		fail(1, err)
	}
}

// pickTheme prefers the --theme flag, then the config file, then the default.
func pickTheme(flagValue string, cfg config.Config) string {
	switch {
	case flagValue != "":
		return flagValue
	case cfg.Theme != "":
		return cfg.Theme
	}
	return theme.Default
}

func fail(code int, err error) {
	fmt.Fprintf(os.Stderr, "dockboard: %v\n", err)
	os.Exit(code)
}
