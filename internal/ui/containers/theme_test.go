package containers

import (
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

func TestSetThemeRestylesRowsAndLogs(t *testing.T) {
	m, _ := loaded(t, dockertest.New(api))
	m = press(m, "l") // an open log viewer must accept the theme too

	dracula, _ := theme.Get("dracula")
	next, cmd := m.SetTheme(dracula)
	m = next.(Model)
	if cmd != nil {
		t.Fatal("containers restyle in place and need no reload")
	}
	if m.palette != dracula.Palette {
		t.Fatal("palette not updated")
	}
	// The state cell of a running container uses the new success color.
	if got := m.row(docker.Container{State: "running"})[2].Style.GetForeground(); got != dracula.Palette.Success {
		t.Fatalf("running state color %v, want dracula success %v", got, dracula.Palette.Success)
	}
}
