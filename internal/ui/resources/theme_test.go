package resources

import (
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

func TestSetThemeReloadsRows(t *testing.T) {
	f := newFake()
	m := newModel(t, f)
	light, _ := theme.Get("solarized-light")
	next, cmd := m.SetTheme(light)
	if cmd == nil {
		t.Fatal("rows are styled on load, so a theme change must reload")
	}
	if _, ok := cmd().(loadedMsg); !ok {
		t.Fatal("expected the reload to produce a loadedMsg")
	}
	if next.(Model).th.Name != "solarized-light" {
		t.Fatal("theme not stored")
	}
}
