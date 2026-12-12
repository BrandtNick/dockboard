package resources

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func TestVolumesTab(t *testing.T) {
	anon := strings.Repeat("ab", 32)
	f := dockertest.New()
	f.VolumeList = []docker.Volume{
		{Name: "pgdata", Driver: "local", Size: 300 << 20, RefCount: 1},
		{Name: anon, Driver: "local", Size: -1, RefCount: 0},
	}
	f.VolumeUsage = docker.Usage{Count: 2, Active: 1, Size: 300 << 20}
	m := specModel(t, Volumes, f)

	out := screen(m)
	for _, want := range []string{"2 volumes · 300M · 0B reclaimable · 1 in use", "pgdata", "local", "300M", "● 1", "?"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}

	m = press(m, "d")
	// The dialog wraps the warning, so check it in pieces.
	if !strings.Contains(screen(m), "Used by 1 container.") || !strings.Contains(screen(m), "until it is removed.") {
		t.Fatalf("in-use warning missing:\n%s", screen(m))
	}
	m = press(m, "n")
	m = press(m, "jd")
	if !strings.Contains(screen(m), "abababababab…") {
		t.Fatalf("long anonymous names should be shortened in the dialog:\n%s", screen(m))
	}
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	m, _ = update(m, cmd())
	if !slices.Equal(f.CallLog(), []string{"rmv " + anon}) {
		t.Fatalf("calls %v, want full name removed", f.CallLog())
	}

	m = press(m, "P")
	if !strings.Contains(screen(m), "Named volumes are kept.") {
		t.Fatalf("prune dialog should say named volumes stay:\n%s", screen(m))
	}
}
