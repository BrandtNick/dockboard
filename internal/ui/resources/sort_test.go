package resources

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func labels(m Model) []string {
	var out []string
	for _, it := range m.items {
		out = append(out, it.Label)
	}
	return out
}

func headerLine(m Model) string { return strings.Split(screen(m), "\n")[1] }

func TestVolumesNamedBeforeAnonymous(t *testing.T) {
	anon := strings.Repeat("0f", 32)
	f := dockertest.New()
	f.VolumeList = []docker.Volume{
		{Name: anon, Size: 900},
		{Name: "pgdata", Size: 300, RefCount: 1},
		{Name: "cache", Size: 50},
	}
	m := specModel(t, Volumes, f)
	if got := labels(m); !slices.Equal(got, []string{"cache", "pgdata", "0f0f0f0f0f0f…"}) {
		t.Fatalf("name sort should put named volumes first, got %v", got)
	}

	m = press(m, "o") // size, biggest first
	if got := labels(m); got[0] != "0f0f0f0f0f0f…" || !strings.Contains(headerLine(m), "SIZE ▼") {
		t.Fatalf("size sort: %v / %q", got, headerLine(m))
	}
	m = press(m, "O")
	if got := labels(m); got[0] != "cache" || !strings.Contains(headerLine(m), "SIZE ▲") {
		t.Fatalf("reversed size sort: %v / %q", got, headerLine(m))
	}
}

func TestNetworksByContainers(t *testing.T) {
	f := dockertest.New()
	f.NetworkList = []docker.Network{
		{ID: "n1", Name: "alpha"},
		{ID: "n2", Name: "busy", Containers: 4},
		{ID: "n3", Name: "bridge", Containers: 1},
	}
	m := press(specModel(t, Networks, f), "o")
	if got := labels(m); !slices.Equal(got, []string{"busy", "bridge", "alpha"}) {
		t.Fatalf("most attached first, got %v", got)
	}
	if m = press(m, "o"); !strings.Contains(headerLine(m), "NAME ▲") {
		t.Fatalf("o should wrap back to name, header %q", headerLine(m))
	}
}

func TestSortSurvivesReloadAndFilter(t *testing.T) {
	f := dockertest.New()
	f.ImageList = []docker.Image{
		{ID: "a", Repo: "small", Tag: "1", Size: 10},
		{ID: "b", Repo: "big", Tag: "1", Size: 999},
		{ID: "c", Repo: "<none>", Tag: "<none>", Size: 500},
	}
	m := specModel(t, Images, f)
	if got := labels(m); got[len(got)-1] != "c" {
		t.Fatalf("untagged images should sort last by name, got %v", got)
	}
	m = press(m, "o") // size
	m, _ = update(m, m.load()())
	if got := labels(m); !slices.Equal(got, []string{"big:1", "c", "small:1"}) {
		t.Fatalf("reload should keep the size order, got %v", got)
	}
	m = press(m, "/s")
	if got := labels(m); !slices.Equal(got, []string{"small:1"}) {
		t.Fatalf("filter on a sorted list, got %v", got)
	}
}
