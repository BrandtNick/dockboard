package main

import (
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/config"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

func TestPickTheme(t *testing.T) {
	for _, tc := range []struct {
		flag, cfg, want string
	}{
		{"", "", theme.Default},
		{"", "dracula", "dracula"},
		{"light", "dracula", "light"},
	} {
		if got := pickTheme(tc.flag, config.Config{Theme: tc.cfg}); got != tc.want {
			t.Errorf("flag %q cfg %q: got %q, want %q", tc.flag, tc.cfg, got, tc.want)
		}
	}
}
