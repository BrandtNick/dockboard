package containers

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func sized(m Model, w, h int) Model { return m.SetSize(w, h).(Model) }

func TestPanelShowsWhenTallEnough(t *testing.T) {
	m, _ := loaded(t, dockertest.New(api, db))
	if sized(m, 100, 10).panelVisible() {
		t.Fatal("panel should hide when the window is short")
	}
	tall := sized(m, 100, 30)
	if !tall.panelVisible() {
		t.Fatal("panel should show when there is room")
	}
	if !strings.Contains(screen(tall), "Waiting for stats") {
		t.Fatalf("panel should wait for the first sample:\n%s", screen(tall))
	}
	if hidden := press(tall, "p"); hidden.panelVisible() {
		t.Fatal("p should hide the panel")
	}
}

func TestPanelChartsAfterSamples(t *testing.T) {
	fake := dockertest.New(api)
	feed := make(chan docker.Stats, 2)
	fake.StatsFeeds["a1"] = feed
	m, cmd := loaded(t, fake)
	m = sized(m, 100, 30)
	m, waits := openStreams(t, m, cmd)

	feed <- docker.Stats{CPUPercent: 20, MemUsage: 100 << 20, MemLimit: 1 << 30}
	next, wait := m.Update(waits["a1"]())
	feed <- docker.Stats{CPUPercent: 60, MemUsage: 120 << 20, MemLimit: 1 << 30}
	next, _ = next.(Model).Update(wait())
	out := screen(next.(Model))

	// Each chart is (100-3)/2 = 48 columns, so it holds the last 48 samples.
	for _, want := range []string{"CPU 60%  peak 60%", "MEM 120M  peak 120M  of 1.0G (12%)", "48s ago", "now", "█"} {
		if !strings.Contains(out, want) {
			t.Errorf("panel missing %q:\n%s", want, out)
		}
	}
}

func TestPanelForStoppedContainer(t *testing.T) {
	m, _ := loaded(t, dockertest.New(cache))
	m = sized(m, 100, 30)
	if !strings.Contains(screen(m), "No live stats while the container is exited") {
		t.Fatalf("expected stopped message:\n%s", screen(m))
	}
}

func TestViewIsExactlyPageSize(t *testing.T) {
	m, _ := loaded(t, dockertest.New(api, db, cache))
	for _, tc := range []struct {
		name string
		keys string
	}{
		{"list", ""},
		{"panel hidden", "p"},
		{"filtered to nothing", "/zzz"},
		{"confirm open", "d"},
	} {
		for _, size := range [][2]int{{100, 30}, {80, 12}} {
			v := press(sized(m, size[0], size[1]), tc.keys).View()
			if w, h := lipgloss.Width(v), lipgloss.Height(v); w != size[0] || h != size[1] {
				t.Errorf("%s at %dx%d: view is %dx%d", tc.name, size[0], size[1], w, h)
			}
		}
	}
}
