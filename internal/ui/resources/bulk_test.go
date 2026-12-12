package resources

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func confirmAndRun(t *testing.T, m Model) Model {
	t.Helper()
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd == nil {
		t.Fatal("confirming should start the operation")
	}
	m, _ = update(m, cmd())
	return m
}

func TestImagesPruneAllCountsUnusedOnce(t *testing.T) {
	f := dockertest.New()
	f.ImageList = []docker.Image{
		{ID: "sha256:used", Repo: "app", Tag: "1", Size: 100 << 20, Containers: 1},
		{ID: "sha256:old", Repo: "old", Tag: "1", Size: 200 << 20},
		{ID: "sha256:old", Repo: "old", Tag: "latest", Size: 200 << 20}, // same image, second tag
		{ID: "sha256:none", Repo: "<none>", Tag: "<none>", Size: 50 << 20},
	}
	f.PruneResult = docker.Pruned{Count: 2, Reclaimed: 250 << 20}
	m := press(specModel(t, Images, f), "A")
	out := screen(m)
	if !strings.Contains(out, "Removes 2 images no container uses") || !strings.Contains(out, "up to 250M") {
		t.Fatalf("dialog should count 2 unused images (one per ID) and 250M:\n%s", out)
	}
	m = confirmAndRun(t, m)
	if !slices.Equal(f.CallLog(), []string{"prune images --all"}) {
		t.Fatalf("calls %v", f.CallLog())
	}
	if !strings.Contains(screen(m), "✓ Pruned 2 images, freed 250M") {
		t.Fatalf("status:\n%s", screen(m))
	}
}

func TestPruneAllWithNothingUnused(t *testing.T) {
	f := dockertest.New()
	f.ImageList = []docker.Image{{ID: "sha256:used", Repo: "app", Tag: "1", Containers: 1}}
	m := press(specModel(t, Images, f), "A")
	if m.confirm.IsOpen() || !strings.Contains(screen(m), "No unused images") {
		t.Fatalf("expected a notice instead of a dialog:\n%s", screen(m))
	}
}

func TestVolumesPruneAllWarnsAboutData(t *testing.T) {
	f := dockertest.New()
	f.VolumeList = []docker.Volume{
		{Name: "pgdata", Size: 300 << 20, RefCount: 0},
		{Name: "live", Size: 10 << 20, RefCount: 1},
	}
	m := press(specModel(t, Volumes, f), "A")
	out := screen(m)
	if !strings.Contains(out, "Removes 1 unused volume") || !strings.Contains(out, "deleted for good") {
		t.Fatalf("dialog should count and warn:\n%s", out)
	}
	confirmAndRun(t, m)
	if !slices.Equal(f.CallLog(), []string{"prune volumes --all"}) {
		t.Fatalf("calls %v", f.CallLog())
	}
}

func TestNetworksHaveNoPruneAll(t *testing.T) {
	f := dockertest.New()
	f.NetworkList = []docker.Network{{ID: "n1", Name: "old_default"}}
	if m := press(specModel(t, Networks, f), "AS"); m.confirm.IsOpen() {
		t.Fatal("A and S should do nothing on the Networks tab")
	}
}

func TestSystemPrune(t *testing.T) {
	f := dockertest.New()
	f.ImageList = []docker.Image{{ID: "sha256:a", Repo: "app", Tag: "1"}}
	f.BuildCacheUsage = docker.Usage{Count: 10, Size: 3 << 30, Reclaimable: 2 << 30}
	f.PruneResult = docker.Pruned{Count: 1, Reclaimed: 1 << 30}
	m := specModel(t, Images, f)
	if !strings.Contains(screen(m), "build cache 3.0G (2.0G reclaimable)") {
		t.Fatalf("summary should include build cache:\n%s", screen(m))
	}

	m = press(m, "S")
	if !strings.Contains(screen(m), "Volumes are kept.") {
		t.Fatalf("system prune dialog:\n%s", screen(m))
	}
	m = confirmAndRun(t, m)
	want := []string{"prune containers", "prune networks", "prune images", "prune build-cache"}
	if !slices.Equal(f.CallLog(), want) {
		t.Fatalf("calls %v, want %v", f.CallLog(), want)
	}
	if !strings.Contains(screen(m), "✓ System prune: freed 3.0G") {
		t.Fatalf("status:\n%s", screen(m))
	}
}
