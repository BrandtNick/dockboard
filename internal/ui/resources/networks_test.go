package resources

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func TestNetworksTab(t *testing.T) {
	f := dockertest.New()
	f.NetworkList = []docker.Network{
		{ID: "n1", Name: "app_default", Driver: "bridge", Scope: "local", Subnet: "172.20.0.0/16", Containers: 2},
		{ID: "n2", Name: "bridge", Driver: "bridge", Scope: "local", Subnet: "172.17.0.0/16"},
		{ID: "n3", Name: "old_default", Driver: "bridge", Scope: "local"},
	}
	m := specModel(t, Networks, f)

	out := screen(m)
	for _, want := range []string{"3 networks · 1 in use", "app_default", "172.20.0.0/16", "● 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}

	m = press(m, "d")
	if !strings.Contains(screen(m), "2 containers are attached.") {
		t.Fatalf("attached warning missing:\n%s", screen(m))
	}
	m = press(m, "n")

	m = press(m, "jd") // bridge
	if m.confirm.IsOpen() || !strings.Contains(screen(m), "bridge is built into Docker") {
		t.Fatalf("built-in network should refuse:\n%s", screen(m))
	}

	m = press(m, "jd")
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	m, _ = update(m, cmd())
	if !slices.Equal(f.CallLog(), []string{"rmn n3"}) {
		t.Fatalf("calls %v, want [rmn n3]", f.CallLog())
	}
	if !strings.Contains(screen(m), "✓ Removed old_default") {
		t.Fatalf("success status missing:\n%s", screen(m))
	}
}
